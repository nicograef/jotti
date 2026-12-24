package main

import (
	"errors"
	"fmt"
	"testing"
)

func TestNenntAusweg(t *testing.T) {
	roh := errors.New("zugriff verweigert")
	klar := ausweg("Bitte Docker Desktop starten.\n  Ursache: %w", roh)
	for name, tc := range map[string]struct {
		err  error
		want bool
	}{
		"roher Fehler":                       {roh, false},
		"Konsolentext ohne Schritt":          {ratlos("jotti laesst sich nicht starten: %w", roh), false},
		"mit Schritt":                        {klar, true},
		"Schritt tiefer in der Kette":        {fmt.Errorf("%w\n  Eure Daten liegen in x.dump", klar), true},
		"verbunden mit einem ohne Schritt":   {errors.Join(klar, roh), false},
		"verbunden, jeder mit Schritt":       {errors.Join(klar, klar), true},
		"Schritt um verbundene Fehler herum": {ausweg("Bitte warten: %w", errors.Join(roh, roh)), true},
	} {
		if got := nenntAusweg(tc.err); got != tc.want {
			t.Errorf("%s: got %t, want %t", name, got, tc.want)
		}
	}
}
