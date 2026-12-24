package sicherung

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
)

// Getauscht meldet, ob pgdata die eingespielte Datenbank ist. Mit einer abgelösten Datenbank
// beweisen das nur beide Ordner: Fertig bliebe nach einem halben Rückweg falsch.
func (a Auftrag) Getauscht(p layout.Paths) bool {
	if a.Verworfen != "" {
		return istDa(p.PGData) && istDa(filepath.Join(p.Data, a.Verworfen))
	}
	return istDa(p.PGData) && a.Fertig
}

// Tausche setzt die fertige Datenbank neu an die Stelle von pgdata, das als pgdata-verworfen-<zeit>
// liegen bleibt. Vor jedem Schritt steht im Auftrag, was ein neuer Lauf vorfinden wird.
func Tausche(ctx context.Context, p layout.Paths, a *Auftrag, neu string) error {
	if istDa(p.PGData) {
		a.Verworfen = verworfenName(p)
		if err := SchreibeAuftrag(ctx, p, *a); err != nil {
			return err
		}
		if err := layout.Umbenennen(ctx, p.PGData, filepath.Join(p.Data, a.Verworfen)); err != nil {
			return fmt.Errorf("laufende Datenbank zur Seite legen: %w", err)
		}
	}
	if err := layout.Umbenennen(ctx, neu, p.PGData); err != nil {
		if a.Verworfen != "" {
			err = errors.Join(err, layout.Umbenennen(ctx, filepath.Join(p.Data, a.Verworfen), p.PGData))
		}
		return fmt.Errorf("eingespielte Datenbank uebernehmen: %w", err)
	}
	a.Fertig = true
	return SchreibeAuftrag(ctx, p, *a)
}

// ErrOhneVorige heißt: Vor dem Einspielen gab es keine Datenbank, zu der ein Weg zurückführt.
var ErrOhneVorige = errors.New("vor dem Einspielen gab es keine Datenbank")

// Zurueckholen macht einen Auftrag rückgängig und löscht ihn: pgdata ist danach wieder die
// abgelöste Datenbank. Der Dienst muss stehen. Nach einem Abbruch an jeder Stelle führt sowohl ein
// zweiter Aufruf als auch ein neues Einspielen zu einem sauberen Stand.
func Zurueckholen(ctx context.Context, p layout.Paths, a Auftrag) error {
	if a.Getauscht(p) {
		if a.Verworfen == "" {
			return ErrOhneVorige
		}
		a.Fertig = false
		if err := SchreibeAuftrag(ctx, p, a); err != nil {
			return err
		}
		if err := Verwirf(ctx, p, p.PGData); err != nil {
			return err
		}
	}
	if a.Verworfen != "" && !istDa(p.PGData) {
		if err := layout.Umbenennen(ctx, filepath.Join(p.Data, a.Verworfen), p.PGData); err != nil {
			return err
		}
	}
	if err := SchreibeLetzteVersion(ctx, p, a.LetzteVersion); err != nil {
		return err
	}
	return LoescheAuftrag(p)
}

// Verwirf legt die Datenbank in dir als pgdata-verworfen-<zeit> beiseite. Postgres muss stehen.
func Verwirf(ctx context.Context, p layout.Paths, dir string) error {
	return layout.Umbenennen(ctx, dir, filepath.Join(p.Data, verworfenName(p)))
}

// LetzteVersion liefert die zuletzt gesund gestartete Version, leer nur ohne Marker. Wie entferne wartet
// es auf Virenscanner.
func LetzteVersion(p layout.Paths) (string, error) {
	var data []byte
	err := beharrlich(func() (err error) {
		data, err = os.ReadFile(p.LastVersion)
		return err
	})
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("zuletzt gestartete Version nicht lesbar: %w", err)
	}
	return strings.TrimSpace(string(data)), nil
}

// SchreibeLetzteVersion hält fest, welche Version die Daten zuletzt geschrieben hat; leer heißt keine.
func SchreibeLetzteVersion(ctx context.Context, p layout.Paths, version string) error {
	if version == "" {
		return entferne(p.LastVersion)
	}
	return kopiere(ctx, strings.NewReader(version+"\n"), p.LastVersion)
}

// versionDatei liegt in pgdata und wandert mit ihm: Sie nennt die jüngste Version, die diese
// Datenbank öffnen durfte, auch wenn last-version und die Merkzettel etwas anderes sagen.
const versionDatei = "jotti-version"

// DatenVersion liest, welche Version die Datenbank in pgdata zuletzt geöffnet hat; leer heißt unbekannt.
func DatenVersion(pgdata string) (string, error) {
	data, err := os.ReadFile(filepath.Join(pgdata, versionDatei))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return strings.TrimSpace(string(data)), err
}

// SchreibeDatenVersion hält in pgdata fest, dass version die Datenbank öffnet.
func SchreibeDatenVersion(ctx context.Context, pgdata, version string) error {
	return kopiere(ctx, strings.NewReader(version+"\n"), filepath.Join(pgdata, versionDatei))
}

// verworfenName ist frei: Zwei Vorgänge in derselben Sekunde dürfen sich nicht überschreiben.
func verworfenName(p layout.Paths) string {
	for zeit := time.Now(); ; zeit = zeit.Add(time.Second) {
		name := "pgdata-verworfen-" + zeit.Format(zeitFormat)
		if !istDa(filepath.Join(p.Data, name)) {
			return name
		}
	}
}

func istDa(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
