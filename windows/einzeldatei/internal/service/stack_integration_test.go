//go:build integration && linux

package service

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"testing/fstest"
	"time"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/core"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/proxy"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/sicherung"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/uebernahme"
	"golang.org/x/sys/unix"
)

const (
	alt    = "v1.0.0"
	neu    = "v1.1.0"
	hotfix = "v1.1.1"
)

// club ist ein Datenverzeichnis, auf dem mehrere Versionen des Dienstes nacheinander laufen.
type club struct {
	t     *testing.T
	pfade layout.Paths
	bin   string
}

// neuerClub braucht die Programme von Postgres; scripts/test-integration.sh startet diese Tests deshalb
// im Postgres-Image und setzt POSTGRES_BIN.
func neuerClub(t *testing.T) club {
	bin := os.Getenv("POSTGRES_BIN")
	if bin == "" {
		t.Skip("POSTGRES_BIN fehlt; scripts/test-integration.sh setzt es")
	}
	c := club{t: t, bin: bin}
	c.pfade = layout.NewPaths(t.TempDir(), t.TempDir(), alt)
	for _, dir := range []string{c.pfade.Zugang, c.pfade.Logs, c.pfade.Caddy, c.pfade.Backups, c.pfade.Auftraege} {
		ok(t, os.MkdirAll(dir, 0o700))
	}
	ok(t, os.WriteFile(c.pfade.Env, []byte(core.EnvContent()), 0o600))
	return c
}

// migrationen sind die echten und dazu die SQL-Texte in weitere.
func migrationen(t *testing.T, weitere map[string]string) fs.FS {
	dir := os.DirFS("../../../../database/migrations")
	namen, err := fs.Glob(dir, "*.up.sql")
	ok(t, err)
	alle := fstest.MapFS{}
	for _, name := range namen {
		data, err := fs.ReadFile(dir, name)
		ok(t, err)
		alle[name] = &fstest.MapFile{Data: data}
	}
	for name, text := range weitere {
		alle[name] = &fstest.MapFile{Data: []byte(text)}
	}
	return alle
}

var (
	gut    = map[string]string{"98_tabelle.up.sql": "CREATE TABLE tabelle98 (id int);"}
	kaputt = map[string]string{"98_tabelle.up.sql": "CREATE TABLE tabelle98 (id int);", "99_kaputt.up.sql": "SELECT gibt_es_nicht;"}
)

func (c club) stack(version string, weitere map[string]string) Stack {
	paths := layout.NewPaths(filepath.Dir(c.pfade.ProgramRoot), c.pfade.Data, version)
	paths.PostgresBin = c.bin
	return Stack{
		Paths: paths, Version: version, Migrations: migrationen(c.t, weitere),
		PrepareDir: func(dir string) error { return os.MkdirAll(dir, 0o700) },
	}
}

// starte lässt version laufen, bis sie gesund ist, ruft dann pruefe und beendet sie. Der Fehler ist der des Dienstes.
func (c club) starte(version string, weitere map[string]string, pruefe func(db *sql.DB)) error {
	c.t.Helper()
	stack := c.stack(version, weitere)
	ctx, cancel := context.WithTimeout(c.t.Context(), 2*time.Minute)
	defer cancel()
	ende := make(chan error, 1)
	go func() { ende <- stack.Run(ctx) }()
	for {
		select {
		case err := <-ende:
			ok(c.t, ctx.Err())
			return err
		case <-time.After(100 * time.Millisecond):
		}
		if c.fertig(version) {
			break
		}
	}
	if pruefe != nil {
		db := c.db()
		pruefe(db)
		ok(c.t, db.Close())
	}
	cancel()
	return <-ende
}

func (c club) fertig(version string) bool {
	ctx, cancel := context.WithTimeout(c.t.Context(), time.Second)
	defer cancel()
	if WaitReady(ctx, c.pfade) != nil {
		return false
	}
	// Was die Konsole jetzt als Erfolg meldet, muss auch ein Stromausfall nicht mehr zurücknehmen.
	update, err := sicherung.LiesUpdate(c.pfade)
	ok(c.t, err)
	auftrag, err := sicherung.LiesAuftrag(c.pfade)
	ok(c.t, err)
	zettel, err := uebernahme.LiesZettel(c.pfade)
	ok(c.t, err)
	if got, err := sicherung.LetzteVersion(c.pfade); err != nil || got != version || update != nil || auftrag != nil || zettel != nil {
		c.t.Fatalf("fertig mit last-version %q, %v, %v, %v; want %s ohne Merkzettel", got, update, auftrag, zettel, version)
	}
	return true
}

func (c club) db() *sql.DB {
	cfg, err := LoadConfig(c.pfade.Env)
	ok(c.t, err)
	db, err := sql.Open("pgx", ConnString(cfg, databaseName))
	ok(c.t, err)
	return db
}

// buche startet die alte Version zum ersten Mal und hinterlässt die Buchung 42.
func (c club) buche() {
	c.t.Helper()
	ok(c.t, c.starte(alt, nil, func(db *sql.DB) {
		_, err := db.ExecContext(c.t.Context(), "CREATE TABLE buchung (id int); INSERT INTO buchung VALUES (42)")
		ok(c.t, err)
	}))
}

// buchungen verlangt genau die Buchungen want.
func (c club) buchungen(want string) func(db *sql.DB) {
	return func(db *sql.DB) {
		c.t.Helper()
		var got string
		ok(c.t, db.QueryRowContext(c.t.Context(), "SELECT string_agg(id::text, ',' ORDER BY id) FROM buchung").Scan(&got))
		if got != want {
			c.t.Fatalf("Buchungen = %s, want %s", got, want)
		}
	}
}

func (c club) scheitert(version string, weitere map[string]string, text string) {
	c.t.Helper()
	err := c.starte(version, weitere, func(*sql.DB) { c.t.Fatalf("%s laeuft, want Fehler %q", version, text) })
	if err == nil || !strings.Contains(err.Error(), text) {
		c.t.Fatalf("%s: %v, want %q", version, err, text)
	}
}

func (c club) backups() []string {
	namen, err := filepath.Glob(filepath.Join(c.pfade.Backups, "jotti-*.dump"))
	ok(c.t, err)
	return namen
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Die Uhr des Rechners geht nach: Alle alten Backups tragen ein späteres Datum als das neue.
func TestStack_BackupTrotzVerstellterUhr(t *testing.T) {
	c := neuerClub(t)
	c.buche()
	for i := range 5 {
		ok(t, os.WriteFile(filepath.Join(c.pfade.Backups, fmt.Sprintf("jotti-2099010%d-000000-%s.dump", i+1, alt)), nil, 0o600))
	}
	c.scheitert(neu, kaputt, "migrationen")

	update, err := sicherung.LiesUpdate(c.pfade)
	ok(t, err)
	if update == nil || update.Von != alt || !slices.Contains(c.backups(), update.Dump) {
		t.Fatalf("Update = %+v, Backups = %v; das neue Backup fehlt", update, c.backups())
	}
	ok(t, sicherung.SchreibeAuftrag(t.Context(), c.pfade, sicherung.Auftrag{Datei: update.Dump, Version: alt}))
	ok(t, c.starte(alt, nil, c.buchungen("42")))
}

func TestStack_OhneBackupKeineMigration(t *testing.T) {
	c := neuerClub(t)
	c.buche()
	ok(t, os.Rename(c.pfade.Backups, c.pfade.Backups+"-weg"))
	c.scheitert(neu, gut, "ohne Backup keine Migration")
	ok(t, os.Rename(c.pfade.Backups+"-weg", c.pfade.Backups))
	ok(t, c.starte(alt, nil, c.buchungen("42")))
}

// Ein Stromausfall in einer Migration hinterlässt dasselbe wie eine gescheiterte: dirty und halb umgestellt.
func TestStack_HalbeMigrationKommtAusDemBackup(t *testing.T) {
	for _, version := range []string{neu, hotfix} {
		t.Run(version, func(t *testing.T) {
			c := neuerClub(t)
			c.buche()
			c.scheitert(neu, kaputt, "migrationen")
			ok(t, c.starte(version, gut, c.buchungen("42")))
			if got := c.backups(); len(got) != 1 {
				t.Fatalf("Backups = %v, want nur das von %s", got, alt)
			}
		})
	}
}

func TestStack_ErsterStartNachStromausfall(t *testing.T) {
	c := neuerClub(t)
	c.scheitert(alt, kaputt, "gibt_es_nicht") // jotti_neu bleibt halb liegen
	c.buche()
	ok(t, c.starte(alt, nil, func(db *sql.DB) {
		c.buchungen("42")(db)
		var reste int
		ok(t, db.QueryRowContext(t.Context(), "SELECT count(*) FROM pg_database WHERE datname = 'jotti_neu'").Scan(&reste))
		if reste != 0 {
			t.Fatal("die halbe Datenbank jotti_neu liegt noch da")
		}
	}))
}

func TestStack_AltesBackupAufNeuenDaten(t *testing.T) {
	c := neuerClub(t)
	c.buche()
	ok(t, c.starte(neu, gut, func(db *sql.DB) {
		_, err := db.ExecContext(t.Context(), "INSERT INTO buchung VALUES (43)")
		ok(t, err)
	}))
	auftrag := sicherung.Auftrag{Datei: c.backups()[0], Version: alt, Vorher: neu, LetzteVersion: neu}

	t.Run("abgebrochener Rueckweg", func(t *testing.T) {
		// pgdata ist schon wieder die neue Datenbank, der Auftrag gilt noch als fertig.
		halb := auftrag
		halb.Verworfen, halb.Fertig = "pgdata-verworfen-20270102-030405", true
		ok(t, sicherung.SchreibeAuftrag(t.Context(), c.pfade, halb))
		ok(t, c.starte(alt, nil, c.buchungen("42")))
	})
	t.Run("ohne Merkzettel", func(t *testing.T) {
		verworfen, err := filepath.Glob(c.pfade.PGData + "-verworfen-*")
		ok(t, err)
		ok(t, os.RemoveAll(c.pfade.PGData))
		ok(t, os.Rename(verworfen[0], c.pfade.PGData))
		ok(t, os.WriteFile(c.pfade.LastVersion, []byte(alt+"\n"), 0o600))
		c.scheitert(alt, nil, "aelter als die zuletzt gestartete v1.1.0")
		ok(t, os.Remove(filepath.Join(c.pfade.PGData, "jotti-version")))
		c.scheitert(alt, nil, "stammt aus einer neueren Version")
		ok(t, c.starte(neu, gut, c.buchungen("42,43")))
	})
}

func TestStack_AbgeschnittenesBackup(t *testing.T) {
	c := neuerClub(t)
	c.buche()
	ok(t, c.starte(neu, gut, nil))
	dump, err := os.ReadFile(c.backups()[0])
	ok(t, err)
	halb := filepath.Join(c.pfade.Auftraege, "einspielen.dump")
	ok(t, os.WriteFile(halb, dump[:len(dump)/2], 0o600)) //nolint:gosec // Pfad aus t.TempDir
	ok(t, sicherung.SchreibeAuftrag(t.Context(), c.pfade, sicherung.Auftrag{Datei: halb, Version: neu, Vorher: neu, LetzteVersion: neu}))
	c.scheitert(neu, gut, "nicht einspielbar")

	reste := map[string]bool{}
	eintraege, err := os.ReadDir(c.pfade.Data)
	ok(t, err)
	for _, e := range eintraege {
		if strings.HasPrefix(e.Name(), "pgdata") {
			reste[e.Name()] = true
		}
	}
	if len(reste) != 1 || !reste["pgdata"] {
		t.Fatalf("neben pgdata liegt %v", slices.Collect(maps.Keys(reste)))
	}
	offen, err := sicherung.LiesAuftrag(c.pfade)
	ok(t, err)
	ok(t, sicherung.Zurueckholen(t.Context(), c.pfade, *offen))
	ok(t, c.starte(neu, gut, c.buchungen("42")))
}

// Ein Auftrag ohne vorige Version bleibt nach jedem Fehlschlag offen, bis ein anderes Backup ihn ablöst.
func TestStack_AuftragOhneRueckweg(t *testing.T) {
	c := neuerClub(t)
	c.buche()
	ok(t, c.starte(neu, gut, nil))
	halb := filepath.Join(c.pfade.Auftraege, "einspielen.dump")
	ok(t, os.WriteFile(halb, []byte("PGDMP"), 0o600))
	ok(t, sicherung.SchreibeAuftrag(t.Context(), c.pfade, sicherung.Auftrag{Datei: halb, Version: neu, LetzteVersion: neu}))
	for range 2 {
		c.scheitert(neu, gut, "nicht einspielbar")
		if offen, err := sicherung.LiesAuftrag(c.pfade); err != nil || offen == nil {
			t.Fatalf("Auftrag = %v, %v; want offen", offen, err)
		}
	}
	ok(t, sicherung.SchreibeAuftrag(t.Context(), c.pfade, sicherung.Auftrag{Datei: c.backups()[0], Version: neu, LetzteVersion: neu}))
	ok(t, c.starte(neu, gut, c.buchungen("42")))
}

// Die Quelle ist hier der Cluster eines anderen Vereins; aus Docker liest sie uebernahme_integration_test.go.
func TestStack_Uebernahme(t *testing.T) {
	quelle := neuerClub(t)
	quelle.buche()
	zettel := uebernahme.Zettel{LetzteVersion: "v0.19.1"}
	ok(t, quelle.starte(alt, nil, func(db *sql.DB) {
		_, err := db.ExecContext(t.Context(), "UPDATE tse_konfiguration SET api_key = 'k', api_secret = 's', tss_id = 'tss-7', client_id = 'c'")
		ok(t, err)
		zettel.Kennzahlen, err = uebernahme.LiesKennzahlen(t.Context(), db)
		ok(t, err)
	}))
	ok(t, quelle.starte(neu, gut, nil))
	dump := quelle.backups()[0]

	uebernehme := func(t *testing.T, aendere func(z *uebernahme.Zettel)) club {
		c := neuerClub(t)
		z := zettel
		z.Dump = filepath.Join(c.pfade.Backups, "uebernahme-20270102-030405-v0.19.1.dump")
		ok(t, sicherung.Kopiere(t.Context(), dump, z.Dump))
		ok(t, os.WriteFile(c.pfade.LastVersion, []byte("v0.19.1\n"), 0o600))
		if aendere != nil {
			aendere(&z)
		}
		ok(t, z.Schreibe(t.Context(), c.pfade))
		return c
	}
	verworfen := func(t *testing.T, c club) int {
		t.Helper()
		namen, err := filepath.Glob(c.pfade.PGData + "-verworfen-*")
		ok(t, err)
		return len(namen)
	}
	vollstaendig := func(c club) func(db *sql.DB) {
		return func(db *sql.DB) {
			c.buchungen("42")(db)
			var tss string
			ok(c.t, db.QueryRowContext(c.t.Context(), "SELECT tss_id FROM tse_konfiguration").Scan(&tss))
			if tss != "tss-7" {
				c.t.Fatalf("TSS = %q", tss)
			}
		}
	}

	t.Run("gleicher Inhalt", func(t *testing.T) {
		c := uebernehme(t, nil)
		ok(t, c.starte(neu, gut, vollstaendig(c)))
		if n := len(c.backups()); n != 0 || verworfen(t, c) != 0 {
			t.Fatalf("%d Backups, %d verworfene Datenbanken; want keine", n, verworfen(t, c))
		}
		for _, want := range []bool{true, false} { // Die Konsole meldet die Übernahme genau einmal.
			if got := uebernahme.Meldenswert(c.pfade); got != want {
				t.Fatalf("Meldenswert = %v, want %v", got, want)
			}
			ok(t, uebernahme.Gemeldet(c.pfade))
		}
	})
	t.Run("Docker antwortet auf Port 443", func(t *testing.T) {
		c := uebernehme(t, nil)
		ok(t, os.CopyFS(c.pfade.Caddy, os.DirFS(quelle.pfade.Caddy)))
		stoppe := dockerProxy(t, c.pfade.Caddy, false)
		c.scheitert(neu, gut, "caddy")
		c.uebernahmeOffen()
		stoppe()
		ok(t, c.starte(neu, gut, vollstaendig(c)))
	})
	t.Run("Docker antwortet neben dem eigenen Caddy", func(t *testing.T) {
		c := uebernehme(t, nil)
		ok(t, os.CopyFS(c.pfade.Caddy, os.DirFS(quelle.pfade.Caddy)))
		stoppe := dockerProxy(t, c.pfade.Caddy, true)
		c.wartetAufSich()
		c.uebernahmeOffen()
		stoppe()
		ok(t, c.starte(neu, gut, vollstaendig(c)))
	})
	t.Run("abweichender Inhalt", func(t *testing.T) {
		c := uebernehme(t, func(z *uebernahme.Zettel) { z.Kennzahlen.Journal++ })
		c.scheitert(alt, nil, "hoechste Journal-ID")
		if _, err := os.Stat(c.pfade.PGData); !os.IsNotExist(err) || verworfen(t, c) != 1 {
			t.Fatalf("pgdata: %v, %d verworfene Datenbanken; want keines und eine", err, verworfen(t, c))
		}
	})
	t.Run("Stromausfall in der Migration", func(t *testing.T) {
		c := uebernehme(t, nil)
		c.scheitert(neu, kaputt, "gibt_es_nicht")
		ok(t, c.starte(neu, gut, vollstaendig(c)))
	})
}

func (c club) uebernahmeOffen() {
	c.t.Helper()
	if offen, err := uebernahme.LiesZettel(c.pfade); err != nil || offen == nil {
		c.t.Fatalf("Merkzettel = %v, %v; die Antwort von Docker schloss die Uebernahme ab", offen, err)
	}
}

// wartetAufSich startet den Dienst, während auf 127.0.0.1:443 ein anderer antwortet, und hält ihn an,
// nachdem sein geladenes Caddy lange genug lief, um die fremde Antwort zu bekommen.
func (c club) wartetAufSich() {
	c.t.Helper()
	ctx, cancel := context.WithTimeout(c.t.Context(), time.Minute)
	defer cancel()
	ende := make(chan error, 1)
	go func() { ende <- c.stack(neu, gut).Run(ctx) }()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for eigene := false; !eigene; time.Sleep(100 * time.Millisecond) {
		ok(c.t, ctx.Err())
		// Port 80 gehört nur dem eigenen Caddy; es lädt beide Ports gemeinsam.
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1/api/health", nil)
		ok(c.t, err)
		if resp, err := client.Do(req); err == nil {
			eigene = resp.Header.Get(proxy.LaufHeader) != ""
			ok(c.t, resp.Body.Close())
		}
	}
	if err := probeHealth(ctx, c.pfade); err == nil || !strings.Contains(err.Error(), "ein anderes Programm") {
		c.t.Fatalf("probeHealth = %v, want die fremde Antwort", err)
	}
	time.Sleep(2 * time.Second) // Der Dienst fragt alle 500 ms.
	cancel()
	ok(c.t, <-ende)
}

// dockerProxy antwortet auf 443 wie der Proxy der Docker-Installation: gesund und mit derselben CA.
// geteilt lässt daneben ein Caddy denselben Port auf allen Schnittstellen öffnen.
func dockerProxy(t *testing.T, caddy string, geteilt bool) (stoppe func()) {
	t.Helper()
	root := filepath.Join(caddy, "pki", "authorities", "local", "root")
	ca, err := tls.LoadX509KeyPair(root+".crt", root+".key")
	ok(t, err)
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	ok(t, err)
	der, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{
		SerialNumber: big.NewInt(1), NotAfter: time.Now().Add(time.Hour), IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)},
	}, ca.Leaf, key.Public(), ca.PrivateKey)
	ok(t, err)
	lc := net.ListenConfig{Control: func(_, _ string, c syscall.RawConn) error {
		if !geteilt {
			return nil
		}
		var optErr error
		err := c.Control(func(fd uintptr) { optErr = unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_REUSEPORT, 1) })
		return errors.Join(err, optErr)
	}}
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:443")
	ok(t, err)
	ln = tls.NewListener(ln, &tls.Config{
		MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}},
	})
	server := &http.Server{ReadHeaderTimeout: time.Second, Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})}
	go func() { _ = server.Serve(ln) }()
	stoppe = func() { _ = server.Close() }
	t.Cleanup(stoppe)
	return stoppe
}
