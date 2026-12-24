//go:build !windows

package host

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Ein schreibgeschützter Ordner sperrt das Umbenennen wie ein Virenscanner, der die Datei noch offen hält.
func TestAdoptData_WartetAufVirenscanner(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "last-version")
	if err := os.WriteFile(marker, []byte("v1.0.0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o500); err != nil { //nolint:gosec // G302: ein Ordner braucht das x-Bit
		t.Fatal(err)
	}
	frei := time.AfterFunc(200*time.Millisecond, func() { _ = os.Chmod(dir, 0o700) }) //nolint:gosec // ebenso
	defer frei.Stop()
	aside, err := AdoptData(t.Context(), dir, filepath.Join(dir, "pgdata"), "", []string{"last-version"})
	if err != nil || len(aside) != 1 {
		t.Fatalf("aside = %v, %v; want den umbenannten Marker", aside, err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("der Marker liegt noch da: %v", err)
	}
}
