package dsfinvkpruefung

import (
	"strings"
	"testing"
)

// --- Content-check fixtures ---

// gutesInhaltIndexXML declares the seven tables the content rules read, in the generator's column order
// (api/fiskal/dsfinvk). Broken fixtures mutate single fields.
const gutesInhaltIndexXML = `<?xml version="1.0" encoding="utf-8"?>
<!DOCTYPE DataSet SYSTEM "gdpdu-01-09-2004.dtd">
<DataSet>
  <Version>1.0</Version>
  <Media>
    <Name>CD Nummer 1</Name>
    <Table>
      <URL>transactions.csv</URL>
      <Name>Bonkopf</Name>
      <UTF8 />
      <DecimalSymbol>,</DecimalSymbol>
      <Range><From>2</From></Range>
      <VariableLength>
        <ColumnDelimiter>;</ColumnDelimiter>
        <RecordDelimiter>&#xD;&#xA;</RecordDelimiter>
        <TextEncapsulator>"</TextEncapsulator>
        <VariableColumn><Name>BON_ID</Name><AlphaNumeric /></VariableColumn>
        <VariableColumn><Name>BON_TYP</Name><AlphaNumeric /></VariableColumn>
        <VariableColumn><Name>BON_NAME</Name><AlphaNumeric /></VariableColumn>
        <VariableColumn><Name>BON_STORNO</Name><AlphaNumeric /></VariableColumn>
        <VariableColumn><Name>BEDIENER_ID</Name><AlphaNumeric /></VariableColumn>
        <VariableColumn><Name>BEDIENER_NAME</Name><AlphaNumeric /></VariableColumn>
        <VariableColumn><Name>UMS_BRUTTO</Name><Numeric><Accuracy>2</Accuracy></Numeric></VariableColumn>
      </VariableLength>
    </Table>
    <Table>
      <URL>references.csv</URL>
      <Name>Bon_Referenzen</Name>
      <UTF8 />
      <DecimalSymbol>,</DecimalSymbol>
      <Range><From>2</From></Range>
      <VariableLength>
        <ColumnDelimiter>;</ColumnDelimiter>
        <RecordDelimiter>&#xD;&#xA;</RecordDelimiter>
        <TextEncapsulator>"</TextEncapsulator>
        <VariableColumn><Name>BON_ID</Name><AlphaNumeric /></VariableColumn>
        <VariableColumn><Name>POS_ZEILE</Name><AlphaNumeric /></VariableColumn>
        <VariableColumn><Name>REF_TYP</Name><AlphaNumeric /></VariableColumn>
        <VariableColumn><Name>REF_NAME</Name><AlphaNumeric /></VariableColumn>
        <VariableColumn><Name>REF_BON_ID</Name><AlphaNumeric /></VariableColumn>
      </VariableLength>
    </Table>
    <Table>
      <URL>lines.csv</URL>
      <Name>Bonpos</Name>
      <UTF8 />
      <DecimalSymbol>,</DecimalSymbol>
      <Range><From>2</From></Range>
      <VariableLength>
        <ColumnDelimiter>;</ColumnDelimiter>
        <RecordDelimiter>&#xD;&#xA;</RecordDelimiter>
        <TextEncapsulator>"</TextEncapsulator>
        <VariableColumn><Name>BON_ID</Name><AlphaNumeric /></VariableColumn>
        <VariableColumn><Name>ARTIKELTEXT</Name><AlphaNumeric /></VariableColumn>
        <VariableColumn><Name>GV_TYP</Name><AlphaNumeric /></VariableColumn>
        <VariableColumn><Name>MENGE</Name><Numeric><Accuracy>3</Accuracy></Numeric></VariableColumn>
        <VariableColumn><Name>STK_BR</Name><Numeric><Accuracy>2</Accuracy></Numeric></VariableColumn>
      </VariableLength>
    </Table>
    <Table>
      <URL>lines_vat.csv</URL>
      <Name>Bonpos_USt</Name>
      <UTF8 />
      <DecimalSymbol>,</DecimalSymbol>
      <Range><From>2</From></Range>
      <VariableLength>
        <ColumnDelimiter>;</ColumnDelimiter>
        <RecordDelimiter>&#xD;&#xA;</RecordDelimiter>
        <TextEncapsulator>"</TextEncapsulator>
        <VariableColumn><Name>BON_ID</Name><AlphaNumeric /></VariableColumn>
        <VariableColumn><Name>UST_SCHLUESSEL</Name><Numeric><Accuracy>0</Accuracy></Numeric></VariableColumn>
        <VariableColumn><Name>POS_BRUTTO</Name><Numeric><Accuracy>5</Accuracy></Numeric></VariableColumn>
      </VariableLength>
    </Table>
    <Table>
      <URL>transactions_vat.csv</URL>
      <Name>Bonkopf_USt</Name>
      <UTF8 />
      <DecimalSymbol>,</DecimalSymbol>
      <Range><From>2</From></Range>
      <VariableLength>
        <ColumnDelimiter>;</ColumnDelimiter>
        <RecordDelimiter>&#xD;&#xA;</RecordDelimiter>
        <TextEncapsulator>"</TextEncapsulator>
        <VariableColumn><Name>BON_ID</Name><AlphaNumeric /></VariableColumn>
        <VariableColumn><Name>UST_SCHLUESSEL</Name><Numeric><Accuracy>0</Accuracy></Numeric></VariableColumn>
        <VariableColumn><Name>BON_BRUTTO</Name><Numeric><Accuracy>5</Accuracy></Numeric></VariableColumn>
      </VariableLength>
    </Table>
    <Table>
      <URL>tse.csv</URL>
      <Name>Stamm_TSE</Name>
      <UTF8 />
      <DecimalSymbol>,</DecimalSymbol>
      <Range><From>2</From></Range>
      <VariableLength>
        <ColumnDelimiter>;</ColumnDelimiter>
        <RecordDelimiter>&#xD;&#xA;</RecordDelimiter>
        <TextEncapsulator>"</TextEncapsulator>
        <VariableColumn><Name>TSE_ID</Name><Numeric><Accuracy>0</Accuracy></Numeric></VariableColumn>
        <VariableColumn><Name>TSE_SERIAL</Name><AlphaNumeric /></VariableColumn>
        <VariableColumn><Name>TSE_SIG_ALGO</Name><AlphaNumeric /></VariableColumn>
        <VariableColumn><Name>TSE_PUBLIC_KEY</Name><AlphaNumeric /></VariableColumn>
        <VariableColumn><Name>TSE_ZERTIFIKAT_I</Name><AlphaNumeric /></VariableColumn>
      </VariableLength>
    </Table>
    <Table>
      <URL>allocation_groups.csv</URL>
      <Name>Bonkopf_AbrKreis</Name>
      <UTF8 />
      <DecimalSymbol>,</DecimalSymbol>
      <Range><From>2</From></Range>
      <VariableLength>
        <ColumnDelimiter>;</ColumnDelimiter>
        <RecordDelimiter>&#xD;&#xA;</RecordDelimiter>
        <TextEncapsulator>"</TextEncapsulator>
        <VariableColumn><Name>BON_ID</Name><AlphaNumeric /></VariableColumn>
        <VariableColumn><Name>ABRECHNUNGSKREIS</Name><AlphaNumeric /></VariableColumn>
      </VariableLength>
    </Table>
  </Media>
</DataSet>`

// Consistent CSVs: a Kombi sale (7 % + 19 %), a partial Warenrücknahme (negative Beleg with
// reference, BON_STORNO 0) and a Tagesabschluss bon (AVSonstige).
const (
	// transit-1 is a negative Geldtransit outflow without reference; it must not trigger the Storno rule.
	gutTransactionsCSV = "BON_ID;BON_TYP;BON_NAME;BON_STORNO;BEDIENER_ID;BEDIENER_NAME;UMS_BRUTTO\r\n" +
		"verkauf-1;Beleg;;0;4;maria;7,50\r\n" +
		"storno-1;Beleg;;0;3;felix;-3,00\r\n" +
		"transit-1;Beleg;;0;2;thomas;-500,00\r\n" +
		"abschluss-1;AVSonstige;Tagesabschluss;0;2;thomas;0,00\r\n"
	gutLinesCSV = "BON_ID;ARTIKELTEXT;GV_TYP;MENGE;STK_BR\r\n" +
		"verkauf-1;Tagesgericht;Umsatz;1,000;4,50\r\n" +
		"verkauf-1;Bier;Umsatz;1,000;3,00\r\n" +
		"storno-1;Bier;Umsatz;-1,000;3,00\r\n" +
		"transit-1;Geldtransit;Geldtransit;-1,000;500,00\r\n"
	gutReferencesCSV = "BON_ID;POS_ZEILE;REF_TYP;REF_NAME;REF_BON_ID\r\n" +
		"storno-1;;Transaktion;;verkauf-1\r\n"
	gutLinesVatCSV = "BON_ID;UST_SCHLUESSEL;POS_BRUTTO\r\n" +
		"verkauf-1;2;3,50000\r\n" +
		"verkauf-1;1;4,00000\r\n" +
		"storno-1;1;-3,00000\r\n" +
		"transit-1;5;-500,00000\r\n"
	gutTransactionsVatCSV = "BON_ID;UST_SCHLUESSEL;BON_BRUTTO\r\n" +
		"verkauf-1;2;3,50000\r\n" +
		"verkauf-1;1;4,00000\r\n" +
		"storno-1;1;-3,00000\r\n" +
		"transit-1;5;-500,00000\r\n"
	gutTseCSV = "TSE_ID;TSE_SERIAL;TSE_SIG_ALGO;TSE_PUBLIC_KEY;TSE_ZERTIFIKAT_I\r\n" +
		"1;TSE-SN-1;ecdsa-plain-SHA256;PUBKEY==;CERTBASE64\r\n"
	gutAllocationGroupsCSV = "BON_ID;ABRECHNUNGSKREIS\r\n" +
		"verkauf-1;Tisch 1\r\n" +
		"storno-1;Tisch 1\r\n"
)

func gutesInhaltArchiv() []datei {
	return mitAmtlichenTabellen([]datei{
		{name: "index.xml", inhalt: gutesInhaltIndexXML},
		{name: "gdpdu-01-09-2004.dtd", inhalt: "<!-- DTD -->"},
		{name: "transactions.csv", inhalt: gutTransactionsCSV},
		{name: "lines.csv", inhalt: gutLinesCSV},
		{name: "references.csv", inhalt: gutReferencesCSV},
		{name: "lines_vat.csv", inhalt: gutLinesVatCSV},
		{name: "transactions_vat.csv", inhalt: gutTransactionsVatCSV},
		{name: "tse.csv", inhalt: gutTseCSV},
		{name: "allocation_groups.csv", inhalt: gutAllocationGroupsCSV},
	})
}

// --- Good fixture: no findings ---

func TestInhalt_GutesArchivBefundfrei(t *testing.T) {
	befunde, err := PruefenBytes(baueZip(t, gutesInhaltArchiv()))
	if err != nil {
		t.Fatalf("Pruefen: %v", err)
	}
	if len(befunde) != 0 {
		t.Errorf("erwartet befundfrei, erhielt:\n%s", befundText(befunde))
	}
}

// --- Rule 1: Storno references and BON_STORNO ---

func TestInhalt_StornoOhneReferenz(t *testing.T) {
	// The Storno's references.csv row is missing.
	d := ersetze(gutesInhaltArchiv(), "references.csv", "BON_ID;POS_ZEILE;REF_TYP;REF_NAME;REF_BON_ID\r\n")
	befunde, _ := PruefenBytes(baueZip(t, d))
	if !hatBefund(befunde, regelStornoReferenz) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelStornoReferenz, befundText(befunde))
	}
}

func TestInhalt_PfandRuecknahmeOhneReferenz(t *testing.T) {
	// A Warenrücknahme of only Pfand lines is a Storno too.
	lines := strings.Replace(gutLinesCSV, "storno-1;Bier;Umsatz", "storno-1;Pfand Glas;Pfand", 1)
	d := ersetze(gutesInhaltArchiv(), "lines.csv", lines)
	d = ersetze(d, "references.csv", "BON_ID;POS_ZEILE;REF_TYP;REF_NAME;REF_BON_ID\r\n")
	befunde, _ := PruefenBytes(baueZip(t, d))
	if !hatBefund(befunde, regelStornoReferenz) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelStornoReferenz, befundText(befunde))
	}
}

func TestInhalt_StornoMitLeeremRefBonID(t *testing.T) {
	// An empty REF_BON_ID names no original bon.
	kaputt := "BON_ID;POS_ZEILE;REF_TYP;REF_NAME;REF_BON_ID\r\nstorno-1;;Transaktion;;\r\n"
	d := ersetze(gutesInhaltArchiv(), "references.csv", kaputt)
	befunde, _ := PruefenBytes(baueZip(t, d))
	if !hatBefund(befunde, regelStornoReferenz) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelStornoReferenz, befundText(befunde))
	}
}

// TestInhalt_BonStorno derives the expected BON_STORNO from lines.csv and references.csv alone and
// checks both directions: a missing "1" and a wrong one.
func TestInhalt_BonStorno(t *testing.T) {
	const (
		zeilenKopf  = "BON_ID;ARTIKELTEXT;GV_TYP;MENGE;STK_BR\r\n"
		bonKopf     = "BON_ID;BON_TYP;BON_NAME;BON_STORNO;BEDIENER_ID;BEDIENER_NAME;UMS_BRUTTO\r\n"
		referenzen  = "BON_ID;POS_ZEILE;REF_TYP;REF_NAME;REF_BON_ID\r\n"
		verkauf     = "u;Bier;Umsatz;2,000;3,00\r\nu;Brezel;Umsatz;1,000;1,50\r\n"
		rueckgabe   = "u;Pfand Glas;PfandRueckzahlung;-2,000;2,00\r\n"
		bestellung  = "u;Bier;;2,000;3,00\r\n"
		aufUrsprung = "s;;Transaktion;;u\r\n"
	)
	tests := []struct {
		name       string
		ursprung   string
		storno     string
		umsBrutto  string
		referenzen string
		want       string // the expected BON_STORNO of bon "s"
	}{
		{"ganzer Beleg", verkauf, "s;Brezel;Umsatz;-1,000;1,50\r\ns;Bier;Umsatz;-2,000;3,00\r\n", "-7,50", aufUrsprung, "1"},
		{"Teilmenge", verkauf, "s;Brezel;Umsatz;-1,000;1,50\r\ns;Bier;Umsatz;-1,000;3,00\r\n", "-4,50", aufUrsprung, "0"},
		{"Position fehlt", verkauf, "s;Bier;Umsatz;-2,000;3,00\r\n", "-6,00", aufUrsprung, "0"},
		{"anderer Preis", verkauf, "s;Brezel;Umsatz;-1,000;1,00\r\ns;Bier;Umsatz;-2,000;3,00\r\n", "-7,00", aufUrsprung, "0"},
		{"ganze Pfandrückgabe", rueckgabe, "s;Pfand Glas;PfandRueckzahlung;2,000;2,00\r\n", "4,00", aufUrsprung, "1"},
		{"Teil einer Pfandrückgabe", rueckgabe, "s;Pfand Glas;PfandRueckzahlung;1,000;2,00\r\n", "2,00", aufUrsprung, "0"},
		{"Beleg ohne Referenz", verkauf, "s;Bier;Umsatz;2,000;3,00\r\n", "6,00", "", "0"},
	}
	for _, tt := range tests {
		for _, kennzeichen := range []string{"0", "1"} {
			t.Run(tt.name+"/"+kennzeichen, func(t *testing.T) {
				befunde := muessePruefen(t, baueZip(t, ersetze(ersetze(ersetze(gutesInhaltArchiv(),
					"lines.csv", zeilenKopf+tt.ursprung+tt.storno),
					"references.csv", referenzen+tt.referenzen),
					"transactions.csv", bonKopf+"s;Beleg;;"+kennzeichen+";4;maria;"+tt.umsBrutto+"\r\n")))
				if got, want := hatBefund(befunde, "storno-bon-storno-kennzeichen"), kennzeichen != tt.want; got != want {
					t.Errorf("Befund = %t, erwartet %t; Befunde:\n%s", got, want, befundText(befunde))
				}
			})
		}
	}

	t.Run("Korrektur hebt die Bestellung ganz auf und bleibt 0", func(t *testing.T) {
		befunde := muessePruefen(t, baueZip(t, ersetze(ersetze(ersetze(gutesInhaltArchiv(),
			"lines.csv", zeilenKopf+bestellung+"s;Bier;;-2,000;3,00\r\n"),
			"references.csv", referenzen+aufUrsprung),
			"transactions.csv", bonKopf+"s;AVBestellung;;0;4;maria;0,00\r\n")))
		if hatBefund(befunde, "storno-bon-storno-kennzeichen") {
			t.Errorf("erwartet keinen Befund, erhielt:\n%s", befundText(befunde))
		}
	})
	t.Run("Storno einer Pfandrückgabe braucht eine Referenz", func(t *testing.T) {
		befunde := muessePruefen(t, baueZip(t, ersetze(ersetze(ersetze(gutesInhaltArchiv(),
			"lines.csv", zeilenKopf+"s;Pfand Glas;PfandRueckzahlung;1,000;2,00\r\n"),
			"references.csv", referenzen),
			"transactions.csv", bonKopf+"s;Beleg;;0;4;maria;2,00\r\n")))
		if !hatBefund(befunde, "storno-referenz") {
			t.Errorf("erwartet Befund storno-referenz, erhielt:\n%s", befundText(befunde))
		}
	})
}

func TestInhalt_BargeldabflussIstKeinStorno(t *testing.T) {
	// Guards against a false positive: transit-1, a negative Geldtransit bon without reference, is no Storno.
	befunde, _ := PruefenBytes(baueZip(t, gutesInhaltArchiv()))
	for _, b := range befunde {
		if b.Regel == regelStornoReferenz {
			t.Errorf("Bargeldabfluss fälschlich als Storno gewertet: %s", b.String())
		}
	}
}

// --- Rule 2: Kombi tax split ---

func TestInhalt_KombiOhneBonkopfAufteilung(t *testing.T) {
	// lines_vat.csv splits verkauf-1 into both rates; transactions_vat.csv wrongly merges them into one 19 % row.
	kaputt := "BON_ID;UST_SCHLUESSEL;BON_BRUTTO\r\n" +
		"verkauf-1;1;7,50000\r\n" +
		"storno-1;1;-3,00000\r\n"
	d := ersetze(gutesInhaltArchiv(), "transactions_vat.csv", kaputt)
	befunde, _ := PruefenBytes(baueZip(t, d))
	if !hatBefund(befunde, regelKombiSteuer) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelKombiSteuer, befundText(befunde))
	}
}

// --- Rule 3: Bediener fields ---

func TestInhalt_BedienerNameLeer(t *testing.T) {
	kaputt := strings.Replace(gutTransactionsCSV, "verkauf-1;Beleg;;0;4;maria;", "verkauf-1;Beleg;;0;4;;", 1)
	d := ersetze(gutesInhaltArchiv(), "transactions.csv", kaputt)
	befunde, _ := PruefenBytes(baueZip(t, d))
	if !hatBefund(befunde, regelBedienerLeer) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelBedienerLeer, befundText(befunde))
	}
}

func TestInhalt_BedienerIDNichtNumerisch(t *testing.T) {
	// BEDIENER_ID carries the name instead of the user_id.
	kaputt := strings.Replace(gutTransactionsCSV, "verkauf-1;Beleg;;0;4;maria;", "verkauf-1;Beleg;;0;maria;maria;", 1)
	d := ersetze(gutesInhaltArchiv(), "transactions.csv", kaputt)
	befunde, _ := PruefenBytes(baueZip(t, d))
	if !hatBefund(befunde, regelBedienerIDNumerisch) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelBedienerIDNumerisch, befundText(befunde))
	}
}

// --- Rule 4: Tagesabschluss bon ---

func TestInhalt_TagesabschlussFalscherBonName(t *testing.T) {
	kaputt := strings.Replace(gutTransactionsCSV, "abschluss-1;AVSonstige;Tagesabschluss;", "abschluss-1;AVSonstige;Kassenschnitt;", 1)
	d := ersetze(gutesInhaltArchiv(), "transactions.csv", kaputt)
	befunde, _ := PruefenBytes(baueZip(t, d))
	if !hatBefund(befunde, regelTagesabschlussName) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelTagesabschlussName, befundText(befunde))
	}
}

// --- Rule 5: TSE master data ---

func TestInhalt_TSEStammdatenUnvollstaendig(t *testing.T) {
	// Public key and certificate are missing, the default of an unconfigured TSE.
	kaputt := "TSE_ID;TSE_SERIAL;TSE_SIG_ALGO;TSE_PUBLIC_KEY;TSE_ZERTIFIKAT_I\r\n" +
		"1;TSE-SN-1;ecdsa-plain-SHA256;;\r\n"
	d := ersetze(gutesInhaltArchiv(), "tse.csv", kaputt)
	befunde, _ := PruefenBytes(baueZip(t, d))
	if !hatBefund(befunde, regelTSEStammdaten) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelTSEStammdaten, befundText(befunde))
	}
}

// --- Rule 6: Abrechnungskreis ---

func TestInhalt_AbrechnungskreisLeer(t *testing.T) {
	kaputt := "BON_ID;ABRECHNUNGSKREIS\r\nverkauf-1;\r\nstorno-1;Tisch 1\r\n"
	d := ersetze(gutesInhaltArchiv(), "allocation_groups.csv", kaputt)
	befunde, _ := PruefenBytes(baueZip(t, d))
	if !hatBefund(befunde, regelAbrechnungskreis) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelAbrechnungskreis, befundText(befunde))
	}
}

func TestInhalt_AbrechnungskreisOhneBonkopf(t *testing.T) {
	// An Abrechnungskreis row points at a BON_ID without Bonkopf.
	kaputt := "BON_ID;ABRECHNUNGSKREIS\r\nverkauf-1;Tisch 1\r\nunbekannt-9;Tisch 2\r\n"
	d := ersetze(gutesInhaltArchiv(), "allocation_groups.csv", kaputt)
	befunde, _ := PruefenBytes(baueZip(t, d))
	if !hatBefund(befunde, regelAbrechnungskreis) {
		t.Errorf("erwartet Befund %q, erhielt:\n%s", regelAbrechnungskreis, befundText(befunde))
	}
}
