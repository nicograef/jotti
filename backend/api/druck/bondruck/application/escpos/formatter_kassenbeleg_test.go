package escpos_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/nicograef/jotti/backend/api/druck/bondruck/application/escpos"
	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/domain/steuer"
)

func TestFormatKassenbeleg_ContainsPflichtfelder(t *testing.T) {
	payload := escpos.FormatKassenbeleg(escpos.KassenbelegData{
		Vereinsname:        "SV Musterstadt",
		Strasse:            "Musterstrasse 1",
		Plz:                "12345",
		Ort:                "Musterstadt",
		KassenSeriennummer: "2e00c5d4-7adb-4f63-84d6-a34235f2b0f4",
		Belegnummer:        "42",
		Zeitpunkt:          testTime,
		Positionen:         []kasse.Position{testPos},
		GesamtbetragCents:  900,
		Zahlungsart:        "bar",
	})
	got := string(payload)

	checks := []string{
		"KASSENBELEG",
		"SV Musterstadt",
		"Kassen-ID: 2e00c5d4-7adb-4f63-84d6-a34235f2b0f4",
		"Bon-Nr: 42",
		"3x Pommes gross",
		"GESAMT: 9,00 EUR",
		"Zahlungsart: bar",
	}

	for _, check := range checks {
		if !strings.Contains(got, check) {
			t.Errorf("Kassenbeleg enthaelt %q nicht; got:\n%q", check, got)
		}
	}
}

func TestFormatKassenbeleg_TSEVermerk(t *testing.T) {
	tests := []struct {
		name        string
		vermerk     escpos.TSEBelegvermerk
		wantText    []string
		wantOhneTxt string
	}{
		{name: "keine Konfiguration", vermerk: escpos.TSEVermerkKeineKonfiguration, wantText: []string{"TSE-Hinweis:", "keine TSE konfiguriert"}, wantOhneTxt: "nachsigniert"},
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

func TestFormatKassenbeleg_WithTSE_ContainsTSEPflichtfelder(t *testing.T) {
	tseBeginn := time.Date(2026, 5, 1, 20, 0, 12, 0, time.UTC)
	tseEnde := time.Date(2026, 5, 1, 20, 0, 14, 0, time.UTC)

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
			ZeitpunktBeginn: tseBeginn,
			ZeitpunktEnde:   tseEnde,
			Signatur:        "ABCDEF0123456789",
			QRCodeData:      "V0;TSE:1003",
		},
	})
	got := string(payload)

	checks := []string{
		"TSE-Daten:",
		"TSE-Transaktion: 1003",
		"Signaturzaehler: 5871",
		"TSE-Seriennummer: SW-TSE-SN-0042",
		"TSE-Start: 01.05.2026 22:00:12",
		"TSE-Ende: 01.05.2026 22:00:14",
		"Signatur: ABCDEF0123456789",
	}

	for _, check := range checks {
		if !strings.Contains(got, check) {
			t.Errorf("Kassenbeleg enthaelt TSE-Pflichtfeld %q nicht; got:\n%q", check, got)
		}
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
