// docker steht im Smoke-Modus uebernahme für Docker Desktop, das auf keinem Windows-Runner Linux-Container
// startet. Es spielt die Daten aus UEBERNAHME_QUELLE ab, die scripts/uebernahme-quelle.sh aus echten
// Volumes gelesen hat, und lehnt jeden Aufruf ab, den die Übernahme nicht braucht.
//
// Dateien in UEBERNAHME_QUELLE: laeuft (laufende Container, der älteste zuerst), befehle.log (jeder
// Aufruf), offen (es gibt eine offene Kassensitzung), haengt (pg_dump bleibt stehen).
package main

import (
	"archive/tar"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

var quelle = os.Getenv("UEBERNAHME_QUELLE")

func main() {
	if err := docker(os.Args[1:]); err != nil {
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
		return aendere(func(namen []string) []string { return append(namen, args[1:]...) })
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
	case strings.Contains(aufruf, "FROM public.kassensitzungen WHERE"):
		if istDa("offen") {
			fmt.Println("1")
		} else {
			fmt.Println("0")
		}
		return nil
	case strings.Contains(aufruf, "json_build_object"):
		return gibAus("kennzahlen.json")
	case strings.Contains(aufruf, "string_agg"):
		fmt.Println("SELECT 1")
		return nil
	}
	return fmt.Errorf("unerwarteter Befehl %q", aufruf)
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
