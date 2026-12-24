package laufzeit

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type fall struct {
	name         string
	vorhanden    bool // Laufzeit liegt schon in System32
	daneben      bool // Paket liegt neben jotti.exe
	offline      bool
	fehlversuche int // so oft antwortet der Download mit 503
	sperrErr     error
	code         int
	installiert  bool   // das Paket legt die DLLs an
	wantPaket    string // Inhalt des gestarteten Pakets, leer: kein Start
	wantFehler   string
	wantAusgabe  string
}

func TestLaufzeit(t *testing.T) {
	cases := []fall{
		{name: "vorhanden", vorhanden: true},
		{name: "datei_daneben", daneben: true, installiert: true, wantPaket: "vom Stick", wantAusgabe: "Quelle: "},
		{name: "download", installiert: true, wantPaket: "aus dem Netz", wantAusgabe: "https://aka.ms/VCRedistLicense"},
		{name: "signatur_falsch", sperrErr: errSignatur, wantFehler: "nicht gueltig von Microsoft signiert"},
		{name: "neuere_version", code: 1638, installiert: true, wantPaket: "aus dem Netz"},
		{name: "neustart", code: 3010, installiert: true, wantPaket: "aus dem Netz", wantAusgabe: "Neustart"},
		{name: "kein_internet", offline: true, wantFehler: "download fehlgeschlagen"},
		{name: "installer_scheitert", code: 1603, installiert: true, wantPaket: "aus dem Netz", wantFehler: "Code 1603"},
		{name: "dritter_versuch", fehlversuche: 2, installiert: true, wantPaket: "aus dem Netz", wantAusgabe: "rund 19 MB"},
		{name: "drei_fehlversuche", fehlversuche: 3, wantFehler: "Status 503"},
		{name: "datei_gesperrt", sperrErr: errors.New("in Benutzung"), wantFehler: "laesst sich nicht oeffnen: in Benutzung"},
		{name: "daneben_signatur_falsch", daneben: true, sperrErr: errSignatur, wantFehler: "nicht gueltig von Microsoft signiert"},
		{name: "daneben_dlls_fehlen", daneben: true, wantPaket: "vom Stick", wantFehler: "fehlt aber weiter"},
		{name: "dlls_fehlen_danach", wantPaket: "aus dem Netz", wantFehler: "fehlt aber weiter"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := neuerRechner(t, tc)

			err := r.Sicherstellen(context.Background())

			pruefeFehler(t, err, tc.wantFehler)
			pruefeAusweg(t, err, filepath.Join(r.Neben, "VC_redist.x64.exe"), tc.daneben)
			if r.paket != tc.wantPaket {
				t.Errorf("gestartetes Paket = %q, want %q", r.paket, tc.wantPaket)
			}
			if r.gefragt == tc.vorhanden {
				t.Errorf("gefragt = %v bei vorhanden = %v", r.gefragt, tc.vorhanden)
			}
			if !strings.Contains(r.out.String(), tc.wantAusgabe) {
				t.Errorf("Ausgabe ohne %q:\n%s", tc.wantAusgabe, r.out.String())
			}
			if _, err := os.Stat(r.Arbeit); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("Arbeitsordner bleibt liegen: %v", err)
			}
		})
	}
}

// rechner ist ein Installer auf einem nachgestellten Windows; er merkt sich, was gestartet wurde.
type rechner struct {
	Installer
	out      bytes.Buffer
	gefragt  bool
	gesperrt bool
	paket    string
}

func neuerRechner(t *testing.T, tc fall) *rechner {
	t.Helper()
	system, neben := t.TempDir(), t.TempDir()
	anfragen := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		anfragen++
		if anfragen <= tc.fehlversuche {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("aus dem Netz"))
	}))
	t.Cleanup(server.Close)
	if tc.offline {
		server.Close()
	}
	if tc.vorhanden {
		legeAn(t, system, laufzeitDLLs...)
	}
	if tc.daneben {
		if err := os.WriteFile(filepath.Join(neben, "VC_redist.x64.exe"), []byte("vom Stick"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	r := &rechner{}
	r.Installer = New(neben, filepath.Join(t.TempDir(), "laufzeit"), &r.out, func(context.Context) bool {
		r.gefragt = true
		if !strings.Contains(r.out.String(), "Microsoft") {
			t.Error("Enter wird vor der Quelle verlangt")
		}
		return true
	})
	r.system32 = func() (string, error) { return system, nil }
	r.url = server.URL
	r.pause = 0
	r.sperren = func(string) (func(), error) {
		r.gesperrt = tc.sperrErr == nil
		return func() { r.gesperrt = false }, tc.sperrErr
	}
	r.ausfuehren = func(_ context.Context, path string, args ...string) (int, error) {
		if !r.gesperrt {
			t.Error("Paket laeuft ohne Sperre")
		}
		if !slices.Equal(args, []string{"/install", "/quiet", "/norestart"}) {
			t.Errorf("Argumente = %q", args)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		r.paket = string(data)
		if tc.installiert {
			legeAn(t, system, laufzeitDLLs...)
		}
		return tc.code, nil
	}
	return r
}

// Zwei der drei DLLs genügen nicht: icuuc67.dll startet ohne msvcp140.dll nicht.
func TestSicherstellen_AbbruchStartetNichts(t *testing.T) {
	system := t.TempDir()
	legeAn(t, system, "vcruntime140.dll", "vcruntime140_1.dll")
	ctx, cancel := context.WithCancel(context.Background())
	gefragt := false
	i := New(t.TempDir(), filepath.Join(t.TempDir(), "laufzeit"), &bytes.Buffer{}, func(context.Context) bool {
		gefragt = true
		cancel()
		return false
	})
	i.system32 = func() (string, error) { return system, nil }
	i.ausfuehren = func(context.Context, string, ...string) (int, error) {
		t.Error("Paket startet nach dem Abbruch")
		return 0, nil
	}
	if err := i.Sicherstellen(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Sicherstellen = %v, want context.Canceled", err)
	}
	if !gefragt {
		t.Fatal("fehlende msvcp140.dll bleibt unbemerkt")
	}
}

// Vor der Installation hilft weder ein Download noch ein USB-Stick; die Konsole nennt dann ihren eigenen Schritt.
func TestSicherstellen_SystemordnerUnbekannt(t *testing.T) {
	i := New(t.TempDir(), t.TempDir(), &bytes.Buffer{}, func(context.Context) bool {
		t.Error("fragt nach der Installation")
		return false
	})
	i.system32 = func() (string, error) { return "", errors.New("zugriff verweigert") }
	if err := i.Sicherstellen(context.Background()); !errors.Is(err, ErrUnklar) {
		t.Fatalf("Sicherstellen = %v, want ErrUnklar", err)
	}
}

// pruefeFehler verlangt bei jedem Fehler auch den Download-Link und den Weg per USB-Stick.
func pruefeFehler(t *testing.T, err error, want string) {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Fatalf("Sicherstellen: %v", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("Sicherstellen ohne Fehler, want %q", want)
	}
	for _, teil := range []string{want, "https://aka.ms/vc14/vc_redist.x64.exe", "USB-Stick"} {
		if !strings.Contains(err.Error(), teil) {
			t.Errorf("Fehler ohne %q: %v", teil, err)
		}
	}
}

// pruefeAusweg verlangt nach einem Fehler mit der Datei neben jotti.exe, sie zu löschen: Der
// nächste Start nähme sonst wieder dieselbe Datei.
func pruefeAusweg(t *testing.T, err error, datei string, daneben bool) {
	t.Helper()
	if err == nil {
		return
	}
	loeschen := strings.Contains(err.Error(), "loeschen") && strings.Contains(err.Error(), datei)
	if loeschen != daneben {
		t.Errorf("Hinweis, %s zu loeschen = %v, want %v: %v", datei, loeschen, daneben, err)
	}
}

func legeAn(t *testing.T, dir string, namen ...string) {
	t.Helper()
	for _, name := range namen {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
