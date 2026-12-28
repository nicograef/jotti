package layout

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"
	"time"
)

func TestPlanUpdate(t *testing.T) {
	cases := []struct {
		name      string
		installed string
		own       string
		want      UpdateAction
	}{
		{"nichts installiert", "", "v1.0.0", Einrichten},
		{"dieselbe Version", "v1.0.0", "v1.0.0", Menue},
		{"neuere Datei", "v1.9.0", "v1.10.0", Update},
		{"aeltere Datei", "v1.10.0", "v1.9.0", Ablehnen},
		{"Vorabversion auf die naechste", "v1.0.0-rc1", "v1.0.0-rc2", Update},
		{"Release auf die Vorabversion", "v1.0.0-rc1", "v1.0.0", Update},
		{"Vorabversion auf das Release", "v1.0.0", "v1.0.0-rc1", Ablehnen},
		{"Release ersetzt einen Dev-Build", "dev", "v1.0.0", Update},
		{"Dev-Build ersetzt kein Release", "v1.0.0", "dev", Ablehnen},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := PlanUpdate(tc.installed, tc.own); got != tc.want {
				t.Fatalf("PlanUpdate(%q, %q) = %v, want %v", tc.installed, tc.own, got, tc.want)
			}
		})
	}
}

func TestRemoveOldVersions(t *testing.T) {
	root := t.TempDir()
	for _, v := range []string{"v1.0.0", "v1.1.0", "v1.2.0"} {
		if err := os.MkdirAll(filepath.Join(root, v, "postgres"), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	if err := RemoveOldVersions(root, "v1.1.0", "v1.2.0"); err != nil {
		t.Fatal(err)
	}
	var left []string
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		left = append(left, e.Name())
	}
	if want := []string{"v1.1.0", "v1.2.0"}; !slices.Equal(left, want) {
		t.Fatalf("uebrig = %v, want %v", left, want)
	}
}

func programmdateien(t *testing.T) fstest.MapFS {
	t.Helper()
	var archive bytes.Buffer
	w := zip.NewWriter(&archive)
	f, err := w.Create("bin/postgres.exe")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("postgres")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return fstest.MapFS{
		"postgres.zip":          {Data: archive.Bytes()},
		"app/index.html":        {Data: []byte("<html>")},
		"lizenzen/postgres.txt": {Data: []byte("Lizenz")},
	}
}

func TestExtract_RepariertFehlendeDatei(t *testing.T) {
	src := programmdateien(t)
	for _, name := range []string{"postgres/bin/postgres.exe", "app/index.html", "lizenzen/postgres.txt", ".entpackt"} {
		t.Run(name, func(t *testing.T) {
			dst := t.TempDir()
			if err := Extract(src, dst); err != nil {
				t.Fatal(err)
			}
			if !Complete(src, dst) {
				t.Fatal("frisch entpackt und doch unvollstaendig")
			}
			if err := os.Remove(filepath.Join(dst, name)); err != nil {
				t.Fatal(err)
			}
			if Complete(src, dst) {
				t.Fatalf("ohne %s vollstaendig", name)
			}
			if err := Extract(src, dst); err != nil {
				t.Fatal(err)
			}
			if !Complete(src, dst) {
				t.Fatal("nicht repariert")
			}
		})
	}
}

// Neben den Programmdateien hält der Umzug docker.exe aus einem Benutzerprofil gesperrt, während Extract läuft.
func TestExtract_LaesstFremdeDateiInRuhe(t *testing.T) {
	src, dst := programmdateien(t), t.TempDir()
	if err := os.WriteFile(filepath.Join(dst, "docker.exe"), []byte("docker"), 0o400); err != nil { // nicht zum Schreiben zu öffnen
		t.Fatal(err)
	}
	if err := Extract(src, dst); err != nil {
		t.Fatal(err)
	}
	if !Complete(src, dst) {
		t.Fatal("nicht vollstaendig entpackt")
	}
}

// Ein nicht leerer Ordner sperrt das Umbenennen wie ein Virenscanner, der die frische Datei noch offen hält.
func TestCopyExe_WartetAufVirenscanner(t *testing.T) {
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "download.exe"), filepath.Join(dir, "jotti.exe")
	if err := os.WriteFile(src, []byte("jotti"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dst, "gesperrt"), 0o700); err != nil {
		t.Fatal(err)
	}
	frei := time.AfterFunc(200*time.Millisecond, func() { _ = os.RemoveAll(dst) })
	defer frei.Stop()
	if err := CopyExe(t.Context(), src, dst); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(dst); err != nil || string(got) != "jotti" {
		t.Fatalf("jotti.exe = %q, %v", got, err)
	}
}
