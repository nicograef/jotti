//go:build integration

package tse_live

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nicograef/jotti/backend/domain/event"
	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/domain/tse"
	"github.com/nicograef/jotti/backend/repository/kassenjournal_repo"
	"github.com/nicograef/jotti/backend/repository/tisch_repo"
	"github.com/nicograef/jotti/backend/repository/tse_repo"
)

// gegenprobeFrist stays below the five minutes of fiskaly's token. Processing a closing takes about one.
const gegenprobeFrist = 4 * time.Minute

// The mapping below reads the events on its own and shares no code with api/fiskal/dsfinvk: otherwise the
// comparison would hold jotti's export against itself.

// ereignisDaten is the union of the event fields the closing needs.
type ereignisDaten struct {
	BestellungID      string                      `json:"bestellungId"`
	ZahlungID         string                      `json:"zahlungId"`
	StornierungID     string                      `json:"stornierungId"`
	KorrekturID       string                      `json:"korrekturId"`
	UmbuchungID       string                      `json:"umbuchungId"`
	VerkaufID         string                      `json:"verkaufId"`
	RueckgabeID       string                      `json:"rueckgabeId"`
	GeldtransitID     string                      `json:"geldtransitId"`
	QuellTischID      int                         `json:"quellTischId"`
	TischID           int                         `json:"tischId"`
	Richtung          string                      `json:"richtung"`
	BetragCents       int                         `json:"betragCents"`
	Bezeichnung       string                      `json:"bezeichnung"`
	Kommentar         string                      `json:"kommentar"`
	BenutzerKommentar string                      `json:"benutzerKommentar"`
	Positionen        []kasse.PositionV2EventData `json:"positionen"`
}

// gegenBon is one transaction of the closing; amounts carry their sign.
type gegenBon struct {
	id         string
	typ        string
	name       string
	ursprung   string // the Beleg a Storno takes back
	aufhebung  bool
	notiz      string
	tischID    int
	event      event.Event
	gvTyp      string
	vorzeichen int // -1 for a Beleg that takes back
	zeilen     []gegenZeile
	umsatzlos  bool // AVBestellung and AVSonstige: signed, but without revenue
	txID       string
}

type gegenZeile struct {
	gvTyp      string
	text       string
	nummer     string
	gruppe     string
	menge      int
	preis      int
	schluessel int
}

func (z gegenZeile) brutto() int { return z.menge * z.preis }

// ust is the VAT share of the gross amount, rounded half away from zero.
func (z gegenZeile) ust() int {
	prozent := map[int]int{1: 19, 5: 0}[z.schluessel]
	betrag := (2*max(z.brutto(), -z.brutto())*prozent + 100 + prozent) / (2 * (100 + prozent))
	if z.brutto() < 0 {
		return -betrag
	}
	return betrag
}

// gegenprobe submits the Kassensitzung to fiskaly's own DSFinV-K exporter and compares both exports.
func gegenprobe(t *testing.T, u *liveTestUmgebung, credentials tse.Credentials, ksNr int, archiv []byte) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), gegenprobeFrist)
	defer cancel()
	client, err := tse_repo.NewFiskalyDSFinVKClient(ctx, tse.SetupCredentials{ApiKey: credentials.ApiKey, ApiSecret: credentials.ApiSecret})
	if err != nil {
		t.Fatalf("NewFiskalyDSFinVKClient: %v", err)
	}
	if err := client.MeldeKasseAn(ctx, credentials.ClientID, credentials.TssID); err != nil {
		t.Fatalf("MeldeKasseAn: %v", err)
	}
	beginn := time.Now()
	bericht, err := client.ReicheAbschlussEin(ctx, baueAbschluss(t, u, credentials.ClientID, ksNr))
	if err != nil {
		t.Fatalf("ReicheAbschlussEin: %v", err)
	}
	for _, m := range bericht {
		if m.IstWarnung() {
			t.Errorf("fiskaly warnt: %s: %s", m.Code, m.Message)
		}
	}
	gegen, err := client.LadeExport(ctx, credentials.ClientID, beginn.Add(-time.Hour), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("LadeExport: %v", err)
	}
	legeAb(t, "gegenprobe.zip", gegen)
	var seriennummer string
	if err := u.db.QueryRow("SELECT seriennummer FROM kassenidentitaet").Scan(&seriennummer); err != nil {
		t.Fatalf("Seriennummer der Kasse: %v", err)
	}
	vergleicheExporte(t, archiv, gegen, seriennummer, credentials.ClientID)
}

func baueAbschluss(t *testing.T, u *liveTestUmgebung, clientID string, ksNr int) map[string]any {
	t.Helper()
	ctx := context.Background()
	events, _, err := kassenjournal_repo.NewRepository(u.db).ReadEventsByKassensitzung(ctx, ksNr)
	if err != nil {
		t.Fatalf("Events der Kassensitzung %d: %v", ksNr, err)
	}
	tische, err := tisch_repo.NewRepository(u.db).GetAlleTischNamen(ctx)
	if err != nil {
		t.Fatalf("Tischnamen: %v", err)
	}

	bons := baueBons(t, u, events)
	transaktionen := make([]map[string]any, len(bons))
	summen := map[string]map[int][2]int{} // GV_TYP → UST_SCHLUESSEL → gross, VAT
	bar := 0
	for i := range bons {
		b := &bons[i]
		transaktionen[i] = b.alsTransaktion(tische, bons)
		if b.umsatzlos {
			continue
		}
		for _, z := range b.zeilen {
			if summen[z.gvTyp] == nil {
				summen[z.gvTyp] = map[int][2]int{}
			}
			s := summen[z.gvTyp][z.schluessel]
			summen[z.gvTyp][z.schluessel] = [2]int{s[0] + z.brutto(), s[1] + z.ust()}
			bar += z.brutto()
		}
	}
	var geschaeftsvorfaelle []map[string]any
	for _, gvTyp := range slices.Sorted(maps.Keys(summen)) {
		geschaeftsvorfaelle = append(geschaeftsvorfaelle, map[string]any{"type": gvTyp, "amounts_per_vat_id": ustBetraege(summen[gvTyp])})
	}

	abschluss := events[len(events)-1]
	if abschluss.Type != string(kasse.EventTypeTagesabschlussErstelltV1) {
		t.Fatalf("letztes Event ist %s, erwartet den Tagesabschluss", abschluss.Type)
	}
	return map[string]any{
		"client_id":                    clientID,
		"cash_point_closing_export_id": ksNr,
		"metadata":                     map[string]string{"jotti": "testlauf"},
		"head": map[string]any{
			"export_creation_date":        abschluss.Time.Unix(),
			"first_transaction_export_id": bons[0].id,
			"last_transaction_export_id":  bons[len(bons)-1].id,
		},
		"cash_statement": map[string]any{
			"business_cases": geschaeftsvorfaelle,
			"payment": map[string]any{
				"full_amount":              betrag(bar),
				"cash_amount":              betrag(bar),
				"cash_amounts_by_currency": []any{map[string]any{"currency_code": "EUR", "amount": betrag(bar)}},
				"payment_types":            []any{barzahlung(bar)},
			},
		},
		"transactions": transaktionen,
	}
}

func barzahlung(cents int) map[string]any {
	return map[string]any{"type": "Bar", "name": "Bar", "currency_code": "EUR", "amount": betrag(cents)}
}

func ustBetraege(jeSchluessel map[int][2]int) []map[string]any {
	var betraege []map[string]any
	for _, schluessel := range slices.Sorted(maps.Keys(jeSchluessel)) {
		brutto, ust := jeSchluessel[schluessel][0], jeSchluessel[schluessel][1]
		betraege = append(betraege, map[string]any{
			"vat_definition_export_id": schluessel,
			"incl_vat":                 betrag(brutto),
			"excl_vat":                 betrag(brutto - ust),
			"vat":                      betrag(ust),
		})
	}
	return betraege
}

func (b *gegenBon) alsTransaktion(tische map[int]string, bons []gegenBon) map[string]any {
	kopf := map[string]any{
		"type":                  b.typ,
		"storno":                b.aufhebung,
		"number":                b.event.ID,
		"timestamp_start":       b.event.Time.Unix(),
		"timestamp_end":         b.event.Time.Unix(),
		"user":                  map[string]any{"user_export_id": fmt.Sprint(b.event.UserID), "name": b.event.UserName},
		"tx_id":                 b.txID,
		"transaction_export_id": b.id,
	}
	if b.name != "" {
		kopf["name"] = b.name
	}
	if b.tischID != 0 {
		kopf["allocation_groups"] = []string{tische[b.tischID]}
	}
	for i := range bons {
		if bons[i].id == b.ursprung {
			kopf["references"] = []any{map[string]string{"type": "InterneTransaktion", "tx_id": bons[i].txID}}
		}
	}

	brutto := 0
	jeSchluessel := map[int][2]int{}
	zeilen := make([]map[string]any, len(b.zeilen))
	for i, z := range b.zeilen {
		brutto += z.brutto()
		s := jeSchluessel[z.schluessel]
		jeSchluessel[z.schluessel] = [2]int{s[0] + z.brutto(), s[1] + z.ust()}
		artikel := map[string]any{"number": z.nummer, "quantity": z.menge, "price_per_unit": betrag(z.preis)}
		if z.gruppe != "" {
			artikel["group_id"], artikel["group_name"] = z.gruppe, z.gruppe
		}
		zeilen[i] = map[string]any{
			"lineitem_export_id": fmt.Sprint(i + 1),
			"storno":             false,
			"text":               z.text,
			"item":               artikel,
			"business_case": map[string]any{
				"type":               z.gvTyp,
				"amounts_per_vat_id": ustBetraege(map[int][2]int{z.schluessel: {z.brutto(), z.ust()}}),
			},
		}
	}
	daten := map[string]any{"full_amount_incl_vat": betrag(0), "lines": zeilen}
	if !b.umsatzlos {
		daten["full_amount_incl_vat"] = betrag(brutto)
		daten["payment_types"] = []any{barzahlung(brutto)}
		daten["amounts_per_vat_id"] = ustBetraege(jeSchluessel)
	}
	if b.notiz != "" {
		daten["notes"] = b.notiz
	}
	return map[string]any{"head": kopf, "data": daten, "security": map[string]string{"tss_tx_id": b.txID}}
}

func baueBons(t *testing.T, u *liveTestUmgebung, events []event.Event) []gegenBon {
	t.Helper()
	var bons []gegenBon
	mengen := map[string]map[string]int{} // Beleg → PositionID → quantity
	pfand := map[string]bool{}            // PositionID sold as Pfand
	for _, ev := range events {
		if ev.Type == string(kasse.EventTypeKassensturzDurchgefuehrtV1) {
			continue // counts the cash, moves none
		}
		var d ereignisDaten
		if err := json.Unmarshal(ev.Data, &d); err != nil {
			t.Fatalf("Event %d lesen: %v", ev.ID, err)
		}
		b := gegenBon{typ: "Beleg", gvTyp: "Umsatz", vorzeichen: 1, notiz: d.Kommentar, tischID: d.TischID, event: ev}
		if tischID, err := kasse.ParseTischIDFromSubject(ev.Subject); err == nil {
			b.tischID = tischID
		}
		if !b.ordneZu(d) {
			t.Fatalf("Event-Typ %s hat keine Abbildung für die Gegenprobe", ev.Type)
		}

		mengen[b.id] = map[string]int{}
		for _, p := range d.Positionen {
			if p.Steuersatz != "regel" {
				t.Fatalf("Steuersatz %q hat keine Abbildung für die Gegenprobe", p.Steuersatz)
			}
			mengen[b.id][p.PositionID] += p.Menge
			pfand[p.PositionID] = pfand[p.PositionID] || p.Pfand
			b.zeilen = append(b.zeilen, b.zeile(p, pfand[p.PositionID]))
		}
		b.aufhebung = b.ursprung != "" && maps.Equal(mengen[b.id], mengen[b.ursprung])
		if err := u.db.QueryRow("SELECT tx_id FROM tse_signaturauftraege WHERE event_id = $1", ev.ID).Scan(&b.txID); err != nil {
			t.Fatalf("tx_id zu Event %d: %v", ev.ID, err)
		}
		bons = append(bons, b)
	}
	return bons
}

// ordneZu sets what the event type decides; false means the type has no mapping.
func (b *gegenBon) ordneZu(d ereignisDaten) bool { //nolint:cyclop // flat switch over the event types
	switch kasse.EventType(b.event.Type) {
	case kasse.EventTypeKassensitzungEroeffnetV1:
		b.id, b.notiz = fmt.Sprintf("anfangsbestand-%d", b.event.ID), d.Bezeichnung
		b.zeilen = geldzeile("Anfangsbestand", d.BetragCents)
	case kasse.EventTypeGeldtransitGebuchtV1:
		b.id = d.GeldtransitID
		if d.Richtung == "entnahme" {
			d.BetragCents = -d.BetragCents
		}
		b.zeilen = geldzeile("Geldtransit", d.BetragCents)
	case kasse.EventTypeDifferenzSollIstGebuchtV1:
		b.id = fmt.Sprintf("differenz-soll-ist-%d", b.event.ID)
		b.zeilen = geldzeile("DifferenzSollIst", -d.BetragCents) // Soll minus Ist: a shortfall is positive
	case kasse.EventTypeTagesabschlussErstelltV1:
		b.id, b.typ, b.name, b.umsatzlos = fmt.Sprintf("tagesabschluss-%d", b.event.ID), "AVSonstige", "Tagesabschluss", true
	case kasse.EventTypeBestellungAufgenommenV1:
		b.id, b.typ, b.umsatzlos = d.BestellungID, "AVBestellung", true
	case kasse.EventTypeBestellungKorrigiertV1:
		b.id, b.typ, b.umsatzlos, b.vorzeichen = d.KorrekturID, "AVBestellung", true, -1
	case kasse.EventTypeBestellungUmgebuchtV1:
		b.id, b.typ, b.umsatzlos = fmt.Sprintf("umbuchung-%d", b.event.ID), "AVBestellung", true
		if b.tischID == d.QuellTischID {
			b.id, b.vorzeichen = d.UmbuchungID, -1
		}
		if d.BenutzerKommentar != "" {
			b.notiz += "; " + d.BenutzerKommentar
		}
	case kasse.EventTypeZahlungKassiertV2:
		b.id = d.ZahlungID
	case kasse.EventTypeDirektverkaufGetaetigtV2:
		b.id = d.VerkaufID
	case kasse.EventTypePfandZurueckgegebenV1:
		b.id, b.gvTyp, b.vorzeichen = d.RueckgabeID, "PfandRueckzahlung", -1
	case kasse.EventTypeStornierungErteiltV1:
		b.id, b.ursprung, b.vorzeichen = d.StornierungID, d.ZahlungID, -1
	case kasse.EventTypeDirektverkaufStorniertV1:
		b.id, b.ursprung, b.vorzeichen = d.StornierungID, d.VerkaufID, -1
	case kasse.EventTypePfandrueckgabeStorniertV1:
		b.id, b.ursprung, b.gvTyp = d.StornierungID, d.RueckgabeID, "PfandRueckzahlung"
	case kasse.EventTypeZahlungKassiertV1, kasse.EventTypeDirektverkaufGetaetigtV1, kasse.EventTypeKassensturzDurchgefuehrtV1:
		return false // no longer written, or no Beleg
	default:
		return false
	}
	return true
}

func (b *gegenBon) zeile(p kasse.PositionV2EventData, pfand bool) gegenZeile {
	z := gegenZeile{
		gvTyp: b.gvTyp, text: p.ProduktName + " " + p.VarianteName, nummer: fmt.Sprint(p.VarianteID), gruppe: p.Kategorie,
		menge: b.vorzeichen * p.Menge, preis: p.EinzelpreisCents, schluessel: 1,
	}
	if pfand && b.gvTyp == "Umsatz" && !b.umsatzlos {
		z.gvTyp = "Pfand"
	}
	return z
}

// geldzeile is the one line of a cash movement; its quantity carries the sign.
func geldzeile(gvTyp string, cents int) []gegenZeile {
	z := gegenZeile{gvTyp: gvTyp, text: gvTyp, nummer: gvTyp, menge: 1, preis: cents, schluessel: 5}
	if cents < 0 {
		z.menge, z.preis = -1, -cents
	}
	return []gegenZeile{z}
}

// TestAbweichungen pins the comparison itself, without fiskaly: a rule that accepts too much passes every live run.
func TestAbweichungen(t *testing.T) {
	kennungen := exportKennungen{seriennummer: "kasse-1", clientID: "client-1", bonTypen: map[string]string{"bestellung": "AVBestellung", "zahlung": "Beleg"}}
	zeile := func(paare ...string) map[string]string {
		z := map[string]string{}
		for paar := range slices.Chunk(paare, 2) {
			z[paar[0]] = paar[1]
		}
		return z
	}
	for _, tc := range []struct {
		name           string
		jotti, fiskaly map[string]string
		want           string
	}{
		{"euro", zeile("UMS_BRUTTO", "5,00"), zeile("UMS_BRUTTO", "5.00000"), ""},
		{"negativ", zeile("STK_BR", "-1,37"), zeile("STK_BR", "-1.37"), ""},
		{"cent statt euro", zeile("UMS_BRUTTO", "500"), zeile("UMS_BRUTTO", "5.00000"), "UMS_BRUTTO"},
		{"cent statt euro bei fiskaly", zeile("UMS_BRUTTO", "5,00"), zeile("UMS_BRUTTO", "500"), "UMS_BRUTTO"},
		{"bruchteil eines cents", zeile("Z_UST", "0,56"), zeile("Z_UST", "0.56100"), "Z_UST"},
		{"spalte fehlt", zeile(), zeile("Z_UST", "0.56"), "Z_UST"},
		{"kasse", zeile("Z_KASSE_ID", "kasse-1"), zeile("Z_KASSE_ID", "client-1"), ""},
		{"fremde kasse", zeile("Z_KASSE_ID", "kasse-2"), zeile("Z_KASSE_ID", "client-1"), "Z_KASSE_ID"},
		{"fremder client", zeile("Z_KASSE_ID", "kasse-1"), zeile("Z_KASSE_ID", "client-2"), "Z_KASSE_ID"},
		{"fremdwaehrung leer", zeile("ZAHLWAEH_BETRAG", "3,50", "BASISWAEH_BETRAG", "3,50"), zeile("ZAHLWAEH_BETRAG", "", "BASISWAEH_BETRAG", "3.50"), ""},
		{"fremdwaehrung falsch", zeile("ZAHLWAEH_BETRAG", "3,51", "BASISWAEH_BETRAG", "3,50"), zeile("ZAHLWAEH_BETRAG", "", "BASISWAEH_BETRAG", "3.50"), "ZAHLWAEH_BETRAG"},
		{"bestellung ohne gv-typ", zeile("BON_ID", "bestellung", "GV_TYP", ""), zeile("BON_ID", "bestellung", "GV_TYP", "Umsatz"), ""},
		{"zahlung ohne gv-typ", zeile("BON_ID", "zahlung", "GV_TYP", ""), zeile("BON_ID", "zahlung", "GV_TYP", "Umsatz"), "GV_TYP"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := strings.Join(abweichungen(tc.jotti, tc.fiskaly, kennungen), " "); got != tc.want {
				t.Errorf("abweichungen = %q, want %q", got, tc.want)
			}
		})
	}
}

// betrag renders cents as the decimal number the API expects.
func betrag(cents int) json.Number {
	vorzeichen := ""
	if cents < 0 {
		vorzeichen, cents = "-", -cents
	}
	return json.Number(fmt.Sprintf("%s%d.%02d", vorzeichen, cents/100, cents%100))
}

// vergleichsTabellen maps each compared table to the columns that identify a row.
var vergleichsTabellen = map[string][]string{
	"transactions.csv":     {"BON_ID"},
	"transactions_vat.csv": {"BON_ID", "UST_SCHLUESSEL"},
	"datapayment.csv":      {"BON_ID", "ZAHLART_TYP"},
	"lines.csv":            {"BON_ID", "POS_ZEILE"},
	"businesscases.csv":    {"GV_TYP", "UST_SCHLUESSEL"},
	"payment.csv":          {"ZAHLART_TYP"},
}

func vergleicheExporte(t *testing.T, archiv, gegen []byte, seriennummer, clientID string) {
	t.Helper()
	kennungen := exportKennungen{seriennummer: seriennummer, clientID: clientID, bonTypen: map[string]string{}}
	for _, zeile := range csvZeilen(t, archiv, "transactions.csv") {
		kennungen.bonTypen[zeile["BON_ID"]] = zeile["BON_TYP"]
	}
	for _, datei := range slices.Sorted(maps.Keys(vergleichsTabellen)) {
		jotti := zeilenJeSchluessel(t, archiv, datei)
		fiskaly := zeilenJeSchluessel(t, gegen, datei)
		if len(jotti) == 0 {
			t.Errorf("%s: jotti exportiert keine Zeile", datei)
		}
		for schluessel, zeile := range jotti {
			andere, ok := fiskaly[schluessel]
			if !ok {
				t.Errorf("%s %s: fehlt bei fiskaly", datei, schluessel)
				continue
			}
			for _, spalte := range abweichungen(zeile, andere, kennungen) {
				t.Errorf("%s %s: %s ist bei jotti %q, bei fiskaly %q", datei, schluessel, spalte, zeile[spalte], andere[spalte])
			}
		}
		for schluessel := range fiskaly {
			if _, ok := jotti[schluessel]; !ok {
				t.Errorf("%s %s: fehlt bei jotti", datei, schluessel)
			}
		}
	}
}

// exportKennungen is what a row's exceptions depend on besides the row.
type exportKennungen struct {
	seriennummer string            // Z_KASSE_ID at jotti
	clientID     string            // Z_KASSE_ID at fiskaly
	bonTypen     map[string]string // BON_ID → BON_TYP
}

func abweichungen(jotti, fiskaly map[string]string, kennungen exportKennungen) []string {
	spalten := maps.Clone(jotti)
	maps.Copy(spalten, fiskaly)
	return slices.DeleteFunc(slices.Sorted(maps.Keys(spalten)), func(spalte string) bool {
		return zahlOderText(jotti[spalte]) == zahlOderText(fiskaly[spalte]) || istBegruendet(spalte, jotti, fiskaly, kennungen)
	})
}

// istBegruendet names the differences that follow from fiskaly's API and not from the data.
func istBegruendet(spalte string, jotti, fiskaly map[string]string, kennungen exportKennungen) bool {
	switch spalte {
	case "Z_KASSE_ID": // jotti uses the serial number of the Kasse, fiskaly the client ID
		return jotti[spalte] == kennungen.seriennummer && fiskaly[spalte] == kennungen.clientID
	case "ZAHLWAEH_BETRAG": // fiskaly fills it for a foreign currency only
		return fiskaly[spalte] == "" && jotti[spalte] == jotti["BASISWAEH_BETRAG"]
	case "INHAUS": // fiskaly's default; jotti does not record it
		return jotti[spalte] == "" && fiskaly[spalte] == "1"
	case "ART_NR": // the API requires one, a cash movement has none
		return jotti[spalte] == "" && fiskaly[spalte] == fiskaly["GV_TYP"]
	case "GV_TYP": // the API requires one, an order has none
		return jotti[spalte] == "" && kennungen.bonTypen[jotti["BON_ID"]] == "AVBestellung"
	}
	return false
}

func zeilenJeSchluessel(t *testing.T, archiv []byte, datei string) map[string]map[string]string {
	t.Helper()
	zeilen := map[string]map[string]string{}
	for _, zeile := range csvZeilen(t, archiv, datei) {
		var teile []string
		for _, spalte := range vergleichsTabellen[datei] {
			teile = append(teile, zeile[spalte])
		}
		schluessel := strings.Join(teile, " / ")
		if _, doppelt := zeilen[schluessel]; doppelt {
			t.Errorf("%s: %s steht zweimal im Export", datei, schluessel)
		}
		zeilen[schluessel] = zeile
	}
	return zeilen
}

var dezimalzahl = regexp.MustCompile(`^(-?\d+)[.,](\d{2})(\d*)$`)

// zahlOderText gives a decimal number one form: fiskaly writes a point and up to five decimals. The
// separator stays, so 500 never equals 5,00, and digits below a cent stay unless they are zero.
func zahlOderText(feld string) string {
	teile := dezimalzahl.FindStringSubmatch(feld)
	if teile == nil {
		return feld
	}
	return teile[1] + "." + teile[2] + strings.TrimRight(teile[3], "0")
}
