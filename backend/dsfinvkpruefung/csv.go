package dsfinvkpruefung

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	regelIndexDatei       = "index-datei-fehlt"
	regelCsvUndeklar      = "csv-nicht-deklariert"
	regelCsvLeer          = "csv-leer"
	regelCsvCRLF          = "csv-crlf"
	regelCsvKopfzeile     = "csv-kopfzeile"
	regelCsvSpaltenzahl   = "csv-spaltenzahl"
	regelCsvDezimal       = "csv-dezimal"
	regelCsvFeldlaenge    = "csv-feldlaenge"
	regelCsvTextbegrenzer = "csv-textbegrenzer"
	crlf                  = "\r\n"
)

// pruefeTabellenGegenIndex matches index.xml declarations and archive CSVs in both directions.
// See docs/compliance.md §6.2.
func pruefeTabellenGegenIndex(dateien map[string][]byte, tabellen []indexTabelle) []Befund {
	var befunde []Befund

	deklariert := make(map[string]indexTabelle, len(tabellen))
	for _, t := range tabellen {
		deklariert[t.URL] = t
	}

	for _, t := range tabellen {
		inhalt, ok := dateien[t.URL]
		if !ok {
			befunde = append(befunde, Befund{
				Datei:   t.URL,
				Regel:   regelIndexDatei,
				Meldung: "in index.xml deklariert, aber nicht im Archiv vorhanden",
			})
			continue
		}
		befunde = append(befunde, pruefeCSV(t.URL, inhalt, t)...)
	}

	for _, name := range sortierteNamen(dateien) {
		if !strings.HasSuffix(name, csvEndung) {
			continue
		}
		if _, ok := deklariert[name]; !ok {
			befunde = append(befunde, Befund{
				Datei:   name,
				Regel:   regelCsvUndeklar,
				Meldung: "CSV im Archiv, aber nicht in index.xml deklariert",
			})
		}
	}

	return befunde
}

// pruefeCSV checks a CSV against its index.xml declaration: header in line 1, ';', CRLF,
// decimal comma, field length, columns in <VariableColumn> order. See docs/compliance.md §6.2.
func pruefeCSV(name string, inhalt []byte, tab indexTabelle) []Befund {
	var befunde []Befund
	add := func(regel, meldung string) {
		befunde = append(befunde, Befund{Datei: name, Regel: regel, Meldung: meldung})
	}

	if len(inhalt) == 0 {
		add(regelCsvLeer, "Datei ist leer (mindestens die Kopfzeile wird erwartet)")
		return befunde
	}

	text := string(inhalt)

	if verletztCRLF(text) {
		add(regelCsvCRLF, "Zeilenenden sind nicht durchgängig CRLF (\\r\\n)")
	}

	// An unclosed quote would swallow every following line as field content.
	if strings.Count(text, dtdTextEncapsulator)%2 != 0 {
		add(regelCsvTextbegrenzer, "ein Anführungszeichen ist nicht geschlossen")
		return befunde
	}

	zeilen := zerlegeCRLF(text)
	if len(zeilen) == 0 {
		add(regelCsvKopfzeile, "keine Kopfzeile vorhanden")
		return befunde
	}

	header := splitFelder(zeilen[0])
	erwartet := spaltenNamen(tab)
	if !slices.Equal(header, erwartet) {
		add(regelCsvKopfzeile, fmt.Sprintf(
			"Kopfzeile weicht von der index.xml-Deklaration ab\n  erwartet: %s\n  gefunden: %q",
			strings.Join(erwartet, ";"), strings.Join(header, ";")))
		// Without a matching header, per-column checks are meaningless.
		return befunde
	}

	for i := 1; i < len(zeilen); i++ {
		felder := splitFelder(zeilen[i])
		if len(felder) != len(erwartet) {
			add(regelCsvSpaltenzahl, fmt.Sprintf("Zeile %d hat %d Felder, erwartet %d", i+1, len(felder), len(erwartet)))
			continue
		}
		for si, sp := range tab.Spalten {
			if sp.Numeric && verletztDezimalKomma(felder[si]) {
				add(regelCsvDezimal, fmt.Sprintf("Zeile %d, Spalte %q: numerisches Feld %q nutzt einen Punkt statt Komma als Dezimaltrenner", i+1, sp.Name, felder[si]))
			}
			if ist := utf8.RuneCountInString(felder[si]); sp.MaxLength > 0 && ist > sp.MaxLength {
				add(regelCsvFeldlaenge, fmt.Sprintf("Zeile %d, Spalte %q: %d Zeichen, erlaubt sind %d", i+1, sp.Name, ist, sp.MaxLength))
			}
		}
	}

	return befunde
}

func spaltenNamen(tab indexTabelle) []string {
	namen := make([]string, len(tab.Spalten))
	for i, s := range tab.Spalten {
		namen[i] = s.Name
	}
	return namen
}

// verletztCRLF reports a bare LF as line end; inside quotes it is field content.
func verletztCRLF(text string) bool {
	inQuotes := false
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '"':
			inQuotes = !inQuotes
		case '\n':
			if !inQuotes && (i == 0 || text[i-1] != '\r') {
				return true
			}
		}
	}
	return false
}

// zerlegeCRLF splits at each CRLF outside quotes and drops the empty tail after the final one.
func zerlegeCRLF(text string) []string {
	var zeilen []string
	inQuotes := false
	anfang := 0
	for i := 0; i < len(text); i++ {
		switch {
		case text[i] == '"':
			inQuotes = !inQuotes
		case !inQuotes && strings.HasPrefix(text[i:], crlf):
			zeilen = append(zeilen, text[anfang:i])
			anfang = i + len(crlf)
			i++
		}
	}
	if anfang < len(text) {
		zeilen = append(zeilen, text[anfang:])
	}
	return zeilen
}

// splitFelder splits on ';' with '"' as text encapsulator: a quoted ';' does not split, "" is a literal quote.
func splitFelder(zeile string) []string {
	var felder []string
	var b strings.Builder
	inQuotes := false
	for i := 0; i < len(zeile); i++ {
		c := zeile[i]
		switch {
		case c == '"':
			if inQuotes && i+1 < len(zeile) && zeile[i+1] == '"' {
				b.WriteByte('"')
				i++
				continue
			}
			inQuotes = !inQuotes
		case c == ';' && !inQuotes:
			felder = append(felder, b.String())
			b.Reset()
		default:
			b.WriteByte(c)
		}
	}
	felder = append(felder, b.String())
	return felder
}

// verletztDezimalKomma: DSFinV-K numbers use a decimal comma and no thousands separator, so any '.' violates.
func verletztDezimalKomma(feld string) bool {
	return strings.ContainsRune(feld, '.')
}
