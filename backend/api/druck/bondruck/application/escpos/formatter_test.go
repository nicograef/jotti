package escpos_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/nicograef/jotti/backend/api/druck/bondruck/application/escpos"
	"github.com/nicograef/jotti/backend/domain/kasse"
)

var (
	testPos = kasse.Position{
		PositionID:       "pos-1",
		VarianteID:       1,
		ProduktName:      "Pommes",
		VarianteName:     "gross",
		Kategorie:        "essen",
		EinzelpreisCents: 300,
		Menge:            3,
	}
	testTime = time.Date(2024, 6, 15, 19, 34, 0, 0, time.UTC)
)

func TestFormatPositionBon_WithoutKommentar_NoEmptyKommentarLine(t *testing.T) {
	withKommentar := escpos.FormatPositionBon(testPos, "Tisch 7", "Maria", testTime, "Kommentar")
	without := escpos.FormatPositionBon(testPos, "Tisch 7", "Maria", testTime, "")
	if len(without) >= len(withKommentar) {
		t.Errorf("Bon ohne Kommentar sollte kuerzer sein als mit Kommentar")
	}
}

// ESC t 6 is Hiragana on Epson (#144); ESC t 0 is PC437 on Epson, MUNBYN and most clones.
func TestFormatPositionBon_SetsPC437CodepageAfterInit(t *testing.T) {
	payload := string(escpos.FormatPositionBon(testPos, "Tisch 7", "Maria", testTime, ""))

	cpIdx := strings.Index(payload, "\x1b\x74\x00")
	if cpIdx < 0 {
		t.Fatal("Bon setzt nicht die PC437-Codepage (ESC t 0)")
	}

	// ESC @ (Init) setzt die Codepage zurück; sie muss danach gesetzt werden.
	initIdx := strings.Index(payload, escpos.Init)
	if initIdx < 0 || cpIdx < initIdx {
		t.Errorf("PC437-Codepage muss nach Init gesetzt werden; initIdx=%d cpIdx=%d", initIdx, cpIdx)
	}
}

// Handy-Tastaturen setzen typografische Zeichen, die CP437 fehlt; sie werden lesbares ASCII.
func TestFormatPositionBon_KommentarAlsCP437(t *testing.T) {
	payload := escpos.FormatPositionBon(testPos, "Tisch 7", "Maria", testTime, "„Weißwein“ für Jörg – ÄÖÜ, 2 € zurück…")

	want := []byte("\"Wei\xe1wein\" f\x81r J\x94rg - \x8e\x99\x9a, 2 EUR zur\x81ck...")
	if !bytes.Contains(payload, want) {
		t.Errorf("Bon enthaelt nicht den CP437-Kommentar %q; got:\n%q", want, payload)
	}
}

// Steuerbytes im Kommentar führt der Drucker als ESC/POS-Befehle aus; printable entfernt sie.
func TestFormatPositionBon_KommentarOhneSteuerbytes(t *testing.T) {
	payload := escpos.FormatPositionBon(testPos, "Tisch 7", "Maria", testTime, "Ohne\x1b\x64\x05Zwiebeln\x1d\x56\x00!")

	for _, injiziert := range []string{"\x1b\x64\x05", "\x1d\x56\x00"} {
		if bytes.Contains(payload, []byte(injiziert)) {
			t.Errorf("Bon enthaelt den injizierten Befehl %q; got:\n%q", injiziert, payload)
		}
	}
	if !bytes.Contains(payload, []byte("OhnedZwiebelnV!\n")) {
		t.Errorf("Bon enthaelt den bereinigten Kommentar nicht; got:\n%q", payload)
	}
}

func TestFormatTestbon_DrucktUmlautzeileInCP437(t *testing.T) {
	payload := escpos.FormatTestbon("Getränke", testTime)

	for _, want := range []string{"Station: Getr\x84nke\n", "Umlaute: \x84\x94\x81 \x8e\x99\x9a \xe1\n"} {
		if !bytes.Contains(payload, []byte(want)) {
			t.Errorf("Testbon enthaelt %q nicht; got:\n%q", want, payload)
		}
	}
}
