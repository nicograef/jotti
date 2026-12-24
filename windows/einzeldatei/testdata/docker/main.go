// docker steht im Smoke-Modus uebernahme für Docker Desktop, das auf keinem Windows-Runner Linux-Container
// startet. Es spielt die Daten aus UEBERNAHME_QUELLE ab, die scripts/uebernahme-quelle.sh aus echten
// Volumes gelesen hat, und lehnt jeden Aufruf ab, den die Übernahme nicht braucht.
//
// Dateien in UEBERNAHME_QUELLE: laeuft (laufende Container, der älteste zuerst), befehle.log (jeder
// Aufruf), offen (es gibt eine offene Kassensitzung), offen-kopie (sie kam erst nach der Prüfung an der
// laufenden Datenbank dazu), haengt (pg_dump bleibt stehen), weg (die Container sind gelöscht).
//
// "docker proxy" steht für den Proxy der wieder gestarteten Installation: Er antwortet auf Port 443 mit
// der CA aus UEBERNAHME_QUELLE auf jede Anfrage mit 200. Als pg_ctl.exe steht es für eine Datenbank, die
// läuft und sich nicht beenden lässt.
package main

import (
	"archive/tar"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

var quelle = os.Getenv("UEBERNAHME_QUELLE")

func main() {
	if strings.EqualFold(filepath.Base(os.Args[0]), "pg_ctl.exe") {
		if slices.Contains(os.Args, "status") {
			return
		}
		fmt.Fprintln(os.Stderr, "pg_ctl: server does not shut down")
		os.Exit(1)
	}
	starte := docker
	if slices.Equal(os.Args[1:], []string{"proxy"}) {
		starte = func([]string) error { return proxy() }
	}
	if err := starte(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func docker(args []string) error {
	log, err := os.OpenFile(filepath.Join(quelle, "befehle.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(log, strings.Join(args, " "))
	if err := errors.Join(err, log.Close()); err != nil {
		return err
	}
	if len(args) < 5 || args[0] != "--config" || args[2] != "--host" {
		return errors.New("die Verbindung fehlt")
	}
	args = args[4:]
	aufruf := strings.Join(args, " ")
	switch {
	case aufruf == "version --format {{.Server.Os}}":
		fmt.Println("linux")
		return nil
	case strings.HasPrefix(aufruf, "volume inspect "):
		if !slices.Contains([]string{"jotti-local_postgres-data", "jotti-local_caddy-data", "jotti-local_proxy-state"}, args[2]) {
			return fmt.Errorf("get %s: no such volume", args[2])
		}
		return nil
	case args[0] == "ps":
		return zeigeLaufende(strings.Contains(aufruf, "volume=jotti-local_postgres-data"))
	case args[0] == "stop":
		return aendere(func(namen []string) []string {
			return slices.DeleteFunc(namen, func(name string) bool { return slices.Contains(args[1:], name) })
		})
	case args[0] == "start":
		if istDa("weg") {
			return fmt.Errorf("No such container: %s", args[1]) //nolint:staticcheck // Wortlaut von docker
		}
		return aendere(func(namen []string) []string {
			namen = slices.DeleteFunc(namen, func(name string) bool { return slices.Contains(args[1:], name) })
			return append(namen, args[1:]...)
		})
	case aufruf == "rm --force jotti-uebernahme":
		return nil
	case strings.HasPrefix(aufruf, "container inspect --format {{.State.Running}}"):
		fmt.Println("true")
		return nil
	case strings.HasPrefix(aufruf, "container inspect --format {{.Config.Image}}"):
		fmt.Println("postgres:17.12")
		return nil
	case args[0] == "run":
		return starte(aufruf)
	case strings.HasPrefix(aufruf, "exec jotti-postgres-local ") && strings.HasSuffix(aufruf, offeneSitzungen):
		return zaehle(istDa("offen"))
	case strings.HasPrefix(aufruf, "exec jotti-uebernahme "):
		return fuehreAus(aufruf)
	}
	return fmt.Errorf("unerwarteter Aufruf %q", aufruf)
}

func laufende() ([]string, error) {
	data, err := os.ReadFile(filepath.Join(quelle, "laeuft"))
	return strings.Fields(string(data)), err
}

func zeigeLaufende(nurPostgres bool) error {
	namen, err := laufende()
	slices.Reverse(namen) // der jüngste zuerst, wie docker ps
	for _, name := range namen {
		if !nurPostgres || name == "jotti-postgres-local" {
			fmt.Println(name)
		}
	}
	return err
}

func aendere(wie func(namen []string) []string) error {
	namen, err := laufende()
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(quelle, "laeuft"), []byte(strings.Join(wie(namen), "\n")+"\n"), 0o600)
}

func starte(aufruf string) error {
	if namen, err := laufende(); err != nil || slices.Contains(namen, "jotti-postgres-local") {
		return errors.Join(err, errors.New("die Datenbank der Quelle laeuft noch"))
	}
	switch {
	case !strings.Contains(aufruf, ",readonly") || strings.Contains(aufruf, " -v "):
		return errors.New("das Volume ist beschreibbar eingehaengt")
	case strings.Contains(aufruf, " --detach "):
		return nil
	case strings.Contains(aufruf, "tar -C caddy"):
		return packe(filepath.Join(quelle, "caddy"))
	case strings.HasSuffix(aufruf, "cat install.json"):
		return gibAus("install.json")
	}
	return fmt.Errorf("unerwarteter Container %q", aufruf)
}

func fuehreAus(aufruf string) error {
	switch {
	case strings.Contains(aufruf, " pg_isready "):
		return nil
	case strings.Contains(aufruf, " pg_dump "):
		for istDa("haengt") {
			time.Sleep(time.Second)
		}
		return gibAus("daten.dump")
	case strings.HasSuffix(aufruf, offeneSitzungen):
		return zaehle(istDa("offen") || istDa("offen-kopie"))
	case strings.Contains(aufruf, "json_build_object"):
		return gibAus("kennzahlen.json")
	case strings.Contains(aufruf, "string_agg"):
		fmt.Println("SELECT 1")
		return nil
	}
	return fmt.Errorf("unerwarteter Befehl %q", aufruf)
}

const offeneSitzungen = "SELECT count(*) FROM public.kassensitzungen WHERE status <> 'abgeschlossen'"

func zaehle(offen bool) error {
	if offen {
		fmt.Println("1")
	} else {
		fmt.Println("0")
	}
	return nil
}

func proxy() error {
	root := filepath.Join(quelle, "caddy", "pki", "authorities", "local", "root")
	ca, err := tls.LoadX509KeyPair(root+".crt", root+".key")
	if err != nil {
		return err
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	der, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{
		SerialNumber: big.NewInt(1), NotAfter: time.Now().Add(time.Hour), IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)},
	}, ca.Leaf, key.Public(), ca.PrivateKey)
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr: "127.0.0.1:443", ReadHeaderTimeout: time.Second,
		Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}},
		},
	}
	return server.ListenAndServeTLS("", "")
}

func istDa(name string) bool {
	_, err := os.Stat(filepath.Join(quelle, name))
	return err == nil
}

func gibAus(name string) error {
	data, err := os.ReadFile(filepath.Join(quelle, name))
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(data)
	return err
}

func packe(dir string) error {
	w := tar.NewWriter(os.Stdout)
	return errors.Join(w.AddFS(os.DirFS(dir)), w.Close())
}
