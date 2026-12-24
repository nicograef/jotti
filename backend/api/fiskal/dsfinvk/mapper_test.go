package dsfinvk

import (
	"encoding/json"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/nicograef/jotti/backend/domain/betreiber"
	"github.com/nicograef/jotti/backend/domain/event"
	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/domain/tse"
)

const (
	testSerial = "11111111-2222-3333-4444-555555555555"
	testBonID  = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
)

func testSignatur(t *testing.T, txNr, sigZaehler int, start, ende, signatur string) *tse.Signatur {
	t.Helper()
	logStart, err := time.Parse(time.RFC3339, start)
	if err != nil {
		t.Fatalf("logTimeStart parsen: %v", err)
	}
	logEnd, err := time.Parse(time.RFC3339, ende)
	if err != nil {
		t.Fatalf("logTimeEnd parsen: %v", err)
	}
	return &tse.Signatur{
		TransaktionNummer: txNr,
		SignaturZaehler:   sigZaehler,
		TSESeriennummer:   testTSESerial,
		LogTimeStart:      logStart,
		LogTimeEnd:        logEnd,
		Signatur:          signatur,
		QRCodeData:        "V0;qr",
	}
}

const testSWVersion = "dev"
const testTSESerial = "TSE-STAMMDATEN-SERIAL"

func testSnapshot() Snapshot {
	steuernummer := "12345/67890"
	return Snapshot{
		KasseSeriennummer: testSerial,
		Erstellung:        time.Date(2026, 6, 16, 14, 30, 0, 0, time.UTC),
		KassensitzungNr:   3,
		Betreiber: betreiber.Betreiber{
			Vereinsname:  "TSV Beispiel",
			Strasse:      "Hauptstr. 1",
			Plz:          "12345",
			Ort:          "Musterdorf",
			Steuernummer: &steuernummer,
		},
		AktuelleTSE:       testTSEStammdaten,
		TSEJeSeriennummer: map[string]tse.Stammdaten{testTSESerial: testTSEStammdaten},
		SoftwareVersion:   testSWVersion,
	}
}

var testTSEStammdaten = tse.Stammdaten{
	Seriennummer:        testTSESerial,
	SignaturAlgorithmus: "ecdsa-plain-SHA256",
	PublicKey:           "PUBKEY==",
	Zertifikat:          "CERTBASE64",
	LogTimeFormat:       "unixTime",
}

// barverkaufEvent builds the simplest fiscal payment: one beer (19 %) and one
// pretzel (7 %), paid in cash.
func barverkaufEvent(t *testing.T) event.Event {
	t.Helper()

	data := kasse.ZahlungKassiertV1Data{
		ZahlungID:          testBonID,
		GesamtZahlungCents: 1050,
		Positionen: []kasse.PositionEventData{
			{PositionID: "p1", VarianteID: 101, ProduktName: "Bier", VarianteName: "0,5l", Kategorie: "getraenk", Steuersatz: "regel", EinzelpreisCents: 450, Menge: 2},
			{PositionID: "p2", VarianteID: 202, ProduktName: "Brezel", VarianteName: "", Kategorie: "essen", Steuersatz: "ermaessigt", EinzelpreisCents: 150, Menge: 1},
		},
	}

	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("marshal zahlung data: %v", err)
	}

	return event.Event{
		ID:       1,
		UserID:   7,
		UserName: "anna",
		Type:     string(kasse.EventTypeZahlungKassiertV1),
		Time:     time.Date(2026, 6, 16, 12, 0, 0, 0, time.UTC),
		Subject:  kasse.TischSessionSubject(3, 42),
		Version:  1,
		Data:     raw,
	}
}

func barverkaufSignaturen(t *testing.T) map[int]tse.EventSignatur {
	t.Helper()
	return map[int]tse.EventSignatur{
		1: {ProcessType: "Kassenbeleg-V1", Signatur: testSignatur(t, 4711, 12, "2026-06-16T12:00:00Z", "2026-06-16T12:00:01Z", "SIGBASE64==")},
	}
}

func TestMapBarverkaufGoldenRows(t *testing.T) {
	archive, err := Map(testSnapshot(), []event.Event{barverkaufEvent(t)}, barverkaufSignaturen(t))
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}

	const erstellung = "2026-06-16T14:30:00Z"

	wantRecords := map[string][][]string{
		"transactions_vat.csv": {
			{testSerial, erstellung, "3", testBonID, "1", "9,00", "7,56", "1,44"},
			{testSerial, erstellung, "3", testBonID, "2", "1,50", "1,40", "0,10"},
		},
		"lines.csv": {
			{testSerial, erstellung, "3", testBonID, "1", "", "Bier 0,5l", "", "Umsatz", "", "", "0", "0", "101", "", "getraenk", "getraenk", "2,000", "", "", "4,50"},
			{testSerial, erstellung, "3", testBonID, "2", "", "Brezel", "", "Umsatz", "", "", "0", "0", "202", "", "essen", "essen", "1,000", "", "", "1,50"},
		},
		"lines_vat.csv": {
			{testSerial, erstellung, "3", testBonID, "1", "1", "9,00", "7,56", "1,44"},
			{testSerial, erstellung, "3", testBonID, "2", "2", "1,50", "1,40", "0,10"},
		},
		"transactions_tse.csv": {
			{testSerial, erstellung, "3", testBonID, "1", "4711", "2026-06-16T12:00:00.000Z", "2026-06-16T12:00:01.000Z", "Kassenbeleg-V1", "12", "SIGBASE64==", "", ""},
		},
		"vat.csv": {
			{testSerial, erstellung, "3", "1", "19,00", "Allgemeiner Steuersatz"},
			{testSerial, erstellung, "3", "2", "7,00", "Ermäßigter Steuersatz"},
			{testSerial, erstellung, "3", "3", "7,80", "Durchschnittsatz (§ 24 Abs. 1 Nr. 3 UStG)"},
			{testSerial, erstellung, "3", "4", "5,50", "Durchschnittsatz (§ 24 Abs. 1 Nr. 1 UStG)"},
			{testSerial, erstellung, "3", "5", "0,00", "Nicht Steuerbar"},
			{testSerial, erstellung, "3", "6", "0,00", "Umsatzsteuerfrei"},
			{testSerial, erstellung, "3", "7", "0,00", "UmsatzsteuerNichtErmittelbar"},
		},
		"tse.csv": {
			{testSerial, erstellung, "3", "1", testTSESerial, "ecdsa-plain-SHA256", "unixTime", "UTF-8", "PUBKEY==", "CERTBASE64", ""},
		},
		"location.csv": {
			{testSerial, erstellung, "3", "TSV Beispiel", "Hauptstr. 1", "12345", "Musterdorf", "DEU", ""},
		},
		"cashregister.csv": {
			{testSerial, erstellung, "3", "jotti", "jotti mPOS", testSerial, "jotti", testSWVersion, "EUR", ""},
		},
		"cashpointclosing.csv": {
			{testSerial, erstellung, "3", "", "2.4", testBonID, testBonID, "TSV Beispiel", "Hauptstr. 1", "12345", "Musterdorf", "DEU", "12345/67890", "", "10,50", "10,50"},
		},
	}

	for file, want := range wantRecords {
		table := tableByFile(t, archive, file)
		if !reflect.DeepEqual(table.Records, want) {
			t.Errorf("%s records =\n%#v\nwant\n%#v", file, table.Records, want)
		}
	}

	// Bonkopf is wide; check the fiscally relevant fields.
	transactions := tableByFile(t, archive, "transactions.csv")
	if len(transactions.Records) != 1 {
		t.Fatalf("transactions: got %d rows, want 1", len(transactions.Records))
	}
	checks := map[string]string{
		"Z_KASSE_ID":    testSerial,
		"Z_ERSTELLUNG":  erstellung,
		"Z_NR":          "3",
		"BON_ID":        testBonID,
		"BON_NR":        "1",
		"BON_TYP":       "Beleg",
		"BON_STORNO":    "0",
		"BON_START":     "2026-06-16T12:00:00Z",
		"BON_ENDE":      "2026-06-16T12:00:00Z",
		"BEDIENER_ID":   "7",
		"BEDIENER_NAME": "anna",
		"UMS_BRUTTO":    "10,50",
	}
	for name, want := range checks {
		if got := field(t, transactions, 0, name); got != want {
			t.Errorf("transactions %s = %q, want %q", name, got, want)
		}
	}
}

// TestMapZertifikatChunking guards the two official TSE_ZERTIFIKAT fields: up to
// 2,000 characters fill I/II, a longer certificate leaves both empty instead of truncated.
func TestMapZertifikatChunking(t *testing.T) {
	passt := strings.Repeat("A", 1500)
	snap := testSnapshot()
	snap.TSEJeSeriennummer[testTSESerial] = tse.Stammdaten{Seriennummer: testTSESerial, Zertifikat: passt}

	archive, err := Map(snap, []event.Event{barverkaufEvent(t)}, barverkaufSignaturen(t))
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}
	tseTabelle := tableByFile(t, archive, "tse.csv")
	gotCert := field(t, tseTabelle, 0, "TSE_ZERTIFIKAT_I") + field(t, tseTabelle, 0, "TSE_ZERTIFIKAT_II")
	if gotCert != passt {
		t.Errorf("zusammengesetztes Zertifikat = %d Zeichen, want %d", len(gotCert), len(passt))
	}
	if ZertifikatZuLang(passt) {
		t.Error("Zertifikat bis 2000 Zeichen darf nicht als zu lang gelten")
	}

	zuLang := strings.Repeat("B", 2500)
	snap.TSEJeSeriennummer[testTSESerial] = tse.Stammdaten{Seriennummer: testTSESerial, Zertifikat: zuLang}
	// The caller (export) logs a warning on this; the fields stay empty.
	if !ZertifikatZuLang(zuLang) {
		t.Error("Zertifikat > 2000 Zeichen muss als zu lang gelten (Log-Warnung im Export)")
	}
	archive, err = Map(snap, []event.Event{barverkaufEvent(t)}, barverkaufSignaturen(t))
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}
	tseTabelle = tableByFile(t, archive, "tse.csv")
	if field(t, tseTabelle, 0, "TSE_ZERTIFIKAT_I") != "" || field(t, tseTabelle, 0, "TSE_ZERTIFIKAT_II") != "" {
		t.Error("Zertifikat > 2000 Zeichen darf nicht abgeschnitten exportiert werden — Felder müssen leer bleiben")
	}
}

const (
	bestellungBonID = "11111111-1111-1111-1111-111111111111"
	zahlungBonID    = "22222222-2222-2222-2222-222222222222"
)

func bestellungEvent(t *testing.T) event.Event {
	t.Helper()

	data := kasse.BestellungAufgenommenV1Data{
		BestellungID:     bestellungBonID,
		GesamtPreisCents: 450,
		Positionen: []kasse.KommentiertePositionEventData{
			{PositionEventData: kasse.PositionEventData{PositionID: "p1", VarianteID: 101, ProduktName: "Bier", VarianteName: "0,5l", Kategorie: "getraenk", Steuersatz: "regel", EinzelpreisCents: 450, Menge: 1}},
		},
	}

	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("marshal bestellung data: %v", err)
	}

	return event.Event{
		ID:       1,
		UserID:   7,
		UserName: "anna",
		Type:     string(kasse.EventTypeBestellungAufgenommenV1),
		Time:     time.Date(2026, 6, 16, 11, 0, 0, 0, time.UTC),
		Subject:  kasse.TischSessionSubject(3, 42),
		Version:  1,
		Data:     raw,
	}
}

func zahlungEvent(t *testing.T) event.Event {
	t.Helper()

	data := kasse.ZahlungKassiertV1Data{
		ZahlungID:          zahlungBonID,
		GesamtZahlungCents: 450,
		Positionen: []kasse.PositionEventData{
			{PositionID: "p1", VarianteID: 101, ProduktName: "Bier", VarianteName: "0,5l", Kategorie: "getraenk", Steuersatz: "regel", EinzelpreisCents: 450, Menge: 1},
		},
	}

	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("marshal zahlung data: %v", err)
	}

	return event.Event{
		ID:       2,
		UserID:   7,
		UserName: "anna",
		Type:     string(kasse.EventTypeZahlungKassiertV1),
		Time:     time.Date(2026, 6, 16, 12, 0, 0, 0, time.UTC),
		Subject:  kasse.TischSessionSubject(3, 42),
		Version:  1,
		Data:     raw,
	}
}

func tischablaufSignaturen(t *testing.T) map[int]tse.EventSignatur {
	t.Helper()
	return map[int]tse.EventSignatur{
		1: {ProcessType: "Bestellung-V1", Signatur: testSignatur(t, 4710, 11, "2026-06-16T11:00:00Z", "2026-06-16T11:00:01Z", "BESTELLSIG==")},
		2: {ProcessType: "Kassenbeleg-V1", Signatur: testSignatur(t, 4711, 12, "2026-06-16T12:00:00Z", "2026-06-16T12:00:01Z", "ZAHLSIG==")},
	}
}

// TestMapTischablaufTrennt guards revenue-at-payment for the table flow: the order is
// a cash-neutral AVBestellung, the payment the only revenue Beleg. Both share the
// Abrechnungskreis and each has its own TSE transaction.
func TestMapTischablaufTrennt(t *testing.T) {
	snapshot := testSnapshot()
	snapshot.Tischnamen = map[int]string{42: "Tisch 42"}

	archive, err := Map(snapshot, []event.Event{bestellungEvent(t), zahlungEvent(t)}, tischablaufSignaturen(t))
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}

	const erstellung = "2026-06-16T14:30:00Z"

	wantRecords := map[string][][]string{
		// Both Vorgänge belong to their table and are each TSE-signed.
		"allocation_groups.csv": {
			{testSerial, erstellung, "3", bestellungBonID, "Tisch 42"},
			{testSerial, erstellung, "3", zahlungBonID, "Tisch 42"},
		},
		"transactions_tse.csv": {
			{testSerial, erstellung, "3", bestellungBonID, "1", "4710", "2026-06-16T11:00:00.000Z", "2026-06-16T11:00:01.000Z", "Bestellung-V1", "11", "BESTELLSIG==", "", ""},
			{testSerial, erstellung, "3", zahlungBonID, "1", "4711", "2026-06-16T12:00:00.000Z", "2026-06-16T12:00:01.000Z", "Kassenbeleg-V1", "12", "ZAHLSIG==", "", ""},
		},
		// Only the payment moves cash: the AVBestellung contributes no Zahlart.
		"datapayment.csv": {
			{testSerial, erstellung, "3", zahlungBonID, "Bar", "Bar", "EUR", "4,50", "4,50"},
		},
		// Revenue arises exactly once (at payment), no doubling.
		"businesscases.csv": {
			{testSerial, erstellung, "3", "Umsatz", "", "0", "1", "4,50", "3,78", "0,72"},
		},
		"payment.csv": {
			{testSerial, erstellung, "3", "Bar", "Bar", "4,50"},
		},
	}

	for file, want := range wantRecords {
		table := tableByFile(t, archive, file)
		if !reflect.DeepEqual(table.Records, want) {
			t.Errorf("%s records =\n%#v\nwant\n%#v", file, table.Records, want)
		}
	}

	// The cash-neutral AVBestellung contributes nothing to transactions_vat/lines_vat.
	for _, file := range []string{"transactions_vat.csv", "lines_vat.csv"} {
		table := tableByFile(t, archive, file)
		for _, rec := range table.Records {
			if rec[3] == bestellungBonID {
				t.Errorf("%s enthält Zeile für die AVBestellung: %v", file, rec)
			}
		}
	}

	// lines.csv holds the order lines informatively (with price); the cash-neutral
	// AVBestellung has no GV_TYP, as it is no revenue business case.
	lines := tableByFile(t, archive, "lines.csv")
	if got := field(t, lines, 0, "GV_TYP"); got != "" {
		t.Errorf("bestellung GV_TYP = %q, want leer (geldneutrale AVBestellung)", got)
	}
	if got := field(t, lines, 0, "STK_BR"); got != "4,50" {
		t.Errorf("bestellung STK_BR = %q, want 4.50 (informativer Preis)", got)
	}
	if got := field(t, lines, 1, "GV_TYP"); got != "Umsatz" {
		t.Errorf("zahlung GV_TYP = %q, want Umsatz", got)
	}

	// BON_TYP separates open order and payment Beleg; the AVBestellung has
	// UMS_BRUTTO=0.00, revenue appears only at payment.
	transactions := tableByFile(t, archive, "transactions.csv")
	if got := field(t, transactions, 0, "BON_TYP"); got != "AVBestellung" {
		t.Errorf("bestellung BON_TYP = %q, want AVBestellung", got)
	}
	if got := field(t, transactions, 0, "UMS_BRUTTO"); got != "0,00" {
		t.Errorf("bestellung UMS_BRUTTO = %q, want 0.00", got)
	}
	if got := field(t, transactions, 1, "BON_TYP"); got != "Beleg" {
		t.Errorf("zahlung BON_TYP = %q, want Beleg", got)
	}
	if got := field(t, transactions, 1, "UMS_BRUTTO"); got != "4,50" {
		t.Errorf("zahlung UMS_BRUTTO = %q, want 4.50", got)
	}

	// Only the cash payment enters the cash balance, not the AVBestellung.
	closing := tableByFile(t, archive, "cashpointclosing.csv")
	if got := field(t, closing, 0, "Z_SE_BARZAHLUNGEN"); got != "4,50" {
		t.Errorf("Z_SE_BARZAHLUNGEN = %q, want 4.50 (nur Zahlung, nicht AVBestellung)", got)
	}
}

// Regression: if the table name differs from the table ID (e.g. table 42 is "Stehtisch
// Bar"), ABRECHNUNGSKREIS must hold the master-data name, not the subject ID.
func TestAbrechnungskreisNutztTischnamen(t *testing.T) {
	snapshot := testSnapshot()
	snapshot.Tischnamen = map[int]string{42: "Stehtisch Bar"}

	archive, err := Map(snapshot, []event.Event{barverkaufEvent(t)}, barverkaufSignaturen(t))
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}

	groups := tableByFile(t, archive, "allocation_groups.csv")
	if got := field(t, groups, 0, "ABRECHNUNGSKREIS"); got != "Stehtisch Bar" {
		t.Errorf("ABRECHNUNGSKREIS = %q, want Stehtisch Bar", got)
	}
}

// A table name may exceed the official ABRECHNUNGSKREIS field. The mapper truncates
// it to the index.xml MaxLength without splitting an umlaut.
func TestAbrechnungskreisKuerztAufAmtlicheMaxLength(t *testing.T) {
	maxLength := amtlicheMaxLength(t, "allocation_groups.csv", "ABRECHNUNGSKREIS")

	faelle := []struct {
		name      string
		tischname string
	}{
		{"hundert Zeichen", strings.Repeat("A", 100)},
		// "Tä" alternates one- and two-byte runes: the cut hits a UTF-8 sequence whether
		// the field length is even or odd.
		{"Umlaute", strings.Repeat("Tä", 33) + "T"},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			if utf8.RuneCountInString(f.tischname) <= maxLength {
				t.Fatalf("Tischname hat %d Zeichen, muss die Feldlänge %d überschreiten", utf8.RuneCountInString(f.tischname), maxLength)
			}

			snapshot := testSnapshot()
			snapshot.Tischnamen = map[int]string{42: f.tischname}

			archive, err := Map(snapshot, []event.Event{barverkaufEvent(t)}, barverkaufSignaturen(t))
			if err != nil {
				t.Fatalf("Map() error = %v", err)
			}

			groups := tableByFile(t, archive, "allocation_groups.csv")
			got := field(t, groups, 0, "ABRECHNUNGSKREIS")

			if !utf8.ValidString(got) {
				t.Errorf("ABRECHNUNGSKREIS = %q, eine UTF-8-Folge ist zerschnitten", got)
			}
			if anzahl := utf8.RuneCountInString(got); anzahl != maxLength {
				t.Errorf("ABRECHNUNGSKREIS hat %d Zeichen, amtlich sind %d erlaubt: %q", anzahl, maxLength, got)
			}
			if !strings.HasPrefix(f.tischname, got) {
				t.Errorf("ABRECHNUNGSKREIS = %q ist kein Anfang des Tischnamens %q", got, f.tischname)
			}
		})
	}
}

// TestAbrechnungskreisFallback synthesises "Tisch N" as last resort for a table missing
// from master data. Deleted tables are no such case: the export loads their names.
func TestAbrechnungskreisFallback(t *testing.T) {
	snapshot := testSnapshot()
	snapshot.Tischnamen = nil // no table name known

	archive, err := Map(snapshot, []event.Event{barverkaufEvent(t)}, barverkaufSignaturen(t))
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}

	groups := tableByFile(t, archive, "allocation_groups.csv")
	if got := field(t, groups, 0, "ABRECHNUNGSKREIS"); got != "Tisch 42" {
		t.Errorf("ABRECHNUNGSKREIS = %q, want Tisch 42", got)
	}
}

const (
	stornoBonID              = "33333333-3333-3333-3333-333333333333"
	korrekturBonID           = "33333333-3333-3333-3333-3333333333cc"
	kombiBonID               = "44444444-4444-4444-4444-444444444444"
	direktverkaufBonID       = "55555555-5555-5555-5555-555555555555"
	direktverkaufStornoBonID = "66666666-6666-6666-6666-666666666666"
	nachsigniertSignedBonID  = "77777777-7777-7777-7777-aaaaaaaaaaaa"
	nachsigniertOutageBonID  = "88888888-8888-8888-8888-bbbbbbbbbbbb"
)

// warenruecknahmeEvent returns the paid beer line (zahlungEvent, ZahlungID zahlungBonID)
// with cash effect: negative revenue with cash refund at table 42.
func warenruecknahmeEvent(t *testing.T) event.Event {
	t.Helper()

	data := kasse.StornierungErteiltV1Data{
		StornierungID:          stornoBonID,
		ZahlungID:              zahlungBonID,
		GesamtStornierungCents: 450,
		Kommentar:              "Reklamation",
		Positionen: []kasse.PositionEventData{
			{PositionID: "p1", VarianteID: 101, ProduktName: "Bier", VarianteName: "0,5l", Kategorie: "getraenk", Steuersatz: "regel", EinzelpreisCents: 450, Menge: 1},
		},
	}

	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("marshal warenruecknahme data: %v", err)
	}

	return event.Event{
		ID:       3,
		UserID:   7,
		UserName: "anna",
		Type:     string(kasse.EventTypeStornierungErteiltV1),
		Time:     time.Date(2026, 6, 16, 13, 0, 0, 0, time.UTC),
		Subject:  kasse.TischSessionSubject(3, 42),
		Version:  3,
		Data:     raw,
	}
}

// korrekturEvent cancels the unpaid beer line of the bestellungEvent order (same
// PositionID "p1") without cash effect.
func korrekturEvent(t *testing.T) event.Event {
	t.Helper()

	data := kasse.BestellungKorrigiertV1Data{
		KorrekturID: korrekturBonID,
		GesamtCents: 450,
		Kommentar:   "Versehentlich bestellt",
		Positionen: []kasse.PositionEventData{
			{PositionID: "p1", VarianteID: 101, ProduktName: "Bier", VarianteName: "0,5l", Kategorie: "getraenk", Steuersatz: "regel", EinzelpreisCents: 450, Menge: 1},
		},
	}

	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("marshal korrektur data: %v", err)
	}

	return event.Event{
		ID:       2,
		UserID:   7,
		UserName: "anna",
		Type:     string(kasse.EventTypeBestellungKorrigiertV1),
		Time:     time.Date(2026, 6, 16, 13, 0, 0, 0, time.UTC),
		Subject:  kasse.TischSessionSubject(3, 42),
		Version:  2,
		Data:     raw,
	}
}

// TestMapKorrekturGeldneutralWithReference guards the Radierverbot for the cash-neutral
// Korrektur: an AVBestellung with negated MENGE (BON_STORNO=0) referencing the origin
// order via REF_BON_ID. Order and Korrektur add nothing to VAT, Zahlart or cash balance.
func TestMapKorrekturGeldneutralWithReference(t *testing.T) {
	snapshot := testSnapshot()
	snapshot.Tischnamen = map[int]string{42: "Tisch 42"}

	signaturen := map[int]tse.EventSignatur{
		1: {ProcessType: "Bestellung-V1", Signatur: testSignatur(t, 4710, 11, "2026-06-16T11:00:00Z", "2026-06-16T11:00:01Z", "BESTELLSIG==")},
		2: {ProcessType: "Bestellung-V1", Signatur: testSignatur(t, 4712, 13, "2026-06-16T13:00:00Z", "2026-06-16T13:00:01Z", "KORREKTURSIG==")},
	}
	archive, err := Map(snapshot, []event.Event{bestellungEvent(t), korrekturEvent(t)}, signaturen)
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}

	const erstellung = "2026-06-16T14:30:00Z"

	wantRecords := map[string][][]string{
		// Link Korrektur → origin order (same session: REF_DATUM/REF_Z_NR identical).
		"references.csv": {
			{testSerial, erstellung, "3", korrekturBonID, "", "Transaktion", "", erstellung, testSerial, "3", bestellungBonID},
		},
		// The Korrektur has its own TSE signature.
		"transactions_tse.csv": {
			{testSerial, erstellung, "3", bestellungBonID, "1", "4710", "2026-06-16T11:00:00.000Z", "2026-06-16T11:00:01.000Z", "Bestellung-V1", "11", "BESTELLSIG==", "", ""},
			{testSerial, erstellung, "3", korrekturBonID, "1", "4712", "2026-06-16T13:00:00.000Z", "2026-06-16T13:00:01.000Z", "Bestellung-V1", "13", "KORREKTURSIG==", "", ""},
		},
	}

	for file, want := range wantRecords {
		table := tableByFile(t, archive, file)
		if !reflect.DeepEqual(table.Records, want) {
			t.Errorf("%s records =\n%#v\nwant\n%#v", file, table.Records, want)
		}
	}

	// Cash neutrality: an order/Korrektur-only session creates no VAT, Zahlart or
	// business-case rows.
	for _, file := range []string{"transactions_vat.csv", "lines_vat.csv", "datapayment.csv", "businesscases.csv", "payment.csv"} {
		table := tableByFile(t, archive, file)
		if len(table.Records) != 0 {
			t.Errorf("%s muss leer sein (geldneutrale AVBestellung), hat %d Zeilen", file, len(table.Records))
		}
	}

	// Bonkopf: both Vorgänge are cash-neutral (UMS_BRUTTO=0.00, BON_STORNO=0).
	transactions := tableByFile(t, archive, "transactions.csv")
	if got := field(t, transactions, 0, "BON_STORNO"); got != "0" {
		t.Errorf("ursprung BON_STORNO = %q, want 0", got)
	}
	if got := field(t, transactions, 0, "UMS_BRUTTO"); got != "0,00" {
		t.Errorf("ursprung UMS_BRUTTO = %q, want 0.00", got)
	}
	if got := field(t, transactions, 1, "BON_STORNO"); got != "0" {
		t.Errorf("korrektur BON_STORNO = %q, want 0", got)
	}
	if got := field(t, transactions, 1, "UMS_BRUTTO"); got != "0,00" {
		t.Errorf("korrektur UMS_BRUTTO = %q, want 0.00", got)
	}

	// Line level: negated MENGE instead of a P_STORNO flag (DSFinV-K Tz. 4.2.3); the
	// informative price stays.
	lines := tableByFile(t, archive, "lines.csv")
	if got := field(t, lines, 1, "MENGE"); got != "-1,000" {
		t.Errorf("korrektur MENGE = %q, want -1.000", got)
	}
	if got := field(t, lines, 1, "P_STORNO"); got != "0" {
		t.Errorf("korrektur P_STORNO = %q, want 0 (negierte MENGE statt Flag)", got)
	}
}

// TestMapWarenruecknahmeNegativeWithZahlungReference guards the Warenrücknahme of paid
// lines: a negative Bar Beleg with REF_BON_ID to the payment. The cash
// balance offsets the preceding payment (no double booking).
func TestMapWarenruecknahmeNegativeWithZahlungReference(t *testing.T) {
	snapshot := testSnapshot()
	snapshot.Tischnamen = map[int]string{42: "Tisch 42"}

	signaturen := tischablaufSignaturen(t)
	signaturen[3] = tse.EventSignatur{ProcessType: "Kassenbeleg-V1", Signatur: testSignatur(t, 4713, 14, "2026-06-16T13:00:00Z", "2026-06-16T13:00:01Z", "STORNOSIG==")}
	archive, err := Map(snapshot, []event.Event{bestellungEvent(t), zahlungEvent(t), warenruecknahmeEvent(t)}, signaturen)
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}

	const erstellung = "2026-06-16T14:30:00Z"

	wantRecords := map[string][][]string{
		// Link Warenrücknahme → payment (not the order).
		"references.csv": {
			{testSerial, erstellung, "3", stornoBonID, "", "Transaktion", "", erstellung, testSerial, "3", zahlungBonID},
		},
		// Negative cash refund, opposite to the payment.
		"datapayment.csv": {
			{testSerial, erstellung, "3", zahlungBonID, "Bar", "Bar", "EUR", "4,50", "4,50"},
			{testSerial, erstellung, "3", stornoBonID, "Bar", "Bar", "EUR", "-4,50", "-4,50"},
		},
	}

	for file, want := range wantRecords {
		table := tableByFile(t, archive, file)
		if !reflect.DeepEqual(table.Records, want) {
			t.Errorf("%s records =\n%#v\nwant\n%#v", file, table.Records, want)
		}
	}

	// Bonkopf: the Warenrücknahme is a Beleg with negative revenue that voids the whole
	// payment.
	transactions := tableByFile(t, archive, "transactions.csv")
	if got := field(t, transactions, 2, "BON_TYP"); got != "Beleg" {
		t.Errorf("warenruecknahme BON_TYP = %q, want Beleg", got)
	}
	if got := field(t, transactions, 2, "BON_STORNO"); got != "1" {
		t.Errorf("warenruecknahme BON_STORNO = %q, want 1", got)
	}
	if got := field(t, transactions, 2, "UMS_BRUTTO"); got != "-4,50" {
		t.Errorf("warenruecknahme UMS_BRUTTO = %q, want -4.50", got)
	}

	// The cash balance evens out: payment +4.50, Warenrücknahme −4.50.
	closing := tableByFile(t, archive, "cashpointclosing.csv")
	if got := field(t, closing, 0, "Z_SE_BARZAHLUNGEN"); got != "0,00" {
		t.Errorf("Z_SE_BARZAHLUNGEN = %q, want 0.00 (Zahlung und Rückgabe heben sich auf)", got)
	}

	// Revenue per VAT rate nets to 0 (payment +, Warenrücknahme −).
	businesscases := tableByFile(t, archive, "businesscases.csv")
	if got := field(t, businesscases, 0, "Z_UMS_BRUTTO"); got != "0,00" {
		t.Errorf("businesscases Z_UMS_BRUTTO = %q, want 0.00", got)
	}
}

const umbuchungBonID = "99999999-9999-4999-8999-999999999999"

// umbuchungEventPaar builds the linked, cash-neutral Umbuchung pair: Abgang at table 42
// (BON_ID = UmbuchungID) and Zugang at table 7, both with the same UmbuchungID.
func umbuchungEventPaar(t *testing.T) (event.Event, event.Event) {
	t.Helper()
	return umbuchungEventPaarMitBenutzerKommentar(t, "")
}

// umbuchungEventPaarMitBenutzerKommentar builds the Umbuchung pair with an optional user
// comment (both sides carry the same text, as in production).
func umbuchungEventPaarMitBenutzerKommentar(t *testing.T, benutzerKommentar string) (event.Event, event.Event) {
	t.Helper()

	bauen := func(id int, tischID int, posID string, kommentar string) event.Event {
		data := kasse.BestellungUmgebuchtV1Data{
			UmbuchungID:       umbuchungBonID,
			QuellTischID:      42,
			ZielTischID:       7,
			GesamtCents:       450,
			Kommentar:         kommentar,
			BenutzerKommentar: benutzerKommentar,
			Positionen: []kasse.PositionEventData{
				{PositionID: posID, VarianteID: 101, ProduktName: "Bier", VarianteName: "0,5l", Kategorie: "getraenk", Steuersatz: "regel", EinzelpreisCents: 450, Menge: 1},
			},
		}
		raw, err := json.Marshal(data)
		if err != nil {
			t.Fatalf("marshal umbuchung data: %v", err)
		}
		return event.Event{
			ID:       id,
			UserID:   7,
			UserName: "anna",
			Type:     string(kasse.EventTypeBestellungUmgebuchtV1),
			Time:     time.Date(2026, 6, 16, 13, 30, 0, 0, time.UTC),
			Subject:  kasse.TischSessionSubject(3, tischID),
			Version:  2,
			Data:     raw,
		}
	}

	abgang := bauen(2, 42, "p1", "Umbuchung auf Tisch Tisch 7")
	zugang := bauen(3, 7, "p1z", "Umbuchung von Tisch Tisch 42")
	return abgang, zugang
}

// TestMapUmbuchungGeldneutralMitReferenz guards that an Umbuchung yields one cash-neutral
// AVBestellung per side and the Zugang references the Abgang via REF_BON_ID.
func TestMapUmbuchungGeldneutralMitReferenz(t *testing.T) {
	snapshot := testSnapshot()
	snapshot.Tischnamen = map[int]string{42: "Tisch 42", 7: "Tisch 7"}

	abgang, zugang := umbuchungEventPaar(t)
	signaturen := map[int]tse.EventSignatur{
		2: {ProcessType: "Bestellung-V1", Signatur: testSignatur(t, 4722, 22, "2026-06-16T13:30:00Z", "2026-06-16T13:30:01Z", "UMBUCHABSIG==")},
		3: {ProcessType: "Bestellung-V1", Signatur: testSignatur(t, 4723, 23, "2026-06-16T13:30:00Z", "2026-06-16T13:30:01Z", "UMBUCHZUSIG==")},
	}
	archive, err := Map(snapshot, []event.Event{abgang, zugang}, signaturen)
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}

	const erstellung = "2026-06-16T14:30:00Z"
	const zugangBonID = "umbuchung-3"

	wantRecords := map[string][][]string{
		// Link Zugang → Abgang (same session).
		"references.csv": {
			{testSerial, erstellung, "3", zugangBonID, "", "Transaktion", "", erstellung, testSerial, "3", umbuchungBonID},
		},
		// The Abgang negates MENGE (DSFinV-K 3.0 Tz. 4.2.8) like the signed TSE processData; no GV_TYP on cash-neutral lines.
		"lines.csv": {
			{testSerial, erstellung, "3", umbuchungBonID, "1", "", "Bier 0,5l", "", "", "", "", "0", "0", "101", "", "getraenk", "getraenk", "-1,000", "", "", "4,50"},
			{testSerial, erstellung, "3", zugangBonID, "1", "", "Bier 0,5l", "", "", "", "", "0", "0", "101", "", "getraenk", "getraenk", "1,000", "", "", "4,50"},
		},
	}
	for file, want := range wantRecords {
		table := tableByFile(t, archive, file)
		if !reflect.DeepEqual(table.Records, want) {
			t.Errorf("%s records =\n%#v\nwant\n%#v", file, table.Records, want)
		}
	}

	// Cash neutrality: no VAT, Zahlart or business-case rows.
	for _, file := range []string{"transactions_vat.csv", "lines_vat.csv", "datapayment.csv", "businesscases.csv", "payment.csv"} {
		table := tableByFile(t, archive, file)
		if len(table.Records) != 0 {
			t.Errorf("%s muss leer sein (geldneutrale Umbuchung), hat %d Zeilen", file, len(table.Records))
		}
	}

	// Both sides are AVBestellungen without Storno flag and without revenue.
	transactions := tableByFile(t, archive, "transactions.csv")
	for row := range 2 {
		if got := field(t, transactions, row, "BON_TYP"); got != "AVBestellung" {
			t.Errorf("umbuchung[%d] BON_TYP = %q, want AVBestellung", row, got)
		}
		if got := field(t, transactions, row, "BON_STORNO"); got != "0" {
			t.Errorf("umbuchung[%d] BON_STORNO = %q, want 0", row, got)
		}
		if got := field(t, transactions, row, "UMS_BRUTTO"); got != "0,00" {
			t.Errorf("umbuchung[%d] UMS_BRUTTO = %q, want 0.00", row, got)
		}
	}
	// Without a user comment BON_NOTIZ is the unchanged direction autotext.
	if got := field(t, transactions, 0, "BON_NOTIZ"); got != "Umbuchung auf Tisch Tisch 7" {
		t.Errorf("abgang BON_NOTIZ = %q, want Autotext", got)
	}
	if got := field(t, transactions, 1, "BON_NOTIZ"); got != "Umbuchung von Tisch Tisch 42" {
		t.Errorf("zugang BON_NOTIZ = %q, want Autotext", got)
	}

	// The Umbuchung moves no cash.
	closing := tableByFile(t, archive, "cashpointclosing.csv")
	if got := field(t, closing, 0, "Z_SE_BARZAHLUNGEN"); got != "0,00" {
		t.Errorf("Z_SE_BARZAHLUNGEN = %q, want 0.00 (Umbuchung ist geldneutral)", got)
	}
}

// TestMapUmbuchungNotizMitBenutzerKommentar guards that BON_NOTIZ joins the direction
// autotext and the user comment with "; ".
func TestMapUmbuchungNotizMitBenutzerKommentar(t *testing.T) {
	snapshot := testSnapshot()
	snapshot.Tischnamen = map[int]string{42: "Tisch 42", 7: "Tisch 7"}

	abgang, zugang := umbuchungEventPaarMitBenutzerKommentar(t, "Gast gewechselt")
	signaturen := map[int]tse.EventSignatur{
		2: {ProcessType: "Bestellung-V1", Signatur: testSignatur(t, 4722, 22, "2026-06-16T13:30:00Z", "2026-06-16T13:30:01Z", "UMBUCHABSIG==")},
		3: {ProcessType: "Bestellung-V1", Signatur: testSignatur(t, 4723, 23, "2026-06-16T13:30:00Z", "2026-06-16T13:30:01Z", "UMBUCHZUSIG==")},
	}
	archive, err := Map(snapshot, []event.Event{abgang, zugang}, signaturen)
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}

	transactions := tableByFile(t, archive, "transactions.csv")
	if got := field(t, transactions, 0, "BON_NOTIZ"); got != "Umbuchung auf Tisch Tisch 7; Gast gewechselt" {
		t.Errorf("abgang BON_NOTIZ = %q, want Autotext + Benutzerkommentar", got)
	}
	if got := field(t, transactions, 1, "BON_NOTIZ"); got != "Umbuchung von Tisch Tisch 42; Gast gewechselt" {
		t.Errorf("zugang BON_NOTIZ = %q, want Autotext + Benutzerkommentar", got)
	}
}

// kombiZahlungEvent takes payment for a combo menu at the flat price of 5,01 €.
func kombiZahlungEvent(t *testing.T) event.Event {
	t.Helper()

	data := kasse.ZahlungKassiertV1Data{
		ZahlungID:          kombiBonID,
		GesamtZahlungCents: 501,
		Positionen: []kasse.PositionEventData{
			{PositionID: "p1", VarianteID: 303, ProduktName: "Menü", VarianteName: "", Kategorie: "essen", Steuersatz: "kombi", EinzelpreisCents: 501, Menge: 1},
		},
	}

	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("marshal kombi data: %v", err)
	}

	return event.Event{
		ID:       1,
		UserID:   7,
		UserName: "anna",
		Type:     string(kasse.EventTypeZahlungKassiertV1),
		Time:     time.Date(2026, 6, 16, 12, 30, 0, 0, time.UTC),
		Subject:  kasse.TischSessionSubject(3, 42),
		Version:  1,
		Data:     raw,
	}
}

// TestMapKombiSteuerSplit guards the split of a kombi line into 70 % at 7 % and 30 % at
// 19 %. lines_vat follows the Aufteilen order (ermaessigt, regel), transactions_vat the
// Steuermatrix order (regel, ermaessigt).
func TestMapKombiSteuerSplit(t *testing.T) {
	signaturen := map[int]tse.EventSignatur{
		1: {ProcessType: "Kassenbeleg-V1", Signatur: testSignatur(t, 4800, 20, "2026-06-16T12:30:00Z", "2026-06-16T12:30:01Z", "KOMBISIG==")},
	}
	archive, err := Map(testSnapshot(), []event.Event{kombiZahlungEvent(t)}, signaturen)
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}

	const erstellung = "2026-06-16T14:30:00Z"

	wantRecords := map[string][][]string{
		"lines_vat.csv": {
			{testSerial, erstellung, "3", kombiBonID, "1", "2", "3,51", "3,28", "0,23"},
			{testSerial, erstellung, "3", kombiBonID, "1", "1", "1,50", "1,26", "0,24"},
		},
		"transactions_vat.csv": {
			{testSerial, erstellung, "3", kombiBonID, "1", "1,50", "1,26", "0,24"},
			{testSerial, erstellung, "3", kombiBonID, "2", "3,51", "3,28", "0,23"},
		},
		"vat.csv": {
			{testSerial, erstellung, "3", "1", "19,00", "Allgemeiner Steuersatz"},
			{testSerial, erstellung, "3", "2", "7,00", "Ermäßigter Steuersatz"},
			{testSerial, erstellung, "3", "3", "7,80", "Durchschnittsatz (§ 24 Abs. 1 Nr. 3 UStG)"},
			{testSerial, erstellung, "3", "4", "5,50", "Durchschnittsatz (§ 24 Abs. 1 Nr. 1 UStG)"},
			{testSerial, erstellung, "3", "5", "0,00", "Nicht Steuerbar"},
			{testSerial, erstellung, "3", "6", "0,00", "Umsatzsteuerfrei"},
			{testSerial, erstellung, "3", "7", "0,00", "UmsatzsteuerNichtErmittelbar"},
		},
	}

	for file, want := range wantRecords {
		table := tableByFile(t, archive, file)
		if !reflect.DeepEqual(table.Records, want) {
			t.Errorf("%s records =\n%#v\nwant\n%#v", file, table.Records, want)
		}
	}
}

// direktverkaufEvent sells a beer directly at the counter (own stream, no table).
func direktverkaufEvent(t *testing.T) event.Event {
	t.Helper()

	data := kasse.DirektverkaufGetaetigtV1Data{
		VerkaufID:         direktverkaufBonID,
		GesamtbetragCents: 450,
		Positionen: []kasse.PositionEventData{
			{PositionID: "d1", VarianteID: 101, ProduktName: "Bier", VarianteName: "0,5l", Kategorie: "getraenk", Steuersatz: "regel", EinzelpreisCents: 450, Menge: 1},
		},
	}

	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("marshal direktverkauf data: %v", err)
	}

	return event.Event{
		ID:       1,
		UserID:   7,
		UserName: "anna",
		Type:     string(kasse.EventTypeDirektverkaufGetaetigtV1),
		Time:     time.Date(2026, 6, 16, 14, 0, 0, 0, time.UTC),
		Subject:  kasse.DirektverkaufSubject(3, direktverkaufBonID),
		Version:  1,
		Data:     raw,
	}
}

// direktverkaufStornoEvent cancels the Direktverkauf, own stream with reference.
func direktverkaufStornoEvent(t *testing.T) event.Event {
	t.Helper()

	data := kasse.DirektverkaufStorniertV1Data{
		StornierungID:          direktverkaufStornoBonID,
		VerkaufID:              direktverkaufBonID,
		GesamtStornierungCents: 450,
		Kommentar:              "Falsch eingegeben",
		Positionen: []kasse.PositionEventData{
			{PositionID: "d1", VarianteID: 101, ProduktName: "Bier", VarianteName: "0,5l", Kategorie: "getraenk", Steuersatz: "regel", EinzelpreisCents: 450, Menge: 1},
		},
	}

	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("marshal direktverkauf storno data: %v", err)
	}

	return event.Event{
		ID:       2,
		UserID:   7,
		UserName: "anna",
		Type:     string(kasse.EventTypeDirektverkaufStorniertV1),
		Time:     time.Date(2026, 6, 16, 14, 5, 0, 0, time.UTC),
		Subject:  kasse.DirektverkaufSubject(3, direktverkaufBonID),
		Version:  1,
		Data:     raw,
	}
}

// TestMapDirektverkaufUndStorno guards that Direktverkauf and its Storno are separate Bar
// Belege without Abrechnungskreis; the Storno references the sale and flips the signs.
func TestMapDirektverkaufUndStorno(t *testing.T) {
	signaturen := map[int]tse.EventSignatur{
		1: {ProcessType: "Kassenbeleg-V1", Signatur: testSignatur(t, 5000, 30, "2026-06-16T14:00:00Z", "2026-06-16T14:00:01Z", "DVSIG==")},
		2: {ProcessType: "Kassenbeleg-V1", Signatur: testSignatur(t, 5001, 31, "2026-06-16T14:05:00Z", "2026-06-16T14:05:01Z", "DVSTORNOSIG==")},
	}
	archive, err := Map(testSnapshot(), []event.Event{direktverkaufEvent(t), direktverkaufStornoEvent(t)}, signaturen)
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}

	const erstellung = "2026-06-16T14:30:00Z"

	wantRecords := map[string][][]string{
		"references.csv": {
			{testSerial, erstellung, "3", direktverkaufStornoBonID, "", "Transaktion", "", erstellung, testSerial, "3", direktverkaufBonID},
		},
		"datapayment.csv": {
			{testSerial, erstellung, "3", direktverkaufBonID, "Bar", "Bar", "EUR", "4,50", "4,50"},
			{testSerial, erstellung, "3", direktverkaufStornoBonID, "Bar", "Bar", "EUR", "-4,50", "-4,50"},
		},
	}

	for file, want := range wantRecords {
		table := tableByFile(t, archive, file)
		if !reflect.DeepEqual(table.Records, want) {
			t.Errorf("%s records =\n%#v\nwant\n%#v", file, table.Records, want)
		}
	}

	// Both Belege have BON_TYP "Beleg"; the Storno is a negative Beleg that
	// voids the whole sale.
	transactions := tableByFile(t, archive, "transactions.csv")
	if got := field(t, transactions, 0, "BON_TYP"); got != "Beleg" {
		t.Errorf("direktverkauf BON_TYP = %q, want Beleg", got)
	}
	if got := field(t, transactions, 0, "BON_STORNO"); got != "0" {
		t.Errorf("direktverkauf BON_STORNO = %q, want 0", got)
	}
	if got := field(t, transactions, 1, "BON_STORNO"); got != "1" {
		t.Errorf("direktverkauf-storno BON_STORNO = %q, want 1", got)
	}

	// Direktverkäufe carry no Abrechnungskreis (no table).
	groups := tableByFile(t, archive, "allocation_groups.csv")
	if len(groups.Records) != 0 {
		t.Errorf("allocation_groups must be empty for Direktverkauf, got %d rows", len(groups.Records))
	}
}

const (
	pfandRueckgabeTischBonID  = "a1a1a1a1-a1a1-4a1a-8a1a-a1a1a1a1a1a1"
	pfandStornoBonID          = "b2b2b2b2-b2b2-4b2b-8b2b-b2b2b2b2b2b2"
	pfandRueckgabeThekeBonID  = "c3c3c3c3-c3c3-4c3c-8c3c-c3c3c3c3c3c3"
	pfandRueckgabeTischNummer = 42
)

func pfandPosition(positionID string, menge int) kasse.PositionEventData {
	return kasse.PositionEventData{PositionID: positionID, VarianteID: 909, ProduktName: "Pfand", VarianteName: "Glas", Kategorie: "getraenk", Steuersatz: "regel", EinzelpreisCents: 200, Menge: menge}
}

func pfandEvent(t *testing.T, id int, typ kasse.EventType, subject string, version int, userID int, userName string, minute int, data any) event.Event {
	t.Helper()

	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("marshal %s data: %v", typ, err)
	}

	return event.Event{
		ID:       id,
		UserID:   userID,
		UserName: userName,
		Type:     string(typ),
		Time:     time.Date(2026, 6, 16, 15, minute, 0, 0, time.UTC),
		Subject:  subject,
		Version:  version,
		Data:     raw,
	}
}

// TestMapPfandrueckgabeUndStorno guards the Pfand return as a negative Bar Beleg with GV_TYP
// "PfandRueckzahlung" without reference, and its Storno as a positive one referencing the
// Rückgabe. Both take the Abrechnungskreis from their own tischId; tischId 0 has none.
func TestMapPfandrueckgabeUndStorno(t *testing.T) {
	snapshot := testSnapshot()
	snapshot.Tischnamen = map[int]string{pfandRueckgabeTischNummer: "Stehtisch Bar"}

	tischSubject := kasse.PfandrueckgabeSubject(3, pfandRueckgabeTischBonID)
	events := []event.Event{
		direktverkaufEvent(t),
		pfandEvent(t, 2, kasse.EventTypePfandZurueckgegebenV1, tischSubject, 1, 7, "anna", 0, kasse.PfandZurueckgegebenV1Data{
			RueckgabeID:       pfandRueckgabeTischBonID,
			TischID:           pfandRueckgabeTischNummer,
			Positionen:        []kasse.PositionEventData{pfandPosition("pf1", 2)},
			GesamtbetragCents: 400,
			Kommentar:         "Zwei Gläser",
		}),
		pfandEvent(t, 3, kasse.EventTypePfandrueckgabeStorniertV1, tischSubject, 2, 9, "lea", 5, kasse.PfandrueckgabeStorniertV1Data{
			StornierungID:          pfandStornoBonID,
			RueckgabeID:            pfandRueckgabeTischBonID,
			TischID:                pfandRueckgabeTischNummer,
			Positionen:             []kasse.PositionEventData{pfandPosition("pf1", 1)},
			GesamtStornierungCents: 200,
			Kommentar:              "Ein Glas zu viel",
		}),
		pfandEvent(t, 4, kasse.EventTypePfandZurueckgegebenV1, kasse.PfandrueckgabeSubject(3, pfandRueckgabeThekeBonID), 1, 7, "anna", 10, kasse.PfandZurueckgegebenV1Data{
			RueckgabeID:       pfandRueckgabeThekeBonID,
			TischID:           0,
			Positionen:        []kasse.PositionEventData{pfandPosition("pf2", 1)},
			GesamtbetragCents: 200,
		}),
	}

	archive, err := Map(snapshot, events, nil)
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}

	const erstellung = "2026-06-16T14:30:00Z"
	leer8 := []string{"", "", "", "", "", "", "", ""}
	bonkopf := func(bonID, bonNr, start, bedienerID, bedienerName, umsBrutto, notiz string) []string {
		row := []string{testSerial, erstellung, "3", bonID, bonNr, "Beleg", "", "", "0", start, start, bedienerID, bedienerName, umsBrutto}
		row = append(row, leer8...)
		return append(row, notiz)
	}

	wantRecords := map[string][][]string{
		"transactions.csv": {
			bonkopf(direktverkaufBonID, "1", "2026-06-16T14:00:00Z", "7", "anna", "4,50", ""),
			bonkopf(pfandRueckgabeTischBonID, "2", "2026-06-16T15:00:00Z", "7", "anna", "-4,00", "Zwei Gläser"),
			bonkopf(pfandStornoBonID, "3", "2026-06-16T15:05:00Z", "9", "lea", "2,00", "Ein Glas zu viel"),
			bonkopf(pfandRueckgabeThekeBonID, "4", "2026-06-16T15:10:00Z", "7", "anna", "-2,00", ""),
		},
		"lines.csv": {
			{testSerial, erstellung, "3", direktverkaufBonID, "1", "", "Bier 0,5l", "", "Umsatz", "", "", "0", "0", "101", "", "getraenk", "getraenk", "1,000", "", "", "4,50"},
			{testSerial, erstellung, "3", pfandRueckgabeTischBonID, "1", "", "Pfand Glas", "", "PfandRueckzahlung", "", "", "0", "0", "909", "", "getraenk", "getraenk", "-2,000", "", "", "2,00"},
			{testSerial, erstellung, "3", pfandStornoBonID, "1", "", "Pfand Glas", "", "PfandRueckzahlung", "", "", "0", "0", "909", "", "getraenk", "getraenk", "1,000", "", "", "2,00"},
			{testSerial, erstellung, "3", pfandRueckgabeThekeBonID, "1", "", "Pfand Glas", "", "PfandRueckzahlung", "", "", "0", "0", "909", "", "getraenk", "getraenk", "-1,000", "", "", "2,00"},
		},
		// Only the Storno references; the Rückgabe stands without a reference.
		"references.csv": {
			{testSerial, erstellung, "3", pfandStornoBonID, "", "Transaktion", "", erstellung, testSerial, "3", pfandRueckgabeTischBonID},
		},
		// The Storno carries the table name from its own tischId; the counter return has none.
		"allocation_groups.csv": {
			{testSerial, erstellung, "3", pfandRueckgabeTischBonID, "Stehtisch Bar"},
			{testSerial, erstellung, "3", pfandStornoBonID, "Stehtisch Bar"},
		},
		// 19 %: sale 4,50 = 3,78 + 0,72; Pfand −4,00 + 2,00 − 2,00 = −4,00 = −3,36 − 0,64.
		"businesscases.csv": {
			{testSerial, erstellung, "3", "Umsatz", "", "0", "1", "4,50", "3,78", "0,72"},
			{testSerial, erstellung, "3", "PfandRueckzahlung", "", "0", "1", "-4,00", "-3,36", "-0,64"},
		},
		"datapayment.csv": {
			{testSerial, erstellung, "3", direktverkaufBonID, "Bar", "Bar", "EUR", "4,50", "4,50"},
			{testSerial, erstellung, "3", pfandRueckgabeTischBonID, "Bar", "Bar", "EUR", "-4,00", "-4,00"},
			{testSerial, erstellung, "3", pfandStornoBonID, "Bar", "Bar", "EUR", "2,00", "2,00"},
			{testSerial, erstellung, "3", pfandRueckgabeThekeBonID, "Bar", "Bar", "EUR", "-2,00", "-2,00"},
		},
	}

	for file, want := range wantRecords {
		table := tableByFile(t, archive, file)
		if !reflect.DeepEqual(table.Records, want) {
			t.Errorf("%s records =\n%#v\nwant\n%#v", file, table.Records, want)
		}
	}

	// Cash: 4,50 − 4,00 + 2,00 − 2,00.
	closing := tableByFile(t, archive, "cashpointclosing.csv")
	if got := field(t, closing, 0, "Z_SE_BARZAHLUNGEN"); got != "0,50" {
		t.Errorf("Z_SE_BARZAHLUNGEN = %q, want 0,50", got)
	}
}

// TestMapBonStorno guards BON_STORNO: "1" only when a single Storno takes back every line of its
// origin Beleg (Tz. 4.2.2). Two partial ones that empty it together stay "0", and so do Korrektur
// and Umbuchung, since orders are no Belege (Tz. 4.2.3).
func TestMapBonStorno(t *testing.T) {
	const (
		ursprungID = "f1f1f1f1-f1f1-4f1f-8f1f-f1f1f1f1f1f1"
		stornoID   = "f2f2f2f2-f2f2-4f2f-8f2f-f2f2f2f2f2f2"
		folgeID    = "f3f3f3f3-f3f3-4f3f-8f3f-f3f3f3f3f3f3"
	)
	alle := []kasse.PositionEventData{pfandPosition("a", 2), pfandPosition("b", 1)}
	arten := []struct {
		name     string
		subject  string
		ursprung kasse.EventType
		storno   kasse.EventType
		original any
		zurueck  func(id string, positionen []kasse.PositionEventData) any
	}{
		{
			"Zahlung", kasse.TischSessionSubject(3, 42), kasse.EventTypeZahlungKassiertV1, kasse.EventTypeStornierungErteiltV1,
			kasse.ZahlungKassiertV1Data{ZahlungID: ursprungID, GesamtZahlungCents: 600, Positionen: alle},
			func(id string, positionen []kasse.PositionEventData) any {
				return kasse.StornierungErteiltV1Data{StornierungID: id, ZahlungID: ursprungID, Positionen: positionen}
			},
		},
		{
			"Direktverkauf", kasse.DirektverkaufSubject(3, ursprungID), kasse.EventTypeDirektverkaufGetaetigtV1, kasse.EventTypeDirektverkaufStorniertV1,
			kasse.DirektverkaufGetaetigtV1Data{VerkaufID: ursprungID, GesamtbetragCents: 600, Positionen: alle},
			func(id string, positionen []kasse.PositionEventData) any {
				return kasse.DirektverkaufStorniertV1Data{StornierungID: id, VerkaufID: ursprungID, Positionen: positionen}
			},
		},
		{
			"Pfandrückgabe", kasse.PfandrueckgabeSubject(3, ursprungID), kasse.EventTypePfandZurueckgegebenV1, kasse.EventTypePfandrueckgabeStorniertV1,
			kasse.PfandZurueckgegebenV1Data{RueckgabeID: ursprungID, GesamtbetragCents: 600, Positionen: alle},
			func(id string, positionen []kasse.PositionEventData) any {
				return kasse.PfandrueckgabeStorniertV1Data{StornierungID: id, RueckgabeID: ursprungID, Positionen: positionen}
			},
		},
	}
	kennzeichen := func(t *testing.T, events ...event.Event) []string {
		t.Helper()
		archive, err := Map(testSnapshot(), events, nil)
		if err != nil {
			t.Fatalf("Map() error = %v", err)
		}
		transactions := tableByFile(t, archive, "transactions.csv")
		var out []string
		for row := range transactions.Records {
			out = append(out, field(t, transactions, row, "BON_STORNO"))
		}
		return out
	}
	for _, art := range arten {
		original := pfandEvent(t, 1, art.ursprung, art.subject, 1, 7, "anna", 0, art.original)
		storno := func(id int, bonID string, positionen ...kasse.PositionEventData) event.Event {
			return pfandEvent(t, id, art.storno, art.subject, id, 7, "anna", id, art.zurueck(bonID, positionen))
		}
		faelle := []struct {
			name   string
			events []event.Event
			want   []string
		}{
			{"ganzer Beleg", []event.Event{original, storno(2, stornoID, alle[1], alle[0])}, []string{"0", "1"}},
			{"Teilmenge", []event.Event{original, storno(2, stornoID, pfandPosition("a", 1), alle[1])}, []string{"0", "0"}},
			{"Position fehlt", []event.Event{original, storno(2, stornoID, alle[0])}, []string{"0", "0"}},
			{"Folge-Teil leert den Beleg", []event.Event{original, storno(2, stornoID, alle[0]), storno(3, folgeID, alle[1])}, []string{"0", "0", "0"}},
		}
		for _, fall := range faelle {
			t.Run(art.name+"/"+fall.name, func(t *testing.T) {
				if got := kennzeichen(t, fall.events...); !reflect.DeepEqual(got, fall.want) {
					t.Errorf("BON_STORNO = %v, want %v", got, fall.want)
				}
			})
		}
	}

	t.Run("Korrektur einer ganzen Bestellung", func(t *testing.T) {
		if got, want := kennzeichen(t, bestellungEvent(t), korrekturEvent(t)), []string{"0", "0"}; !reflect.DeepEqual(got, want) {
			t.Errorf("BON_STORNO = %v, want %v", got, want)
		}
	})
	t.Run("Umbuchung einer ganzen Bestellung", func(t *testing.T) {
		abgang, zugang := umbuchungEventPaar(t)
		if got, want := kennzeichen(t, bestellungEvent(t), abgang, zugang), []string{"0", "0", "0"}; !reflect.DeepEqual(got, want) {
			t.Errorf("BON_STORNO = %v, want %v", got, want)
		}
	})
}

// TestMapPfandVerkaufTraegtGvTypPfand guards the Anhang C GV_TYP "Pfand" on the Pfand lines of a
// v2 sale and of its Warenrücknahme, which takes the flag from the sale. A v1 sale carries no
// flag, so its Pfand line stays "Umsatz".
func TestMapPfandVerkaufTraegtGvTypPfand(t *testing.T) {
	const (
		zahlungID   = "e1e1e1e1-e1e1-4e1e-8e1e-e1e1e1e1e1e1"
		ruecknahme  = "e2e2e2e2-e2e2-4e2e-8e2e-e2e2e2e2e2e2"
		verkaufV1ID = "e3e3e3e3-e3e3-4e3e-8e3e-e3e3e3e3e3e3"
		verkaufV2ID = "e4e4e4e4-e4e4-4e4e-8e4e-e4e4e4e4e4e4"
		dvStornoID  = "e5e5e5e5-e5e5-4e5e-8e5e-e5e5e5e5e5e5"
	)
	bier := kasse.PositionEventData{PositionID: "b1", VarianteID: 101, ProduktName: "Bier", VarianteName: "0,5l", Kategorie: "getraenk", Steuersatz: "regel", EinzelpreisCents: 450, Menge: 1}
	tisch := kasse.TischSessionSubject(3, 42)
	events := []event.Event{
		pfandEvent(t, 1, kasse.EventTypeZahlungKassiertV2, tisch, 2, 7, "anna", 0, kasse.ZahlungKassiertV2Data{
			ZahlungID: zahlungID,
			Positionen: []kasse.PositionV2EventData{
				{PositionEventData: bier},
				{PositionEventData: pfandPosition("pf1", 2), Pfand: true},
			},
			GesamtZahlungCents: 850,
		}),
		pfandEvent(t, 2, kasse.EventTypeStornierungErteiltV1, tisch, 3, 7, "anna", 5, kasse.StornierungErteiltV1Data{
			StornierungID:          ruecknahme,
			ZahlungID:              zahlungID,
			Positionen:             []kasse.PositionEventData{pfandPosition("pf1", 1)},
			GesamtStornierungCents: 200,
			Kommentar:              "Glas zurück",
		}),
		pfandEvent(t, 3, kasse.EventTypeDirektverkaufGetaetigtV1, kasse.DirektverkaufSubject(3, verkaufV1ID), 1, 7, "anna", 10, kasse.DirektverkaufGetaetigtV1Data{
			VerkaufID:         verkaufV1ID,
			Positionen:        []kasse.PositionEventData{pfandPosition("pf2", 1)},
			GesamtbetragCents: 200,
		}),
		pfandEvent(t, 4, kasse.EventTypeDirektverkaufGetaetigtV2, kasse.DirektverkaufSubject(3, verkaufV2ID), 1, 7, "anna", 15, kasse.DirektverkaufGetaetigtV2Data{
			VerkaufID:         verkaufV2ID,
			Positionen:        []kasse.KommentiertePositionV2EventData{{PositionV2EventData: kasse.PositionV2EventData{PositionEventData: pfandPosition("pf3", 1), Pfand: true}}},
			GesamtbetragCents: 200,
		}),
		pfandEvent(t, 5, kasse.EventTypeDirektverkaufStorniertV1, kasse.DirektverkaufSubject(3, verkaufV2ID), 2, 7, "anna", 20, kasse.DirektverkaufStorniertV1Data{
			StornierungID:          dvStornoID,
			VerkaufID:              verkaufV2ID,
			Positionen:             []kasse.PositionEventData{pfandPosition("pf3", 1)},
			GesamtStornierungCents: 200,
			Kommentar:              "Falsch eingegeben",
		}),
	}

	archive, err := Map(testSnapshot(), events, nil)
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}

	lines := tableByFile(t, archive, "lines.csv")
	var gvTypen []string
	for i := range lines.Records {
		gvTypen = append(gvTypen, field(t, lines, i, "BON_ID")+"/"+field(t, lines, i, "POS_ZEILE")+" "+field(t, lines, i, "GV_TYP")+" "+field(t, lines, i, "MENGE"))
	}
	wantLines := []string{
		zahlungID + "/1 Umsatz 1,000",
		zahlungID + "/2 Pfand 2,000",
		ruecknahme + "/1 Pfand -1,000",
		verkaufV1ID + "/1 Umsatz 1,000",
		verkaufV2ID + "/1 Pfand 1,000",
		dvStornoID + "/1 Pfand -1,000",
	}
	if !reflect.DeepEqual(gvTypen, wantLines) {
		t.Errorf("lines.csv GV_TYP =\n%v\nwant\n%v", gvTypen, wantLines)
	}

	// 19 % je Position: Umsatz 4,50 + 2,00 (v1) = 6,50 = 5,46 + 1,04;
	// Pfand 4,00 − 2,00 + 2,00 − 2,00 = 2,00 = 1,68 + 0,32.
	const erstellung = "2026-06-16T14:30:00Z"
	wantBusinesscases := [][]string{
		{testSerial, erstellung, "3", "Umsatz", "", "0", "1", "6,50", "5,46", "1,04"},
		{testSerial, erstellung, "3", "Pfand", "", "0", "1", "2,00", "1,68", "0,32"},
	}
	if got := tableByFile(t, archive, "businesscases.csv").Records; !reflect.DeepEqual(got, wantBusinesscases) {
		t.Errorf("businesscases.csv records =\n%#v\nwant\n%#v", got, wantBusinesscases)
	}
}

// eroeffnetEvent opens the session with an Anfangsbestand of 100,00 €.
func eroeffnetEvent(t *testing.T, betragCents int) event.Event {
	t.Helper()

	data := kasse.KassensitzungEroeffnetV1Data{
		Datum:        "2026-06-16",
		Bezeichnung:  "Sommerfest",
		BetragCents:  betragCents,
		EroeffnetVon: 7,
	}
	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("marshal eroeffnet data: %v", err)
	}

	return event.Event{
		ID: 10, UserID: 7, UserName: "anna",
		Type:    string(kasse.EventTypeKassensitzungEroeffnetV1),
		Time:    time.Date(2026, 6, 16, 10, 0, 0, 0, time.UTC),
		Subject: kasse.KassensitzungSubject(3), Version: 1, Data: raw,
	}
}

// geldtransitEvent withdraws 50,00 € from the till (e.g. to the safe).
func geldtransitEvent(t *testing.T) event.Event {
	t.Helper()

	data := kasse.GeldtransitGebuchtV1Data{
		GeldtransitID: "77777777-7777-4777-8777-777777777777",
		Richtung:      "entnahme",
		BetragCents:   5000,
		Kommentar:     "Abschöpfung Tresor",
		GebuchtVon:    7,
	}
	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("marshal geldtransit data: %v", err)
	}

	return event.Event{
		ID: 11, UserID: 7, UserName: "anna",
		Type:    string(kasse.EventTypeGeldtransitGebuchtV1),
		Time:    time.Date(2026, 6, 16, 15, 0, 0, 0, time.UTC),
		Subject: kasse.KassensitzungSubject(3), Version: 1, Data: raw,
	}
}

// differenzEvent books a cash shortfall of 1,00 € (Soll − Ist = +100).
func differenzEvent(t *testing.T) event.Event {
	t.Helper()

	data := kasse.DifferenzSollIstGebuchtV1Data{
		BetragCents: 100,
		GebuchtVon:  7,
	}
	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("marshal differenz data: %v", err)
	}

	return event.Event{
		ID: 13, UserID: 7, UserName: "anna",
		Type:    string(kasse.EventTypeDifferenzSollIstGebuchtV1),
		Time:    time.Date(2026, 6, 16, 16, 0, 0, 0, time.UTC),
		Subject: kasse.KassensitzungSubject(3), Version: 1, Data: raw,
	}
}

// TestMapAmtlicheBeispiele rebuilds the official examples 6.1, 6.2 (V_2_3_06) and 7 (V_2_3_07) of
// DSFinV-K 2.4; IDs, times and TSE values are inputs. Not compared: KEINE_UST_ZUORDNUNG (the examples write 0,
// jotti leaves it empty, since the norm only defines its activation), TSE_ID (a row number) and BON_ENDE (one event, one time).
func TestMapAmtlicheBeispiele(t *testing.T) {
	const signatur = "BEYwRAIgMUtgFW9tQh8wkSj5FZ+Z7PJB6vioYDXSJO/vyT08wYkCIFjr9KiYSVeRMl0rju"
	transit := func(id string, richtung string, cents int) any {
		return kasse.GeldtransitGebuchtV1Data{GeldtransitID: id, Richtung: richtung, BetragCents: cents, GebuchtVon: 7}
	}
	tests := []struct {
		name     string
		typ      kasse.EventType
		data     any
		bonID    string
		start    string
		ende     string
		transNr  int
		zaehler  int
		gvTyp    string
		betrag   string
		wantTANR string
		wantSIGZ string
	}{
		{"6.1 Einlage", kasse.EventTypeGeldtransitGebuchtV1, transit("10230", kasse.GeldtransitRichtungEinlage, 25000), "10230", "2018-03-21T06:30:54", "2018-03-21T06:30:55", 13, 13, "Geldtransit", "250,00", "13", "13"},
		{"6.2 Entnahme", kasse.EventTypeGeldtransitGebuchtV1, transit("10315", kasse.GeldtransitRichtungEntnahme, 420000), "10315", "2018-03-21T20:03:02", "2018-03-21T20:03:03", 20, 17, "Geldtransit", "-4200,00", "20", "17"},
		{"7 Fehlbetrag", kasse.EventTypeDifferenzSollIstGebuchtV1, kasse.DifferenzSollIstGebuchtV1Data{BetragCents: 8700, GebuchtVon: 7}, "differenz-soll-ist-1", "2018-03-21T19:45:22", "2018-03-21T19:45:23", 14, 15, "DifferenzSollIst", "-87,00", "14", "15"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ev := pfandEvent(t, 1, tt.typ, kasse.KassensitzungSubject(3), 1, 7, "anna", 0, tt.data)
			start, err := time.Parse(time.RFC3339, tt.start+"Z")
			if err != nil {
				t.Fatal(err)
			}
			ev.Time = start
			archive, err := Map(testSnapshot(), []event.Event{ev}, map[int]tse.EventSignatur{
				1: {ProcessType: "Kassenbeleg-V1", Signatur: testSignatur(t, tt.transNr, tt.zaehler, tt.start+"Z", tt.ende+"Z", signatur)},
			})
			if err != nil {
				t.Fatalf("Map() error = %v", err)
			}
			want := map[string]map[string]string{
				"transactions.csv":     {"BON_ID": tt.bonID, "BON_TYP": "Beleg", "BON_NAME": "", "BON_STORNO": "0", "BON_START": tt.start + "Z", "UMS_BRUTTO": tt.betrag},
				"transactions_vat.csv": {"BON_ID": tt.bonID, "UST_SCHLUESSEL": "5", "BON_BRUTTO": tt.betrag, "BON_NETTO": tt.betrag, "BON_UST": "0,00"},
				"datapayment.csv":      {"BON_ID": tt.bonID, "ZAHLART_TYP": "Bar", "BASISWAEH_BETRAG": tt.betrag},
				"lines.csv":            {"BON_ID": tt.bonID, "GV_TYP": tt.gvTyp, "GV_NAME": ""},
				"lines_vat.csv":        {"BON_ID": tt.bonID, "UST_SCHLUESSEL": "5", "POS_BRUTTO": tt.betrag},
				"transactions_tse.csv": {
					"BON_ID": tt.bonID, "TSE_TANR": tt.wantTANR, "TSE_TA_START": tt.start + ".000Z", "TSE_TA_ENDE": tt.ende + ".000Z",
					"TSE_TA_VORGANGSART": "Kassenbeleg-V1", "TSE_TA_SIGZ": tt.wantSIGZ, "TSE_TA_SIG": signatur, "TSE_TA_FEHLER": "",
				},
			}
			for file, felder := range want {
				table := tableByFile(t, archive, file)
				if len(table.Records) != 1 {
					t.Fatalf("%s: %d rows, want 1", file, len(table.Records))
				}
				for name, wert := range felder {
					if got := field(t, table, 0, name); got != wert {
						t.Errorf("%s %s = %q, want %q", file, name, got, wert)
					}
				}
			}
		})
	}
}

// tagesabschlussEvent closes the session (Z-Bon). As last event it has the highest
// event ID and so becomes the session's last Beleg.
func tagesabschlussEvent(t *testing.T) event.Event {
	t.Helper()

	data := kasse.TagesabschlussErstelltV1Data{
		ZNr:               3,
		ZeitraumVon:       time.Date(2026, 6, 16, 10, 0, 0, 0, time.UTC),
		ZeitraumBis:       time.Date(2026, 6, 16, 18, 0, 0, 0, time.UTC),
		UmsatzGesamtCents: 450,
		GeldtransitCents:  -5000,
		ErstelltVon:       7,
	}
	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("marshal tagesabschluss data: %v", err)
	}

	return event.Event{
		ID: 20, UserID: 7, UserName: "anna",
		Type:    string(kasse.EventTypeTagesabschlussErstelltV1),
		Time:    time.Date(2026, 6, 16, 18, 0, 0, 0, time.UTC),
		Subject: kasse.KassensitzungSubject(3), Version: 1, Data: raw,
	}
}

// Kassenabschlussmodul over a mixed session: Anfangsbestand, cash-neutral order plus
// payment, Direktverkauf, Geldtransit and cash difference. businesscases.csv and
// payment.csv must reconcile with the single Bons, revenue arising only at payment.
func TestMapKassenabschlussGemischteSitzung(t *testing.T) {
	snapshot := testSnapshot()
	snapshot.Tischnamen = map[int]string{42: "Tisch 42"}

	// The Direktverkauf gets its own event ID (the fixture default collides with the
	// order) so the signature map stays unique.
	direktverkauf := direktverkaufEvent(t)
	direktverkauf.ID = 4

	events := []event.Event{
		eroeffnetEvent(t, 10000), // Anfangsbestand 100,00 € (ID 10)
		bestellungEvent(t),       // AVBestellung 4,50 € (beer, 19 %, cash-neutral, ID 1)
		zahlungEvent(t),          // Umsatz 4,50 € (beer, 19 %, ID 2)
		direktverkauf,            // Umsatz 4,50 € (beer, 19 %, ID 4)
		geldtransitEvent(t),      // withdrawal −50,00 € (ID 11)
		differenzEvent(t),        // shortfall −1,00 € (ID 13)
	}

	signaturen := tischablaufSignaturen(t)
	signaturen[10] = tse.EventSignatur{ProcessType: "Kassenbeleg-V1", Signatur: testSignatur(t, 6100, 44, "2026-06-16T10:00:00Z", "2026-06-16T10:00:01Z", "EROEFFNUNGSIG==")}
	signaturen[4] = tse.EventSignatur{ProcessType: "Kassenbeleg-V1", Signatur: testSignatur(t, 5000, 30, "2026-06-16T14:00:00Z", "2026-06-16T14:00:01Z", "DVSIG==")}
	signaturen[11] = tse.EventSignatur{ProcessType: "Kassenbeleg-V1", Signatur: testSignatur(t, 6000, 40, "2026-06-16T15:00:00Z", "2026-06-16T15:00:01Z", "GTSIG==")}
	signaturen[13] = tse.EventSignatur{ProcessType: "Kassenbeleg-V1", Signatur: testSignatur(t, 6002, 42, "2026-06-16T16:00:00Z", "2026-06-16T16:00:01Z", "DIFFSIG==")}

	archive, err := Map(snapshot, events, signaturen)
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}

	const erstellung = "2026-06-16T14:30:00Z"

	wantRecords := map[string][][]string{
		// Per GV type and VAT rate: Umsatz (2 × beer 19 %, payments only) before the
		// non-taxable cash movements (key 5). The cash-neutral AVBestellung adds no row.
		"businesscases.csv": {
			{testSerial, erstellung, "3", "Umsatz", "", "0", "1", "9,00", "7,56", "1,44"},
			{testSerial, erstellung, "3", "Anfangsbestand", "", "0", "5", "100,00", "100,00", "0,00"},
			{testSerial, erstellung, "3", "Geldtransit", "", "0", "5", "-50,00", "-50,00", "0,00"},
			{testSerial, erstellung, "3", "DifferenzSollIst", "", "0", "5", "-1,00", "-1,00", "0,00"},
		},
		// Bar = 100 + 4,50 + 4,50 − 50 − 1 = 58,00; the AVBestellung adds nothing.
		"payment.csv": {
			{testSerial, erstellung, "3", "Bar", "Bar", "58,00"},
		},
		"cash_per_currency.csv": {
			{testSerial, erstellung, "3", "EUR", "58,00"},
		},
	}

	for file, want := range wantRecords {
		table := tableByFile(t, archive, file)
		if !reflect.DeepEqual(table.Records, want) {
			t.Errorf("%s records =\n%#v\nwant\n%#v", file, table.Records, want)
		}
	}

	// Reconcile the day total with the single Bons: the Bonkopf gross sum must equal the
	// aggregates per GV type and per Zahlart (Bonmodul ↔ Kassenabschlussmodul).
	bonkopfSumme := summe(t, archive, "transactions.csv", "UMS_BRUTTO")
	gvSumme := summe(t, archive, "businesscases.csv", "Z_UMS_BRUTTO")
	zahlartSumme := summe(t, archive, "payment.csv", "Z_ZAHLART_BETRAG")
	if bonkopfSumme != gvSumme {
		t.Errorf("Summe Bonkopf (%d) ≠ Summe businesscases (%d)", bonkopfSumme, gvSumme)
	}
	if bonkopfSumme != zahlartSumme {
		t.Errorf("Summe Bonkopf (%d) ≠ Summe payment (%d)", bonkopfSumme, zahlartSumme)
	}

	// All three signed cash movements have their transactions_tse row, including the
	// Anfangsbestand, whose opening event requires a signature (Bareinlage).
	tse := tableByFile(t, archive, "transactions_tse.csv")
	for _, sig := range []string{"EROEFFNUNGSIG==", "GTSIG==", "DIFFSIG=="} {
		if !hatSignatur(tse, sig) {
			t.Errorf("transactions_tse fehlt Signatur %q", sig)
		}
	}

	// No orphans: every transactions_tse row belongs to a Bonkopf and every Bonkopf has
	// exactly one TSE row (all Vorgänge of the session require a signature).
	transactions := tableByFile(t, archive, "transactions.csv")
	bonIDs := map[string]bool{}
	for row := range transactions.Records {
		bonIDs[field(t, transactions, row, "BON_ID")] = true
	}
	for row := range tse.Records {
		if bonID := field(t, tse, row, "BON_ID"); !bonIDs[bonID] {
			t.Errorf("transactions_tse-Zeile ohne Bonkopf: BON_ID %q", bonID)
		}
	}
	if len(tse.Records) != len(transactions.Records) {
		t.Errorf("transactions_tse-Zeilen (%d) ≠ Bonkopf-Vorgänge (%d)", len(tse.Records), len(transactions.Records))
	}
}

// The TSE-signed Tagesabschluss appears as a cash-neutral AVSonstige Bon with its own
// transactions_tse.csv row, leaving aggregates and cash sums unchanged. As last Vorgang
// it becomes Z_ENDE_ID without shifting the other Belege's BON_NR.
func TestMapTagesabschlussSigniertErscheintAlsAVSonstigeBon(t *testing.T) {
	const tagesabschlussBonID = "tagesabschluss-20"

	// The same session with and without closing: the aggregates must be identical.
	ohneAbschluss := []event.Event{
		eroeffnetEvent(t, 10000), // Anfangsbestand 100,00 € (ID 10)
		zahlungEvent(t),          // Umsatz 4,50 € (beer 19 %, ID 2)
		geldtransitEvent(t),      // withdrawal −50,00 € (ID 11)
		differenzEvent(t),        // shortfall −1,00 € (ID 13)
	}
	mitAbschluss := append(append([]event.Event{}, ohneAbschluss...), tagesabschlussEvent(t))

	signaturen := map[int]tse.EventSignatur{
		10: {ProcessType: "Kassenbeleg-V1", Signatur: testSignatur(t, 6100, 44, "2026-06-16T10:00:00Z", "2026-06-16T10:00:01Z", "EROEFFNUNGSIG==")},
		2:  {ProcessType: "Kassenbeleg-V1", Signatur: testSignatur(t, 4711, 12, "2026-06-16T12:00:00Z", "2026-06-16T12:00:01Z", "ZAHLSIG==")},
		11: {ProcessType: "Kassenbeleg-V1", Signatur: testSignatur(t, 6000, 40, "2026-06-16T15:00:00Z", "2026-06-16T15:00:01Z", "GTSIG==")},
		13: {ProcessType: "Kassenbeleg-V1", Signatur: testSignatur(t, 6002, 42, "2026-06-16T16:00:00Z", "2026-06-16T16:00:01Z", "DIFFSIG==")},
		20: {ProcessType: "SonstigerVorgang", Signatur: testSignatur(t, 7777, 88, "2026-06-16T18:00:00Z", "2026-06-16T18:00:02Z", "TAGSIG==")},
	}

	archivOhne, err := Map(testSnapshot(), ohneAbschluss, signaturen)
	if err != nil {
		t.Fatalf("Map(ohne) error = %v", err)
	}
	archivMit, err := Map(testSnapshot(), mitAbschluss, signaturen)
	if err != nil {
		t.Fatalf("Map(mit) error = %v", err)
	}

	// The zero Bon leaves the aggregation files unchanged.
	for _, file := range []string{"businesscases.csv", "payment.csv", "cash_per_currency.csv"} {
		ohne := tableByFile(t, archivOhne, file)
		mit := tableByFile(t, archivMit, file)
		if !reflect.DeepEqual(mit.Records, ohne.Records) {
			t.Errorf("%s durch Tagesabschluss verändert:\n mit  %#v\n ohne %#v", file, mit.Records, ohne.Records)
		}
	}

	// cashpointclosing: cash sums and Z_START_ID unchanged, Z_ENDE_ID points to the
	// closing Bon (last BON_ID of the closing).
	closingOhne := tableByFile(t, archivOhne, "cashpointclosing.csv")
	closingMit := tableByFile(t, archivMit, "cashpointclosing.csv")
	for _, spalte := range []string{"Z_START_ID", "Z_SE_ZAHLUNGEN", "Z_SE_BARZAHLUNGEN"} {
		if got, want := field(t, closingMit, 0, spalte), field(t, closingOhne, 0, spalte); got != want {
			t.Errorf("cashpointclosing %s = %q, want %q (unverändert)", spalte, got, want)
		}
	}
	if got := field(t, closingMit, 0, "Z_ENDE_ID"); got != tagesabschlussBonID {
		t.Errorf("Z_ENDE_ID = %q, want %q", got, tagesabschlussBonID)
	}

	// Exactly one AVSonstige Bon as last Bonkopf, cash-neutral (UMS_BRUTTO 0,00); the
	// other BON_NR stay unshifted against the session without closing.
	transOhne := tableByFile(t, archivOhne, "transactions.csv")
	transMit := tableByFile(t, archivMit, "transactions.csv")
	if len(transMit.Records) != len(transOhne.Records)+1 {
		t.Fatalf("transactions: %d Zeilen, want %d", len(transMit.Records), len(transOhne.Records)+1)
	}
	for i := range transOhne.Records {
		if got, want := field(t, transMit, i, "BON_NR"), field(t, transOhne, i, "BON_NR"); got != want {
			t.Errorf("BON_NR Zeile %d = %q, want %q (verschoben)", i, got, want)
		}
	}
	letzte := len(transMit.Records) - 1
	checks := map[string]string{
		"BON_ID":     tagesabschlussBonID,
		"BON_NR":     "20",
		"BON_TYP":    "AVSonstige",
		"BON_NAME":   "Tagesabschluss",
		"BON_STORNO": "0",
		"UMS_BRUTTO": "0,00",
		"BON_START":  "2026-06-16T18:00:00Z",
		"BON_ENDE":   "2026-06-16T18:00:00Z",
	}
	for name, want := range checks {
		if got := field(t, transMit, letzte, name); got != want {
			t.Errorf("Abschluss-Bon %s = %q, want %q", name, got, want)
		}
	}
	sonstige := 0
	for i := range transMit.Records {
		if field(t, transMit, i, "BON_TYP") == "AVSonstige" {
			sonstige++
		}
	}
	if sonstige != 1 {
		t.Errorf("AVSonstige-Bons = %d, want 1", sonstige)
	}

	// The closing Bon carries its own signed TSE row.
	tseTab := tableByFile(t, archivMit, "transactions_tse.csv")
	row := tseRowByBonID(t, tseTab, tagesabschlussBonID)
	if got := field(t, tseTab, row, "TSE_TA_SIG"); got != "TAGSIG==" {
		t.Errorf("Abschluss TSE_TA_SIG = %q, want TAGSIG==", got)
	}
	if got := field(t, tseTab, row, "TSE_TA_FEHLER"); got != "" {
		t.Errorf("Abschluss TSE_TA_FEHLER = %q, want leer", got)
	}
}

// A signature-required, still unsigned Tagesabschluss gets a TSE_TA_FEHLER row instead
// of going missing: every Bonkopf has exactly one TSE row, the AVSonstige Bon included.
func TestMapTagesabschlussAusfallTraegtFehlerzeile(t *testing.T) {
	const tagesabschlussBonID = "tagesabschluss-20"

	events := []event.Event{
		zahlungEvent(t),        // signed payment (ID 2)
		tagesabschlussEvent(t), // closing without signature (Auftrag pending, ID 20)
	}

	signaturen := map[int]tse.EventSignatur{
		2:  {ProcessType: "Kassenbeleg-V1", Signatur: testSignatur(t, 4711, 12, "2026-06-16T12:00:00Z", "2026-06-16T12:00:01Z", "ZAHLSIG==")},
		20: {ProcessType: "SonstigerVorgang", Status: tse.StatusFehlgeschlagen}, // signature required but failed
	}

	archive, err := Map(testSnapshot(), events, signaturen)
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}

	tse := tableByFile(t, archive, "transactions_tse.csv")
	row := tseRowByBonID(t, tse, tagesabschlussBonID)
	if got := field(t, tse, row, "TSE_TA_FEHLER"); got != tseFehlerAusfall {
		t.Errorf("Abschluss TSE_TA_FEHLER = %q, want %q", got, tseFehlerAusfall)
	}
	if got := field(t, tse, row, "TSE_TA_SIG"); got != "" {
		t.Errorf("Abschluss TSE_TA_SIG = %q, want leer", got)
	}

	// Invariant: every Bonkopf Vorgang has exactly one TSE row.
	transactions := tableByFile(t, archive, "transactions.csv")
	if len(tse.Records) != len(transactions.Records) {
		t.Errorf("transactions_tse-Zeilen (%d) ≠ Bonkopf-Vorgänge (%d)", len(tse.Records), len(transactions.Records))
	}
}

func summe(t *testing.T, tables []Table, file, spalte string) int {
	t.Helper()
	table := tableByFile(t, tables, file)
	total := 0
	for row := range table.Records {
		total += centsAus(t, field(t, table, row, spalte))
	}
	return total
}

// centsAus parses a DSFinV-K decimal amount ("−50,00", comma per the official
// index.xml) back to cents.
func centsAus(t *testing.T, s string) int {
	t.Helper()
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	ganz, frac, ok := strings.Cut(s, ",")
	if !ok {
		t.Fatalf("kein Dezimalbetrag: %q", s)
	}
	euros, err := strconv.Atoi(ganz)
	if err != nil {
		t.Fatalf("ganzer Teil %q: %v", ganz, err)
	}
	cents, err := strconv.Atoi(frac)
	if err != nil {
		t.Fatalf("Nachkommateil %q: %v", frac, err)
	}
	betrag := euros*100 + cents
	if neg {
		return -betrag
	}
	return betrag
}

func hatSignatur(table Table, sig string) bool {
	for row := range table.Records {
		for i, c := range table.Columns {
			if c == "TSE_TA_SIG" && table.Records[row][i] == sig {
				return true
			}
		}
	}
	return false
}

func zahlungAm(t *testing.T, id int, bonID string, ts time.Time) event.Event {
	t.Helper()

	data := kasse.ZahlungKassiertV1Data{
		ZahlungID:          bonID,
		GesamtZahlungCents: 450,
		Positionen: []kasse.PositionEventData{
			{PositionID: "p1", VarianteID: 101, ProduktName: "Bier", VarianteName: "0,5l", Kategorie: "getraenk", Steuersatz: "regel", EinzelpreisCents: 450, Menge: 1},
		},
	}

	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("marshal zahlung data: %v", err)
	}

	return event.Event{
		ID: id, UserID: 7, UserName: "anna",
		Type:    string(kasse.EventTypeZahlungKassiertV1),
		Time:    ts,
		Subject: kasse.TischSessionSubject(3, 42), Version: 1, Data: raw,
	}
}

// TestMapNachsigniertVorgang guards the single read path: an Auftrag confirmed late
// after an outage appears fully in transactions_tse.csv. The Auftrag's signature columns
// are the only source, TSE_TA_VORGANGSART comes from its process_type snapshot.
func TestMapNachsigniertVorgang(t *testing.T) {
	prompt := zahlungAm(t, 1, nachsigniertSignedBonID, time.Date(2026, 6, 16, 12, 0, 0, 0, time.UTC))
	nachsigniert := zahlungAm(t, 2, nachsigniertOutageBonID, time.Date(2026, 6, 16, 13, 0, 0, 0, time.UTC))

	signaturen := map[int]tse.EventSignatur{
		1: {ProcessType: "Kassenbeleg-V1", Signatur: testSignatur(t, 4711, 12, "2026-06-16T12:00:00Z", "2026-06-16T12:00:01Z", "EVENTSIG==")},
		// Late confirmation: logTime well after the event time.
		2: {ProcessType: "Kassenbeleg-V1", Signatur: testSignatur(t, 9100, 99, "2026-06-16T13:00:05Z", "2026-06-16T13:00:06Z", "BACKFILLSIG==")},
	}

	archive, err := Map(testSnapshot(), []event.Event{prompt, nachsigniert}, signaturen)
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}

	const erstellung = "2026-06-16T14:30:00Z"
	want := [][]string{
		{testSerial, erstellung, "3", nachsigniertSignedBonID, "1", "4711", "2026-06-16T12:00:00.000Z", "2026-06-16T12:00:01.000Z", "Kassenbeleg-V1", "12", "EVENTSIG==", "", ""},
		{testSerial, erstellung, "3", nachsigniertOutageBonID, "1", "9100", "2026-06-16T13:00:05.000Z", "2026-06-16T13:00:06.000Z", "Kassenbeleg-V1", "99", "BACKFILLSIG==", "", ""},
	}
	tse := tableByFile(t, archive, "transactions_tse.csv")
	if !reflect.DeepEqual(tse.Records, want) {
		t.Errorf("transactions_tse.csv records =\n%#v\nwant\n%#v", tse.Records, want)
	}
}

// A signature-required Vorgang without signature gets a transactions_tse.csv error row:
// TSE_TA_FEHLER names its Auftrag status and the signature stays empty.
func TestMapAusfallOhneNachsignierungFehlerzeile(t *testing.T) {
	tests := []struct {
		status     string
		fehlertext string
	}{
		{tse.StatusOffen, "Signatur ausstehend"},
		{tse.StatusFehlgeschlagen, "TSE-Ausfall"},
		{tse.StatusTSENichtKonfiguriert, "keine TSE konfiguriert"},
	}
	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			signiert := zahlungAm(t, 1, nachsigniertSignedBonID, time.Date(2026, 6, 16, 12, 0, 0, 0, time.UTC))
			unsigniert := zahlungAm(t, 2, nachsigniertOutageBonID, time.Date(2026, 6, 16, 13, 0, 0, 0, time.UTC))

			signaturen := map[int]tse.EventSignatur{
				1: {ProcessType: "Kassenbeleg-V1", Status: tse.StatusErledigt, Signatur: testSignatur(t, 4711, 12, "2026-06-16T12:00:00Z", "2026-06-16T12:00:01Z", "EVENTSIG==")},
				2: {ProcessType: "Kassenbeleg-V1", Status: tt.status},
			}

			archive, err := Map(testSnapshot(), []event.Event{signiert, unsigniert}, signaturen)
			if err != nil {
				t.Fatalf("Map() error = %v", err)
			}

			const erstellung = "2026-06-16T14:30:00Z"
			want := [][]string{
				{testSerial, erstellung, "3", nachsigniertSignedBonID, "1", "4711", "2026-06-16T12:00:00.000Z", "2026-06-16T12:00:01.000Z", "Kassenbeleg-V1", "12", "EVENTSIG==", "", ""},
				{testSerial, erstellung, "3", nachsigniertOutageBonID, "1", "", "", "", "", "", "", tt.fehlertext, ""},
			}
			tseTabelle := tableByFile(t, archive, "transactions_tse.csv")
			if !reflect.DeepEqual(tseTabelle.Records, want) {
				t.Errorf("transactions_tse.csv records =\n%#v\nwant\n%#v", tseTabelle.Records, want)
			}

			// Every Bonkopf Vorgang has exactly one TSE row (signed or as error row).
			transactions := tableByFile(t, archive, "transactions.csv")
			if len(tseTabelle.Records) != len(transactions.Records) {
				t.Errorf("transactions_tse-Zeilen (%d) ≠ Bonkopf-Vorgänge (%d)", len(tseTabelle.Records), len(transactions.Records))
			}
		})
	}
}

// After a TSS change each signature still names the TSS that made it: tse.csv lists every
// signing TSS with its own key, and the current TSS only when it has Vorgänge left to sign.
func TestMapTSEJeSignierenderTSS(t *testing.T) {
	alt := tse.Stammdaten{Seriennummer: "TSS-ALT", SignaturAlgorithmus: "ecdsa-plain-SHA256", PublicKey: "ALTKEY==", Zertifikat: "ALTCERT", LogTimeFormat: "unixTime"}
	neu := tse.Stammdaten{Seriennummer: "TSS-NEU", SignaturAlgorithmus: "ecdsa-plain-SHA256", PublicKey: "NEUKEY==", Zertifikat: "NEUCERT", LogTimeFormat: "unixTime"}
	signiertVon := func(serial string) tse.EventSignatur {
		sig := testSignatur(t, 4711, 12, "2026-06-16T12:00:00Z", "2026-06-16T12:00:01Z", "SIG==")
		sig.TSESeriennummer = serial
		return tse.EventSignatur{ProcessType: "Kassenbeleg-V1", Status: tse.StatusErledigt, Signatur: sig}
	}
	const erstellung = "2026-06-16T14:30:00Z"
	altZeile := []string{testSerial, erstellung, "3", "1", "TSS-ALT", "ecdsa-plain-SHA256", "unixTime", "UTF-8", "ALTKEY==", "ALTCERT", ""}

	tests := []struct {
		name       string
		zweiteSig  tse.EventSignatur
		wantTSE    [][]string
		wantTSEIDs []string
	}{
		{
			name:       "alte Sitzung nach dem Wechsel",
			zweiteSig:  signiertVon("TSS-ALT"),
			wantTSE:    [][]string{altZeile},
			wantTSEIDs: []string{"1", "1"},
		},
		{
			name:      "beide TSS signierten",
			zweiteSig: signiertVon("TSS-NEU"),
			wantTSE: [][]string{
				altZeile,
				{testSerial, erstellung, "3", "2", "TSS-NEU", "ecdsa-plain-SHA256", "unixTime", "UTF-8", "NEUKEY==", "NEUCERT", ""},
			},
			wantTSEIDs: []string{"1", "2"},
		},
		{
			name:      "unsignierter Vorgang wartet auf die aktuelle TSS",
			zweiteSig: tse.EventSignatur{ProcessType: "Kassenbeleg-V1", Status: tse.StatusOffen},
			wantTSE: [][]string{
				altZeile,
				{testSerial, erstellung, "3", "2", "TSS-NEU", "ecdsa-plain-SHA256", "unixTime", "UTF-8", "NEUKEY==", "NEUCERT", ""},
			},
			wantTSEIDs: []string{"1", "2"},
		},
		{
			name:       "TSS ohne gespeicherte Stammdaten",
			zweiteSig:  signiertVon("TSS-UNBEKANNT"),
			wantTSE:    [][]string{altZeile, {testSerial, erstellung, "3", "2", "TSS-UNBEKANNT", "", "unixTime", "UTF-8", "", "", ""}},
			wantTSEIDs: []string{"1", "2"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			snap := testSnapshot()
			snap.AktuelleTSE = neu
			snap.TSEJeSeriennummer = map[string]tse.Stammdaten{"TSS-ALT": alt, "TSS-NEU": neu}
			events := []event.Event{
				zahlungAm(t, 1, nachsigniertSignedBonID, time.Date(2026, 6, 16, 12, 0, 0, 0, time.UTC)),
				zahlungAm(t, 2, nachsigniertOutageBonID, time.Date(2026, 6, 16, 13, 0, 0, 0, time.UTC)),
			}
			signaturen := map[int]tse.EventSignatur{1: signiertVon("TSS-ALT"), 2: tt.zweiteSig}

			archive, err := Map(snap, events, signaturen)
			if err != nil {
				t.Fatalf("Map() error = %v", err)
			}

			if got := tableByFile(t, archive, "tse.csv").Records; !reflect.DeepEqual(got, tt.wantTSE) {
				t.Errorf("tse.csv records =\n%#v\nwant\n%#v", got, tt.wantTSE)
			}
			transaktionen := tableByFile(t, archive, "transactions_tse.csv")
			var ids []string
			for i := range transaktionen.Records {
				ids = append(ids, field(t, transaktionen, i, "TSE_ID"))
			}
			if !reflect.DeepEqual(ids, tt.wantTSEIDs) {
				t.Errorf("transactions_tse.csv TSE_ID = %v, want %v", ids, tt.wantTSEIDs)
			}
		})
	}
}

// Unsigned Vorgänge of ALL kinds, not just payment and Direktverkauf, get a TSE_TA_FEHLER
// row: an Auftrag without signature is an outage to document (AEAO 1.14).
func TestUnsignierteVorgaengeAllerArtenTragenAusfallzeile(t *testing.T) {
	// The Korrektur gets its own event ID (the fixture default collides with the payment)
	// so the signature map stays unique.
	korrektur := korrekturEvent(t)
	korrektur.ID = 4

	events := []event.Event{
		eroeffnetEvent(t, 10000), // ID 10
		bestellungEvent(t),       // ID 1
		zahlungEvent(t),          // ID 2
		warenruecknahmeEvent(t),  // ID 3
		korrektur,                // ID 4
		geldtransitEvent(t),      // ID 11
		differenzEvent(t),        // ID 13
	}

	// All Aufträge exist (signature required), none is confirmed.
	signaturen := map[int]tse.EventSignatur{
		10: {ProcessType: "Kassenbeleg-V1", Status: tse.StatusFehlgeschlagen},
		1:  {ProcessType: "Bestellung-V1", Status: tse.StatusFehlgeschlagen},
		2:  {ProcessType: "Kassenbeleg-V1", Status: tse.StatusFehlgeschlagen},
		3:  {ProcessType: "Kassenbeleg-V1", Status: tse.StatusFehlgeschlagen},
		4:  {ProcessType: "Bestellung-V1", Status: tse.StatusFehlgeschlagen},
		11: {ProcessType: "Kassenbeleg-V1", Status: tse.StatusFehlgeschlagen},
		13: {ProcessType: "Kassenbeleg-V1", Status: tse.StatusFehlgeschlagen},
	}

	archive, err := Map(testSnapshot(), events, signaturen)
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}

	transactions := tableByFile(t, archive, "transactions.csv")
	tse := tableByFile(t, archive, "transactions_tse.csv")

	// Invariant: every Bonkopf Vorgang has exactly one TSE row.
	if len(tse.Records) != len(transactions.Records) {
		t.Errorf("transactions_tse-Zeilen (%d) ≠ Bonkopf-Vorgänge (%d)", len(tse.Records), len(transactions.Records))
	}

	for i := range tse.Records {
		if got := field(t, tse, i, "TSE_TA_FEHLER"); got != tseFehlerAusfall {
			t.Errorf("Zeile %d (BON_ID %s): TSE_TA_FEHLER = %q, want %q", i, field(t, tse, i, "BON_ID"), got, tseFehlerAusfall)
		}
		if got := field(t, tse, i, "TSE_TA_SIG"); got != "" {
			t.Errorf("Zeile %d: TSE_TA_SIG = %q, want leer", i, got)
		}
	}
}

// The Anfangsbestand carries its opening event's TSE signature in the export.
func TestAnfangsbestandTraegtTSESignatur(t *testing.T) {
	evt := eroeffnetEvent(t, 10000)

	signaturen := map[int]tse.EventSignatur{
		10: {ProcessType: "Kassenbeleg-V1", Signatur: testSignatur(t, 7000, 50, "2026-06-16T10:00:00Z", "2026-06-16T10:00:01Z", "EROEFFNUNGSIG==")},
	}

	archive, err := Map(testSnapshot(), []event.Event{evt}, signaturen)
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}

	tse := tableByFile(t, archive, "transactions_tse.csv")
	if len(tse.Records) != 1 {
		t.Fatalf("expected 1 transactions_tse row, got %d", len(tse.Records))
	}
	if got := field(t, tse, 0, "TSE_TA_SIG"); got != "EROEFFNUNGSIG==" {
		t.Errorf("TSE_TA_SIG = %q, want EROEFFNUNGSIG==", got)
	}
	if got := field(t, tse, 0, "TSE_TA_FEHLER"); got != "" {
		t.Errorf("TSE_TA_FEHLER = %q, want leer", got)
	}
}

func TestErstellungszeitpunkt(t *testing.T) {
	fallback := time.Date(2026, 6, 16, 14, 30, 0, 0, time.UTC)
	abschlussZeit := time.Date(2026, 6, 16, 23, 0, 0, 0, time.UTC)

	abschluss := event.Event{
		ID: 9, Type: string(kasse.EventTypeTagesabschlussErstelltV1),
		Time: abschlussZeit, Subject: kasse.KassensitzungSubject(3), Version: 1,
		Data: json.RawMessage(`{}`),
	}

	// Closed session: the time comes from the Tagesabschluss event.
	if got := Erstellungszeitpunkt([]event.Event{barverkaufEvent(t), abschluss}, fallback); !got.Equal(abschlussZeit) {
		t.Errorf("Erstellungszeitpunkt = %v, want %v (Tagesabschluss)", got, abschlussZeit)
	}

	// Open session without closing: fallback (export time).
	if got := Erstellungszeitpunkt([]event.Event{barverkaufEvent(t)}, fallback); !got.Equal(fallback) {
		t.Errorf("Erstellungszeitpunkt = %v, want %v (fallback)", got, fallback)
	}
}

func TestMapErzeugtAlle20AmtlichenTabellen(t *testing.T) {
	archive, err := Map(testSnapshot(), []event.Event{barverkaufEvent(t)}, barverkaufSignaturen(t))
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}

	// Order and scope of the official index.xml; unfilled tables (slaves, pa,
	// itemamounts, subitems) are included header-only.
	want := []string{
		"cashpointclosing.csv", "location.csv", "cashregister.csv", "slaves.csv", "pa.csv",
		"tse.csv", "vat.csv", "businesscases.csv", "payment.csv", "cash_per_currency.csv",
		"transactions.csv", "datapayment.csv", "lines.csv", "itemamounts.csv", "subitems.csv",
		"transactions_tse.csv", "transactions_vat.csv", "lines_vat.csv", "allocation_groups.csv", "references.csv",
	}

	var got []string
	for _, tbl := range archive {
		got = append(got, tbl.File)
		if (tbl.File == "slaves.csv" || tbl.File == "pa.csv" || tbl.File == "itemamounts.csv" || tbl.File == "subitems.csv") && len(tbl.Records) != 0 {
			t.Errorf("%s muss Header-only sein, hat %d Zeilen", tbl.File, len(tbl.Records))
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("tables = %v, want %v", got, want)
	}
}

func TestMapEmptySessionIsError(t *testing.T) {
	// A session with only the opening event has no Beleg.
	eroeffnet := event.Event{
		ID: 1, UserID: 7, UserName: "anna",
		Type: string(kasse.EventTypeKassensitzungEroeffnetV1),
		Time: time.Now().UTC(), Subject: kasse.KassensitzungSubject(3), Version: 1,
		Data: json.RawMessage(`{}`),
	}

	_, err := Map(testSnapshot(), []event.Event{eroeffnet}, nil)
	if !errors.Is(err, ErrKeineVorgaenge) {
		t.Errorf("Map() error = %v, want ErrKeineVorgaenge", err)
	}
}

// KASSE_SW_VERSION comes from the snapshot, not a constant.
func TestBuildCashregisterVersionAusSnapshot(t *testing.T) {
	const wantVersion = "1.2.3-test"
	snap := testSnapshot()
	snap.SoftwareVersion = wantVersion

	archive, err := Map(snap, []event.Event{barverkaufEvent(t)}, barverkaufSignaturen(t))
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}
	cr := tableByFile(t, archive, "cashregister.csv")
	if got := field(t, cr, 0, "KASSE_SW_VERSION"); got != wantVersion {
		t.Errorf("KASSE_SW_VERSION = %q, want %q", got, wantVersion)
	}
}

func tableByFile(t *testing.T, tables []Table, file string) Table {
	t.Helper()
	for _, tbl := range tables {
		if tbl.File == file {
			return tbl
		}
	}
	t.Fatalf("table %q not in archive", file)
	return Table{}
}

func field(t *testing.T, table Table, row int, name string) string {
	t.Helper()
	for i, c := range table.Columns {
		if c == name {
			return table.Records[row][i]
		}
	}
	t.Fatalf("column %q not found in %s", name, table.File)
	return ""
}

func tseRowByBonID(t *testing.T, table Table, bonID string) int {
	t.Helper()
	for row := range table.Records {
		if field(t, table, row, "BON_ID") == bonID {
			return row
		}
	}
	t.Fatalf("keine transactions_tse-Zeile für BON_ID %q", bonID)
	return -1
}

// Betreiber columns are TEXT, so a stored value may exceed the official MaxLength. The
// mapper truncates rune-safe, checked with a 70-character umlaut name (NAME/LOC_NAME: 60).
func TestMapKuerztZuLangeBetreiberStammdaten(t *testing.T) {
	snapshot := testSnapshot()
	snapshot.Betreiber.Vereinsname = strings.Repeat("ä", 70)
	snapshot.Betreiber.Ort = strings.Repeat("ö", 65)

	archive, err := Map(snapshot, []event.Event{barverkaufEvent(t)}, barverkaufSignaturen(t))
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}

	closing := tableByFile(t, archive, "cashpointclosing.csv")
	location := tableByFile(t, archive, "location.csv")
	wantName := strings.Repeat("ä", 60)
	wantOrt := strings.Repeat("ö", 62)

	for _, fall := range []struct {
		table  Table
		spalte string
		want   string
	}{
		{table: closing, spalte: "NAME", want: wantName},
		{table: closing, spalte: "ORT", want: wantOrt},
		{table: location, spalte: "LOC_NAME", want: wantName},
		{table: location, spalte: "LOC_ORT", want: wantOrt},
	} {
		got := field(t, fall.table, 0, fall.spalte)
		if got != fall.want {
			t.Errorf("%s %s hat %d Zeichen (%q), erwartet %d", fall.table.File, fall.spalte, len([]rune(got)), got, len([]rune(fall.want)))
		}
	}
}
