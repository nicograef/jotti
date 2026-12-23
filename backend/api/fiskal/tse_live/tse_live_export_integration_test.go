//go:build integration

package tse_live

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"context"
	"encoding/asn1"
	"encoding/base64"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	exportApp "github.com/nicograef/jotti/backend/api/fiskal/export/application"
	"github.com/nicograef/jotti/backend/domain/tse"
	"github.com/nicograef/jotti/backend/dsfinvkpruefung"
	"github.com/nicograef/jotti/backend/repository/betreiber_repo"
	"github.com/nicograef/jotti/backend/repository/kassenjournal_repo"
	"github.com/nicograef/jotti/backend/repository/kassensitzungen_repo"
	"github.com/nicograef/jotti/backend/repository/tisch_repo"
	"github.com/nicograef/jotti/backend/repository/tse_repo"
)

const tarExportFrist = 3 * time.Minute

// signierterVorgang is one finished TSE transaction as a source reports it. r and s compare signatures
// across encodings: the TAR may hold r‖s where database and ZIP hold DER.
type signierterVorgang struct {
	zaehler int64
	r, s    string
}

// pruefeLiveExport checks the DSFinV-K export of the closed Kassensitzung against its rules, its signatures
// and the log messages the TSE itself exports. With JOTTI_TSE_LIVE_ABLAGE set, the three files land there.
func pruefeLiveExport(t *testing.T, u *liveTestUmgebung, credentials tse.Credentials, ksNr int) {
	t.Helper()

	var archiv []byte
	t.Run("Export", func(t *testing.T) {
		archiv = erstelleExport(t, u, ksNr)
		befunde, err := dsfinvkpruefung.PruefenBytes(archiv)
		if err != nil {
			t.Fatalf("PruefenBytes: %v", err)
		}
		for _, b := range befunde {
			t.Errorf("Befund: %s", b)
		}
	})
	if archiv == nil {
		return
	}

	t.Run("Signaturen", func(t *testing.T) { pruefeSignaturen(t, u, archiv) })
	t.Run("TAR", func(t *testing.T) { vergleicheMitTAR(t, u, credentials, archiv) })
	t.Run("Gegenprobe", func(t *testing.T) { gegenprobe(t, u, credentials, ksNr, archiv) })
}

func erstelleExport(t *testing.T, u *liveTestUmgebung, ksNr int) []byte {
	t.Helper()
	export := exportApp.Export{
		KassenjournalRepo:   kassenjournal_repo.NewRepository(u.db),
		KassensitzungenRepo: kassensitzungen_repo.NewRepository(u.db),
		BetreiberRepo:       betreiber_repo.NewRepository(u.db),
		TSERepo:             tse_repo.NewRepository(u.db),
		TischRepo:           tisch_repo.NewRepository(u.db),
		Version:             "live-test",
	}
	archiv, err := export.Erstellen(context.Background(), ksNr)
	if err != nil {
		t.Fatalf("Export der Kassensitzung %d: %v", ksNr, err)
	}
	legeAb(t, "export.zip", archiv.Inhalt)
	return archiv.Inhalt
}

func pruefeSignaturen(t *testing.T, u *liveTestUmgebung, archiv []byte) {
	t.Helper()
	ergebnis, err := dsfinvkpruefung.PruefeSignaturen(archiv)
	if err != nil {
		t.Fatalf("PruefeSignaturen: %v", err)
	}
	for _, b := range ergebnis.Befunde {
		t.Errorf("Befund: %s", b)
	}

	rows, err := u.db.Query(`
		SELECT process_type, process_data, transaktion_nummer, signatur_zaehler, signatur, qr_code_data
		FROM tse_signaturauftraege ORDER BY transaktion_nummer`)
	if err != nil {
		t.Fatalf("Signaturaufträge lesen: %v", err)
	}
	defer func() { _ = rows.Close() }()

	imZIP := vorgaengeAusZIP(t, archiv)
	var qrTexte []string
	for rows.Next() {
		var processType, processData, signatur, qr string
		var transaktion, zaehler int64
		if err := rows.Scan(&processType, &processData, &transaktion, &zaehler, &signatur, &qr); err != nil {
			t.Fatalf("Signaturauftrag lesen: %v", err)
		}
		qrTexte = append(qrTexte, qr)

		if err := dsfinvkpruefung.PruefeSignaturQR(qr); err != nil {
			t.Errorf("Transaktion %d (%s): QR-Text: %v", transaktion, processType, err)
		}
		// The QR text reads "…;<processType>;<processData>;<Nummer>;<Zähler>;<Start>;<Ende>;…;<Signatur>;<Schlüssel>".
		if !strings.Contains(qr, fmt.Sprintf(";%s;%s;%d;%d;", processType, processData, transaktion, zaehler)) ||
			!strings.Contains(qr, ";"+signatur+";") {
			t.Errorf("Transaktion %d (%s): QR-Text und Datenbank weichen ab:\n%s", transaktion, processType, qr)
		}
		// PruefeSignaturen verifies the same signature over the processData it rebuilds from the CSVs.
		if ist, soll := imZIP[transaktion], neuerVorgang(t, zaehler, signatur); ist != soll {
			t.Errorf("Transaktion %d (%s): ZIP %+v, Datenbank %+v", transaktion, processType, ist, soll)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("Signaturaufträge lesen: %v", err)
	}
	legeAb(t, "qr.txt", []byte(strings.Join(qrTexte, "\n")+"\n"))

	// Only the Tagesabschluss is a SonstigerVorgang, whose processData the ZIP does not hold.
	if len(imZIP) != len(qrTexte) || ergebnis.Gueltig != len(qrTexte)-1 || ergebnis.NichtPruefbar != 1 || ergebnis.OhneSignatur != 0 {
		t.Errorf("Signaturen im ZIP: %d gültig, %d nicht prüfbar, %d ohne Signatur, %d Zeilen; in der Datenbank %d",
			ergebnis.Gueltig, ergebnis.NichtPruefbar, ergebnis.OhneSignatur, len(imZIP), len(qrTexte))
	}
}

func vergleicheMitTAR(t *testing.T, u *liveTestUmgebung, credentials tse.Credentials, archiv []byte) {
	t.Helper()
	client, err := tse_repo.NewFiskalyTSESetupClient(fiskalyBaseURL(), tse.SetupCredentials{
		ApiKey:    credentials.ApiKey,
		ApiSecret: credentials.ApiSecret,
	}, nil)
	if err != nil {
		t.Fatalf("Setup-Client bauen: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), tarExportFrist)
	defer cancel()
	inhalt, err := client.ExportiereTAR(ctx, u.tssID)
	if err != nil {
		t.Fatalf("ExportiereTAR: %v", err)
	}
	legeAb(t, "export.tar", inhalt)

	imZIP := vorgaengeAusZIP(t, archiv)
	if len(imZIP) == 0 {
		t.Fatal("keine signierte Zeile im ZIP")
	}
	var von, bis int64
	for nummer := range imZIP {
		if von == 0 || nummer < von {
			von = nummer
		}
		bis = max(bis, nummer)
	}

	imTAR := vorgaengeAusTAR(t, inhalt)
	for nummer, soll := range imTAR {
		if nummer < von || nummer > bis {
			continue // signed by another test of this run
		}
		if ist, ok := imZIP[nummer]; !ok {
			t.Errorf("Transaktion %d steht im TAR, aber nicht im ZIP", nummer)
		} else if ist != soll {
			t.Errorf("Transaktion %d: ZIP %+v, TAR %+v", nummer, ist, soll)
		}
	}
	for nummer := range imZIP {
		if _, ok := imTAR[nummer]; !ok {
			t.Errorf("Transaktion %d steht im ZIP, aber nicht im TAR", nummer)
		}
	}
}

// vorgaengeAusZIP reads the signed rows of transactions_tse.csv, keyed by transaction number.
func vorgaengeAusZIP(t *testing.T, archiv []byte) map[int64]signierterVorgang {
	t.Helper()
	vorgaenge := map[int64]signierterVorgang{}
	for _, zeile := range csvZeilen(t, archiv, "transactions_tse.csv") {
		if zeile["TSE_TA_SIG"] == "" {
			continue
		}
		nummer := ganzzahl(t, zeile["TSE_TANR"])
		if _, doppelt := vorgaenge[nummer]; doppelt {
			t.Errorf("Transaktion %d steht zweimal im ZIP", nummer)
		}
		vorgaenge[nummer] = neuerVorgang(t, ganzzahl(t, zeile["TSE_TA_SIGZ"]), zeile["TSE_TA_SIG"])
	}
	return vorgaenge
}

// csvZeilen returns the rows of one table of the archive as column-to-value maps.
func csvZeilen(t *testing.T, archiv []byte, name string) []map[string]string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(archiv), int64(len(archiv)))
	if err != nil {
		t.Fatalf("ZIP öffnen: %v", err)
	}
	datei, err := zr.Open(name)
	if err != nil {
		t.Fatalf("%s öffnen: %v", name, err)
	}
	defer func() { _ = datei.Close() }()
	leser := csv.NewReader(datei)
	leser.Comma = ';'
	saetze, err := leser.ReadAll()
	if err != nil {
		t.Fatalf("%s lesen: %v", name, err)
	}
	if len(saetze) == 0 {
		t.Fatalf("%s ist leer", name)
	}
	zeilen := make([]map[string]string, 0, len(saetze)-1)
	for _, satz := range saetze[1:] {
		zeile := make(map[string]string, len(satz))
		for i, wert := range satz {
			zeile[saetze[0][i]] = wert
		}
		zeilen = append(zeilen, zeile)
	}
	return zeilen
}

// vorgaengeAusTAR reads the FinishTransaction log messages, keyed by transaction number.
func vorgaengeAusTAR(t *testing.T, inhalt []byte) map[int64]signierterVorgang {
	t.Helper()
	vorgaenge := map[int64]signierterVorgang{}
	leser := tar.NewReader(bytes.NewReader(inhalt))
	for {
		kopf, err := leser.Next()
		if errors.Is(err, io.EOF) {
			return vorgaenge
		}
		if err != nil {
			t.Fatalf("TAR lesen: %v", err)
		}
		if !strings.HasSuffix(kopf.Name, ".log") {
			continue
		}
		nachricht, err := io.ReadAll(leser)
		if err != nil {
			t.Fatalf("%s lesen: %v", kopf.Name, err)
		}
		nummer, vorgang, istFinish, err := leseLogNachricht(nachricht)
		if err != nil {
			t.Fatalf("%s: %v", kopf.Name, err)
		}
		if !istFinish {
			continue
		}
		if _, doppelt := vorgaenge[nummer]; doppelt {
			t.Errorf("Transaktion %d ist im TAR zweimal beendet", nummer)
		}
		vorgaenge[nummer] = vorgang
	}
}

// logFelder holds the fields of a log message (BSI TR-03153-1 Tabelle 7, TR-03151-1). Its universal fields
// come in a fixed order: INTEGER version, OCTET STRING serial number, INTEGER counter, OCTET STRING signature last.
type logFelder struct {
	operation   string
	transaktion []byte
	zahlen      [][]byte
	signatur    []byte
}

func leseLogFelder(nachricht []byte) (logFelder, error) {
	var huelle asn1.RawValue
	if _, err := asn1.Unmarshal(nachricht, &huelle); err != nil {
		return logFelder{}, fmt.Errorf("log-Nachricht: %w", err)
	}
	var felder logFelder
	for rest := huelle.Bytes; len(rest) > 0; {
		var feld asn1.RawValue
		var err error
		if rest, err = asn1.Unmarshal(rest, &feld); err != nil {
			return logFelder{}, fmt.Errorf("feld der Log-Nachricht: %w", err)
		}
		switch [2]int{feld.Class, feld.Tag} {
		case [2]int{asn1.ClassContextSpecific, 0}:
			felder.operation = string(feld.Bytes)
		case [2]int{asn1.ClassContextSpecific, 5}:
			felder.transaktion = feld.Bytes
		case [2]int{asn1.ClassUniversal, asn1.TagInteger}:
			felder.zahlen = append(felder.zahlen, feld.Bytes)
		case [2]int{asn1.ClassUniversal, asn1.TagOctetString}:
			felder.signatur = feld.Bytes
		}
	}
	return felder, nil
}

func leseLogNachricht(nachricht []byte) (int64, signierterVorgang, bool, error) {
	felder, err := leseLogFelder(nachricht)
	if err != nil || !strings.EqualFold(felder.operation, "FinishTransaction") {
		return 0, signierterVorgang{}, false, err
	}
	if len(felder.transaktion) == 0 || len(felder.zahlen) < 2 || len(felder.signatur) == 0 {
		return 0, signierterVorgang{}, false, errors.New("log-Nachricht ohne Transaktionsnummer, Zähler oder Signatur")
	}
	r, s := zerlegeRS(felder.signatur)
	nummer := new(big.Int).SetBytes(felder.transaktion).Int64()
	zaehler := new(big.Int).SetBytes(felder.zahlen[1]).Int64()
	return nummer, signierterVorgang{zaehler: zaehler, r: r, s: s}, true, nil
}

func neuerVorgang(t *testing.T, zaehler int64, signatur string) signierterVorgang {
	t.Helper()
	roh, err := base64.StdEncoding.DecodeString(signatur)
	if err != nil {
		t.Fatalf("Signatur %q: %v", signatur, err)
	}
	r, s := zerlegeRS(roh)
	return signierterVorgang{zaehler: zaehler, r: r, s: s}
}

// zerlegeRS reads a signature as DER SEQUENCE{r, s}, else as r‖s.
func zerlegeRS(signatur []byte) (r, s string) {
	var werte struct{ R, S *big.Int }
	if rest, err := asn1.Unmarshal(signatur, &werte); err == nil && len(rest) == 0 {
		return werte.R.Text(16), werte.S.Text(16)
	}
	mitte := len(signatur) / 2
	return new(big.Int).SetBytes(signatur[:mitte]).Text(16), new(big.Int).SetBytes(signatur[mitte:]).Text(16)
}

func ganzzahl(t *testing.T, text string) int64 {
	t.Helper()
	zahl, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		t.Fatalf("keine ganze Zahl: %v", err)
	}
	return zahl
}

func legeAb(t *testing.T, name string, inhalt []byte) {
	t.Helper()
	ordner := os.Getenv("JOTTI_TSE_LIVE_ABLAGE")
	if ordner == "" {
		return
	}
	if err := os.WriteFile(filepath.Join(ordner, name), inhalt, 0o600); err != nil { //nolint:gosec // the caller names the directory
		t.Fatalf("%s ablegen: %v", name, err)
	}
}
