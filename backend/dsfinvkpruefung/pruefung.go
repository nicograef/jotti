// Package dsfinvkpruefung checks a DSFinV-K 2.4 export ZIP against structure and content rules.
// It parses independently of the generator (api/fiskal/dsfinvk) so a shared mistake still
// surfaces; see docs/compliance.md §6.1.
package dsfinvkpruefung

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"sort"
)

// Befund is one structure or content violation; Datei stays empty for package-wide findings.
type Befund struct {
	Datei   string
	Regel   string
	Meldung string
}

func (b Befund) String() string {
	if b.Datei == "" {
		return fmt.Sprintf("[%s] %s", b.Regel, b.Meldung)
	}
	return fmt.Sprintf("[%s] %q: %s", b.Regel, b.Datei, b.Meldung)
}

// Pruefen returns no findings for a conforming archive; an error means the ZIP itself is unreadable.
func Pruefen(r io.ReaderAt, size int64) ([]Befund, error) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return nil, fmt.Errorf("zip nicht lesbar: %w", err)
	}
	return pruefeArchiv(zr)
}

// PruefenBytes checks an in-memory archive, the form the export produces.
func PruefenBytes(archiv []byte) ([]Befund, error) {
	return Pruefen(bytes.NewReader(archiv), int64(len(archiv)))
}

func pruefeArchiv(zr *zip.Reader) ([]Befund, error) {
	dateien, err := dateiInhalte(zr)
	if err != nil {
		return nil, err
	}

	var befunde []Befund
	befunde = append(befunde, pruefeDateinamen(dateien)...)
	befunde = append(befunde, pruefePaketpflichtdateien(dateien)...)

	tabellen, indexBefunde := pruefeIndexXML(dateien[indexDatei])
	befunde = append(befunde, indexBefunde...)

	befunde = append(befunde, pruefeTabellenGegenIndex(dateien, tabellen)...)

	befunde = append(befunde, pruefeInhalt(dateien, tabellen)...)

	return befunde, nil
}

// maxInhalt caps the uncompressed size of an archive. A Kassensitzung stays far below it; a crafted ZIP
// of 1 MB can unpack to gigabytes.
const maxInhalt = 100 << 20

// dateiInhalte reads every entry; an unreadable one or too much content makes the archive unreadable.
func dateiInhalte(zr *zip.Reader) (map[string][]byte, error) {
	out := make(map[string][]byte, len(zr.File))
	rest := int64(maxInhalt)
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		data, err := leseEintrag(f, rest)
		if err != nil {
			return nil, fmt.Errorf("eintrag %q nicht lesbar: %w", f.Name, err)
		}
		rest -= int64(len(data))
		out[f.Name] = data
	}
	return out, nil
}

func leseEintrag(f *zip.File, rest int64) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close() //nolint:errcheck // read-only; ReadAll already reports a broken checksum
	return leseHoechstens(rc, rest)
}

// leseHoechstens reads r to its end and fails when it holds more than grenze bytes.
func leseHoechstens(r io.Reader, grenze int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, grenze+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > grenze {
		return nil, fmt.Errorf("mehr als %d MB Inhalt", maxInhalt>>20)
	}
	return data, nil
}

// sortierteNamen sorts the file names so findings come in a stable order.
func sortierteNamen(dateien map[string][]byte) []string {
	namen := make([]string, 0, len(dateien))
	for name := range dateien {
		namen = append(namen, name)
	}
	sort.Strings(namen)
	return namen
}
