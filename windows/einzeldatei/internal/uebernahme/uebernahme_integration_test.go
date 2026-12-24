//go:build integration

package uebernahme

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/nicograef/jotti/backend/seed"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/schema"
)

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Das Demo-Szenario übersteht Dump und Einspielen; eigene Datenbanken, weil die Backend-Tests jotti füllen.
func TestUebernahme_DemoSzenario(t *testing.T) {
	const von, nach = "jotti_quelle", "jotti_ziel"
	dsn := func(schema, db string) string {
		dsn := url.URL{
			Scheme: schema, Path: "/" + db, RawQuery: "sslmode=disable",
			User: url.UserPassword(os.Getenv("POSTGRES_USER"), os.Getenv("POSTGRES_PASSWORD")),
			Host: net.JoinHostPort(os.Getenv("POSTGRES_HOST"), os.Getenv("POSTGRES_PORT")),
		}
		return dsn.String()
	}
	oeffne := func(name string) *sql.DB {
		db, err := sql.Open("pgx", dsn("postgres", name))
		ok(t, err)
		return db
	}
	admin := oeffne("postgres")
	loesche := func() {
		for _, name := range []string{von, nach} {
			_, err := admin.ExecContext(context.WithoutCancel(t.Context()), "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
			ok(t, err)
		}
	}
	t.Cleanup(func() { loesche(); ok(t, admin.Close()) })
	loesche()
	ok(t, schema.CreateMigrated(t.Context(), dsn("postgres", "postgres"), von,
		func(db string) string { return dsn("pgx5", db) }, os.DirFS("../../../../database/migrations")))
	quelle := oeffne(von)
	defer quelle.Close() //nolint:errcheck // Testende
	ok(t, seed.Run(t.Context(), quelle))
	_, err := quelle.ExecContext(t.Context(), "UPDATE tse_konfiguration SET api_key = 'k', api_secret = 's', tss_id = 'tss-7', client_id = 'c'")
	ok(t, err)
	_, err = admin.ExecContext(t.Context(), "CREATE DATABASE "+nach)
	ok(t, err)

	kopiere := exec.CommandContext(t.Context(), "docker", "exec", os.Getenv("TEST_PG_CONTAINER"), "sh", "-c", //nolint:gosec // Name aus test-integration.sh
		"pg_dump -Fc -U admin -d "+von+" | pg_restore -1 --exit-on-error -U admin -d "+nach)
	if out, err := kopiere.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	ziel := oeffne(nach)
	defer ziel.Close() //nolint:errcheck // Testende

	k, err := LiesKennzahlen(t.Context(), quelle)
	ok(t, err)
	z, err := LiesKennzahlen(t.Context(), ziel)
	ok(t, err)
	if a := Abgleich(k, z); len(a) != 0 {
		t.Fatalf("Abgleich = %v, want leer", a)
	}
	if k.Journal < 100 || k.Zeilen["kassenjournal"] < 100 || k.Seriennummer != z.Seriennummer {
		t.Fatalf("Kennzahlen = %+v, want das Demo-Szenario", k)
	}
	pruefeErkannt(t, ziel, k)
	// Zugänge und TSE-Konfiguration müssen Wert für Wert gleich sein; dafür genügt die Zeilenzahl nicht.
	for _, tabelle := range []string{"users", "tse_konfiguration", "tse_stammdaten"} {
		text := "SELECT string_agg(z::text, '|' ORDER BY z::text) FROM " + tabelle + " AS z"
		var a, b string
		ok(t, quelle.QueryRowContext(t.Context(), text).Scan(&a))
		ok(t, ziel.QueryRowContext(t.Context(), text).Scan(&b))
		if a != b {
			t.Errorf("%s: %s, want %s", tabelle, b, a)
		}
	}
	if _, err := quelle.ExecContext(t.Context(), "UPDATE kassenjournal SET id = id"); err == nil {
		t.Error("die Quelle schuetzt das Journal nicht")
	}
	if _, err := ziel.ExecContext(t.Context(), "DELETE FROM kassenjournal"); err == nil {
		t.Error("nach dem Einspielen fehlt der Schutz des Journals")
	}
}

// pruefeErkannt ändert db so, wie es keine Zeilenzahl zeigt, und nimmt jede Änderung zurück.
func pruefeErkannt(t *testing.T, db *sql.DB, quelle Kennzahlen) {
	t.Helper()
	for _, tc := range []struct{ aendere, was string }{
		{"SET LOCAL TimeZone = 'Asia/Tokyo'", ""},
		{"ALTER TABLE kassenjournal DISABLE TRIGGER USER; UPDATE kassenjournal SET timestamp = timestamp + interval '1 hour'; " +
			"ALTER TABLE kassenjournal ENABLE TRIGGER USER", "Pruefsumme der Buchungen"},
		{"ALTER TABLE kassenjournal DISABLE TRIGGER USER", "aktive Trigger"},
		{"ALTER TABLE kassenjournal ALTER COLUMN id RESTART WITH 1", "Zaehler kassenjournal_id_seq"},
	} {
		tx, err := db.BeginTx(t.Context(), nil)
		ok(t, err)
		_, err = tx.ExecContext(t.Context(), tc.aendere)
		ok(t, err)
		k, err := liesKennzahlen(t.Context(), func(ctx context.Context, sql string) (wert string, err error) {
			err = tx.QueryRowContext(ctx, sql).Scan(&wert)
			return wert, err
		})
		ok(t, err)
		a := Abgleich(quelle, k)
		if tc.was == "" && len(a) != 0 || tc.was != "" && (len(a) != 1 || a[0].Was != tc.was) {
			t.Errorf("%s: Abgleich = %v, want %q", tc.aendere, a, tc.was)
		}
		ok(t, tx.Rollback())
	}
}

// TestHole_DockerInstallation liest die laufende Installation, die scripts/uebernahme-quelle.sh startet.
func TestHole_DockerInstallation(t *testing.T) {
	ordner := os.Getenv("UEBERNAHME_ORDNER")
	if ordner == "" {
		t.Skip("UEBERNAHME_ORDNER fehlt; scripts/uebernahme-quelle.sh setzt es")
	}
	d := &Docker{exe: "docker", installiert: true, freigeben: func() {}}
	if got := d.Erkenne(t.Context()); got != Vorhanden {
		t.Fatalf("Erkenne = %v", got)
	}
	alle := []string{"jotti-postgres-local", "jotti-backend-local", "jotti-reverse-proxy-local"}
	laufen := pruefeLaufende(t, d, alle)
	volumes := docker(t, "volume", "ls", "--quiet")

	// Das Demo-Szenario lässt eine Kassensitzung offen.
	if err := d.PruefeOffeneSitzung(t.Context(), laufen); !errors.Is(err, ErrOffeneSitzung) {
		t.Fatalf("PruefeOffeneSitzung = %v, want ErrOffeneSitzung", err)
	}
	ok(t, d.Stoppe(t.Context(), laufen))
	summen := pruefsummen(t)
	_, err := d.Hole(t.Context(), ablage(t.TempDir()))
	if !errors.Is(err, ErrOffeneSitzung) {
		t.Fatalf("Hole = %v, want ErrOffeneSitzung", err)
	}
	if got := pruefsummen(t); got != summen {
		t.Fatal("die Volumes haben sich beim Lesen geaendert")
	}
	ok(t, d.Starte(t.Context(), laufen))
	pruefeLaufende(t, d, alle)

	// Ohne Backend fragt die erfundene TSE-Konfiguration niemand ab.
	docker(t, "stop", "jotti-backend-local")
	docker(t, "exec", "jotti-postgres-local", "psql", "-U", "admin", "-d", "jotti", "-v", "ON_ERROR_STOP=1", "-c",
		"UPDATE kassensitzungen SET status = 'abgeschlossen'; "+
			"UPDATE tse_konfiguration SET api_key = 'uebernahme-key', api_secret = 'uebernahme-secret', tss_id = 'uebernahme-tss', client_id = 'uebernahme-client'")
	laufen = pruefeLaufende(t, d, []string{"jotti-postgres-local", "jotti-reverse-proxy-local"})
	ok(t, d.Stoppe(t.Context(), laufen))
	summen = pruefsummen(t)
	k, err := d.Hole(t.Context(), ablage(ordner))
	ok(t, err)
	if got := pruefsummen(t); got != summen {
		t.Fatal("die Volumes haben sich beim Lesen geaendert")
	}
	if k.Journal < 100 {
		t.Fatalf("Kennzahlen = %+v, want das Demo-Szenario", k)
	}
	data, err := json.Marshal(k)
	ok(t, err)
	ok(t, os.WriteFile(filepath.Join(ordner, "kennzahlen.json"), data, 0o600)) //nolint:gosec // Ordner aus uebernahme-quelle.sh
	for _, name := range []string{"install.json", "caddy/pki/authorities/local/root.crt"} {
		if info, err := os.Stat(filepath.Join(ordner, name)); err != nil || info.Size() == 0 { //nolint:gosec // wie oben
			t.Errorf("%s fehlt: %v", name, err)
		}
	}
	ok(t, d.Starte(t.Context(), laufen))
	pruefeLaufende(t, d, laufen)

	pruefeOhneContainer(t, d, alle, laufen, k)
	if got := docker(t, "volume", "ls", "--quiet"); got != volumes {
		t.Errorf("Volumes danach:\n%s\nvorher:\n%s", got, volumes)
	}
}

// Nach jotti-stop.cmd gibt es keine Container mehr, nur die Volumes.
func pruefeOhneContainer(t *testing.T, d *Docker, alle, laufen []string, k Kennzahlen) {
	t.Helper()
	ok(t, d.Stoppe(t.Context(), laufen))
	summen := pruefsummen(t)
	docker(t, append([]string{"rm"}, alle...)...)
	if err := d.Starte(t.Context(), laufen); !errors.Is(err, ErrContainerFehlt) {
		t.Errorf("Starte = %v, want ErrContainerFehlt", err)
	}
	ohne, err := d.Hole(t.Context(), ablage(t.TempDir()))
	ok(t, err)
	if a := Abgleich(k, ohne); len(a) != 0 {
		t.Errorf("ohne Container: %v", a)
	}
	if got := pruefsummen(t); got != summen {
		t.Error("die Volumes haben sich beim Lesen geaendert")
	}
}

func ablage(ordner string) Ablage {
	return Ablage{
		Dump: filepath.Join(ordner, "daten.dump"), Caddy: filepath.Join(ordner, "caddy"), InstallState: filepath.Join(ordner, "install.json"),
	}
}

func pruefeLaufende(t *testing.T, d *Docker, want []string) []string {
	t.Helper()
	laufen, err := d.Laufende(t.Context())
	ok(t, err)
	if !slices.Equal(slices.Sorted(slices.Values(laufen)), slices.Sorted(slices.Values(want))) {
		t.Fatalf("es laufen %v, want %v", laufen, want)
	}
	return laufen
}

func docker(t *testing.T, args ...string) string {
	t.Helper()
	var fehler bytes.Buffer
	cmd := exec.CommandContext(t.Context(), "docker", args...)
	cmd.Stderr = &fehler
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("docker %s: %v: %s", strings.Join(args, " "), err, fehler.String())
	}
	return strings.TrimSpace(string(out))
}

// pruefsummen umfasst Inhalt, Änderungszeit und Rechte jeder Datei in den Volumes, die Hole liest.
func pruefsummen(t *testing.T) string {
	t.Helper()
	args := []string{"run", "--rm", "--tmpfs", "/var/lib/postgresql/data", "--entrypoint", "sh"}
	for _, volume := range []string{volumeDaten, volumeCaddy, volumeProxy} {
		args = append(args, "--mount", "type=volume,source="+volume+",target=/v/"+volume+",readonly")
	}
	return docker(t, append(args, ersatzImage, "-c",
		"cd /v && { find . -type f -exec sha256sum {} + ; find . -mindepth 1 -printf '%p %T@ %m %u\\n'; } | sort | sha256sum")...)
}
