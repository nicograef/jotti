package logfile

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLogfile_Rotation(t *testing.T) {
	const maxBytes = 5 << 20
	dir := t.TempDir()
	w := New(dir, maxBytes, 3)
	// Jede Zeile hat 1 MB; die erste Ziffer sagt, welche es ist.
	for i := range 23 {
		zeile := append(bytes.Repeat([]byte{byte('a' + i)}, 1<<20-1), '\n')
		if _, err := w.Write(zeile); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if want := []string{"jotti.log", "jotti.log.1", "jotti.log.2"}; !slices.Equal(names, want) {
		t.Fatalf("Dateien = %v, want %v", names, want)
	}
	for _, tc := range []struct {
		name  string
		bytes int
		first byte
	}{
		{"jotti.log", 3 << 20, 'u'},
		{"jotti.log.1", 5 << 20, 'p'},
		{"jotti.log.2", 5 << 20, 'k'},
	} {
		data, err := os.ReadFile(filepath.Join(dir, tc.name))
		if err != nil {
			t.Fatal(err)
		}
		if len(data) != tc.bytes || data[0] != tc.first {
			t.Errorf("%s: %d Bytes ab %q, want %d ab %q", tc.name, len(data), data[0], tc.bytes, tc.first)
		}
	}

	// Ein neuer Lauf hängt an die vorhandene Datei an.
	w = New(dir, maxBytes, 3)
	if _, err := w.Write([]byte("weiter\n")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "jotti.log"))
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 3<<20+len("weiter\n") {
		t.Errorf("jotti.log nach dem zweiten Lauf: %d Bytes", len(data))
	}
}
