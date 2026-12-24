package host

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// AdoptData entscheidet, ob ein vorgefundenes Datenverzeichnis zu jotti gehoert. Der Beweis ist
// der Besitzer von pgdata: Diesen Ordner legt nur der Dienst selbst an, und kein Benutzer ohne
// Administratorrechte kann ihn dem Dienstkonto zuschreiben. Fehlt pgdata, gibt es noch keine
// Daten; dann benennt AdoptData names um, statt fremde Secrets zu uebernehmen, und liefert die
// neuen Namen. dir muss schon gesperrt sein.
func AdoptData(dir, pgdata, dienstSID string, names []string) (aside []string, err error) {
	switch _, err := os.Lstat(pgdata); {
	case err == nil:
		return nil, requireOwner(pgdata, dienstSID)
	case !errors.Is(err, fs.ErrNotExist):
		return nil, err
	}
	suffix := "-vorgefunden-" + time.Now().Format("20060102-150405")
	for _, name := range names {
		from := filepath.Join(dir, name)
		if _, err := os.Lstat(from); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err := os.Rename(from, from+suffix); err != nil {
			return aside, fmt.Errorf("umbenennen von %s: %w", from, err)
		}
		aside = append(aside, name+suffix)
	}
	return aside, nil
}
