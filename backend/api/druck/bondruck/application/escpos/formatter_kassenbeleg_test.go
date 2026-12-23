package escpos_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/nicograef/jotti/backend/api/druck/bondruck/application/escpos"
	"github.com/nicograef/jotti/backend/api/druck/bondruck/application/escpos/escpostest"
	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/domain/steuer"
)

func TestFormatKassenbeleg_TSEVermerk(t *testing.T) {
	tests := []struct {
		name        string
		vermerk     escpos.TSEBelegvermerk
		wantText    []string
		wantOhneTxt string
	}{
		{name: "keine Konfiguration", vermerk: escpos.TSEVermerkKeineKonfiguration, wantText: []string{"TSE-Hinweis:", "war keine TSE"}, wantOhneTxt: "nachsigniert"},
		{name: "Signatur fehlgeschlagen", vermerk: escpos.TSEVermerkSignaturFehlgeschlagen, wantText: []string{"TSE-Hinweis:", "Signatur fehlgeschlagen.", "Vorgang ohne TSE-Signatur erfasst."}, wantOhneTxt: "nachsigniert"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := escpos.FormatKassenbeleg(escpos.KassenbelegData{
				Vereinsname:        "SV Musterstadt",
				Strasse:            "Musterstrasse 1",
				Plz:                "12345",
				Ort:                "Musterstadt",
				KassenSeriennummer: "2e00c5d4-7adb-4f63-84d6-a34235f2b0f4",
				Belegnummer:        "42",
				Zeitpunkt:          testTime,
				Positionen:         []kasse.Position{{PositionID: "pos-1", VarianteID: 1, ProduktName: "Cola", VarianteName: "0,5l", Kategorie: "getraenk", Steuersatz: "regel", EinzelpreisCents: 700, Menge: 1}},
				Steuermatrix: []steuer.Aufteilung{
					{Satz: steuer.RegelSteuersatz, Brutto: 700, Netto: 588, Steuer: 112},
				},
				TSEVermerk:        tt.vermerk,
				GesamtbetragCents: 700,
				Zahlungsart:       "bar",
			})
			got := string(payload)

			for _, want := range tt.wantText {
				if !strings.Contains(got, want) {
					t.Errorf("Kassenbeleg muss %q enthalten; got:\n%q", want, got)
				}
			}
			if tt.wantOhneTxt != "" && strings.Contains(got, tt.wantOhneTxt) {
				t.Errorf("Kassenbeleg darf %q nicht enthalten; got:\n%q", tt.wantOhneTxt, got)
			}
		})
	}
}

func TestFormatKassenbeleg_WithoutTSEQRCode_DoesNotContainNativeESCPosQR(t *testing.T) {
	payload := escpos.FormatKassenbeleg(escpos.KassenbelegData{
		Vereinsname:        "SV Musterstadt",
		Strasse:            "Musterstrasse 1",
		Plz:                "12345",
		Ort:                "Musterstadt",
		KassenSeriennummer: "2e00c5d4-7adb-4f63-84d6-a34235f2b0f4",
		Belegnummer:        "1003",
		Zeitpunkt:          testTime,
		Positionen:         []kasse.Position{{PositionID: "pos-1", VarianteID: 1, ProduktName: "Cola", VarianteName: "0,5l", Kategorie: "getraenk", Steuersatz: "regel", EinzelpreisCents: 700, Menge: 1}},
		GesamtbetragCents:  700,
		Zahlungsart:        "bar",
		TSE: &escpos.TSEAbschnitt{
			TransaktionNr:   1003,
			Signaturzaehler: 5871,
			TSESeriennummer: "SW-TSE-SN-0042",
			ZeitpunktBeginn: time.Date(2026, 5, 1, 20, 0, 12, 0, time.UTC),
			ZeitpunktEnde:   time.Date(2026, 5, 1, 20, 0, 14, 0, time.UTC),
			Signatur:        "ABCDEF0123456789",
		},
	})

	if bytes.Contains(payload, []byte(escpos.QRCodePrint)) {
		t.Error("Kassenbeleg ohne qr_code_data darf keinen nativen QR-Printbefehl enthalten")
	}
}

// The norm text is § 6 Satz 1 KassenSichV, shortened to the item; the raster wraps long values, so
// blanks and line breaks do not count.
func TestKassenbeleg_Pflichtangaben(t *testing.T) {
	bon, err := escpostest.Lies(escpos.FormatKassenbeleg(kassenbeleg()))
	if err != nil {
		t.Fatalf("Beleg nicht druckbar: %v", err)
	}
	ohneLeerraum := func(s string) string { return strings.Join(strings.Fields(s), "") }
	beleg := ohneLeerraum(bon.Raster)

	for _, angabe := range []struct{ nummer, norm, want string }{
		{"1", "vollständiger Name des leistenden Unternehmers", "Förderverein der Freiwilligen Feuerwehr Musterstadt-Süd e.V."},
		{"1", "vollständige Anschrift", "Musterstraße 1 12345 Musterstadt"},
		{"2", "Datum der Belegausstellung", "Datum: 02.07.2026 01:30"},
		{"2", "Zeitpunkt des Vorgangsbeginns", "TSE-Start: 02.07.2026 01:30:12"},
		{"2", "Zeitpunkt des Vorgangsbeginns, erste Bestellung", "Erste Bestellung: 02.07.2026 00:05:09"},
		{"2", "Zeitpunkt der Vorgangsbeendigung", "TSE-Ende: 02.07.2026 01:30:14"},
		{"3", "Menge und Art der gelieferten Gegenstände", "2x Cola 0,5l"},
		{"4", "Transaktionsnummer", "TSE-Transaktion: 13"},
		{"5", "Entgelt", "GESAMT: 25,00 EUR"},
		{"5", "Steuersatz, Entgelt und Steuerbetrag, 19 %", "A (19 %): Brutto 10,00 EUR Netto 8,40 EUR, Steuer 1,60 EUR"},
		{"5", "Steuersatz, Entgelt und Steuerbetrag, 7 %", "B (7 %): Brutto 10,00 EUR Netto 9,35 EUR, Steuer 0,65 EUR"},
		{"5", "Hinweis auf eine Steuerbefreiung", "C (umsatzsteuerfrei): Brutto 5,00 EUR"},
		{"6", "Seriennummer des elektronischen Aufzeichnungssystems", "Kassen-ID: 2e00c5d4-7adb-4f63-84d6-a34235f2b0f4"},
		{"6", "Seriennummer der technischen Sicherheitseinrichtung", "TSE-Seriennummer: " + tseSeriennummer},
		{"7", "Prüfwert der Vorgangsbeendigung", "Signatur: " + amtlicheSignatur},
		{"7", "fortlaufender Signaturzähler", "Signaturzaehler: 44131"},
	} {
		if !strings.Contains(beleg, ohneLeerraum(angabe.want)) {
			t.Errorf("§ 6 Satz 1 Nr. %s KassenSichV, %s: %q fehlt; Beleg:\n%s", angabe.nummer, angabe.norm, angabe.want, bon.Raster)
		}
	}
}

// The largest amounts jotti can book, on every line that carries one.
func TestKassenbeleg_GrosseBetraegePassenAufsPapier(t *testing.T) {
	for _, vorzeichen := range []int{1, -1} {
		beleg := kassenbeleg()
		for i := range beleg.Positionen {
			beleg.Positionen[i].Menge = 999
			beleg.Positionen[i].EinzelpreisCents = vorzeichen * 999_999_99
		}
		beleg.GesamtbetragCents = vorzeichen * 999_999_999_99
		for i := range beleg.Steuermatrix {
			zeile := &beleg.Steuermatrix[i]
			zeile.Brutto, zeile.Netto, zeile.Steuer = vorzeichen*999_999_999_99, vorzeichen*999_999_999_99, vorzeichen*999_999_999_99
		}
		if _, err := escpostest.Lies(escpos.FormatKassenbeleg(beleg)); err != nil {
			t.Errorf("Vorzeichen %d: %v", vorzeichen, err)
		}
	}
}
