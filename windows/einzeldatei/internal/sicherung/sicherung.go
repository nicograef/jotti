// Package sicherung kennt die Dateien rund um Backups: ihre Namen, was in ihnen steckt und die
// Merkzettel, mit denen Konsole und Dienst ein Update oder ein Zurückspielen auch nach einem
// Stromausfall zu Ende bringen.
package sicherung

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/core"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
)

const (
	// Behalten ist die Zahl der Backups, die die Rotation stehen lässt.
	Behalten = 5
	// TeilEndung trägt ein Backup, solange pg_dump daran schreibt.
	TeilEndung = ".teil"

	updateDatei  = "update.json"
	auftragDatei = "zurueckspielen.json"
	beginnDatei  = "zurueckspielen-beginn.json"
	zeitFormat   = "20060102-150405"
	schlusszeile = "-- PostgreSQL database dump complete"
)

var (
	dumpName    = regexp.MustCompile(`^jotti-\d{8}-\d{6}-(v?\d+\.\d+\.\d+[0-9A-Za-z.+-]*)\.dump$`)
	versionName = regexp.MustCompile(`^v?\d+\.\d+\.\d+[0-9A-Za-z.+-]*$`)
)

// Name ist der Dateiname eines Backups; version ist die, die seine Daten geschrieben hat.
func Name(zeit time.Time, version string) string {
	if !versionName.MatchString(version) {
		version = "unbekannt"
	}
	return "jotti-" + zeit.Format(zeitFormat) + "-" + version + ".dump"
}

// UebernahmeName ist der Dateiname des Dumps aus einer Docker-Installation. Die Rotation lässt ihn stehen.
func UebernahmeName(zeit time.Time, version string) string {
	return "uebernahme-" + strings.TrimPrefix(Name(zeit, version), "jotti-")
}

// VersionAus liest die Version aus dem Namen eines Backups; leer heißt unbekannt.
func VersionAus(name string) string {
	if m := dumpName.FindStringSubmatch(name); m != nil {
		return m[1]
	}
	return ""
}

// Rotiere löscht in dir die ältesten jotti-*.dump, bis Behalten übrig sind. Andere Dateien bleiben,
// auch die in gebraucht: Geht die Uhr des Rechners nach, gilt das jüngste Backup als das älteste.
func Rotiere(dir string, gebraucht ...string) error {
	treffer, err := filepath.Glob(filepath.Join(dir, "jotti-*.dump"))
	if err != nil {
		return err
	}
	namen := make([]string, len(treffer))
	for i, pfad := range treffer {
		namen[i] = filepath.Base(pfad)
	}
	for _, name := range core.DumpsToDelete(namen, Behalten) {
		if pfad := filepath.Join(dir, name); !slices.Contains(gebraucht, pfad) {
			err = errors.Join(err, os.Remove(pfad))
		}
	}
	return err
}

// RaeumeTeile löscht halbe Backups abgebrochener Läufe.
func RaeumeTeile(dir string) error {
	teile, err := filepath.Glob(filepath.Join(dir, "*.dump"+TeilEndung))
	for _, teil := range teile {
		err = errors.Join(err, entferne(teil))
	}
	return err
}

// Update ist der Merkzettel eines Updates. Er liegt von der Aktivierung der neuen Version bis zum
// nächsten gesunden Start; Dump kommt dazu, sobald das geprüfte Backup liegt, also vor der Migration.
type Update struct {
	Von  string `json:"von"`
	Nach string `json:"nach"`
	Dump string `json:"dump"`
}

// NeuesUpdate ist der Merkzettel für das Update von alt auf neu. Kam das vorige Update nie gesund
// hoch, führt der Rückweg weiter zu dessen Ausgangsversion und deren Backup.
func NeuesUpdate(offen *Update, alt, neu string) Update {
	if offen == nil {
		return Update{Von: alt, Nach: neu}
	}
	return Update{Von: offen.Von, Nach: neu, Dump: offen.Dump}
}

// Auftrag lässt den Dienst der Version Version die Datei Datei einspielen.
type Auftrag struct {
	Datei   string `json:"datei"`
	Version string `json:"version"`
	// Vorher ist die Version, die nach einem gescheiterten Einspielen wieder läuft. Leer ist sie beim
	// Rückweg aus einem Update: Dort gibt es keinen besseren Stand als den Dump.
	Vorher        string `json:"vorher"`
	LetzteVersion string `json:"letzteVersion"`
	// Verworfen ist der Ordnername der abgelösten Datenbank, gesetzt vor dem Tausch.
	Verworfen string `json:"verworfen"`
	Fertig    bool   `json:"fertig"`
	// Wiederholung führt nur vor eine abgebrochene Migration zurück; das Update läuft danach weiter.
	Wiederholung bool `json:"wiederholung"`
}

// LiesUpdate liefert nil, wenn kein Update offen ist.
func LiesUpdate(p layout.Paths) (*Update, error) { return LiesZettel[Update](p, updateDatei) }

// SchreibeUpdate ersetzt den Merkzettel des Updates.
func SchreibeUpdate(ctx context.Context, p layout.Paths, u Update) error {
	return SchreibeZettel(ctx, p, updateDatei, u)
}

// LiesAuftrag liefert nil, wenn nichts einzuspielen ist.
func LiesAuftrag(p layout.Paths) (*Auftrag, error) { return LiesZettel[Auftrag](p, auftragDatei) }

// SchreibeAuftrag ersetzt den Auftrag.
func SchreibeAuftrag(ctx context.Context, p layout.Paths, a Auftrag) error {
	return SchreibeZettel(ctx, p, auftragDatei, a)
}

// beginn ist der Merkzettel vom Halt des Dienstes bis zum Auftrag: Bricht die Konsole dazwischen ab,
// ist nichts eingespielt.
type beginn struct {
	Datei string `json:"datei"`
}

// SchreibeBeginn hält fest, dass datei gleich eingespielt werden soll.
func SchreibeBeginn(ctx context.Context, p layout.Paths, datei string) error {
	return SchreibeZettel(ctx, p, beginnDatei, beginn{datei})
}

// LoescheBeginn entfernt den Merkzettel; ab dann gilt der Auftrag.
func LoescheBeginn(p layout.Paths) error { return LoescheZettel(p, beginnDatei) }

// BeendeBeginn entfernt einen liegen gebliebenen Merkzettel und meldet, ob das Einspielen ohne Auftrag
// abbrach. Die Kopie der fremden Datei geht mit, sofern sie nicht zu auftrag gehört.
func BeendeBeginn(p layout.Paths, auftrag *Auftrag) (abgebrochen bool, err error) {
	b, err := LiesZettel[beginn](p, beginnDatei)
	if err != nil || b == nil {
		return false, err
	}
	if filepath.Dir(b.Datei) == p.Auftraege && (auftrag == nil || auftrag.Datei != b.Datei) {
		if err := entferne(b.Datei); err != nil {
			return false, err
		}
	}
	return auftrag == nil, LoescheBeginn(p)
}

// LoescheUpdate entfernt den Merkzettel des Updates.
func LoescheUpdate(p layout.Paths) error { return LoescheZettel(p, updateDatei) }

// LoescheAuftrag entfernt den Auftrag und die Kopie einer fremden Datei, die für ihn angelegt wurde.
// Eine Kopie, die liegen bleibt, schadet nicht.
func LoescheAuftrag(p layout.Paths) error {
	a, err := LiesAuftrag(p)
	if err != nil || a == nil {
		return err
	}
	if err := LoescheZettel(p, auftragDatei); err != nil {
		return err
	}
	if filepath.Dir(a.Datei) == p.Auftraege {
		if err := entferne(a.Datei); err != nil {
			slog.Warn("Die Kopie des Backups laesst sich nicht loeschen", "error", err)
		}
	}
	return nil
}

// LiesZettel liefert nil, wenn der Merkzettel name fehlt.
func LiesZettel[T any](p layout.Paths, name string) (*T, error) {
	data, err := os.ReadFile(filepath.Join(p.Auftraege, name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil //nolint:nilnil // kein Merkzettel ist kein Fehler
	}
	if err != nil {
		return nil, err
	}
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return &v, nil
}

// SchreibeZettel legt erst eine vollständige Datei daneben, damit ein Stromausfall keinen halben Merkzettel hinterlässt.
func SchreibeZettel(ctx context.Context, p layout.Paths, name string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	ziel := filepath.Join(p.Auftraege, name)
	return kopiere(ctx, bytes.NewReader(data), ziel)
}

// LoescheZettel entfernt den Merkzettel name, falls es ihn gibt.
func LoescheZettel(p layout.Paths, name string) error {
	return entferne(filepath.Join(p.Auftraege, name))
}

// entferne wartet bis zu zehn Sekunden: Windows löscht keine Datei, die die Konsole oder ein Virenscanner gerade liest.
func entferne(path string) error {
	for versuch := 1; ; versuch++ {
		err := os.Remove(path)
		if err == nil || errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if versuch == 100 {
			return err
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// kopiere schreibt nach ziel+".neu", zwingt die Daten auf die Platte und benennt dann um.
func kopiere(ctx context.Context, quelle io.Reader, ziel string) error {
	neu := ziel + ".neu"
	out, err := os.OpenFile(neu, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, quelle)
	if err == nil {
		err = out.Sync()
	}
	if err = errors.Join(err, out.Close()); err != nil {
		return errors.Join(err, entferne(neu))
	}
	return Umbenennen(ctx, neu, ziel)
}

// Kopiere legt quelle als ziel ab und ersetzt eine vorhandene Datei erst durch eine vollständige.
func Kopiere(ctx context.Context, quelle, ziel string) error {
	in, err := os.Open(quelle)
	if err != nil {
		return err
	}
	defer in.Close() //nolint:errcheck // nur gelesen
	info, err := in.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s ist keine Datei", quelle)
	}
	return kopiere(ctx, in, ziel)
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

// HoechsteMigration ist die höchste Nummer der Dateien NN_<name>.up.sql in migrations.
func HoechsteMigration(migrations fs.FS) (int, error) {
	dateien, err := fs.Glob(migrations, "*.up.sql")
	if err != nil {
		return 0, err
	}
	hoechste := 0
	for _, name := range dateien {
		nummer, _, _ := strings.Cut(name, "_")
		n, err := strconv.Atoi(nummer)
		if err != nil {
			return 0, fmt.Errorf("migration %s: %w", name, err)
		}
		hoechste = max(hoechste, n)
	}
	if hoechste == 0 {
		return 0, errors.New("keine Migrationen eingebettet")
	}
	return hoechste, nil
}

// ErrKeinJotti heißt: Die Datei enthält keinen Stand von schema_migrations.
var ErrKeinJotti = errors.New("darin steckt keine jotti-Datenbank")

// SchemaVersion liest aus dem SQL-Text eines Dumps die Nummer der letzten Migration.
func SchemaVersion(r io.Reader) (int, error) {
	in := bufio.NewReader(r)
	gefunden := false
	for {
		zeile, err := in.ReadString('\n')
		if gefunden {
			nummer, dirty, _ := strings.Cut(strings.TrimSpace(zeile), "\t")
			n, convErr := strconv.Atoi(nummer)
			if convErr != nil {
				return 0, ErrKeinJotti
			}
			if dirty != "f" {
				return 0, errors.New("das Backup stammt aus einer abgebrochenen Migration")
			}
			return n, nil
		}
		gefunden = strings.HasPrefix(zeile, "COPY public.schema_migrations (")
		if errors.Is(err, io.EOF) {
			return 0, ErrKeinJotti
		}
		if err != nil {
			return 0, err
		}
	}
}

// Vollstaendig prüft die Schlusszeile von pg_dump: Ein an einer Anweisung abgeschnittener
// SQL-Dump liefe sonst ohne Fehler durch.
func Vollstaendig(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close() //nolint:errcheck // nur gelesen
	info, err := f.Stat()
	if err != nil {
		return false, err
	}
	ende := make([]byte, min(info.Size(), 4096))
	if _, err := f.ReadAt(ende, info.Size()-int64(len(ende))); err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	for zeile := range strings.Lines(string(ende)) {
		if strings.TrimRight(zeile, "\r\n") == schlusszeile {
			return true, nil
		}
	}
	return false, nil
}
