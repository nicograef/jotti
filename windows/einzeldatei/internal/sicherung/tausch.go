package sicherung

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
)

// Getauscht meldet, ob die eingespielte Datenbank schon pgdata heißt.
func (a Auftrag) Getauscht(p layout.Paths) bool {
	return istDa(p.PGData) && (a.Fertig || a.Verworfen != "" && istDa(filepath.Join(p.Data, a.Verworfen)))
}

// Tausche setzt die fertige Datenbank neu an die Stelle von pgdata, das als pgdata-verworfen-<zeit>
// liegen bleibt. Vor jedem Schritt steht im Auftrag, was ein neuer Lauf vorfinden wird.
func Tausche(ctx context.Context, p layout.Paths, a *Auftrag, neu string) error {
	if istDa(p.PGData) {
		a.Verworfen = verworfenName(p)
		if err := SchreibeAuftrag(ctx, p, *a); err != nil {
			return err
		}
		if err := Umbenennen(ctx, p.PGData, filepath.Join(p.Data, a.Verworfen)); err != nil {
			return fmt.Errorf("bisherige Datenbank zur Seite legen: %w", err)
		}
	}
	if err := Umbenennen(ctx, neu, p.PGData); err != nil {
		if a.Verworfen != "" {
			err = errors.Join(err, Umbenennen(ctx, filepath.Join(p.Data, a.Verworfen), p.PGData))
		}
		return fmt.Errorf("eingespielte Datenbank uebernehmen: %w", err)
	}
	a.Fertig = true
	return SchreibeAuftrag(ctx, p, *a)
}

// Zurueckholen macht einen Auftrag rückgängig und löscht ihn: pgdata ist danach wieder die
// abgelöste Datenbank. Der Dienst muss stehen.
func Zurueckholen(ctx context.Context, p layout.Paths, a Auftrag) error {
	verworfen := filepath.Join(p.Data, a.Verworfen)
	switch {
	case a.Getauscht(p) && a.Verworfen == "":
		return errors.New("vor dem Einspielen gab es keine Datenbank")
	case a.Getauscht(p):
		if err := Verwirf(ctx, p); err != nil {
			return err
		}
		fallthrough
	case a.Verworfen != "" && !istDa(p.PGData):
		if err := Umbenennen(ctx, verworfen, p.PGData); err != nil {
			return err
		}
	}
	if err := SchreibeLetzteVersion(ctx, p, a.LetzteVersion); err != nil {
		return err
	}
	return LoescheAuftrag(p)
}

// Verwirf legt pgdata als pgdata-verworfen-<zeit> beiseite. Postgres muss stehen.
func Verwirf(ctx context.Context, p layout.Paths) error {
	return Umbenennen(ctx, p.PGData, filepath.Join(p.Data, verworfenName(p)))
}

// SchreibeLetzteVersion hält fest, welche Version die Daten zuletzt geschrieben hat; leer heißt keine.
func SchreibeLetzteVersion(ctx context.Context, p layout.Paths, version string) error {
	if version == "" {
		return entferne(p.LastVersion)
	}
	return kopiere(ctx, strings.NewReader(version+"\n"), p.LastVersion)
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
