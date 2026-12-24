package uebernahme

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/sicherung"
)

const (
	zettelDatei = "uebernahme.json"
	// fertigDatei bleibt, bis die Konsole die Übernahme gemeldet hat: Ihr Fenster kann beim ersten Start zu sein.
	fertigDatei = "uebernahme-fertig.json"
)

// Zettel ist der Merkzettel einer Übernahme. Er liegt vom Halt der Container bis zum ersten gesunden
// Start: So lange gilt die Docker-Installation, und jeder Abbruch führt zu ihr zurück.
type Zettel struct {
	// Container liefen vor der Übernahme, in der Reihenfolge ihrer Erstellung.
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

// LoescheZettel beendet eine zurückgenommene Übernahme.
func LoescheZettel(p layout.Paths) error { return sicherung.LoescheZettel(p, zettelDatei) }

// Schliesse schließt eine offene Übernahme ab. Ab dann gelten die Daten von jotti.exe.
func Schliesse(ctx context.Context, p layout.Paths) error {
	err := sicherung.Umbenennen(ctx, filepath.Join(p.Auftraege, zettelDatei), filepath.Join(p.Auftraege, fertigDatei))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// Meldenswert sagt, ob eine Übernahme abgeschlossen und noch nicht gemeldet ist.
func Meldenswert(p layout.Paths) bool {
	_, err := os.Stat(filepath.Join(p.Auftraege, fertigDatei))
	return err == nil
}

// Gemeldet hält fest, dass die Konsole die Übernahme gemeldet hat.
func Gemeldet(p layout.Paths) error { return sicherung.LoescheZettel(p, fertigDatei) }
