// Package uebernahme erkennt eine jotti-Installation mit Docker auf demselben Rechner.
package uebernahme

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// volume hält die Datenbank der Docker-Installation (Compose-Projekt jotti-local).
const volume = "jotti-local_postgres-data"

// Befund sagt, ob das Volume existiert.
type Befund int

const (
	Fehlt Befund = iota
	Vorhanden
	Unbekannt // Docker Desktop ist installiert, antwortet aber nicht
)

// SucheVolume fragt Docker Desktop. Die Datei und ihre Konfiguration liegen in Ordnern, die nur
// Administratoren beschreiben: Eine docker.exe aus dem PATH liefe hier mit deren Rechten.
func SucheVolume(ctx context.Context, programFiles string) Befund {
	bin := filepath.Join(programFiles, "Docker", "Docker", "resources", "bin")
	docker := filepath.Join(bin, "docker.exe")
	if _, err := os.Stat(docker); errors.Is(err, os.ErrNotExist) {
		return Fehlt
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, docker, "--config", filepath.Join(bin, "jotti-ohne-konfiguration"),
		"--host", "npipe:////./pipe/docker_engine", "volume", "inspect", volume).CombinedOutput()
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

// Verweigern entscheidet über die Einrichtung einer leeren Datenbank. spuren heißt: Im
// Datenverzeichnis liegen Dateien, die auch die Docker-Installation anlegt.
func (b Befund) Verweigern(spuren bool) bool {
	return b == Vorhanden || b == Unbekannt && spuren
}
