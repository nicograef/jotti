package service

import (
	"testing"
	"time"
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
