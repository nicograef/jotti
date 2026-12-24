package laufzeit

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Als gültiges Muster dient das Paket selbst aus dem Package Cache des Windows-Runners.
// explorer.exe ist von Microsoft, aber auf "Microsoft Windows" signiert, git.exe von einem anderen Herausgeber.
func TestSperren(t *testing.T) {
	pakete, err := filepath.Glob(filepath.Join(os.Getenv("ProgramData"), "Package Cache", "*", paketName))
	if err != nil || len(pakete) == 0 {
		t.Fatalf("kein %s im Package Cache: %v", paketName, err)
	}
	paket := lies(t, pakete[0])
	explorer := lies(t, filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"))
	veraendert := append([]byte(nil), paket...)
	veraendert[len(veraendert)/2] ^= 0xff
	gitPfad, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	git := lies(t, gitPfad)
	eigene, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	unsigniert := lies(t, eigene)

	cases := []struct {
		name   string
		inhalt []byte
		fehler string // leer: die Datei wird angenommen
	}{
		{"paket", paket, ""},
		{"anderer Name von Microsoft", explorer, "statt von"},
		{"veraendert", veraendert, " "},
		{"unsigniert", unsigniert, " "},
		{"fremder Herausgeber", git, "statt von"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "paket.exe")
			if err := os.WriteFile(path, tc.inhalt, 0o600); err != nil {
				t.Fatal(err)
			}
			if tc.fehler != "" {
				pruefeAbgewiesen(t, path, tc.fehler)
				return
			}
			freigeben, err := sperren(path)
			if err != nil {
				t.Fatal(err)
			}
			pruefeGesperrt(t, path)
			freigeben()
			if err := os.Remove(path); err != nil {
				t.Errorf("freigegebene Datei bleibt gesperrt: %v", err)
			}
		})
	}
}

func lies(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // G703: ein Programm des Rechners, das der Test nur liest
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func pruefeAbgewiesen(t *testing.T, path, fehler string) {
	t.Helper()
	freigeben, err := sperren(path)
	if err == nil {
		freigeben()
		t.Fatal("sperren nimmt die Datei an")
	}
	if !errors.Is(err, errSignatur) || !strings.Contains(err.Error(), fehler) {
		t.Fatalf("Fehler = %v, want %q", err, fehler)
	}
}

// pruefeGesperrt verlangt, dass niemand die geprüfte Datei austauschen kann.
func pruefeGesperrt(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("anderes"), 0o600); err == nil {
		t.Error("gesperrte Datei laesst sich ueberschreiben")
	}
	if err := os.Rename(path, path+".alt"); err == nil {
		t.Error("gesperrte Datei laesst sich umbenennen")
	}
	if err := os.Rename(filepath.Dir(path), filepath.Dir(path)+"-alt"); err == nil {
		t.Error("Ordner der gesperrten Datei laesst sich umbenennen")
	}
}
