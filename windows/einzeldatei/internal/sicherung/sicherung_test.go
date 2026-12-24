package sicherung

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
)

func TestNameUndVersion(t *testing.T) {
	zeit := time.Date(2027, 1, 2, 3, 4, 5, 0, time.Local)
	for version, name := range map[string]string{
		"v1.10.0":     "jotti-20270102-030405-v1.10.0.dump",
		"v0.0.1-ci":   "jotti-20270102-030405-v0.0.1-ci.dump",
		"":            "jotti-20270102-030405-unbekannt.dump",
		`..\..\boese`: "jotti-20270102-030405-unbekannt.dump",
	} {
		if got := Name(zeit, version); got != name {
			t.Errorf("Name(%q) = %q, want %q", version, got, name)
		}
	}
	for name, want := range map[string]string{
		"jotti-20270102-030405-v1.10.0.dump":      "v1.10.0",
		"jotti-20270102-030405-unbekannt.dump":    "",
		"jotti-20260613-090000.sql":               "",
		"uebernahme-20270102-030405-v0.19.1.dump": "v0.19.1",
		"uebernahme-20270102-030405-v0.19.dump":   "",
	} {
		if got := VersionAus(name); got != want {
			t.Errorf("VersionAus(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestSchemaVersion(t *testing.T) {
	const kopf = "COPY public.produkte (id) FROM stdin;\n7\n\\.\n\nCOPY public.schema_migrations (version, dirty) FROM stdin;\n"
	cases := []struct {
		name, sql string
		want      int
		fehler    bool
	}{
		{"fertige Migration", kopf + "20\tf\n\\.\n", 20, false},
		{"Zeilenenden von Windows", strings.ReplaceAll(kopf+"20\tf\n\\.\n", "\n", "\r\n"), 20, false},
		{"abgebrochene Migration", kopf + "20\tt\n\\.\n", 0, true},
		{"leere Tabelle", kopf + "\\.\n", 0, true},
		{"fremde Datenbank", "CREATE TABLE public.kunden (id int);\n", 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := SchemaVersion(strings.NewReader(tc.sql))
			if got != tc.want || (err != nil) != tc.fehler {
				t.Fatalf("SchemaVersion = %d, %v; want %d, Fehler %v", got, err, tc.want, tc.fehler)
			}
		})
	}
}

func TestVollstaendig(t *testing.T) {
	const daten = "COPY public.produkte (id) FROM stdin;\n7\n\\.\n"
	for name, tc := range map[string]struct {
		inhalt string
		want   bool
	}{
		"Schlusszeile":                {daten + "--\n-- PostgreSQL database dump complete\n--\n\n", true},
		"Schlusszeile vor unrestrict": {daten + "--\n-- PostgreSQL database dump complete\n--\n\n\\unrestrict abc\n\n", true},
		"abgeschnitten":               {daten, false},
		"leer":                        {"", false},
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "dump.sql")
			schreibeDatei(t, path, tc.inhalt)
			if got, err := Vollstaendig(path); err != nil || got != tc.want {
				t.Fatalf("Vollstaendig = %v, %v; want %v", got, err, tc.want)
			}
		})
	}
}

func TestHoechsteMigration(t *testing.T) {
	got, err := HoechsteMigration(fstest.MapFS{"01_a.up.sql": {}, "20_b.up.sql": {}, "9_c.up.sql": {}, "README.md": {}})
	if err != nil || got != 20 {
		t.Fatalf("HoechsteMigration = %d, %v; want 20", got, err)
	}
}

// TestTausch hält an jeder Stelle an, an der ein Stromausfall treffen kann.
func TestTausch(t *testing.T) {
	auftrag := Auftrag{Version: "v1.0.0", Vorher: "v1.1.0", LetzteVersion: "v1.1.0"}
	t.Run("Tausch und Rueckweg", func(t *testing.T) {
		p, neu := neuerOrdner(t)
		a := auftrag
		if err := Tausche(t.Context(), p, &a, neu); err != nil {
			t.Fatal(err)
		}
		pruefeStand(t, p.PGData, "neu")
		pruefeStand(t, filepath.Join(p.Data, a.Verworfen), "alt")
		if err := SchreibeLetzteVersion(t.Context(), p, "v1.0.0"); err != nil {
			t.Fatal(err)
		}
		gelesen, err := LiesAuftrag(p)
		if err != nil || !gelesen.Getauscht(p) {
			t.Fatalf("Auftrag nach dem Tausch = %+v, %v", gelesen, err)
		}
		pruefeRueckweg(t, p, *gelesen)
		if reste, _ := filepath.Glob(p.PGData + "-verworfen-*"); len(reste) != 1 {
			t.Fatalf("die eingespielte Datenbank bleibt liegen, gefunden: %v", reste)
		}
	})
	t.Run("Ausfall zwischen beiden Umbenennungen", func(t *testing.T) {
		p, _ := neuerOrdner(t)
		a := auftrag
		a.Verworfen = "pgdata-verworfen-20270102-030405"
		if err := os.Rename(p.PGData, filepath.Join(p.Data, a.Verworfen)); err != nil {
			t.Fatal(err)
		}
		if a.Getauscht(p) {
			t.Fatal("ohne pgdata ist nichts getauscht")
		}
		pruefeRueckweg(t, p, a)
	})
	t.Run("Ausfall vor dem letzten Eintrag im Auftrag", func(t *testing.T) {
		p, neu := neuerOrdner(t)
		a := auftrag
		if err := Tausche(t.Context(), p, &a, neu); err != nil {
			t.Fatal(err)
		}
		a.Fertig = false
		if !a.Getauscht(p) {
			t.Fatal("ein zweiter Tausch wuerde die eingespielten Daten verwerfen")
		}
	})
	t.Run("der neue Ordner fehlt", func(t *testing.T) {
		p, _ := neuerOrdner(t)
		a := auftrag
		if err := Tausche(t.Context(), p, &a, filepath.Join(p.Data, "fehlt")); err == nil {
			t.Fatal("Tausche ohne neue Datenbank meldet keinen Fehler")
		}
		pruefeStand(t, p.PGData, "alt")
	})
	t.Run("Einspielen scheitert vor dem Tausch", func(t *testing.T) {
		p, _ := neuerOrdner(t)
		pruefeRueckweg(t, p, auftrag)
	})
}

// Ein neues Einspielen und ein zweiter Rückweg müssen nach jedem Schritt von Zurueckholen gelingen.
func TestZurueckholen_Abgebrochen(t *testing.T) {
	for schritte := 1; schritte <= 3; schritte++ {
		t.Run(fmt.Sprintf("nach Schritt %d", schritte), func(t *testing.T) {
			p, neu := neuerOrdner(t)
			a := Auftrag{Version: "v1.0.0", Vorher: "v1.1.0", LetzteVersion: "v1.1.0"}
			pruefeFehler(t, Tausche(t.Context(), p, &a, neu)) // Fertig bleibt gesetzt, als ließe der Auftrag sich nicht mehr schreiben.
			if schritte >= 2 {
				pruefeFehler(t, Verwirf(t.Context(), p, p.PGData))
			}
			if schritte >= 3 {
				pruefeFehler(t, os.Rename(filepath.Join(p.Data, a.Verworfen), p.PGData))
			}
			if got := a.Getauscht(p); got != (schritte == 1) {
				t.Fatalf("Getauscht = %v", got)
			}
			pruefeRueckweg(t, p, a)
			pruefeFehler(t, Zurueckholen(t.Context(), p, a))
			pruefeStand(t, p.PGData, "alt")
		})
	}
}

func pruefeFehler(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func neuerOrdner(t *testing.T) (layout.Paths, string) {
	t.Helper()
	p := layout.NewPaths(t.TempDir(), t.TempDir(), "v1.0.0")
	neu := p.PGData + "-einspielen"
	schreibeDatei(t, filepath.Join(p.PGData, "stand"), "alt")
	schreibeDatei(t, filepath.Join(neu, "stand"), "neu")
	schreibeDatei(t, p.LastVersion, "v1.1.0\n")
	if err := os.Mkdir(p.Auftraege, 0o700); err != nil {
		t.Fatal(err)
	}
	return p, neu
}

func pruefeRueckweg(t *testing.T, p layout.Paths, a Auftrag) {
	t.Helper()
	if err := SchreibeAuftrag(t.Context(), p, a); err != nil {
		t.Fatal(err)
	}
	if err := Zurueckholen(t.Context(), p, a); err != nil {
		t.Fatal(err)
	}
	pruefeStand(t, p.PGData, "alt")
	if lv, err := os.ReadFile(p.LastVersion); err != nil || string(lv) != "v1.1.0\n" {
		t.Fatalf("last-version = %q, %v", lv, err)
	}
	if offen, err := LiesAuftrag(p); err != nil || offen != nil {
		t.Fatalf("der Auftrag ist noch offen: %+v, %v", offen, err)
	}
}

func pruefeStand(t *testing.T, dir, want string) {
	t.Helper()
	if got, err := os.ReadFile(filepath.Join(dir, "stand")); err != nil || string(got) != want {
		t.Fatalf("%s traegt %q, %v; want %q", dir, got, err, want)
	}
}

func schreibeDatei(t *testing.T, path, inhalt string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(inhalt), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestRotiere(t *testing.T) {
	dir := t.TempDir()
	namen := []string{
		"jotti-20270101-000000-v1.0.0.dump", "jotti-20270102-000000-v1.0.0.dump", "jotti-20270103-000000-v1.0.0.dump",
		"jotti-20270104-000000-v1.0.0.dump", "jotti-20270105-000000-v1.0.0.dump", "jotti-20270106-000000-v1.0.0.dump",
		"jotti-20270107-000000-v1.0.0.dump", "eigenes.dump",
	}
	for _, name := range namen {
		schreibeDatei(t, filepath.Join(dir, name), "x")
	}
	if err := Rotiere(dir, filepath.Join(dir, namen[0])); err != nil {
		t.Fatal(err)
	}
	for i, name := range namen {
		_, err := os.Stat(filepath.Join(dir, name))
		if weg := i == 1; os.IsNotExist(err) != weg {
			t.Errorf("%s: %v, want geloescht = %v", name, err, weg)
		}
	}
}

func TestNeuesUpdate(t *testing.T) {
	if got := NeuesUpdate(nil, "v1.0.0", "v1.1.0"); got != (Update{Von: "v1.0.0", Nach: "v1.1.0"}) {
		t.Errorf("ohne offenes Update: %+v", got)
	}
	offen := Update{Von: "v1.0.0", Nach: "v1.1.0", Dump: "gut.dump"}
	if got := NeuesUpdate(&offen, "v1.1.0", "v1.1.1"); got != (Update{Von: "v1.0.0", Nach: "v1.1.1", Dump: "gut.dump"}) {
		t.Errorf("nach einem gescheiterten Update: %+v", got)
	}
}

// Ein Ordner mit Inhalt lässt sich so wenig löschen wie unter Windows eine Datei, die jemand gerade liest.
func TestLoescheZettel_WartetAufLeser(t *testing.T) {
	p := layout.NewPaths(t.TempDir(), t.TempDir(), "v1.0.0")
	gesperrt := filepath.Join(p.Auftraege, "update.json")
	leser := filepath.Join(gesperrt, "leser")
	if err := os.MkdirAll(leser, 0o700); err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(300*time.Millisecond, func() { _ = os.Remove(leser) })
	if err := LoescheUpdate(p); err != nil {
		t.Fatal(err)
	}
	if istDa(gesperrt) {
		t.Fatal("der Merkzettel liegt noch da")
	}
}

func TestLetzteVersion_WartetAufVirenscanner(t *testing.T) {
	p := layout.NewPaths(t.TempDir(), t.TempDir(), "v1.0.0")
	if err := os.Mkdir(p.LastVersion, 0o700); err != nil { // Ein Ordner lässt sich nicht als Datei lesen.
		t.Fatal(err)
	}
	time.AfterFunc(300*time.Millisecond, func() {
		_ = os.Remove(p.LastVersion)
		_ = os.WriteFile(p.LastVersion, []byte("v1.0.0\n"), 0o600)
	})
	if got, err := LetzteVersion(p); err != nil || got != "v1.0.0" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestBeendeBeginn(t *testing.T) {
	for _, tc := range []struct {
		name        string
		auftrag     bool
		abgebrochen bool
	}{
		{"Abbruch vor dem Auftrag", false, true},
		{"Abbruch nach dem Auftrag", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := layout.NewPaths(t.TempDir(), t.TempDir(), "v1.0.0")
			pruefeFehler(t, os.MkdirAll(p.Auftraege, 0o700))
			kopie := filepath.Join(p.Auftraege, "einspielen-20270102-030405.dump")
			pruefeFehler(t, os.WriteFile(kopie, []byte("x"), 0o600))
			pruefeFehler(t, SchreibeBeginn(t.Context(), p, kopie))
			var auftrag *Auftrag
			if tc.auftrag {
				auftrag = &Auftrag{Datei: kopie}
			}
			for _, want := range []bool{tc.abgebrochen, false} { // gemeldet wird einmal
				if got, err := BeendeBeginn(p, auftrag); err != nil || got != want {
					t.Fatalf("BeendeBeginn = %v, %v; want %v", got, err, want)
				}
			}
			if istDa(kopie) != tc.auftrag {
				t.Fatalf("Kopie liegt da = %v, want %v", istDa(kopie), tc.auftrag)
			}
		})
	}
}
