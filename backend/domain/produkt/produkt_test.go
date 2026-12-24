package produkt

import (
	"testing"

	"github.com/nicograef/jotti/backend/domain/steuer"
)

func TestRichtungSchema_AkzeptiertNurHochUndRunter(t *testing.T) {
	for _, gueltig := range []Richtung{RichtungHoch, RichtungRunter} {
		if issues := RichtungSchema.Validate(&gueltig); issues != nil {
			t.Errorf("erwartete kein Issue für %q, bekam: %v", gueltig, issues)
		}
	}

	ungueltig := Richtung("links")
	if issues := RichtungSchema.Validate(&ungueltig); issues == nil {
		t.Error("erwartete Validierungsissue für \"links\", bekam nil")
	}
}

// zog skips every test on a zero value unless the field schema itself is Required.
func TestNewProdukt_LeereFelder(t *testing.T) {
	for _, tc := range []struct {
		name       string
		kategorie  Kategorie
		steuersatz steuer.Steuersatz
		gueltig    bool
	}{
		{"Bier", GetraenkKategorie, steuer.RegelSteuersatz, true},
		{"", GetraenkKategorie, steuer.RegelSteuersatz, false},
		{"Bier", "", steuer.RegelSteuersatz, false},
		{"Bier", GetraenkKategorie, "", false},
	} {
		if _, err := NewProdukt(tc.name, tc.kategorie, tc.steuersatz, false); (err == nil) != tc.gueltig {
			t.Errorf("NewProdukt(%q, %q, %q): gueltig = %v, bekam %v", tc.name, tc.kategorie, tc.steuersatz, tc.gueltig, err)
		}
	}
}
