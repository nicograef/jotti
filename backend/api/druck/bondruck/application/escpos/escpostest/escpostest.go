// Package escpostest reads a Bon the way an 80 mm printer does: text becomes a character raster,
// the QR command an image. Only test files import it.
package escpostest

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"strings"

	"github.com/makiuchi-d/gozxing/qrcode/decoder"
	"github.com/makiuchi-d/gozxing/qrcode/encoder"
	"golang.org/x/text/encoding/charmap"
)

const ruhezone = 4 // Module je Seite

// Geraet is what a printer offers.
type Geraet struct {
	Spalten     int              // characters of font A per line
	Punkte      int              // print width
	Codepage0   *charmap.Charmap // selected by ESC t 0
	QRCode      bool             // GS ( k
	Teilschnitt bool             // GS V B
}

// Schmal80mm is the narrowest 80 mm printer jotti supports.
var Schmal80mm = Geraet{Spalten: 42, Punkte: 512, Codepage0: charmap.CodePage437, QRCode: true, Teilschnitt: true}

// Bon is the printed result.
//
// Each Raster line starts with three marker columns: "F" (bold) or blank, "H" (double height) or
// blank, blank. Up to 42 print columns follow; a double-width character takes two, itself and a
// blank. Trailing blanks are cut, so an empty line has no characters. "[QR-Code …]" and
// "[Schnitt]" stand for the QR symbol and the cut.
type Bon struct {
	Raster  string
	QRCodes []*image.Gray
}

type stil struct {
	zentriert, fett, hoch, breit bool
}

type drucker struct {
	geraet  Geraet
	raster  strings.Builder
	qrCodes []*image.Gray

	stil
	pc437 bool
	zeile []rune

	qrModell2, qrStufeM bool
	qrModulgroesse      int
	qrDaten             []byte
}

// Lies prints on Schmal80mm.
func Lies(payload []byte) (Bon, error) {
	return LiesAuf(Schmal80mm, payload)
}

// LiesAuf runs the payload command by command and fails on the first one the printer does not know,
// on a line wider than the paper and on a QR code that does not fit.
func LiesAuf(geraet Geraet, payload []byte) (Bon, error) {
	d := drucker{geraet: geraet}
	for pos := 0; pos < len(payload); {
		n, err := d.schritt(payload[pos:])
		if err != nil {
			return Bon{}, fmt.Errorf("byte %d: %w", pos, err)
		}
		pos += n
	}
	if len(d.zeile) > 0 {
		return Bon{}, fmt.Errorf("letzte Zeile ohne Zeilenvorschub: %q", string(d.zeile))
	}
	return Bon{Raster: d.raster.String(), QRCodes: d.qrCodes}, nil
}

// schritt executes the first command or character of rest and returns its length.
func (d *drucker) schritt(rest []byte) (int, error) {
	switch b := rest[0]; {
	case b == '\n':
		d.zeilenvorschub()
		return 1, nil
	case b >= 0x20 && b != 0x7F:
		return 1, d.zeichen(b)
	}
	// A printer applies alignment only at the line start, and the raster marks whole lines.
	if len(d.zeile) > 0 {
		return 0, fmt.Errorf("befehl % X mitten in der Zeile %q", rest[:min(len(rest), 4)], string(d.zeile))
	}
	for _, bef := range befehle {
		if bytes.HasPrefix(rest, []byte(bef.bytes)) {
			return len(bef.bytes), bef.wirkung(d)
		}
	}
	if bytes.HasPrefix(rest, []byte("\x1D(k")) {
		return d.qrBefehl(rest)
	}
	return 0, fmt.Errorf("unbekannter Befehl % X", rest[:min(len(rest), 4)])
}

// befehle spells the bytes out instead of using the constants of escpos: a typo there must fail.
var befehle = []struct {
	bytes   string
	wirkung func(*drucker) error
}{
	{"\x1B@", func(d *drucker) error { d.stil, d.pc437 = stil{}, false; return nil }},
	{"\x1Bt\x00", func(d *drucker) error { d.pc437 = true; return nil }},
	{"\x1Ba\x00", func(d *drucker) error { d.zentriert = false; return nil }},
	{"\x1Ba\x01", func(d *drucker) error { d.zentriert = true; return nil }},
	{"\x1BE\x00", func(d *drucker) error { d.fett = false; return nil }},
	{"\x1BE\x01", func(d *drucker) error { d.fett = true; return nil }},
	{"\x1D!\x00", func(d *drucker) error { d.hoch, d.breit = false, false; return nil }},
	{"\x1D!\x01", func(d *drucker) error { d.hoch, d.breit = true, false; return nil }},
	{"\x1D!\x11", func(d *drucker) error { d.hoch, d.breit = true, true; return nil }},
	{"\x1D(k\x04\x001A2\x00", func(d *drucker) error { d.qrModell2 = true; return nil }},
	{"\x1D(k\x03\x001E1", func(d *drucker) error { d.qrStufeM = true; return nil }},
	{"\x1D(k\x03\x001Q0", (*drucker).druckeQRCode},
	{"\x1DVB\x00", (*drucker).schneide},
}

func (d *drucker) schneide() error {
	if !d.geraet.Teilschnitt {
		return errors.New("der Drucker kennt GS V B nicht")
	}
	d.raster.WriteString("   [Schnitt]\n")
	return nil
}

func (d *drucker) zeichen(b byte) error {
	if !d.pc437 {
		return fmt.Errorf("text 0x%02X vor der Wahl der Codepage", b)
	}
	d.zeile = append(d.zeile, d.geraet.Codepage0.DecodeByte(b))
	if d.breit {
		d.zeile = append(d.zeile, ' ')
	}
	if len(d.zeile) > d.geraet.Spalten {
		return fmt.Errorf("zeile breiter als %d Spalten: %q", d.geraet.Spalten, string(d.zeile))
	}
	return nil
}

func (d *drucker) zeilenvorschub() {
	text := string(d.zeile)
	if d.zentriert {
		text = strings.Repeat(" ", (d.geraet.Spalten-len(d.zeile))/2) + text
	}
	marke := []byte("   ")
	if d.fett {
		marke[0] = 'F'
	}
	if d.hoch {
		marke[1] = 'H'
	}
	if strings.TrimSpace(text) == "" {
		marke = nil
	}
	d.raster.WriteString(strings.TrimRight(string(marke)+text, " "))
	d.raster.WriteByte('\n')
	d.zeile = d.zeile[:0]
}

// qrBefehl executes the GS ( k pL pH cn fn … commands with a variable part, module size and data;
// the length counts from cn.
func (d *drucker) qrBefehl(rest []byte) (int, error) {
	if len(rest) < 8 {
		return 0, errors.New("QR-Befehl abgeschnitten")
	}
	laenge := int(rest[3]) + 256*int(rest[4])
	if laenge < 3 || laenge > len(rest)-5 {
		return 0, fmt.Errorf("QR-Befehl nennt %d Bytes, %d folgen", laenge, len(rest)-5)
	}
	parameter := rest[7 : 5+laenge]
	switch kopf := string(rest[5:7]); {
	case kopf == "1C" && len(parameter) == 1 && parameter[0] >= 1 && parameter[0] <= 16:
		d.qrModulgroesse = int(parameter[0])
	case kopf == "1P" && parameter[0] == '0':
		d.qrDaten = parameter[1:]
	default:
		return 0, fmt.Errorf("unbekannter QR-Befehl % X", rest[:min(5+laenge, 12)])
	}
	return 5 + laenge, nil
}

func (d *drucker) druckeQRCode() error {
	if !d.geraet.QRCode {
		return errors.New("der Drucker kennt GS ( k nicht")
	}
	if !d.qrModell2 || !d.qrStufeM || d.qrModulgroesse == 0 || len(d.qrDaten) == 0 {
		return errors.New("QR-Code ohne Modell, Modulgröße, Fehlerkorrektur oder Daten")
	}
	code, err := encoder.Encoder_encode(string(d.qrDaten), decoder.ErrorCorrectionLevel_M, nil)
	if err != nil {
		return fmt.Errorf("QR-Code: %w", err)
	}
	module := code.GetMatrix().GetWidth()
	kante := (module + 2*ruhezone) * d.qrModulgroesse
	if kante > d.geraet.Punkte {
		return fmt.Errorf("QR-Code %d Punkte breit, das Papier fasst %d", kante, d.geraet.Punkte)
	}
	links := 0
	if d.zentriert {
		links = (d.geraet.Punkte - kante) / 2
	}
	d.qrCodes = append(d.qrCodes, zeichneQRCode(code.GetMatrix(), d.qrModulgroesse, links, d.geraet.Punkte))

	d.zeile = []rune(fmt.Sprintf("[QR-Code %dx%d Module, %d Punkte je Modul]", module, module, d.qrModulgroesse))
	d.zeilenvorschub()
	return nil
}

func zeichneQRCode(matrix *encoder.ByteMatrix, modulgroesse, links, breite int) *image.Gray {
	module := matrix.GetWidth()
	bild := image.NewGray(image.Rect(0, 0, breite, (module+2*ruhezone)*modulgroesse))
	draw.Draw(bild, bild.Bounds(), image.White, image.Point{}, draw.Src)
	for y := range module {
		for x := range module {
			if matrix.Get(x, y) != 1 {
				continue
			}
			ecke := image.Pt(links+(x+ruhezone)*modulgroesse, (y+ruhezone)*modulgroesse)
			punkt := image.Rectangle{Min: ecke, Max: ecke.Add(image.Pt(modulgroesse, modulgroesse))}
			draw.Draw(bild, punkt, image.Black, image.Point{}, draw.Src)
		}
	}
	return bild
}
