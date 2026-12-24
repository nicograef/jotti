package service

import (
	"os"
	"testing"
	"testing/synctest"
	"time"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
)

func TestNeustarts(t *testing.T) {
	start := time.Date(2026, 12, 23, 18, 0, 0, 0, time.UTC)
	schritte := []struct {
		nach time.Duration
		want bool
	}{
		{0, true},
		{1 * time.Minute, true},
		{2 * time.Minute, true},
		{3 * time.Minute, true},
		{4 * time.Minute, true},
		{9 * time.Minute, false},
		{10 * time.Minute, true},  // der erste liegt nicht mehr im Fenster
		{10 * time.Minute, false}, // wieder voll
	}
	var n neustarts
	for i, s := range schritte {
		if got := n.erlaubt(start.Add(s.nach)); got != s.want {
			t.Errorf("Neustart %d nach %s: erlaubt = %v, want %v", i+1, s.nach, got, s.want)
		}
	}
}

// Ein gesperrter Marker ist kein fehlender: Sonst entstünde neben einer gelaufenen Kasse eine leere Datenbank.
func TestPruefeDatenbankDa_MarkerUnlesbar(t *testing.T) {
	pfade := layout.NewPaths(t.TempDir(), t.TempDir(), "v1.0.0")
	if err := (Stack{Paths: pfade}).pruefeDatenbankDa(); err != nil {
		t.Fatalf("ohne Marker: %v", err)
	}
	if err := os.Mkdir(pfade.LastVersion, 0o700); err != nil { // Ein Ordner lässt sich nicht als Datei lesen.
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) { // Das Lesen wartet zehn Sekunden.
		if err := (Stack{Paths: pfade}).pruefeDatenbankDa(); err == nil {
			t.Fatal("unlesbarer Marker zaehlt als fehlender")
		}
	})
}
