package dsfinvkpruefung

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
)

// The two published examples: the fiskaly SIGN DE API (SHA-256, brainpoolP256r1, DER signature)
// and DSFinV-K 2.4 Anhang I (SHA-384, brainpoolP384r1, signature as r‖s).
const (
	beispielFiskaly = "V0;955002-00;Kassenbeleg-V1;Beleg^0.00_2.55_0.00_0.00_0.00^2.55:Bar;18;112;2019-07-10T18:41:04.000Z;2019-07-10T18:41:04.000Z;ecdsa-plain-SHA256;unixTime;" +
		"MEQCIAy4P9k+7x9saDO0uRZ4El8QwN+qTgYiv1DIaJIMWRiuAiAt+saFDGjK2Yi5Cxgy7PprXQ5O0seRgx4ltdpW9REvwA==;" +
		"BHhWOeisRpPBTGQ1W4VUH95TXx2GARf8e2NYZXJoInjtGqnxJ8sZ3CQpYgjI+LYEmW5A37sLWHsyU7nSJUBemyU="

	amtlicheSignatur     = "K8zsZ6NjsBzo/Yd3Hba84aH3oT+c4Og5VcfJ7s6Dxz7UmAwtcKmzW16OkS/lm8pDE/37JHoRlYofUTLNF+9bY5Jv7C2P4nuEaHwlVarbiJs3bYlgQmIXQDZnf+8FhfBm"
	amtlicherSchluessel  = "BBXNYQErM4d9sk9Iy+0T6A4sdTocijml5X78Gq/At2uXTcs/3bZNNpyuHd+dpmY59yLh0xZcr9osHhkDAxsQumgjmtb3d9GIVnTaPCslEki84P1iHPiHKHfcszeQajPk3A=="
	amtlicheSeriennummer = "bf1b13c1cf8a6f7958c190201daf9e18b850cf2cdc0885078d48868f625955e3"
	beispielAmtlich      = "V0;AMA-2642;Kassenbeleg-V1;Beleg^4.05_3.00_0.00_0.00_0.00^7.05:Bar;13;44131;2019-11-22T11:29:48.000Z;2019-11-22T11:29:49.000Z;ecdsa-plain-SHA384;unixTime;" +
		amtlicheSignatur + ";" + amtlicherSchluessel
)

func TestPruefeSignaturQR(t *testing.T) {
	bestellung := selbstSignierterText(t)
	tests := []struct {
		name    string
		text    string
		gueltig bool
	}{
		{"fiskaly", beispielFiskaly, true},
		{"fiskaly mit anderem Betrag", strings.Replace(beispielFiskaly, "_2.55_", "_2.56_", 1), false},
		{"fiskaly mit anderem Zähler", strings.Replace(beispielFiskaly, ";112;", ";113;", 1), false},
		{"fiskaly mit fremdem Schlüssel", beispielFiskaly[:strings.LastIndex(beispielFiskaly, ";")+1] + bestellung[strings.LastIndex(bestellung, ";")+1:], false},
		{"amtlich", beispielAmtlich, true},
		{"amtlich mit anderem Betrag", strings.Replace(beispielAmtlich, "^4.05_", "^4.06_", 1), false},
		{"amtlich mit anderem Zähler", strings.Replace(beispielAmtlich, ";44131;", ";44132;", 1), false},
		{"amtlich mit verändertem Schlüssel", strings.Replace(beispielAmtlich, ";BBXN", ";BBXO", 1), false},
		{"Bestellung mit Semikolon", bestellung, true},
		{"Bestellung mit anderer Menge", strings.Replace(bestellung, `;2;"Bier`, `;3;"Bier`, 1), false},
		{"zu wenige Felder", "V0;AMA-2642;Kassenbeleg-V1", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := PruefeSignaturQR(tt.text); (err == nil) != tt.gueltig {
				t.Errorf("Fehler = %v, erwartet gültig = %t", err, tt.gueltig)
			}
		})
	}
}

// selbstSignierterText signs a Bestellung-V1 on P-256. The message is written out byte by byte,
// so it checks the TLV encoding independently; transaction 200 needs a leading zero byte.
func selbstSignierterText(t *testing.T) string {
	t.Helper()
	const processData = "2;\"Bier; 0,5l\";4.50\r1;\"Brezel \"\"groß\"\"\";1.50"
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	schluessel, err := key.PublicKey.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	seriennummer := sha256.Sum256(schluessel)
	nachricht := "\x02\x01\x02" +
		"\x06\x09\x04\x00\x7f\x00\x07\x03\x07\x01\x01" +
		"\x80\x11FinishTransaction" +
		"\x81\x07KASSE-1" +
		"\x82" + string(rune(len(processData))) + processData +
		"\x83\x0dBestellung-V1" +
		"\x85\x02\x00\xc8" +
		"\x04\x20" + string(seriennummer[:]) +
		"\x30\x0c\x06\x0a\x04\x00\x7f\x00\x07\x01\x01\x04\x01\x03" +
		"\x02\x02\x01\x2c" +
		"\x02\x04\x6a\x31\x3a\xc1"
	hash := sha256.Sum256([]byte(nachricht))
	signatur, err := ecdsa.SignASN1(rand.Reader, key, hash[:])
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("V0;KASSE-1;Bestellung-V1;%s;200;300;2026-06-16T12:00:00.000Z;2026-06-16T12:00:01.000Z;ecdsa-plain-SHA256;unixTime;%s;%s",
		processData, base64.StdEncoding.EncodeToString(signatur), base64.StdEncoding.EncodeToString(schluessel))
}

// amtlichesArchiv is an export with the values of the official example AMA-2642 and a signed
// Tagesabschluss, whose processData no export holds.
func amtlichesArchiv() []datei {
	var index strings.Builder
	index.WriteString(`<?xml version="1.0" encoding="utf-8"?><!DOCTYPE DataSet SYSTEM "gdpdu-01-09-2004.dtd"><DataSet><Version>1.0</Version><Media>`)
	dateien := []datei{{name: "gdpdu-01-09-2004.dtd", inhalt: "<!-- DTD -->"}}
	for _, tabelle := range []datei{
		{"transactions.csv", "BON_ID;BON_TYP;BON_NAME;BON_STORNO;BEDIENER_ID;BEDIENER_NAME;UMS_BRUTTO\r\n" +
			"bon-1;Beleg;;0;1;anna;7,05\r\nabschluss-1;AVSonstige;Tagesabschluss;0;1;anna;0,00\r\nbon-2;Beleg;;0;1;anna;0,00\r\n"},
		{"cashregister.csv", "Z_KASSE_ID;KASSE_SERIENNR\r\nK1;AMA-2642\r\n"},
		{"tse.csv", "TSE_ID;TSE_SERIAL;TSE_SIG_ALGO;TSE_ZEITFORMAT;TSE_PUBLIC_KEY;TSE_ZERTIFIKAT_I\r\n" +
			"1;" + amtlicheSeriennummer + ";ecdsa-plain-SHA384;unixTime;" + amtlicherSchluessel + ";CERT\r\n"},
		{"transactions_vat.csv", "BON_ID;UST_SCHLUESSEL;BON_BRUTTO\r\nbon-1;1;4,05\r\nbon-1;2;3,00\r\n"},
		{"datapayment.csv", "BON_ID;ZAHLART_TYP;BASISWAEH_BETRAG\r\nbon-1;Bar;7,05\r\nbon-1;Unbar;0,00\r\n"},
		{"transactions_tse.csv", "Z_KASSE_ID;BON_ID;TSE_ID;TSE_TANR;TSE_TA_START;TSE_TA_ENDE;TSE_TA_VORGANGSART;TSE_TA_SIGZ;TSE_TA_SIG;TSE_TA_FEHLER\r\n" +
			"K1;bon-1;1;13;2019-11-22T11:29:48.000Z;2019-11-22T11:29:49.000Z;Kassenbeleg-V1;44131;" + amtlicheSignatur + ";\r\n" +
			"K1;abschluss-1;1;14;2019-11-22T12:00:00.000Z;2019-11-22T12:00:01.000Z;SonstigerVorgang;44133;" + amtlicheSignatur + ";\r\n" +
			"K1;bon-2;1;;;;;;;TSE ausgefallen\r\n"},
	} {
		fmt.Fprintf(&index, `<Table><URL>%s</URL><UTF8 /><DecimalSymbol>,</DecimalSymbol><Range><From>2</From></Range><VariableLength>`+
			`<ColumnDelimiter>;</ColumnDelimiter><RecordDelimiter>&#xD;&#xA;</RecordDelimiter><TextEncapsulator>"</TextEncapsulator>`, tabelle.name)
		kopf, _, _ := strings.Cut(tabelle.inhalt, "\r\n")
		for spalte := range strings.SplitSeq(kopf, ";") {
			fmt.Fprintf(&index, `<VariableColumn><Name>%s</Name><AlphaNumeric /></VariableColumn>`, spalte)
		}
		index.WriteString(`</VariableLength></Table>`)
		dateien = append(dateien, tabelle)
	}
	index.WriteString(`</Media></DataSet>`)
	return mitAmtlichenTabellen(append(dateien, datei{name: "index.xml", inhalt: index.String()}))
}

func TestPruefeSignaturen(t *testing.T) {
	ersetzeIn := func(name, alt, neu string) []datei {
		dateien := amtlichesArchiv()
		for i := range dateien {
			if dateien[i].name == name {
				dateien[i].inhalt = strings.Replace(dateien[i].inhalt, alt, neu, 1)
			}
		}
		return dateien
	}
	falscheSignatur := `[tse-signatur] "transactions_tse.csv": Bon "bon-1": falsche Signatur für diese Daten (Kurve brainpoolP384r1)`
	tests := []struct {
		name    string
		dateien []datei
		gueltig int
		befund  string
	}{
		{"amtliche Werte", amtlichesArchiv(), 1, ""},
		{"geänderter Umsatz", ersetzeIn("transactions_vat.csv", "4,05", "4,06"), 0, falscheSignatur},
		{"geänderte Zahlung", ersetzeIn("datapayment.csv", "7,05", "7,06"), 0, falscheSignatur},
		{"andere Kasse", ersetzeIn("cashregister.csv", "AMA-2642", "AMA-2643"), 0, falscheSignatur},
		{"falsche TSE-Seriennummer", ersetzeIn("tse.csv", amtlicheSeriennummer, "00"), 0,
			`[tse-signatur] "transactions_tse.csv": Bon "bon-1": TSE_SERIAL "00" ist nicht der Hash des öffentlichen Schlüssels (` + amtlicheSeriennummer + `)`},
		{"Signatur und Fehlertext geleert", ersetzeIn("transactions_tse.csv", amtlicheSignatur+";\r\n", ";\r\n"), 0,
			`[tse-signatur] "transactions_tse.csv": Bon "bon-1": weder Signatur noch TSE_TA_FEHLER`},
		{"Verkauf als SonstigerVorgang", ersetzeIn("transactions_tse.csv", "Kassenbeleg-V1", "SonstigerVorgang"), 0,
			`[tse-signatur] "transactions_tse.csv": Bon "bon-1": SonstigerVorgang an einem Bon mit BON_TYP "Beleg", erlaubt ist nur "AVSonstige"`},
		{"Signaturzeile gelöscht", ersetzeIn("transactions_tse.csv",
			"K1;bon-1;1;13;2019-11-22T11:29:48.000Z;2019-11-22T11:29:49.000Z;Kassenbeleg-V1;44131;"+amtlicheSignatur+";\r\n", ""), 0,
			`[tse-signatur] "transactions_tse.csv": Bon "bon-1": keine Zeile in transactions_tse.csv`},
		{"doppelte Transaktionsnummer", ersetzeIn("transactions_tse.csv", "abschluss-1;1;14;", "abschluss-1;1;13;"), 1,
			`[tse-signatur] "transactions_tse.csv": TSE "1": TSE_TANR "13" steht an Bon "bon-1" und "abschluss-1"`},
		{"doppelter Signaturzähler", ersetzeIn("transactions_tse.csv", ";44133;", ";44131;"), 1,
			`[tse-signatur] "transactions_tse.csv": TSE "1": TSE_TA_SIGZ "44131" steht an Bon "bon-1" und "abschluss-1"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ergebnis, err := PruefeSignaturen(baueZip(t, tt.dateien))
			if err != nil {
				t.Fatalf("PruefeSignaturen: %v", err)
			}
			if ergebnis.Gueltig != tt.gueltig || ergebnis.NichtPruefbar != 1 {
				t.Errorf("gültig = %d, nicht prüfbar = %d, erwartet %d und 1", ergebnis.Gueltig, ergebnis.NichtPruefbar, tt.gueltig)
			}
			if got := strings.TrimSuffix(befundText(ergebnis.Befunde), "\n"); got != tt.befund {
				t.Errorf("Befunde = %q, erwartet %q", got, tt.befund)
			}
		})
	}
}

func TestPruefeSignaturen_TabelleFehlt(t *testing.T) {
	d := entferne(amtlichesArchiv(), "transactions_tse.csv")
	for i := range d {
		d[i].inhalt = strings.Replace(d[i].inhalt, "<URL>transactions_tse.csv</URL>", "<URL>eigene.csv</URL>", 1)
	}
	ergebnis, err := PruefeSignaturen(baueZip(t, d))
	if err != nil {
		t.Fatal(err)
	}
	if got := befundText(ergebnis.Befunde); !strings.Contains(got, `"transactions_tse.csv": Tabelle fehlt`) {
		t.Errorf("Befunde = %q, erwartet die fehlende Tabelle", got)
	}
}

// TestPruefeSignaturen_Bestellung rebuilds a Bestellung-V1 from lines.csv: line order, ';' and doubled quotes.
func TestPruefeSignaturen_Bestellung(t *testing.T) {
	felder := strings.Split(selbstSignierterText(t), ";")
	signatur, schluessel := felder[len(felder)-2], felder[len(felder)-1]
	roh, err := base64.StdEncoding.DecodeString(schluessel)
	if err != nil {
		t.Fatal(err)
	}
	daten := func(menge string) map[string]tabellendaten {
		return map[string]tabellendaten{
			"cashregister.csv": tabelle([]string{"Z_KASSE_ID", "KASSE_SERIENNR"}, []string{"K1", "KASSE-1"}),
			"tse.csv": tabelle([]string{"TSE_ID", "TSE_SERIAL", "TSE_SIG_ALGO", "TSE_ZEITFORMAT", "TSE_PUBLIC_KEY"},
				[]string{"1", fmt.Sprintf("%x", sha256.Sum256(roh)), "ecdsa-plain-SHA256", "unixTime", schluessel}),
			"lines.csv": tabelle([]string{"BON_ID", "ARTIKELTEXT", "MENGE", "STK_BR"},
				[]string{"b", "Bier; 0,5l", menge, "4,50"}, []string{"anderer", "Bier", "1,000", "4,50"}, []string{"b", `Brezel "groß"`, "1,000", "1,50"}),
			"transactions_tse.csv": tabelle([]string{"Z_KASSE_ID", "BON_ID", "TSE_ID", "TSE_TANR", "TSE_TA_ENDE", "TSE_TA_VORGANGSART", "TSE_TA_SIGZ", "TSE_TA_SIG"},
				[]string{"K1", "b", "1", "200", "2026-06-16T12:00:01.000Z", "Bestellung-V1", "300", signatur}),
		}
	}
	gut := daten("2,000")
	if err := pruefeSignaturzeile(gut, gut["transactions_tse.csv"].zeilen[0]); err != nil {
		t.Errorf("gültige Bestellung: %v", err)
	}
	falsch := daten("-2,000")
	if err := pruefeSignaturzeile(falsch, falsch["transactions_tse.csv"].zeilen[0]); err == nil {
		t.Error("geänderte Menge: erwartet einen Fehler")
	}
}

func tabelle(spalten []string, zeilen ...[]string) tabellendaten {
	out := tabellendaten{spalten: map[string]int{}, zeilen: zeilen}
	for i, s := range spalten {
		out.spalten[s] = i
	}
	return out
}
