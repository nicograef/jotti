package core

import (
	"errors"
	"strings"
	"testing"
)

func TestIstPortDiagnose(t *testing.T) {
	for _, owners := range [][]PortOwner{nil, {{LocalPort: 443, PID: 4}}, {{LocalPort: 443, PID: 9999, ProcessName: "skype"}}} {
		if msg := PortBelegtDiagnose(443, owners); !IstPortDiagnose("jotti: " + msg) {
			t.Errorf("nicht erkannt: %q", msg)
		}
	}
	if IstPortDiagnose("postgres startet nicht: exit status 1") {
		t.Error("ein anderer Fehler gilt als Port-Diagnose")
	}
}

func TestPortBelegtDiagnoseNamesOwner(t *testing.T) {
	msg := PortBelegtDiagnose(80, []PortOwner{{LocalPort: 80, PID: 4, ProcessName: "System"}})
	for _, want := range []string{"Port 80", "System", "PID 4", "den jotti braucht", "WWW-Publishingdienst", "beenden"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("Diagnose enthaelt %q nicht: %q", want, msg)
		}
	}
}

func TestPortBelegtDiagnoseGenericFallback(t *testing.T) {
	msg := PortBelegtDiagnose(443, nil)
	if !strings.Contains(msg, "Port 443") {
		t.Fatalf("Port fehlt: %q", msg)
	}
	if !strings.Contains(msg, "nicht feststellen") {
		t.Fatalf("generischer Fallback-Hinweis fehlt: %q", msg)
	}
}

func TestPortBelegtDiagnoseUnknownProcessName(t *testing.T) {
	msg := PortBelegtDiagnose(80, []PortOwner{{LocalPort: 80, PID: 9999, ProcessName: ""}})
	if !strings.Contains(msg, "PID 9999") {
		t.Fatalf("PID fehlt: %q", msg)
	}
	if !strings.Contains(msg, "unbekanntes Programm") {
		t.Fatalf("Platzhalter fuer unbekannten Prozess fehlt: %q", msg)
	}
}

// Neben einer Datenbank darf keine Meldung zum Umbenennen raten: Der naechste Start faende keine
// Buchungen mehr und richtete eine leere Kasse ein.
func TestZustandsverzeichnisDiagnosen(t *testing.T) {
	const dir = `C:\ProgramData\jotti`
	for _, tc := range []struct {
		name      string
		datenbank bool
		want      []string
		verboten  string
	}{
		{"ohne Datenbank", false, []string{"jotti.exe erneut starten", "Ordner im Explorer umbenennen", "Nicht loeschen"}, "eure Buchungen"},
		{"mit Datenbank", true, []string{"eure Buchungen", "nicht umbenennen", "nicht verschieben", "nicht loeschen"}, "im Explorer umbenennen"},
	} {
		for diagnose, msg := range map[string]string{
			"Fremd":  DiagnoseZustandsverzeichnisFremd(dir, "gehoert PC\\gast", "jotti.exe", tc.datenbank),
			"Rechte": DiagnoseZustandsverzeichnisRechte(dir, errors.New("zugriff verweigert"), "jotti.exe", tc.datenbank),
		} {
			for _, want := range append(tc.want, dir) {
				if !strings.Contains(msg, want) {
					t.Errorf("%s %s enthaelt %q nicht: %q", diagnose, tc.name, want, msg)
				}
			}
			if strings.Contains(msg, tc.verboten) || strings.Contains(msg, "%!") {
				t.Errorf("%s %s ist falsch: %q", diagnose, tc.name, msg)
			}
		}
	}
}
