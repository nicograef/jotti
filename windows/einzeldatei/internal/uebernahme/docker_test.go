package uebernahme

import (
	"errors"
	"testing"
)

func TestDockerErkennung(t *testing.T) {
	fehler := errors.New("exit status 1")
	cases := []struct {
		name    string
		ausgabe string
		err     error
		spuren  bool
		want    bool
	}{
		{"Volume da, Datenverzeichnis leer", `[{"Name":"jotti-local_postgres-data"}]`, nil, false, true},
		{"Volume da mit Spuren", `[{"Name":"jotti-local_postgres-data"}]`, nil, true, true},
		{"kein Volume, untergeschobene Dateien", "[]\nError response from daemon: get jotti-local_postgres-data: no such volume", fehler, true, false},
		{"Docker aus mit Spuren", "error during connect: open //./pipe/docker_engine: The system cannot find the file specified.", fehler, true, true},
		{"Docker aus ohne Spuren", "error during connect: open //./pipe/docker_engine: The system cannot find the file specified.", fehler, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := deute(tc.ausgabe, tc.err).Verweigern(tc.spuren); got != tc.want {
				t.Fatalf("Verweigern = %v, want %v", got, tc.want)
			}
		})
	}
}
