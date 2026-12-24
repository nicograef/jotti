package uebernahme

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDeute(t *testing.T) {
	fehler := errors.New("exit status 1")
	for name, tc := range map[string]struct {
		ausgabe string
		err     error
		want    Befund
	}{
		"Volume da":   {`[{"Name":"jotti-local_postgres-data"}]`, nil, Vorhanden},
		"kein Volume": {"[]\nError response from daemon: get jotti-local_postgres-data: no such volume", fehler, Fehlt},
		"Docker aus":  {"error during connect: open //./pipe/docker_engine: The system cannot find the file specified.", fehler, Unbekannt},
	} {
		t.Run(name, func(t *testing.T) {
			if got := deute(tc.ausgabe, tc.err); got != tc.want {
				t.Fatalf("deute = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEntscheide(t *testing.T) {
	for _, tc := range []struct {
		name   string
		befund Befund
		spur   string // Datei im Datenverzeichnis
		want   Entscheidung
	}{
		{"Volume da, keine Spuren", Vorhanden, "", Uebernehmen},
		{"Volume da, .env", Vorhanden, ".env", Uebernehmen},
		{"kein Volume, .env", Fehlt, ".env", Bestaetigen},
		{"kein Volume, last-version", Fehlt, "last-version", Bestaetigen},
		{"kein Volume", Fehlt, "", Anlegen},
		{"Docker aus, .env", Unbekannt, ".env", DockerStarten},
		{"Docker aus, last-version", Unbekannt, "last-version", DockerStarten},
		{"Docker aus, nur Fremdes", Unbekannt, "install.json", Nachfragen},
		{"Docker aus, keine Spuren", Unbekannt, "", Nachfragen},
		{"Docker aus, eigene Zugangsdaten nach abgebrochener Einrichtung", Unbekannt, "zugang/zugangsdaten.env", Nachfragen},
		{"Rest von Docker, .env", (&Docker{installiert: true}).Erkenne(t.Context()), ".env", Nachfragen},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.spur != "" {
				schreibe(t, filepath.Join(dir, tc.spur))
			}
			spuren, err := Spuren(dir)
			if err != nil {
				t.Fatal(err)
			}
			if got := Entscheide(tc.befund, spuren); got != tc.want {
				t.Fatalf("Entscheide = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestFinde(t *testing.T) {
	const (
		rechnerweit = "Programme/Docker/Docker/resources/bin/docker.exe"
		imProfil    = "Users/anna/AppData/Local/Programs/DockerDesktop/resources/bin/docker.exe"
		kopie       = "privat/docker.exe"
	)
	for _, tc := range []struct {
		name        string
		datei       string
		registriert bool
		signatur    error
		docker      string
		installiert bool
	}{
		{"nichts", "", false, nil, "", false},
		{"nur Docker Engine", "Programme/Docker/docker.exe", false, nil, "", false},
		{"fuer alle Benutzer", rechnerweit, false, nil, rechnerweit, true},
		{"fuer einen Benutzer", imProfil, false, nil, kopie, true},
		{"fuer einen Benutzer, fremde Datei", imProfil, false, errors.New("signatur abgelehnt"), "", true},
		{"nur in der Programmliste", "", true, nil, "", true},
		{"Rest einer Installation", "Programme/Docker/Docker/frontend/x", false, nil, "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.datei != "" {
				schreibe(t, filepath.Join(dir, tc.datei))
			}
			privat := filepath.Join(dir, "privat")
			if err := os.Mkdir(privat, 0o700); err != nil {
				t.Fatal(err)
			}
			r := rechner{
				programFiles: filepath.Join(dir, "Programme"), profile: filepath.Join(dir, "Users"), registriert: tc.registriert,
				sperren: func(string) (func(), error) { return func() {}, tc.signatur },
			}
			docker, freigeben, installiert := r.finde(t.Context(), privat)
			want := ""
			if tc.docker != "" {
				want = filepath.Join(dir, tc.docker)
			}
			if docker != want || installiert != tc.installiert {
				t.Fatalf("finde = %q, %v; want %q, %v", docker, installiert, want, tc.installiert)
			}
			freigeben()
			if reste, _ := os.ReadDir(privat); len(reste) != 0 {
				t.Fatalf("im privaten Ordner bleibt %v", reste)
			}
		})
	}
}

func schreibe(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
}
