// Package logfile schreibt das Log des Dienstes in eine Datei mit begrenzter Größe.
package logfile

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"sync"
)

// Name ist die aktuelle Datei; ältere heißen jotti.log.1, jotti.log.2 und so weiter.
const Name = "jotti.log"

type rotierend struct {
	mu       sync.Mutex
	path     string
	maxBytes int64
	keep     int
	file     *os.File
	size     int64
}

// New schreibt nach dir\jotti.log und beginnt eine neue Datei, bevor maxBytes überschritten ist.
// keep zählt alle Dateien, die aktuelle eingeschlossen. Die Datei entsteht beim ersten Schreiben.
func New(dir string, maxBytes int64, keep int) io.WriteCloser {
	return &rotierend{path: filepath.Join(dir, Name), maxBytes: maxBytes, keep: keep}
}

func (r *rotierend) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.file == nil {
		if err := r.open(); err != nil {
			return 0, err
		}
	}
	if r.size > 0 && r.size+int64(len(p)) > r.maxBytes {
		if err := r.rotate(); err != nil {
			return 0, err
		}
	}
	n, err := r.file.Write(p)
	r.size += int64(n)
	return n, err
}

func (r *rotierend) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.close()
}

func (r *rotierend) close() error {
	if r.file == nil {
		return nil
	}
	err := r.file.Close()
	r.file = nil
	return err
}

func (r *rotierend) open() error {
	file, err := os.OpenFile(r.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return err
	}
	r.file, r.size = file, info.Size()
	return nil
}

// rotate schiebt die Dateien weiter. Hält ein anderes Programm eine davon offen, scheitert unter
// Windows das Umbenennen; dann wächst die aktuelle Datei weiter, statt Zeilen zu verlieren.
func (r *rotierend) rotate() error {
	if err := r.close(); err != nil {
		return err
	}
	for i := r.keep - 1; i > 0; i-- {
		_ = os.Rename(r.nummer(i-1), r.nummer(i))
	}
	return r.open()
}

func (r *rotierend) nummer(i int) string {
	if i == 0 {
		return r.path
	}
	return r.path + "." + strconv.Itoa(i)
}
