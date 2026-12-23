package escpos_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"

	"github.com/nicograef/jotti/backend/api/druck/bondruck/application/escpos/escpostest"
)

func liesProfil(t *testing.T, datei string) escpostest.Geraet {
	t.Helper()
	roh, err := os.ReadFile(datei)
	if err != nil {
		t.Fatal(err)
	}
	var profil struct {
		Spalten     int    `json:"spalten"`
		Punkte      int    `json:"punkte"`
		Codepage0   string `json:"codepage0"`
		QRCode      bool   `json:"qrCode"`
		Teilschnitt bool   `json:"teilschnitt"`
	}
	if err := json.Unmarshal(roh, &profil); err != nil {
		t.Fatalf("%s: %v", datei, err)
	}
	if profil.Codepage0 != "CP437" {
		t.Fatalf("Seite 0 ist %s, jotti sendet CP437", profil.Codepage0)
	}
	return escpostest.Geraet{
		Spalten: profil.Spalten, Punkte: profil.Punkte, Codepage0: charmap.CodePage437,
		QRCode: profil.QRCode, Teilschnitt: profil.Teilschnitt,
	}
}

// Star TSP600 predates GS ( k. It prints every Bon without a QR code; the guide rules it out.
const druckerOhneQRCode = "TSP600"

func TestBons_Geraeteprofile(t *testing.T) {
	dateien, err := filepath.Glob("testdata/profile/*.json")
	if err != nil || len(dateien) != 11 {
		t.Fatalf("%d Profile, want 11 (%v)", len(dateien), err)
	}
	for _, datei := range dateien {
		drucker := strings.TrimSuffix(filepath.Base(datei), ".json")
		t.Run(drucker, func(t *testing.T) {
			geraet := liesProfil(t, datei)
			for name, payload := range alleBons() {
				pruefeBonAuf(t, geraet, drucker == druckerOhneQRCode, name, payload)
			}
		})
	}
}

func pruefeBonAuf(t *testing.T, geraet escpostest.Geraet, ohneQRCode bool, name string, payload []byte) {
	t.Helper()
	schmal, err := escpostest.Lies(payload)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	bon, err := escpostest.LiesAuf(geraet, payload)
	if ohneQRCode && len(schmal.QRCodes) > 0 {
		if err == nil || !strings.Contains(err.Error(), "kennt GS ( k nicht") {
			t.Errorf("%s: Fehler %v, want fehlender QR-Befehl", name, err)
		}
		return
	}
	if err != nil {
		t.Errorf("%s: %v", name, err)
		return
	}
	if !slices.Equal(strings.Fields(bon.Raster), strings.Fields(schmal.Raster)) {
		t.Errorf("%s druckt anderen Text:\n%s", name, bon.Raster)
	}
}
