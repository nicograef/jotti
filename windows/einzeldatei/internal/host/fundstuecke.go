package host

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
)

// AdoptData entscheidet, ob ein vorgefundenes Datenverzeichnis zu jotti gehört. Der Beweis ist
// der Besitzer von pgdata: Diesen Ordner legt nur der Dienst selbst an, und kein Benutzer ohne
// Administratorrechte kann ihn dem Dienstkonto zuschreiben. Fehlt pgdata, gibt es noch keine
// Daten; dann benennt AdoptData names um, statt fremde Secrets zu übernehmen, und liefert die
// neuen Namen. dir muss schon gesperrt sein.
func AdoptData(ctx context.Context, dir, pgdata, dienstSID string, names []string) (aside []string, err error) {
	switch _, err := os.Lstat(pgdata); {
	case err == nil:
		return nil, requireOwner(pgdata, dienstSID)
	case !errors.Is(err, fs.ErrNotExist):
		return nil, err
	}
	for _, name := range names {
		from := filepath.Join(dir, name)
		if _, err := os.Lstat(from); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		to, err := setAside(ctx, from)
		if err != nil {
			return aside, err
		}
		aside = append(aside, filepath.Base(to))
	}
	return aside, nil
}

// NichtUmbenanntError nennt eine Datei, die nicht beiseite geht, meist weil ein anderes Programm sie offen hält.
type NichtUmbenanntError struct {
	Pfad    string
	Ursache error
}

func (e *NichtUmbenanntError) Error() string {
	return fmt.Sprintf("%s laesst sich nicht umbenennen: %v", e.Pfad, e.Ursache)
}

func (e *NichtUmbenanntError) Unwrap() error { return e.Ursache }

// setAside benennt from um und liefert den neuen Pfad; einen vorhandenen überschreibt es nie.
func setAside(ctx context.Context, from string) (string, error) {
	base := from + "-vorgefunden-" + time.Now().Format("20060102-150405")
	to := base
	for n := 2; ; n++ {
		if _, err := os.Lstat(to); errors.Is(err, fs.ErrNotExist) {
			break
		} else if err != nil {
			return "", err
		}
		to = fmt.Sprintf("%s-%d", base, n)
	}
	if err := layout.Umbenennen(ctx, from, to); err != nil {
		return "", &NichtUmbenanntError{Pfad: from, Ursache: err}
	}
	return to, nil
}

// PrepareBackupDir ist PreparePrivateDir für den Backup-Ordner. Gehört ein vorgefundener einem anderen
// Konto, benennt es ihn um und liefert den neuen Pfad: Die Anleitung der Docker-Installation legt ihn
// als der angemeldete Benutzer an. Eine Verknüpfung weist es ab.
// Zurückbenennen muss ihn nach einer abgebrochenen Übernahme niemand: jotti-start.exe und die Anleitung
// schreiben in den neuen Ordner, und jotti-restore.cmd liest nur aus dem Docker-Volume.
func PrepareBackupDir(ctx context.Context, dir, dienstSID string) (aside string, err error) {
	foreign, err := foreignOwner(dir, dienstSID)
	if err != nil {
		return "", err
	}
	if foreign {
		if aside, err = setAside(ctx, dir); err != nil {
			return "", err
		}
	}
	return aside, PreparePrivateDir(dir, dienstSID)
}

// ReturnStateDir gibt dem angemeldeten Benutzer das Zustandsverzeichnis für die Docker-Installation
// zurück, dazu die vorhandenen Ordner in subdirs, die PreparePrivateDir ihm genommen hat.
func ReturnStateDir(dir, programm string, subdirs ...string) error {
	if err := PrepareStateDir(dir, programm, ""); err != nil {
		return err
	}
	for _, sub := range subdirs {
		if _, err := os.Lstat(sub); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err := PrepareStateDir(sub, programm, ""); err != nil {
			return err
		}
	}
	return nil
}
