package dsfinvkpruefung

import (
	"archive/zip"
	"bytes"
	"slices"
	"strings"
	"testing"
)

// --- Fixtures ---

const gutesIndexXML = `<?xml version="1.0" encoding="utf-8"?>
<!DOCTYPE DataSet SYSTEM "gdpdu-01-09-2004.dtd">
<DataSet>
  <Version>1.0</Version>
  <Media>
    <Name>CD Nummer 1</Name>
    <Table>
      <URL>cashregister.csv</URL>
      <Name>Stamm_Kassen</Name>
      <UTF8 />
      <DecimalSymbol>,</DecimalSymbol>
      <DigitGroupingSymbol>.</DigitGroupingSymbol>
      <Range><From>2</From></Range>
      <VariableLength>
        <ColumnDelimiter>;</ColumnDelimiter>
        <RecordDelimiter>&#xD;&#xA;</RecordDelimiter>
        <TextEncapsulator>"</TextEncapsulator>
        <VariableColumn><Name>Z_KASSE_ID</Name><AlphaNumeric /><MaxLength>50</MaxLength></VariableColumn>
        <VariableColumn><Name>KASSE_BRAND</Name><AlphaNumeric /><MaxLength>50</MaxLength></VariableColumn>
      </VariableLength>
    </Table>
    <Table>
      <URL>payment.csv</URL>
      <Name>Z_Zahlart</Name>
      <UTF8 />
      <DecimalSymbol>,</DecimalSymbol>
      <DigitGroupingSymbol>.</DigitGroupingSymbol>
      <Range><From>2</From></Range>
      <VariableLength>
        <ColumnDelimiter>;</ColumnDelimiter>
        <RecordDelimiter>&#xD;&#xA;</RecordDelimiter>
        <TextEncapsulator>"</TextEncapsulator>
        <VariableColumn><Name>ZAHLART_TYP</Name><AlphaNumeric /><MaxLength>25</MaxLength></VariableColumn>
        <VariableColumn><Name>Z_ZAHLART_BETRAG</Name><Numeric><Accuracy>2</Accuracy></Numeric></VariableColumn>
      </VariableLength>
    </Table>
  </Media>
</DataSet>`

type datei struct {
	name   string
	inhalt string
}

func baueZip(t *testing.T, dateien []datei) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, d := range dateien {
		w, err := zw.Create(d.name)
		if err != nil {
			t.Fatalf("zip create %q: %v", d.name, err)
		}
		if _, err := w.Write([]byte(d.inhalt)); err != nil {
			t.Fatalf("zip write %q: %v", d.name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}

// gutesArchiv is a minimal conforming archive: two tables (one with a numeric column), their CSVs and the DTD.
// Broken fixtures mutate single entries of it.
func gutesArchiv() []datei {
	return mitAmtlichenTabellen([]datei{
		{name: "index.xml", inhalt: gutesIndexXML},
		{name: "gdpdu-01-09-2004.dtd", inhalt: "<!-- DTD -->"},
		{name: "cashregister.csv", inhalt: "Z_KASSE_ID;KASSE_BRAND\r\nKASSE-1;jotti\r\n"},
		{name: "payment.csv", inhalt: "ZAHLART_TYP;Z_ZAHLART_BETRAG\r\nBar;12,50\r\n"},
	})
}

// mitAmtlichenTabellen adds each official table index.xml lacks, with one column and no rows.
func mitAmtlichenTabellen(dateien []datei) []datei {
	for i := range dateien {
		if dateien[i].name != "index.xml" {
			continue
		}
		var fehlend strings.Builder
		for _, name := range amtlicheTabellen {
			if strings.Contains(dateien[i].inhalt, "<URL>"+name+"</URL>") {
				continue
			}
			fehlend.WriteString("<Table><URL>" + name + "</URL><UTF8 /><DecimalSymbol>,</DecimalSymbol><Range><From>2</From></Range><VariableLength>" +
				"<ColumnDelimiter>;</ColumnDelimiter><RecordDelimiter>&#xD;&#xA;</RecordDelimiter><TextEncapsulator>\"</TextEncapsulator>" +
				"<VariableColumn><Name>Z_NR</Name><AlphaNumeric /></VariableColumn></VariableLength></Table>")
			dateien = append(dateien, datei{name: name, inhalt: "Z_NR\r\n"})
		}
		dateien[i].inhalt = strings.Replace(dateien[i].inhalt, "</Media>", fehlend.String()+"</Media>", 1)
		return dateien
	}
	return dateien
}

func ersetze(dateien []datei, name, inhalt string) []datei {
	out := make([]datei, len(dateien))
	copy(out, dateien)
	for i := range out {
		if out[i].name == name {
			out[i].inhalt = inhalt
		}
	}
	return out
}

func entferne(dateien []datei, name string) []datei {
	var out []datei
	for _, d := range dateien {
		if d.name != name {
			out = append(out, d)
		}
	}
	return out
}

func hatBefund(befunde []Befund, regel string) bool {
	for _, b := range befunde {
		if b.Regel == regel {
			return true
		}
	}
	return false
}

// muessePruefen fails the test on an unreadable ZIP, so callers get findings only.
func muessePruefen(t *testing.T, archiv []byte) []Befund {
	t.Helper()
	befunde, err := PruefenBytes(archiv)
	if err != nil {
		t.Fatalf("PruefenBytes: %v", err)
	}
	return befunde
}

func befundText(befunde []Befund) string {
	var b strings.Builder
	for _, x := range befunde {
		b.WriteString(x.String())
		b.WriteByte('\n')
	}
	return b.String()
}

// --- Good fixture: no findings ---

func TestPruefen_GutesArchivBefundfrei(t *testing.T) {
	befunde := muessePruefen(t, baueZip(t, gutesArchiv()))
	if len(befunde) != 0 {
		t.Errorf("erwartet befundfrei, erhielt:\n%s", befundText(befunde))
	}
}

func TestPruefen_KeinZip(t *testing.T) {
	if _, err := PruefenBytes([]byte("kein zip")); err == nil {
		t.Error("erwartet Fehler für Nicht-ZIP-Eingabe")
	}
}

func TestPruefen_EintragMitFalscherPruefsumme(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.CreateRaw(&zip.FileHeader{Name: "index.xml", CRC32: 1, CompressedSize64: 3, UncompressedSize64: 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("abc")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := PruefenBytes(buf.Bytes()); err == nil {
		t.Error("erwartet einen Fehler für einen unlesbaren Eintrag")
	}
}

func TestPruefen_ZuVielInhalt(t *testing.T) {
	// 101 MB of zeros pack into about 100 kB.
	archiv := baueZip(t, []datei{{name: "a.csv", inhalt: strings.Repeat("\x00", 101<<20)}})
	if _, err := PruefenBytes(archiv); err == nil {
		t.Error("erwartet einen Fehler oberhalb der Grenze")
	}
}

func TestPruefen_AmtlicheTabelleFehlt(t *testing.T) {
	d := entferne(gutesArchiv(), "transactions_tse.csv")
	for i := range d {
		d[i].inhalt = strings.Replace(d[i].inhalt, "<URL>transactions_tse.csv</URL>", "<URL>eigene.csv</URL>", 1)
	}
	befunde := muessePruefen(t, baueZip(t, append(d, datei{name: "eigene.csv", inhalt: "Z_NR\r\n"})))
	erwartet := []Befund{{Datei: "index.xml", Regel: "index-amtliche-tabelle", Meldung: `amtliche Tabelle "transactions_tse.csv" ist nicht deklariert`}}
	if !slices.Equal(befunde, erwartet) {
		t.Errorf("Befunde = %+v, erwartet %+v", befunde, erwartet)
	}
}

func TestPruefen_CSVAnfuehrungszeichenOffen(t *testing.T) {
	befunde := muessePruefen(t, baueZip(t, ersetze(gutesArchiv(), "cashregister.csv",
		"Z_KASSE_ID;KASSE_BRAND\r\nKASSE-1;\"jotti\r\nKASSE-2;jotti\r\n")))
	if !hatBefund(befunde, "csv-textbegrenzer") {
		t.Errorf("erwartet Befund csv-textbegrenzer, erhielt:\n%s", befundText(befunde))
	}
}

// --- Broken fixtures: package and file names ---

func TestPruefen_GrossgeschriebenerDateiname(t *testing.T) {
	// CSV file names must be lowercase: payment.csv becomes Payment.csv.
	d := entferne(gutesArchiv(), "payment.csv")
	d = append(d, datei{name: "Payment.csv", inhalt: "ZAHLART_TYP;Z_ZAHLART_BETRAG\r\nBar;12,50\r\n"})
	befunde := muessePruefen(t, baueZip(t, d))
	if !hatBefund(befunde, regelDateiname) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelDateiname, befundText(befunde))
	}
}

func TestPruefen_DateiInUnterverzeichnis(t *testing.T) {
	d := append(gutesArchiv(), datei{name: "unterordner/extra.csv", inhalt: "A;B\r\n"})
	befunde := muessePruefen(t, baueZip(t, d))
	if !hatBefund(befunde, regelDateinamePfad) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelDateinamePfad, befundText(befunde))
	}
}

func TestPruefen_UnerwartetesFremdformat(t *testing.T) {
	d := append(gutesArchiv(), datei{name: "readme.txt", inhalt: "hallo"})
	befunde := muessePruefen(t, baueZip(t, d))
	if !hatBefund(befunde, regelDateinameFremdformat) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelDateinameFremdformat, befundText(befunde))
	}
}

func TestPruefen_FehlendeDTD(t *testing.T) {
	befunde := muessePruefen(t, baueZip(t, entferne(gutesArchiv(), "gdpdu-01-09-2004.dtd")))
	if !hatBefund(befunde, regelPaketpflicht) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelPaketpflicht, befundText(befunde))
	}
}

func TestPruefen_FehlendeIndexXML(t *testing.T) {
	befunde := muessePruefen(t, baueZip(t, entferne(gutesArchiv(), "index.xml")))
	if !hatBefund(befunde, regelPaketpflicht) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelPaketpflicht, befundText(befunde))
	}
}

// --- Broken fixtures: index.xml and DTD structure ---

func TestPruefen_IndexNichtWohlgeformt(t *testing.T) {
	befunde := muessePruefen(t, baueZip(t, ersetze(gutesArchiv(), "index.xml", "<DataSet><Version>1.0")))
	if !hatBefund(befunde, regelIndexParsbar) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelIndexParsbar, befundText(befunde))
	}
}

func TestPruefen_IndexOhneDoctype(t *testing.T) {
	ohneDoctype := strings.Replace(gutesIndexXML,
		`<!DOCTYPE DataSet SYSTEM "gdpdu-01-09-2004.dtd">`, "", 1)
	befunde := muessePruefen(t, baueZip(t, ersetze(gutesArchiv(), "index.xml", ohneDoctype)))
	if !hatBefund(befunde, regelIndexDoctype) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelIndexDoctype, befundText(befunde))
	}
}

func TestPruefen_IndexFalschesWurzelelement(t *testing.T) {
	xml := `<?xml version="1.0"?>` + "\n" +
		`<!DOCTYPE DataSet SYSTEM "gdpdu-01-09-2004.dtd">` + "\n" +
		`<Falsch><Version>1.0</Version></Falsch>`
	befunde := muessePruefen(t, baueZip(t, ersetze(gutesArchiv(), "index.xml", xml)))
	if !hatBefund(befunde, regelIndexWurzel) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelIndexWurzel, befundText(befunde))
	}
}

func TestPruefen_IndexFehlendeVersion(t *testing.T) {
	ohneVersion := strings.Replace(gutesIndexXML, "<Version>1.0</Version>", "", 1)
	befunde := muessePruefen(t, baueZip(t, ersetze(gutesArchiv(), "index.xml", ohneVersion)))
	if !hatBefund(befunde, regelIndexVersion) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelIndexVersion, befundText(befunde))
	}
}

func TestPruefen_IndexFalschesDezimalsymbol(t *testing.T) {
	// A '.' DecimalSymbol violates the DSFinV-K decimal comma.
	kaputt := strings.Replace(gutesIndexXML, "<DecimalSymbol>,</DecimalSymbol>", "<DecimalSymbol>.</DecimalSymbol>", 1)
	befunde := muessePruefen(t, baueZip(t, ersetze(gutesArchiv(), "index.xml", kaputt)))
	if !hatBefund(befunde, regelIndexFormat) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelIndexFormat, befundText(befunde))
	}
}

func TestPruefen_IndexFalscheKopfzeilenRange(t *testing.T) {
	kaputt := strings.Replace(gutesIndexXML, "<From>2</From>", "<From>1</From>", 1)
	befunde := muessePruefen(t, baueZip(t, ersetze(gutesArchiv(), "index.xml", kaputt)))
	if !hatBefund(befunde, regelIndexKopfzeile) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelIndexKopfzeile, befundText(befunde))
	}
}

func TestPruefen_IndexSpalteOhneDatentyp(t *testing.T) {
	kaputt := strings.Replace(gutesIndexXML,
		"<VariableColumn><Name>KASSE_BRAND</Name><AlphaNumeric /><MaxLength>50</MaxLength></VariableColumn>",
		"<VariableColumn><Name>KASSE_BRAND</Name><MaxLength>50</MaxLength></VariableColumn>", 1)
	befunde := muessePruefen(t, baueZip(t, ersetze(gutesArchiv(), "index.xml", kaputt)))
	if !hatBefund(befunde, regelIndexSpalte) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelIndexSpalte, befundText(befunde))
	}
}

// --- Broken fixtures: index.xml versus CSV ---

func TestPruefen_DeklarierteDateiFehlt(t *testing.T) {
	befunde := muessePruefen(t, baueZip(t, entferne(gutesArchiv(), "payment.csv")))
	if !hatBefund(befunde, regelIndexDatei) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelIndexDatei, befundText(befunde))
	}
}

func TestPruefen_UndeklarierteCSV(t *testing.T) {
	d := append(gutesArchiv(), datei{name: "extra.csv", inhalt: "A;B\r\nx;y\r\n"})
	befunde := muessePruefen(t, baueZip(t, d))
	if !hatBefund(befunde, regelCsvUndeklar) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelCsvUndeklar, befundText(befunde))
	}
}

// --- Broken fixtures: CSV structure ---

func TestPruefen_CSVFehlendeCRLF(t *testing.T) {
	// Unix line endings instead of CRLF.
	befunde := muessePruefen(t, baueZip(t, ersetze(gutesArchiv(), "cashregister.csv",
		"Z_KASSE_ID;KASSE_BRAND\nKASSE-1;jotti\n")))
	if !hatBefund(befunde, regelCsvCRLF) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelCsvCRLF, befundText(befunde))
	}
}

func TestPruefen_CSVFalscheSpaltenreihenfolge(t *testing.T) {
	// Header with swapped columns.
	befunde := muessePruefen(t, baueZip(t, ersetze(gutesArchiv(), "cashregister.csv",
		"KASSE_BRAND;Z_KASSE_ID\r\njotti;KASSE-1\r\n")))
	if !hatBefund(befunde, regelCsvKopfzeile) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelCsvKopfzeile, befundText(befunde))
	}
}

func TestPruefen_CSVFalscheHeaderNamen(t *testing.T) {
	befunde := muessePruefen(t, baueZip(t, ersetze(gutesArchiv(), "cashregister.csv",
		"Z_KASSE_ID;FALSCH\r\nKASSE-1;jotti\r\n")))
	if !hatBefund(befunde, regelCsvKopfzeile) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelCsvKopfzeile, befundText(befunde))
	}
}

func TestPruefen_CSVFalscheFeldanzahl(t *testing.T) {
	befunde := muessePruefen(t, baueZip(t, ersetze(gutesArchiv(), "cashregister.csv",
		"Z_KASSE_ID;KASSE_BRAND\r\nKASSE-1;jotti;ZUVIEL\r\n")))
	if !hatBefund(befunde, regelCsvSpaltenzahl) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelCsvSpaltenzahl, befundText(befunde))
	}
}

func TestPruefen_CSVPunktStattKommaImNumerischenFeld(t *testing.T) {
	// payment.csv declares Z_ZAHLART_BETRAG as numeric.
	befunde := muessePruefen(t, baueZip(t, ersetze(gutesArchiv(), "payment.csv",
		"ZAHLART_TYP;Z_ZAHLART_BETRAG\r\nBar;12.50\r\n")))
	if !hatBefund(befunde, regelCsvDezimal) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelCsvDezimal, befundText(befunde))
	}
}

func TestPruefen_CSVFeldlaenge(t *testing.T) {
	// KASSE_BRAND declares MaxLength 50, counted in characters: 50 umlauts are 100 bytes.
	voll := strings.Repeat("ä", 50)
	kopf := "Z_KASSE_ID;KASSE_BRAND\r\n"

	befunde := muessePruefen(t, baueZip(t, ersetze(gutesArchiv(), "cashregister.csv", kopf+"KASSE-1;"+voll+"\r\n")))
	if len(befunde) != 0 {
		t.Errorf("genau volles Feld: erwartet befundfrei, erhielt:\n%s", befundText(befunde))
	}

	befunde = muessePruefen(t, baueZip(t, ersetze(gutesArchiv(), "cashregister.csv", kopf+"KASSE-1;"+voll+"x\r\n")))
	erwartet := []Befund{{
		Datei:   "cashregister.csv",
		Regel:   "csv-feldlaenge",
		Meldung: `Zeile 2, Spalte "KASSE_BRAND": 51 Zeichen, erlaubt sind 50`,
	}}
	if !slices.Equal(befunde, erwartet) {
		t.Errorf("zu langes Feld: Befunde = %+v, erwartet %+v", befunde, erwartet)
	}
}

func TestPruefen_CSVLeer(t *testing.T) {
	befunde := muessePruefen(t, baueZip(t, ersetze(gutesArchiv(), "cashregister.csv", "")))
	if !hatBefund(befunde, regelCsvLeer) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelCsvLeer, befundText(befunde))
	}
}

// splitFelder must honour doubled quotes and quoted semicolons.
func TestSplitFelder_QuotedSemicolon(t *testing.T) {
	felder := splitFelder(`A;"B;mit;Semikolon";"C ""quote"""`)
	erwartet := []string{"A", "B;mit;Semikolon", `C "quote"`}
	if !slices.Equal(felder, erwartet) {
		t.Errorf("splitFelder = %#v, erwartet %#v", felder, erwartet)
	}
}
