package laufzeit

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// explorer.exe trägt seine Signatur von Microsoft in der Datei; git.exe signiert ein anderer Herausgeber.
func TestSperren(t *testing.T) {
	explorer, err := os.ReadFile(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"))
	if err != nil {
		t.Fatal(err)
	}
	veraendert := append([]byte(nil), explorer...)
	veraendert[len(veraendert)/2] ^= 0xff
	gitPfad, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	git, err := os.ReadFile(gitPfad)
	if err != nil {
		t.Fatal(err)
	}
	eigene, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	unsigniert, err := os.ReadFile(eigene)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name   string
		inhalt []byte
		fehler string // leer: die Datei wird angenommen
	}{
		{"microsoft", explorer, ""},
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
			freigeben, err := sperren(path)
			if tc.fehler != "" {
				if err == nil {
					freigeben()
					t.Fatal("sperren nimmt die Datei an")
				}
				if !strings.Contains(err.Error(), tc.fehler) {
					t.Fatalf("Fehler = %v, want %q", err, tc.fehler)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, unsigniert, 0o600); err == nil {
				t.Error("gesperrte Datei laesst sich ueberschreiben")
			}
			if err := os.Rename(path, path+".alt"); err == nil {
				t.Error("gesperrte Datei laesst sich umbenennen")
			}
			if err := os.Rename(filepath.Dir(path), filepath.Dir(path)+"-alt"); err == nil {
				t.Error("Ordner der gesperrten Datei laesst sich umbenennen")
			}
			freigeben()
			if err := os.Remove(path); err != nil {
				t.Errorf("freigegebene Datei bleibt gesperrt: %v", err)
			}
		})
	}
}
