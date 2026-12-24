package core

import (
	"errors"
	"strings"
	"testing"
)

func TestPortBelegtDiagnoseNamesOwner(t *testing.T) {
	msg := PortBelegtDiagnose(80, []PortOwner{{LocalPort: 80, PID: 4, ProcessName: "System"}})
	for _, want := range []string{"Port 80", "System", "PID 4", "belegt", "WWW-Publishingdienst", "beenden"} {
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
	if !strings.Contains(msg, "nicht ermittelt werden") {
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

func TestStaticDiagnosesHaveActionHints(t *testing.T) {
	diagnosen := map[string]string{
		"DockerCLIFehlt":             DiagnoseDockerCLIFehlt,
		"DockerNichtInstalliert":     DiagnoseDockerNichtInstalliert,
		"DockerStartFehlgeschlagen":  DiagnoseDockerStartFehlgeschlagen,
		"EngineSwitchFehlgeschlagen": DiagnoseEngineSwitchFehlgeschlagen,
	}
	for name, msg := range diagnosen {
		if !strings.Contains(msg, "Bitte") {
			t.Fatalf("%s nennt keinen Handlungsschritt: %q", name, msg)
		}
	}
}

func TestZustandsverzeichnisDiagnosen(t *testing.T) {
	const dir = `C:\ProgramData\jotti`
	diagnosen := map[string]string{
		"Fremd":  DiagnoseZustandsverzeichnisFremd(dir, "gehoert PC\\gast", "jotti.exe"),
		"Rechte": DiagnoseZustandsverzeichnisRechte(dir, errors.New("zugriff verweigert"), "jotti.exe"),
	}
	for name, msg := range diagnosen {
		for _, want := range []string{dir, "jotti.exe erneut starten", "umbenennen", "Nicht loeschen"} {
			if !strings.Contains(msg, want) {
				t.Errorf("%s enthaelt %q nicht: %q", name, want, msg)
			}
		}
		if strings.Contains(msg, "jotti-start.exe") || strings.Contains(msg, "%!") {
			t.Errorf("%s nennt das falsche Programm oder ist falsch formatiert: %q", name, msg)
		}
	}
}
