package uebernahme

import (
	"context"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/sicherung"
)

const zettelDatei = "uebernahme.json"

// Zettel ist der Merkzettel einer Übernahme. Er liegt vom Halt der Container bis zum ersten gesunden
// Start: So lange gilt die Docker-Installation, und jeder Abbruch führt zu ihr zurück.
type Zettel struct {
	// Container liefen vor der Übernahme, in der Reihenfolge ihres Starts.
	Container []string `json:"container"`
	// LetzteVersion ist die der Docker-Installation; leer heißt unbekannt.
	LetzteVersion string `json:"letzteVersion"`
	// Dump und Kennzahlen kommen dazu, sobald die Quelle gelesen ist.
	Dump       string     `json:"dump"`
	Kennzahlen Kennzahlen `json:"kennzahlen"`
}

// LiesZettel liefert nil, wenn keine Übernahme offen ist.
func LiesZettel(p layout.Paths) (*Zettel, error) { return sicherung.LiesZettel[Zettel](p, zettelDatei) }

// Schreibe ersetzt den Merkzettel.
func (z Zettel) Schreibe(ctx context.Context, p layout.Paths) error {
	return sicherung.SchreibeZettel(ctx, p, zettelDatei, z)
}

// LoescheZettel schließt die Übernahme ab.
func LoescheZettel(p layout.Paths) error { return sicherung.LoescheZettel(p, zettelDatei) }
