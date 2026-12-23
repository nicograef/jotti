// Command dateiinfo schreibt die Windows-Ressourcen von jotti.exe als COFF-Objekt, das der Go-Linker
// einbindet: das Manifest und die Dateieigenschaften mit Produktname, Version und Copyright.
// scripts/einzeldatei-build.sh ruft es vor jedem Bau auf.
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"os"
	"unicode/utf16"
)

const (
	typVersion  = 16
	typManifest = 24
	deutsch     = 0x0407
	unicodeCP   = 0x04b0
	verzeichnis = 0x80000000 // Der Eintrag zeigt auf ein weiteres Verzeichnis.
)

type ressource struct {
	typ   uint32
	daten []byte
}

func main() {
	version := flag.String("version", "dev", "Version in den Dateieigenschaften")
	copyright := flag.String("copyright", "", "Copyright-Zeile")
	manifest := flag.String("manifest", "", "Manifest (XML)")
	ziel := flag.String("o", "", "Ziel (.syso)")
	flag.Parse()

	xml, err := os.ReadFile(*manifest)
	if err == nil {
		err = os.WriteFile(*ziel, objekt([]ressource{
			{typVersion, dateieigenschaften(*version, *copyright)},
			{typManifest, xml},
		}), 0o600)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// schreibe hängt Werte fester Breite in Little Endian an; ein bytes.Buffer meldet keinen Fehler.
func schreibe(b *bytes.Buffer, werte ...any) {
	for _, wert := range werte {
		_ = binary.Write(b, binary.LittleEndian, wert)
	}
}

func fuelleAuf(b *bytes.Buffer, breite int) {
	for b.Len()%breite != 0 {
		b.WriteByte(0)
	}
}

func text(s string) []byte {
	b := new(bytes.Buffer)
	schreibe(b, utf16.Encode([]rune(s+"\x00")))
	return b.Bytes()
}

// knoten baut ein Element von VS_VERSIONINFO; laenge zählt bei Text (art 1) Zeichen, sonst Bytes.
func knoten(name string, art, laenge uint16, wert []byte, kinder ...[]byte) []byte {
	b := new(bytes.Buffer)
	schreibe(b, uint16(0), laenge, art, text(name))
	fuelleAuf(b, 4)
	b.Write(wert)
	for _, kind := range kinder {
		fuelleAuf(b, 4)
		b.Write(kind)
	}
	binary.LittleEndian.PutUint16(b.Bytes(), uint16(b.Len()))
	return b.Bytes()
}

func dateieigenschaften(version, copyright string) []byte {
	// Eine Version ohne Zahlen, etwa "dev", bleibt 0.0.0; der Text trägt sie trotzdem.
	var major, minor, patch uint16
	_, _ = fmt.Sscanf(version, "v%d.%d.%d", &major, &minor, &patch)

	var zeilen [][]byte
	for _, zeile := range [][2]string{
		{"CompanyName", "Nico Gr\u00e4f"},
		{"FileDescription", "jotti"},
		{"FileVersion", version},
		{"LegalCopyright", copyright},
		{"OriginalFilename", "jotti.exe"},
		{"ProductName", "jotti"},
		{"ProductVersion", version},
	} {
		wert := text(zeile[1])
		zeilen = append(zeilen, knoten(zeile[0], 1, uint16(len(wert)/2), wert))
	}

	fest := new(bytes.Buffer)
	schreibe(fest, uint32(0xfeef04bd), uint32(0x00010000))
	for range 2 { // Datei- und Produktversion
		schreibe(fest, minor, major, uint16(0), patch)
	}
	// Maske, Flags, Windows NT, Programm, Untertyp, Datum.
	schreibe(fest, uint32(0x3f), uint32(0), uint32(0x00040004), uint32(1), uint32(0), uint64(0))

	sprache := new(bytes.Buffer)
	schreibe(sprache, uint16(deutsch), uint16(unicodeCP))
	return knoten("VS_VERSION_INFO", 0, uint16(fest.Len()), fest.Bytes(),
		knoten("StringFileInfo", 1, 0, nil, knoten(fmt.Sprintf("%04x%04x", deutsch, unicodeCP), 1, 0, nil, zeilen...)),
		knoten("VarFileInfo", 1, 0, nil, knoten("Translation", 0, 4, sprache.Bytes())))
}

// objekt baut die COFF-Datei mit einer Sektion .rsrc: je Ressource ein Verzeichnis Typ → Name 1 →
// Sprache, danach die Dateneinträge und die Daten. ressourcen sind nach Typ sortiert.
func objekt(ressourcen []ressource) []byte {
	const kopf, eintrag, dateneintrag = 16, 8, 16
	n := len(ressourcen)
	namen := kopf + n*eintrag
	sprachen := namen + n*(kopf+eintrag)
	eintraege := sprachen + n*(kopf+eintrag)
	datenAb := eintraege + n*dateneintrag

	rsrc := new(bytes.Buffer)
	ordner := func(anzahl int) {
		schreibe(rsrc, uint32(0), uint32(0), uint32(0), uint16(0), uint16(anzahl))
	}
	verweis := func(id uint32, ziel int, flag uint32) {
		schreibe(rsrc, id, uint32(ziel)|flag)
	}
	ordner(n)
	for i, r := range ressourcen {
		verweis(r.typ, namen+i*(kopf+eintrag), verzeichnis)
	}
	for i := range ressourcen {
		ordner(1)
		verweis(1, sprachen+i*(kopf+eintrag), verzeichnis)
	}
	for i := range ressourcen {
		ordner(1)
		verweis(deutsch, eintraege+i*dateneintrag, 0)
	}
	daten := new(bytes.Buffer)
	verschiebungen := new(bytes.Buffer)
	for i, r := range ressourcen {
		schreibe(rsrc, uint32(datenAb+daten.Len()), uint32(len(r.daten)), uint32(0), uint32(0))
		// IMAGE_REL_AMD64_ADDR32NB: Der Linker macht aus dem Abstand zur Sektion eine Adresse im Programm.
		schreibe(verschiebungen, uint32(eintraege+i*dateneintrag), uint32(0), uint16(3))
		daten.Write(r.daten)
		fuelleAuf(daten, 8)
	}
	rsrc.Write(daten.Bytes())

	const datei, sektion = 20, 40
	name := [8]byte{'.', 'r', 's', 'r', 'c'}
	laenge := uint32(rsrc.Len())
	nachRsrc := uint32(datei+sektion) + laenge
	out := new(bytes.Buffer)
	// Dateikopf: AMD64, eine Sektion, ein Symbol.
	schreibe(out, uint16(0x8664), uint16(1), uint32(0), nachRsrc+uint32(verschiebungen.Len()), uint32(1), uint16(0), uint16(0))
	// Sektionskopf: initialisierte, lesbare Daten.
	schreibe(out, name, uint32(0), uint32(0), laenge, uint32(datei+sektion), nachRsrc, uint32(0), uint16(n), uint16(0), uint32(0x40000040))
	out.Write(rsrc.Bytes())
	out.Write(verschiebungen.Bytes())
	// Statisches Symbol der Sektion; danach die leere Tabelle der langen Namen.
	schreibe(out, name, uint32(0), uint16(1), uint16(0), uint8(3), uint8(0), uint32(4))
	return out.Bytes()
}
