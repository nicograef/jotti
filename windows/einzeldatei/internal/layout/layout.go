// Package layout kennt die Ablage der Einzeldatei: Programmordner je Version und Datenverzeichnis.
package layout

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Paths sind die Pfade einer Version im Programmordner und im Datenverzeichnis.
type Paths struct {
	Program      string // %ProgramFiles%\jotti\<version>
	Exe          string // <Program>\jotti.exe, das Binary des Dienstes
	PostgresBin  string // <Program>\postgres\bin
	App          string // <Program>\app
	Laufzeit     string // <Program>\laufzeit, nur während der Installation der Visual-C++-Laufzeit
	Data         string // core.StateDir(): %PROGRAMDATA%\jotti
	Env          string // <Data>\.env
	LastVersion  string // <Data>\last-version
	PGData       string // <Data>\pgdata
	InstallState string // <Data>\install.json, Zugangsdaten der grünen Adresse
	Caddy        string // <Data>\caddy
	Logs         string // <Data>\logs
	Backups      string // <Data>\backups, Dumps mit Passwort-Hashes
	Auftraege    string // <Data>\auftraege, Aufträge der Konsole an den Dienst
}

// Dateinamen im Datenverzeichnis, die auch der Docker-Starter schreibt.
const (
	lastVersionFile = "last-version"
	pgdataDir       = "pgdata"
)

// NewPaths leitet alle Pfade aus %ProgramFiles%, dem Datenverzeichnis und der Version ab.
// data kommt aus core.StateDir(), damit Starter und Einzeldatei dasselbe Verzeichnis prüfen.
func NewPaths(programFiles, data, version string) Paths {
	program := filepath.Join(programFiles, "jotti", version)
	return Paths{
		Program:      program,
		Exe:          filepath.Join(program, "jotti.exe"),
		PostgresBin:  filepath.Join(program, "postgres", "bin"),
		App:          filepath.Join(program, "app"),
		Laufzeit:     filepath.Join(program, "laufzeit"),
		Data:         data,
		Env:          filepath.Join(data, ".env"),
		LastVersion:  filepath.Join(data, lastVersionFile),
		PGData:       filepath.Join(data, pgdataDir),
		InstallState: filepath.Join(data, "install.json"),
		Caddy:        filepath.Join(data, "caddy"),
		Logs:         filepath.Join(data, "logs"),
		Backups:      filepath.Join(data, "backups"),
		Auftraege:    filepath.Join(data, "auftraege"),
	}
}

// DockerInstallation meldet eine Docker-Installation im Datenverzeichnis: Der Starter
// schreibt last-version erst nach einem gesunden Start, die Einzeldatei hält ihre Daten
// in pgdata. last-version ohne pgdata gehört also zu Daten im Docker-Volume.
func DockerInstallation(dataDir string) (bool, error) {
	lastVersion, err := exists(filepath.Join(dataDir, lastVersionFile))
	if err != nil {
		return false, err
	}
	pgdata, err := exists(filepath.Join(dataDir, pgdataDir))
	if err != nil {
		return false, err
	}
	return lastVersion && !pgdata, nil
}

// extractedMarker liegt im Programmordner, sobald Extract ihn vollständig befüllt hat.
const extractedMarker = ".entpackt"

// Extract entpackt postgres.zip nach <dst>\postgres und kopiert app/ und lizenzen/ nach <dst>.
// Ein vollständig entpackter Ordner trägt die Marker-Datei; ein zweiter Aufruf ändert dann nichts.
func Extract(src fs.FS, dst string) error {
	marker := filepath.Join(dst, extractedMarker)
	done, err := exists(marker)
	if err != nil || done {
		return err
	}
	// Ein abgebrochener Lauf hinterlässt halbe Ordner ohne Marker.
	for _, dir := range []string{"postgres", "app", "lizenzen"} {
		if err := os.RemoveAll(filepath.Join(dst, dir)); err != nil {
			return err
		}
	}

	zipData, err := fs.ReadFile(src, "postgres.zip")
	if err != nil {
		return err
	}
	if err := unzip(zipData, filepath.Join(dst, "postgres")); err != nil {
		return fmt.Errorf("postgres.zip: %w", err)
	}
	for _, dir := range []string{"app", "lizenzen"} {
		sub, err := fs.Sub(src, dir)
		if err != nil {
			return err
		}
		if err := os.CopyFS(filepath.Join(dst, dir), sub); err != nil {
			return fmt.Errorf("%s: %w", dir, err)
		}
	}
	return os.WriteFile(marker, nil, 0o600)
}

// CopyExe legt src als dst ab. Der letzte Schritt ist ein Umbenennen, damit dst nie halb ist.
func CopyExe(src, dst string) error {
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}
	if dstInfo, err := os.Stat(dst); err == nil && os.SameFile(srcInfo, dstInfo) {
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close() //nolint:errcheck // nur gelesen
	tmp := dst + ".neu"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}

func unzip(data []byte, dst string) error {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	for _, f := range r.File {
		name := path.Clean(f.Name)
		if !fs.ValidPath(name) || strings.Contains(name, `\`) {
			return fmt.Errorf("ungueltiger Pfad im Archiv: %q", f.Name)
		}
		target := filepath.Join(dst, filepath.FromSlash(name))
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o750); err != nil {
				return err
			}
			continue
		}
		if err := writeZipFile(f, target); err != nil {
			return err
		}
	}
	return nil
}

func writeZipFile(f *zip.File, target string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
		return err
	}
	in, err := f.Open()
	if err != nil {
		return err
	}
	defer in.Close() //nolint:errcheck // read-only
	out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil { //nolint:gosec // G110: das Archiv ist eingebettet und gepinnt
		_ = out.Close()
		return err
	}
	return out.Close()
}

func exists(p string) (bool, error) {
	_, err := os.Stat(p)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}
