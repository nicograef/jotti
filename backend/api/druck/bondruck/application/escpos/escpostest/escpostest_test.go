package escpostest_test

import (
	"strings"
	"testing"

	"github.com/nicograef/jotti/backend/api/druck/bondruck/application/escpos/escpostest"
)

const kopf = "\x1B@\x1Bt\x00"

func pruefeFehler(t *testing.T, payload, want string) {
	t.Helper()
	_, err := escpostest.Lies([]byte(payload))
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("Lies(%q): Fehler %v, want %q", payload, err, want)
	}
}

func TestLies_UnbekannterBefehl(t *testing.T) {
	for payload, want := range map[string]string{
		kopf + "Bier\n\x1Bd\x05":              "byte 10: unbekannter Befehl 1B 64 05",
		kopf + "\x1Bt\x06":                    "unbekannter Befehl 1B 74 06",
		kopf + "\x07":                         "unbekannter Befehl 07",
		kopf + "\x1D(k\x03\x00\x31\x45\x30":   "unbekannter QR-Befehl 1D 28 6B 03 00 31 45 30",
		kopf + "\x1D(k\xFF\x00\x31\x50\x30V0": "QR-Befehl nennt 255 Bytes, 5 folgen",
	} {
		pruefeFehler(t, payload, want)
	}
}

func TestLies_ZuBreiteZeile(t *testing.T) {
	const zuBreit = "zeile breiter als 48 Spalten"
	pruefeFehler(t, kopf+strings.Repeat("x", 49)+"\n", zuBreit)
	pruefeFehler(t, kopf+"\x1D!\x11"+strings.Repeat("x", 25)+"\n", zuBreit)

	bon, err := escpostest.Lies([]byte(kopf + strings.Repeat("x", 48) + "\n"))
	if err != nil {
		t.Fatalf("48 Zeichen passen: %v", err)
	}
	if want := "   " + strings.Repeat("x", 48) + "\n"; bon.Raster != want {
		t.Errorf("Raster %q, want %q", bon.Raster, want)
	}
}

// Version 18 has 89 modules; with the quiet zone and 6 dots per module it needs 582 dots.
func TestLies_ZuBreiterQRCode(t *testing.T) {
	pruefeFehler(t, kopf+
		"\x1D(k\x04\x00\x31\x41\x32\x00"+
		"\x1D(k\x03\x00\x31\x43\x06"+
		"\x1D(k\x03\x00\x31\x45\x31"+
		"\x1D(k\xFC\x01\x31\x50\x30"+strings.Repeat("x", 505)+
		"\x1D(k\x03\x00\x31\x51\x30",
		"QR-Code 582 Punkte breit, das Papier fasst 576")
}
