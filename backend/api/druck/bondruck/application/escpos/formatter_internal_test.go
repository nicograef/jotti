package escpos

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/makiuchi-d/gozxing/qrcode/decoder"
	"github.com/makiuchi-d/gozxing/qrcode/encoder"
)

func TestTruncate_KeepsShortStringUnchanged(t *testing.T) {
	if got := truncate("Maria", 24); got != "Maria" {
		t.Errorf("kurzer Name sollte unveraendert bleiben; got %q", got)
	}
}

func TestTruncate_CountsRunesNotBytes(t *testing.T) {
	// 24 Umlaute = 48 Bytes, aber nur 24 Runen -> darf nicht gekürzt werden.
	name := strings.Repeat("ä", 24)
	if got := truncate(name, 24); got != name {
		t.Errorf("24 Runen sollten nicht gekuerzt werden; got %d Runen", utf8.RuneCountInString(got))
	}
}

func TestTruncate_CutsOnRuneBoundary(t *testing.T) {
	name := strings.Repeat("ä", 30) // 30 Runen, 60 Bytes
	got := truncate(name, 24)

	if !utf8.ValidString(got) {
		t.Errorf("truncate erzeugte ungueltiges UTF-8: %q", got)
	}
	if utf8.RuneCountInString(got) != 24 {
		t.Errorf("Ergebnis sollte 24 Runen haben; got %d", utf8.RuneCountInString(got))
	}
}

func TestWrapLine_CountsRunesNotBytes(t *testing.T) {
	// "ääää öööö": 9 Runen, 17 Bytes. Bei Breite 10 runenbasiert kein Umbruch.
	if got := wrapLine("ääää öööö", 10); strings.Contains(got, "\n") {
		t.Errorf("runenbasiert sollte bei Breite 10 kein Umbruch erfolgen; got %q", got)
	}
}

func TestWrapLine_BreaksOnWordBoundary(t *testing.T) {
	// "aaaa bbbb cccc" bei Breite 9 -> Umbruch vor "cccc".
	if got := wrapLine("aaaa bbbb cccc", 9); !strings.Contains(got, "\n") {
		t.Errorf("erwartet Umbruch bei Breite 9; got %q", got)
	}
}

func TestWrapLine_LangesWortBrichtHart(t *testing.T) {
	cases := []struct{ in, want string }{
		{"abcdefghijkl", "abcde\nfghij\nkl"},
		{"2x abcdefgh i", "2x ab\ncdefg\nh i"},
		{"abcd efghijkl", "abcd\nefghi\njkl"},
		{"abcde fghij k", "abcde\nfghij\nk"},
	}
	for _, tc := range cases {
		if got := wrapLine(tc.in, 5); got != tc.want {
			t.Errorf("wrapLine(%q, 5) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestPrintable_ErsetztZeichenOhneCP437(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"Crêpes à la Müller", "Crêpes à la Müller"},
		{"K\u00e4se a\u0308", "Käse ä"},
		{"Dvořák Łukasz", "Dvorák ?ukasz"},
		{"Bier 🍺\u200d, bitte", "Bier ?, bitte"},
		{"Ma\u00adria", "Maria"},
		{"Ohne\tZwiebeln\r\nscharf\x1b\x00\x7f!", "Ohne Zwiebeln  scharf!"},
	}
	for _, tc := range cases {
		if got := printable(tc.in); got != tc.want {
			t.Errorf("printable(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestQRVersionForLengthM_WieEncoder(t *testing.T) {
	for payloadLen := 1; payloadLen <= 600; payloadLen++ {
		// A lowercase letter forces byte mode.
		code, err := encoder.Encoder_encode(strings.Repeat("a", payloadLen), decoder.ErrorCorrectionLevel_M, nil)
		if err != nil {
			t.Fatalf("Encoder bei %d Byte: %v", payloadLen, err)
		}
		if got, want := qrVersionForLengthM(payloadLen), code.GetVersion().GetVersionNumber(); got != want {
			t.Errorf("qrVersionForLengthM(%d) = %d, der Encoder wählt %d", payloadLen, got, want)
		}
	}
}

func TestQRModuleSizeByte_500BytePayload_UsesSize6(t *testing.T) {
	// V17 (504 Bytes): Matrix 85 Module + 8 Ruhezone = 93 Module.
	// 93 * 6 = 558 Dots <= 576 Dots -> Modulgröße 6.
	if got := qrModuleSizeByte(500); got != 6 {
		t.Errorf("qrModuleSizeByte(500) = %d, want 6 (93 Module * 6 = 558 <= 576 Dots)", got)
	}
}

func TestQRModuleSizeByte_505BytePayload_UsesSize5(t *testing.T) {
	// V18 (560 Bytes): Matrix 89 Module + 8 Ruhezone = 97 Module.
	// 97 * 6 = 582 Dots > 576 -> Modulgröße 5: 97 * 5 = 485 <= 576 Dots.
	if got := qrModuleSizeByte(505); got != 5 {
		t.Errorf("qrModuleSizeByte(505) = %d, want 5 (97 Module * 6 = 582 > 576; * 5 = 485 <= 576)", got)
	}
}

func TestQRModuleSizeByte_AllLengthsUpTo600_FitWithin576Dots(t *testing.T) {
	for payloadLen := 1; payloadLen <= 600; payloadLen++ {
		v := qrVersionForLengthM(payloadLen)
		size := qrModuleSizeByte(payloadLen)
		totalModules := 4*v + 17 + 8
		dotsWide := totalModules * int(size)
		if dotsWide > 576 {
			t.Errorf("payload %d Byte: Version %d, Modulgroesse %d -> %d Dots > 576",
				payloadLen, v, size, dotsWide)
		}
	}
}
