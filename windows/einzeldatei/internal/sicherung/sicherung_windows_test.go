package sicherung

import (
	"testing"
	"time"

	"golang.org/x/sys/windows"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
)

// Ein Virenscanner öffnet die Datei so, dass sie bis zum Schließen niemand sonst lesen kann.
func TestLetzteVersion_WartetAufVirenscanner(t *testing.T) {
	p := layout.NewPaths(t.TempDir(), t.TempDir(), "v1.0.0")
	schreibeDatei(t, p.LastVersion, "v1.0.0\n")
	name, err := windows.UTF16PtrFromString(p.LastVersion)
	if err != nil {
		t.Fatal(err)
	}
	scanner, err := windows.CreateFile(name, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(300*time.Millisecond, func() { _ = windows.CloseHandle(scanner) })
	if got, err := LetzteVersion(p); err != nil || got != "v1.0.0" {
		t.Fatalf("got %q, %v", got, err)
	}
}
