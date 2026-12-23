package escpos_test

import (
	"flag"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"

	"github.com/nicograef/jotti/backend/api/druck/bondruck/application/escpos"
	"github.com/nicograef/jotti/backend/api/druck/bondruck/application/escpos/escpostest"
	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/domain/steuer"
)

var update = flag.Bool("update", false, "Textraster in testdata/ neu schreiben")

const (
	// DSFinV-K 2.4, Anhang I.
	amtlicherQRText = "V0;AMA-2642;Kassenbeleg-V1;Beleg^4.05_3.00_0.00_0.00_0.00^7.05:Bar;13;44131;2019-11-22T11:29:48.000Z;2019-11-22T11:29:49.000Z;ecdsa-plain-SHA384;unixTime;" +
		amtlicheSignatur + ";BBXNYQErM4d9sk9Iy+0T6A4sdTocijml5X78Gq/At2uXTcs/3bZNNpyuHd+dpmY59yLh0xZcr9osHhkDAxsQumgjmtb3d9GIVnTaPCslEki84P1iHPiHKHfcszeQajPk3A=="
	amtlicheSignatur = "K8zsZ6NjsBzo/Yd3Hba84aH3oT+c4Og5VcfJ7s6Dxz7UmAwtcKmzW16OkS/lm8pDE/37JHoRlYofUTLNF+9bY5Jv7C2P4nuEaHwlVarbiJs3bYlgQmIXQDZnf+8FhfBm"
	tseSeriennummer  = "bf1b13c1cf8a6f7958c190201daf9e18b850cf2cdc0885078d48868f625955e3"
)

// 23:30 UTC in summer: a Bon in UTC would carry the wrong day.
var sommernacht = time.Date(2026, 7, 1, 23, 30, 0, 0, time.UTC)

func kassenbeleg() escpos.KassenbelegData {
	ersteBestellung := time.Date(2026, 7, 1, 22, 5, 9, 0, time.UTC)
	return escpos.KassenbelegData{
		Vereinsname:              "Förderverein der Freiwilligen Feuerwehr Musterstadt-Süd e.V.",
		Strasse:                  "Musterstraße 1",
		Plz:                      "12345",
		Ort:                      "Musterstadt",
		KassenSeriennummer:       "2e00c5d4-7adb-4f63-84d6-a34235f2b0f4",
		Belegnummer:              "1003",
		Zeitpunkt:                sommernacht,
		ErsteBestellungZeitpunkt: &ersteBestellung,
		Positionen: []kasse.Position{
			{ProduktName: "Cola", VarianteName: "0,5l", Steuersatz: "regel", EinzelpreisCents: 350, Menge: 2},
			{ProduktName: "Bratwurst", VarianteName: "Normal", Steuersatz: "ermaessigt", EinzelpreisCents: 300, Menge: 1},
			{ProduktName: "Spende", Steuersatz: "befreit", EinzelpreisCents: 500, Menge: 1},
			{ProduktName: "Festmenü", VarianteName: "mit Getränk", Steuersatz: "kombi", EinzelpreisCents: 1000, Menge: 1},
		},
		Steuermatrix: []steuer.Aufteilung{
			{Satz: steuer.RegelSteuersatz, Brutto: 1000, Netto: 840, Steuer: 160},
			{Satz: steuer.ErmaessigtSteuersatz, Brutto: 1000, Netto: 935, Steuer: 65},
			{Satz: steuer.BefreitSteuersatz, Brutto: 500, Netto: 500, Steuer: 0},
		},
		TSE:               tseAbschnitt(),
		GesamtbetragCents: 2500,
		Zahlungsart:       "bar",
	}
}

func tseAbschnitt() *escpos.TSEAbschnitt {
	return &escpos.TSEAbschnitt{
		TransaktionNr:   13,
		Signaturzaehler: 44131,
		TSESeriennummer: tseSeriennummer,
		ZeitpunktBeginn: sommernacht.Add(12 * time.Second),
		ZeitpunktEnde:   sommernacht.Add(14 * time.Second),
		Signatur:        amtlicheSignatur,
		QRCodeData:      amtlicherQRText,
	}
}

func stornobeleg() escpos.KassenbelegData {
	beleg := kassenbeleg()
	beleg.Stornobeleg = true
	beleg.Belegnummer = "1004"
	beleg.StornoZuBelegnummer = "1003"
	beleg.ErsteBestellungZeitpunkt = nil
	beleg.Positionen = []kasse.Position{
		{ProduktName: "Cola", VarianteName: "0,5l", Steuersatz: "regel", EinzelpreisCents: -350, Menge: 2},
	}
	beleg.Steuermatrix = []steuer.Aufteilung{{Satz: steuer.RegelSteuersatz, Brutto: -700, Netto: -588, Steuer: -112}}
	beleg.GesamtbetragCents = -700
	beleg.TSE.Nachsigniert = true
	return beleg
}

func belegMitAusfallvermerk() escpos.KassenbelegData {
	beleg := kassenbeleg()
	beleg.TSE = nil
	beleg.TSEVermerk = escpos.TSEVermerkVoruebergehend
	return beleg
}

// alleBons holds every Bon type under the name of its raster file.
func alleBons() map[string][]byte {
	bratwurst := kasse.Position{ProduktName: "Bratwurst", VarianteName: "Normal", Menge: 2, Kommentar: "bitte ohne Zwiebeln und ohne Kümmel, dafür mit extra viel Senf"}
	pommes := kasse.Position{ProduktName: "Pommes", VarianteName: "Groß", Menge: 1}

	// The two Bons of one order that the landing page shows (website/src/components/Bon.astro).
	festabend := time.Date(2026, 7, 4, 16, 12, 0, 0, time.UTC)
	kueche := []kasse.Position{
		{ProduktName: "Bratwurst", VarianteName: "Normal", Menge: 2},
		{ProduktName: "Pommes", VarianteName: "Groß", Menge: 2},
	}
	theke := []kasse.Position{{ProduktName: "Hugo", VarianteName: "0,2l", Menge: 2}}

	const langerTisch = "Biertischgarnitur 12"
	// 100 characters; the last word alone is wider than the paper.
	langerArtikel := kasse.Position{
		ProduktName:  "Hausgemachter Kartoffelsalat mit Speck und Gurken",
		VarianteName: "Donaudampfschifffahrtsgesellschaftskapitaensteller",
		Menge:        12, Kommentar: "ohne Speck",
	}

	return map[string][]byte{
		"website-kueche":             escpos.FormatSammelBon(kueche, "Tisch 1", "maria", festabend, ""),
		"website-theke":              escpos.FormatSammelBon(theke, "Tisch 1", "maria", festabend, ""),
		"sammelbon-lange-namen":      escpos.FormatSammelBon([]kasse.Position{langerArtikel, pommes}, langerTisch, "maria", sommernacht, ""),
		"positionsbon-lange-namen":   escpos.FormatPositionBon(langerArtikel, langerTisch, "maria", sommernacht, ""),
		"testbon-langer-name":        escpos.FormatTestbon("Kuchen und Torten im Zelt neben dem Haupteingang", sommernacht),
		"kassenbeleg":                escpos.FormatKassenbeleg(kassenbeleg()),
		"stornobeleg":                escpos.FormatKassenbeleg(stornobeleg()),
		"kassenbeleg-ausfallvermerk": escpos.FormatKassenbeleg(belegMitAusfallvermerk()),
		"sammelbon":                  escpos.FormatSammelBon([]kasse.Position{bratwurst, pommes}, "Tisch 7", "maria", sommernacht, "Tisch wartet"),
		"positionsbon":               escpos.FormatPositionBon(bratwurst, "Tisch 7", "maria", sommernacht, "Tisch wartet"),
		"abholbon":                   escpos.FormatDirektverkaufAbholbon([]kasse.Position{pommes}, "maria", sommernacht, ""),
		"testbon":                    escpos.FormatTestbon("Getränke", sommernacht),
	}
}

// go test -run TestBons_Textraster ./api/druck/bondruck/application/escpos/ -update rewrites the files.
func TestBons_Textraster(t *testing.T) {
	for name, payload := range alleBons() {
		t.Run(name, func(t *testing.T) {
			bon, err := escpostest.Lies(payload)
			if err != nil {
				t.Fatalf("Bon nicht druckbar: %v", err)
			}
			datei := filepath.Join("testdata", name+".txt")
			if *update {
				if err := os.WriteFile(datei, []byte(bon.Raster), 0o644); err != nil { //nolint:gosec // checked-in test data
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(datei)
			if err != nil {
				t.Fatal(err)
			}
			if bon.Raster != string(want) {
				t.Errorf("Raster weicht von %s ab; got:\n%s", datei, bon.Raster)
			}
		})
	}
}

func TestKassenbeleg_QRCodeLesbar(t *testing.T) {
	for name, text := range map[string]string{
		"amtliches Beispiel": amtlicherQRText,
		"505 Byte":           amtlicherQRText + strings.Repeat("x", 505-len(amtlicherQRText)),
		"600 Byte":           amtlicherQRText + strings.Repeat("x", 600-len(amtlicherQRText)),
	} {
		t.Run(name, func(t *testing.T) {
			beleg := kassenbeleg()
			beleg.TSE.QRCodeData = text
			bon, err := escpostest.Lies(escpos.FormatKassenbeleg(beleg))
			if err != nil {
				t.Fatalf("Beleg nicht druckbar: %v", err)
			}
			if len(bon.QRCodes) != 1 {
				t.Fatalf("%d QR-Codes auf dem Beleg, want 1", len(bon.QRCodes))
			}
			if got := liesQRCode(t, bon.QRCodes[0]); got != text {
				t.Errorf("gelesen %q, gesendet %q", got, text)
			}
		})
	}
}

func liesQRCode(t *testing.T, img image.Image) string {
	t.Helper()
	bild, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		t.Fatal(err)
	}
	gelesen, err := qrcode.NewQRCodeReader().Decode(bild, nil)
	if err != nil {
		t.Fatalf("QR-Code nicht lesbar: %v", err)
	}
	return gelesen.GetText()
}
