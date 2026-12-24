// Package layout kennt die Ablage der Einzeldatei: Programmordner je Version und Datenverzeichnis.
package layout

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/core"
)

// Paths sind die Pfade einer Version im Programmordner und im Datenverzeichnis.
type Paths struct {
	Version      string
	ProgramRoot  string // %ProgramFiles%\jotti, ein Ordner je Version
	Program      string // %ProgramFiles%\jotti\<version>
	Exe          string // <Program>\jotti.exe, das Binary des Dienstes
	PostgresBin  string // <Program>\postgres\bin
	App          string // <Program>\app
	Laufzeit     string // <Program>\laufzeit, nur während der Installation der Visual-C++-Laufzeit
	Data         string // core.StateDir(): %PROGRAMDATA%\jotti
	Zugang       string // <Data>\zugang, privat: Dateien direkt in Data öffnet jotti-start.exe dem angemeldeten Benutzer
	Env          string // <Zugang>\zugangsdaten.env; <Data>\.env gehört der Docker-Installation
	LastVersion  string // <Data>\last-version
	PGData       string // <Data>\pgdata
	InstallState string // <Data>\install.json, Zugangsdaten der grünen Adresse
	Caddy        string // <Data>\caddy
	Logs         string // <Data>\logs
	Backups      string // <Data>\backups, Dumps mit Passwort-Hashes
	Auftraege    string // <Data>\auftraege, Aufträge der Konsole an den Dienst
}

// Dateinamen im Datenverzeichnis, die auch die Docker-Installation schreibt.
const (
	lastVersionFile = "last-version"
	pgdataDir       = "pgdata"
)

// NewPaths leitet alle Pfade aus %ProgramFiles%, dem Datenverzeichnis und der Version ab.
// data kommt aus core.StateDir(), damit Docker-Installation und Einzeldatei dasselbe Verzeichnis prüfen.
func NewPaths(programFiles, data, version string) Paths {
	root := filepath.Join(programFiles, "jotti")
	program := filepath.Join(root, version)
	return Paths{
		Version:      version,
		ProgramRoot:  root,
		Program:      program,
		Exe:          filepath.Join(program, "jotti.exe"),
		PostgresBin:  filepath.Join(program, "postgres", "bin"),
		App:          filepath.Join(program, "app"),
		Laufzeit:     filepath.Join(program, "laufzeit"),
		Data:         data,
		Zugang:       filepath.Join(data, "zugang"),
		Env:          filepath.Join(data, "zugang", "zugangsdaten.env"),
		LastVersion:  filepath.Join(data, lastVersionFile),
		PGData:       filepath.Join(data, pgdataDir),
		InstallState: filepath.Join(data, "install.json"),
		Caddy:        filepath.Join(data, "caddy"),
		Logs:         filepath.Join(data, "logs"),
		Backups:      filepath.Join(data, "backups"),
		Auftraege:    filepath.Join(data, "auftraege"),
	}
}

// UpdateAction sagt, was ein Doppelklick tut.
type UpdateAction int

const (
	Einrichten UpdateAction = iota
	Menue
	Update
	Ablehnen
)

// PlanUpdate vergleicht die installierte Version (leer: keine) mit der dieser Datei. Ein Dev-Build
// ersetzt keine andere Version, weil er vor der Migration kein Backup zieht.
func PlanUpdate(installed, own string) UpdateAction {
	switch {
	case installed == "":
		return Einrichten
	case installed == own:
		return Menue
	case own == "dev" || core.IsDowngrade(own, installed):
		return Ablehnen
	default:
		return Update
	}
}

// VersionOf liest die Version aus dem Pfad des Dienst-Binarys; leer, wenn es nicht im Programmordner liegt.
func (p Paths) VersionOf(exe string) string {
	program := filepath.Dir(exe)
	if exe == "" || !strings.EqualFold(filepath.Dir(program), p.ProgramRoot) {
		return ""
	}
	return filepath.Base(program)
}

// Installed meldet, ob der Programmordner vollständig ist.
func (p Paths) Installed() bool {
	for _, file := range []string{p.Exe, filepath.Join(p.Program, extractedMarker)} {
		if ok, err := exists(file); err != nil || !ok {
			return false
		}
	}
	return true
}

// RemoveOldVersions löscht unter root jeden Ordner einer Version, die nicht in keep steht.
func RemoveOldVersions(root string, keep ...string) error {
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() && !slices.Contains(keep, entry.Name()) {
			err = errors.Join(err, os.RemoveAll(filepath.Join(root, entry.Name())))
		}
	}
	return err
}

// extractedMarker liegt im Programmordner, sobald Extract ihn vollständig befüllt hat.
const extractedMarker = ".entpackt"

// Extract entpackt postgres.zip nach <dst>\postgres und kopiert app/ und lizenzen/ nach <dst>.
// Ein vollständig entpackter Ordner trägt die Marker-Datei; ein zweiter Aufruf ändert dann nichts.
func Extract(src fs.FS, dst string) error {
	if Complete(src, dst) {
		return nil
	}
	marker := filepath.Join(dst, extractedMarker)
	if err := os.Remove(marker); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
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
	// Der Marker steht für fertige Dateien, auch wenn gleich der Strom ausfällt.
	if err := syncTree(dst); err != nil {
		return err
	}
	return WriteFileSync(marker, nil)
}

// Complete meldet, ob dst den Marker trägt und jede Datei aus src mit ihrer Größe da ist.
func Complete(src fs.FS, dst string) bool {
	if done, err := exists(filepath.Join(dst, extractedMarker)); err != nil || !done {
		return false
	}
	zipData, err := fs.ReadFile(src, "postgres.zip")
	if err != nil {
		return false
	}
	archive, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return false
	}
	for _, f := range archive.File {
		if !f.FileInfo().IsDir() && !hasSize(filepath.Join(dst, "postgres", filepath.FromSlash(f.Name)), f.FileInfo().Size()) {
			return false
		}
	}
	return hasTree(src, "app", dst) && hasTree(src, "lizenzen", dst)
}

func hasTree(src fs.FS, dir, dst string) bool {
	return fs.WalkDir(src, dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !hasSize(filepath.Join(dst, filepath.FromSlash(name)), info.Size()) {
			return fs.ErrNotExist
		}
		return nil
	}) == nil
}

func hasSize(path string, size int64) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Size() == size
}

// syncTree zwingt alle Dateien unter dir auf die Platte, acht zugleich.
func syncTree(dir string) error {
	files := make(chan string)
	results := make(chan error)
	const workers = 8
	for range workers {
		go func() {
			var err error
			for path := range files {
				err = errors.Join(err, syncFile(path))
			}
			results <- err
		}()
	}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			files <- path
		}
		return err
	})
	close(files)
	for range workers {
		err = errors.Join(err, <-results)
	}
	return err
}

func syncFile(path string) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	return errors.Join(f.Sync(), f.Close())
}

// WriteFileSync schreibt data nach path und kehrt erst zurück, wenn es auf der Platte liegt.
func WriteFileSync(path string, data []byte) error {
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}
	return syncFile(path)
}

// CopyExe legt src als dst ab. Der letzte Schritt ist ein Umbenennen, damit dst nie halb ist.
func CopyExe(ctx context.Context, src, dst string) error {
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
	if err := errors.Join(out.Sync(), out.Close()); err != nil {
		return err
	}
	return Umbenennen(ctx, tmp, dst)
}

// Umbenennen wartet bis zu zehn Sekunden auf Virenscanner, die frische Dateien noch offen halten.
func Umbenennen(ctx context.Context, von, nach string) error {
	for versuch := 1; ; versuch++ {
		err := os.Rename(von, nach)
		if err == nil || versuch == 20 || errors.Is(err, fs.ErrNotExist) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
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
