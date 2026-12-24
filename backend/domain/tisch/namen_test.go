package tisch

import (
	"slices"
	"testing"
)

func TestNaechsteNamen(t *testing.T) {
	tests := []struct {
		name       string
		basis      string
		anzahl     int
		vorhandene []string
		want       []string
	}{
		{"ohne vorhandene Reihe", "Tisch", 3, nil, []string{"Tisch 1", "Tisch 2", "Tisch 3"}},
		{"setzt nach der höchsten Nummer fort", "Tisch", 3, []string{"Tisch 20", "Tisch 3"}, []string{"Tisch 21", "Tisch 22", "Tisch 23"}},
		{"andere Namen zählen nicht", "Zelt", 2, []string{"Tisch 9", "Zelt", "Zelt A7", "Zeltplatz 5", "Zelt 4b"}, []string{"Zelt 1", "Zelt 2"}},
		{"eine Ziffernfolge ohne Tischnummer zählt nicht", "Tisch", 1, []string{"Tisch 2", "Tisch 9223372036854775807"}, []string{"Tisch 3"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NaechsteNamen(tt.basis, tt.anzahl, tt.vorhandene)
			if !slices.Equal(got, tt.want) {
				t.Errorf("NaechsteNamen(%q, %d) = %v, want %v", tt.basis, tt.anzahl, got, tt.want)
			}
		})
	}
}

// zog skips the length test on "" unless TischNameSchema itself is Required.
func TestNewTisch_LehntLeerenNamenAb(t *testing.T) {
	if _, err := NewTisch(""); err == nil {
		t.Error("expected an error for an empty name, got nil")
	}
}
