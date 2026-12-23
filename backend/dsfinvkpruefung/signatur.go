package dsfinvkpruefung

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/asn1"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"
)

const regelSignatur = "tse-signatur"

const (
	processTypKassenbeleg = "Kassenbeleg-V1"
	processTypBestellung  = "Bestellung-V1"
	processTypSonstiger   = "SonstigerVorgang"
)

// SignaturErgebnis is the result over one archive. NichtPruefbar counts signatures whose
// processData the export does not hold, OhneSignatur the Vorgänge that carry none; neither counts as valid.
type SignaturErgebnis struct {
	Gueltig       int
	NichtPruefbar int
	OhneSignatur  int
	Befunde       []Befund
}

// vorgang holds what a TSE signs on FinishTransaction, plus signature and key.
type vorgang struct {
	client      string
	processType string
	processData string
	transaktion int64
	zaehler     int64
	ende        time.Time
	algorithmus string
	zeitformat  string
	signatur    string // Base64
	schluessel  string // Base64
}

// PruefeSignaturQR verifies the signature of a receipt's QR text (DSFinV-K Anhang I).
func PruefeSignaturQR(text string) error {
	const vorne, hinten = 3, 8
	felder := strings.Split(text, ";")
	if len(felder) < vorne+1+hinten {
		return fmt.Errorf("QR-Text hat %d Felder, erwartet mindestens %d", len(felder), vorne+1+hinten)
	}
	if felder[0] != "V0" {
		return fmt.Errorf("QR-Version %q, erwartet \"V0\"", felder[0])
	}
	// processData may contain ';' itself (Bestellung-V1), so the fields after it count from the right.
	ende := len(felder) - hinten
	rest := felder[ende:]
	v := vorgang{
		client:      felder[1],
		processType: felder[2],
		processData: strings.Join(felder[vorne:ende], ";"),
		algorithmus: rest[4],
		zeitformat:  rest[5],
		signatur:    rest[6],
		schluessel:  rest[7],
	}
	if err := v.setzeZahlen(rest[0], rest[1], rest[3]); err != nil {
		return err
	}
	return v.pruefe()
}

// PruefeSignaturen verifies every signed row of transactions_tse.csv from the archive alone:
// it rebuilds processData from the other tables. An error means the ZIP itself is unreadable.
func PruefeSignaturen(archiv []byte) (SignaturErgebnis, error) {
	zr, err := zip.NewReader(bytes.NewReader(archiv), int64(len(archiv)))
	if err != nil {
		return SignaturErgebnis{}, fmt.Errorf("zip nicht lesbar: %w", err)
	}
	dateien, err := dateiInhalte(zr)
	if err != nil {
		return SignaturErgebnis{}, err
	}
	tabellen, _ := pruefeIndexXML(dateien[indexDatei])
	daten := ladeTabellendaten(dateien, tabellen)

	var ergebnis SignaturErgebnis
	for _, name := range []string{"transactions.csv", "transactions_tse.csv"} {
		if _, ok := daten[name]; !ok {
			ergebnis.melde(name, "Tabelle fehlt oder ist nicht lesbar, die Signaturen sind nicht prüfbar")
		}
	}
	if len(ergebnis.Befunde) > 0 {
		return ergebnis, nil
	}

	bons := daten["transactions.csv"]
	bonTypen := map[string]string{}
	for _, zeile := range bons.zeilen {
		bonTypen[bons.wert(zeile, "BON_ID")] = bons.wert(zeile, "BON_TYP")
	}

	vorgaenge := daten["transactions_tse.csv"]
	mitZeile := map[string]bool{}
	nummern := map[string]string{}
	for _, zeile := range vorgaenge.zeilen {
		bonID := vorgaenge.wert(zeile, "BON_ID")
		mitZeile[bonID] = true
		if vorgaenge.wert(zeile, "TSE_TA_SIG") == "" {
			ergebnis.OhneSignatur++
			if vorgaenge.wert(zeile, "TSE_TA_FEHLER") == "" {
				ergebnis.melde("transactions_tse.csv", fmt.Sprintf("Bon %q: weder Signatur noch TSE_TA_FEHLER", bonID))
			}
			continue
		}
		ergebnis.pruefeEindeutig(vorgaenge, zeile, bonID, nummern)
		ergebnis.pruefeZeile(daten, zeile, bonID, bonTypen[bonID])
	}
	// Every bon is signaturpflichtig: kasse.FiskalischeProjektion exempts only events that yield no bon.
	for _, zeile := range bons.zeilen {
		if bonID := bons.wert(zeile, "BON_ID"); !mitZeile[bonID] {
			ergebnis.OhneSignatur++
			ergebnis.melde("transactions_tse.csv", fmt.Sprintf("Bon %q: keine Zeile in transactions_tse.csv", bonID))
		}
	}
	return ergebnis, nil
}

func (e *SignaturErgebnis) melde(datei, meldung string) {
	e.Befunde = append(e.Befunde, Befund{Datei: datei, Regel: regelSignatur, Meldung: meldung})
}

// pruefeEindeutig reports a transaction number or signature counter a TSE has already used;
// nummern maps each one seen to its BON_ID.
func (e *SignaturErgebnis) pruefeEindeutig(vorgaenge tabellendaten, zeile []string, bonID string, nummern map[string]string) {
	for _, spalte := range []string{"TSE_TANR", "TSE_TA_SIGZ"} {
		nummer := fmt.Sprintf("TSE %q: %s %q", vorgaenge.wert(zeile, "TSE_ID"), spalte, vorgaenge.wert(zeile, spalte))
		if anderer, doppelt := nummern[nummer]; doppelt {
			e.melde("transactions_tse.csv", fmt.Sprintf("%s steht an Bon %q und %q", nummer, anderer, bonID))
		}
		nummern[nummer] = bonID
	}
}

func (e *SignaturErgebnis) pruefeZeile(daten map[string]tabellendaten, zeile []string, bonID, bonTyp string) {
	if daten["transactions_tse.csv"].wert(zeile, "TSE_TA_VORGANGSART") == processTypSonstiger {
		if bonTyp != bonTypSonstige {
			e.melde("transactions_tse.csv", fmt.Sprintf("Bon %q: %s an einem Bon mit BON_TYP %q, erlaubt ist nur %q", bonID, processTypSonstiger, bonTyp, bonTypSonstige))
			return
		}
		e.NichtPruefbar++
		return
	}
	if err := pruefeSignaturzeile(daten, zeile); err != nil {
		e.melde("transactions_tse.csv", fmt.Sprintf("Bon %q: %v", bonID, err))
		return
	}
	e.Gueltig++
}

func pruefeSignaturzeile(daten map[string]tabellendaten, zeile []string) error {
	vorgaenge := daten["transactions_tse.csv"]
	tse, stammdaten, err := eineZeile(daten["tse.csv"], "TSE_ID", vorgaenge.wert(zeile, "TSE_ID"))
	if err != nil {
		return fmt.Errorf("tse.csv: %w", err)
	}
	kasse, kassendaten, err := eineZeile(daten["cashregister.csv"], "Z_KASSE_ID", vorgaenge.wert(zeile, "Z_KASSE_ID"))
	if err != nil {
		return fmt.Errorf("cashregister.csv: %w", err)
	}

	v := vorgang{
		client:      kassendaten.wert(kasse, "KASSE_SERIENNR"),
		processType: vorgaenge.wert(zeile, "TSE_TA_VORGANGSART"),
		algorithmus: stammdaten.wert(tse, "TSE_SIG_ALGO"),
		zeitformat:  stammdaten.wert(tse, "TSE_ZEITFORMAT"),
		signatur:    vorgaenge.wert(zeile, "TSE_TA_SIG"),
		schluessel:  stammdaten.wert(tse, "TSE_PUBLIC_KEY"),
	}
	if err := v.setzeZahlen(vorgaenge.wert(zeile, "TSE_TANR"), vorgaenge.wert(zeile, "TSE_TA_SIGZ"), vorgaenge.wert(zeile, "TSE_TA_ENDE")); err != nil {
		return err
	}
	if err := pruefeTSESeriennummer(stammdaten.wert(tse, "TSE_SERIAL"), v.schluessel); err != nil {
		return err
	}

	bonID := vorgaenge.wert(zeile, "BON_ID")
	switch v.processType {
	case processTypKassenbeleg:
		v.processData, err = kassenbelegAusExport(daten, bonID)
	case processTypBestellung:
		v.processData, err = bestellungAusExport(daten, bonID)
	default:
		err = fmt.Errorf("unbekannte Vorgangsart %q", v.processType)
	}
	if err != nil {
		return err
	}
	return v.pruefe()
}

// eineZeile returns the first row whose column holds the value.
func eineZeile(tabelle tabellendaten, spalte, wert string) ([]string, tabellendaten, error) {
	for _, zeile := range tabelle.zeilen {
		if tabelle.wert(zeile, spalte) == wert {
			return zeile, tabelle, nil
		}
	}
	return nil, tabelle, fmt.Errorf("keine Zeile mit %s %q", spalte, wert)
}

func pruefeTSESeriennummer(seriennummer, schluessel string) error {
	roh, err := base64.StdEncoding.DecodeString(schluessel)
	if err != nil {
		return fmt.Errorf("ungültiges Base64 im öffentlichen Schlüssel: %w", err)
	}
	hash := sha256.Sum256(roh)
	if soll := hex.EncodeToString(hash[:]); !strings.EqualFold(seriennummer, soll) {
		return fmt.Errorf("TSE_SERIAL %q ist nicht der Hash des öffentlichen Schlüssels (%s)", seriennummer, soll)
	}
	return nil
}

// kassenbelegAusExport rebuilds the Kassenbeleg-V1 processData (DSFinV-K Anhang I): gross per
// VAT key 1 to 4 in fields 1 to 4, keys 5 and 6 together in field 5, then the payments.
func kassenbelegAusExport(daten map[string]tabellendaten, bonID string) (string, error) {
	var brutto [5]int
	steuer := daten["transactions_vat.csv"]
	for _, zeile := range steuer.zeilen {
		if steuer.wert(zeile, "BON_ID") != bonID {
			continue
		}
		schluessel, err := strconv.Atoi(steuer.wert(zeile, "UST_SCHLUESSEL"))
		if err != nil || schluessel < 1 || schluessel > 6 {
			return "", fmt.Errorf("transactions_vat.csv: UST_SCHLUESSEL %q hat kein Feld in processData", steuer.wert(zeile, "UST_SCHLUESSEL"))
		}
		cents, err := festkomma(steuer.wert(zeile, "BON_BRUTTO"), 2)
		if err != nil {
			return "", fmt.Errorf("transactions_vat.csv: BON_BRUTTO: %w", err)
		}
		brutto[min(schluessel, 5)-1] += cents
	}
	umsaetze := make([]string, len(brutto))
	for i, cents := range brutto {
		umsaetze[i] = punktBetrag(cents)
	}

	var zahlungen []string
	zahlung := daten["datapayment.csv"]
	for _, zeile := range zahlung.zeilen {
		if zahlung.wert(zeile, "BON_ID") != bonID {
			continue
		}
		cents, err := festkomma(zahlung.wert(zeile, "BASISWAEH_BETRAG"), 2)
		if err != nil {
			return "", fmt.Errorf("datapayment.csv: BASISWAEH_BETRAG: %w", err)
		}
		if cents != 0 {
			zahlungen = append(zahlungen, punktBetrag(cents)+":"+zahlung.wert(zeile, "ZAHLART_TYP"))
		}
	}
	return "Beleg^" + strings.Join(umsaetze, "_") + "^" + strings.Join(zahlungen, "_"), nil
}

// bestellungAusExport rebuilds the Bestellung-V1 processData (DSFinV-K Anhang I) from lines.csv.
func bestellungAusExport(daten map[string]tabellendaten, bonID string) (string, error) {
	var zeilen []string
	positionen := daten["lines.csv"]
	for _, zeile := range positionen.zeilen {
		if positionen.wert(zeile, "BON_ID") != bonID {
			continue
		}
		menge, err := festkomma(positionen.wert(zeile, "MENGE"), 0)
		if err != nil {
			return "", fmt.Errorf("lines.csv: MENGE: %w", err)
		}
		preis, err := festkomma(positionen.wert(zeile, "STK_BR"), 2)
		if err != nil {
			return "", fmt.Errorf("lines.csv: STK_BR: %w", err)
		}
		text := `"` + strings.ReplaceAll(positionen.wert(zeile, "ARTIKELTEXT"), `"`, `""`) + `"`
		zeilen = append(zeilen, fmt.Sprintf("%d;%s;%s", menge, text, punktBetrag(preis)))
	}
	if len(zeilen) == 0 {
		return "", errors.New("lines.csv: keine Positionen")
	}
	return strings.Join(zeilen, "\r"), nil
}

func punktBetrag(cents int) string {
	vorzeichen := ""
	if cents < 0 {
		vorzeichen, cents = "-", -cents
	}
	return fmt.Sprintf("%s%d.%02d", vorzeichen, cents/100, cents%100)
}

func (v *vorgang) setzeZahlen(transaktion, zaehler, ende string) error {
	var err error
	if v.transaktion, err = strconv.ParseInt(transaktion, 10, 64); err != nil {
		return fmt.Errorf("ungültige Transaktionsnummer %q", transaktion)
	}
	if v.zaehler, err = strconv.ParseInt(zaehler, 10, 64); err != nil {
		return fmt.Errorf("ungültiger Signaturzähler %q", zaehler)
	}
	if v.ende, err = time.Parse(time.RFC3339, ende); err != nil {
		return fmt.Errorf("ungültiges Ende der Transaktion %q, erwartet RFC 3339", ende)
	}
	return nil
}

func (v *vorgang) pruefe() error {
	if v.zeitformat != "unixTime" {
		return fmt.Errorf("nicht unterstütztes Zeitformat %q, erwartet unixTime", v.zeitformat)
	}
	schluessel, err := base64.StdEncoding.DecodeString(v.schluessel)
	if err != nil {
		return fmt.Errorf("ungültiges Base64 im öffentlichen Schlüssel: %w", err)
	}
	signatur, err := base64.StdEncoding.DecodeString(v.signatur)
	if err != nil {
		return fmt.Errorf("ungültiges Base64 in der Signatur: %w", err)
	}
	k, q, err := findeKurve(schluessel)
	if err != nil {
		return err
	}
	r, s, err := zerlegeSignatur(signatur, k.koordinatBytes)
	if err != nil {
		return err
	}
	nachricht, hash, err := v.signierteNachricht(schluessel)
	if err != nil {
		return err
	}
	if !k.verifiziere(q, hash(nachricht), r, s) {
		return fmt.Errorf("falsche Signatur für diese Daten (Kurve %s)", k.name)
	}
	return nil
}

// signierteNachricht joins the signed TLV fields of a FinishTransaction log message in order,
// without the outer SEQUENCE (BSI TR-03153-1, TR-03151-1).
func (v *vorgang) signierteNachricht(schluessel []byte) ([]byte, func([]byte) []byte, error) {
	var oid asn1.ObjectIdentifier
	var hash func([]byte) []byte
	switch v.algorithmus {
	case "ecdsa-plain-SHA256":
		oid = asn1.ObjectIdentifier{0, 4, 0, 127, 0, 7, 1, 1, 4, 1, 3}
		hash = func(b []byte) []byte { h := sha256.Sum256(b); return h[:] }
	case "ecdsa-plain-SHA384":
		oid = asn1.ObjectIdentifier{0, 4, 0, 127, 0, 7, 1, 1, 4, 1, 4}
		hash = func(b []byte) []byte { h := sha512.Sum384(b); return h[:] }
	default:
		return nil, nil, fmt.Errorf("nicht unterstützter Signaturalgorithmus %q", v.algorithmus)
	}
	seriennummer := sha256.Sum256(schluessel)
	// [5] IMPLICIT INTEGER: the content is that of a DER INTEGER, so 200 is 00 c8.
	transaktion, err := asn1.MarshalWithParams(v.transaktion, "tag:5")
	if err != nil {
		return nil, nil, fmt.Errorf("signierte Nachricht: %w", err)
	}

	var nachricht []byte
	for _, feld := range []any{
		2, // log message version
		asn1.ObjectIdentifier{0, 4, 0, 127, 0, 7, 3, 7, 1, 1},
		kontextFeld(0, []byte("FinishTransaction")),
		kontextFeld(1, []byte(v.client)),
		kontextFeld(2, []byte(v.processData)),
		kontextFeld(3, []byte(v.processType)),
		asn1.RawValue{FullBytes: transaktion},
		seriennummer[:],
		[]asn1.ObjectIdentifier{oid},
		v.zaehler,
		v.ende.Unix(),
	} {
		tlv, err := asn1.Marshal(feld)
		if err != nil {
			return nil, nil, fmt.Errorf("signierte Nachricht: %w", err)
		}
		nachricht = append(nachricht, tlv...)
	}
	return nachricht, hash, nil
}

func kontextFeld(tag int, inhalt []byte) asn1.RawValue {
	return asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: tag, Bytes: inhalt}
}

// zerlegeSignatur reads r‖s at full width, else the DER form SEQUENCE{r, s}.
func zerlegeSignatur(signatur []byte, breite int) (r, s *big.Int, err error) {
	if len(signatur) == 2*breite {
		return new(big.Int).SetBytes(signatur[:breite]), new(big.Int).SetBytes(signatur[breite:]), nil
	}
	var werte struct{ R, S *big.Int }
	rest, err := asn1.Unmarshal(signatur, &werte)
	if err != nil || len(rest) > 0 {
		return nil, nil, errors.New("unlesbare Signatur: weder r‖s noch DER")
	}
	return werte.R, werte.S, nil
}
