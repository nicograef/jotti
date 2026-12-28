// Package uebernahme erkennt eine jotti-Installation mit Docker auf demselben Rechner, hält sie an
// und liest ihre Daten für die Übernahme.
package uebernahme

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/laufzeit"
)

const herausgeber = "Docker Inc"

// Befund sagt, ob das Volume existiert.
type Befund int

const (
	Fehlt Befund = iota
	Vorhanden
	Unbekannt // Docker Desktop antwortet nicht
	Unfragbar // Anzeichen von Docker Desktop, aber keine docker.exe, die laufen darf
)

// Entscheidung sagt, ob jotti.exe eine leere Datenbank anlegen darf.
type Entscheidung int

const (
	Anlegen Entscheidung = iota
	Uebernehmen
	DockerStarten // ohne Antwort von Docker ist offen, ob Buchungen im Volume liegen
	Nachfragen    // dasselbe, aber nichts deutet auf jotti mit Docker hin oder es gibt nichts zu starten
	Bestaetigen   // jotti lief hier schon, aber seine Datenbank ist nirgends
)

// Entscheide verbindet den Befund mit den Spuren im Datenverzeichnis.
func Entscheide(befund Befund, spuren bool) Entscheidung {
	switch {
	case befund == Vorhanden:
		return Uebernehmen
	case befund == Fehlt && spuren:
		return Bestaetigen
	case befund == Fehlt:
		return Anlegen
	case befund == Unbekannt && spuren:
		return DockerStarten
	default:
		return Nachfragen
	}
}

// Spuren meldet, ob im Datenverzeichnis Dateien liegen, die auch die Docker-Installation anlegt.
func Spuren(dataDir string) (bool, error) {
	for _, name := range []string{".env", "last-version"} {
		_, err := os.Stat(filepath.Join(dataDir, name))
		if err == nil {
			return true, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return false, err
		}
	}
	return false, nil
}

// rechner sind die Orte, an denen Docker Desktop Anzeichen hinterlässt.
type rechner struct {
	programFiles string
	profile      string // Ordner der Benutzerprofile
	registriert  bool   // Docker Desktop steht in der Liste der installierten Programme
	// sperren prüft die Signatur einer Datei und hält sie bis freigeben unveränderlich offen.
	sperren func(path string) (freigeben func(), err error)
}

// Docker ist Docker Desktop auf diesem Rechner.
type Docker struct {
	exe         string   // leer: keine docker.exe, die mit Administratorrechten laufen darf
	args        []string // vor jedem Befehl
	installiert bool
	freigeben   func()
}

// Finde sucht Docker Desktop; der Aufrufer schließt es danach mit Schliesse. privat ist ein Ordner, den
// nur Administratoren beschreiben; dort liegt eine docker.exe aus einem Benutzerprofil, solange sie läuft.
func Finde(ctx context.Context, programFiles, privat string) *Docker {
	profile, registriert := anzeichen()
	r := rechner{
		programFiles: programFiles, profile: profile, registriert: registriert,
		sperren: func(path string) (func(), error) { return laufzeit.Sperren(path, herausgeber) },
	}
	exe, freigeben, installiert := r.finde(ctx, privat)
	return &Docker{exe: exe, installiert: installiert, freigeben: freigeben, args: []string{
		// Diese Konfiguration gibt es nicht: Die aus dem Benutzerprofil könnte auf einen anderen Server zeigen.
		"--config", filepath.Join(filepath.Dir(exe), "jotti-ohne-konfiguration"),
		"--host", "npipe:////./pipe/docker_engine",
	}}
}

// Schliesse gibt docker.exe frei.
func (d *Docker) Schliesse() {
	d.freigeben()
	d.freigeben = func() {}
}

// Erkenne sucht die Datenbank der Docker-Installation.
func (d *Docker) Erkenne(ctx context.Context) Befund {
	if !d.installiert {
		return Fehlt
	}
	if d.exe == "" {
		return Unfragbar
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	// Im Modus für Windows-Container kennt Docker Desktop die Volumes der Linux-Container nicht.
	if system, err := d.lauf(ctx, "version", "--format", "{{.Server.Os}}"); err != nil || system != "linux" {
		return Unbekannt
	}
	return d.sucheVolume(ctx, volumeDaten)
}

// finde liefert eine docker.exe, die mit Administratorrechten laufen darf, und ob Docker Desktop hier
// installiert ist. Beides fällt auseinander, wenn es woanders liegt oder die Signatur nicht stimmt.
func (r rechner) finde(ctx context.Context, privat string) (docker string, freigeben func(), installiert bool) {
	nichts := func() {}
	ordner := filepath.Join(r.programFiles, "Docker", "Docker")
	docker = dockerExe(ordner)
	if istDa(docker) {
		return docker, nichts, true
	}
	installiert = r.registriert || istDa(ordner)
	treffer, _ := filepath.Glob(filepath.Join(r.profile, "*", "AppData", "Local", "Programs", "DockerDesktop"))
	for _, ordner := range treffer {
		installiert = true
		// Dieser Ordner gehört einem Benutzer: Eine Datei daraus liefe hier mit mehr Rechten, als er hat.
		kopie := filepath.Join(privat, "docker.exe")
		if err := kopiere(dockerExe(ordner), kopie); err != nil {
			continue
		}
		freigabe, err := r.sperren(kopie)
		if err == nil {
			return kopie, func() { freigabe(); _ = os.Remove(kopie) }, true
		}
		slog.WarnContext(ctx, "docker.exe wird nicht gestartet", "error", err)
		_ = os.Remove(kopie)
	}
	return "", nichts, installiert
}

func dockerExe(ordner string) string {
	return filepath.Join(ordner, "resources", "bin", "docker.exe")
}

func (d *Docker) sucheVolume(ctx context.Context, volume string) Befund {
	out, err := exec.CommandContext(ctx, d.exe, append(slices.Clone(d.args), "volume", "inspect", volume)...).CombinedOutput()
	return deute(string(out), err)
}

func deute(ausgabe string, err error) Befund {
	switch {
	case err == nil:
		return Vorhanden
	case strings.Contains(strings.ToLower(ausgabe), "no such volume"):
		return Fehlt
	default:
		return Unbekannt
	}
}

func istDa(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func kopiere(quelle, ziel string) error {
	in, err := os.Open(quelle)
	if err != nil {
		return err
	}
	defer in.Close() //nolint:errcheck // nur gelesen
	out, err := os.OpenFile(ziel, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Close())
}
