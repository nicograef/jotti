//go:build !windows

package postgres

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// Nur ohne postmaster.pid oder mit der Antwort "laeuft nicht" (3) steht Postgres sicher. Sonst benennte
// die Konsole pgdata unter einem laufenden Postmaster um.
func TestRunning(t *testing.T) {
	for name, tc := range map[string]struct {
		pid    string
		pgCtl  string // leer: es gibt keines
		want   bool
		fehler bool
	}{
		"sauber beendet, auch ohne pg_ctl":  {},
		"pg_ctl fehlt":                      {pid: strconv.Itoa(os.Getpid()), fehler: true},
		"laeuft":                            {pid: strconv.Itoa(os.Getpid()), pgCtl: "exit 0", want: true},
		"laeuft nicht":                      {pid: strconv.Itoa(os.Getpid()), pgCtl: "exit 3"},
		"pg_ctl scheitert":                  {pid: strconv.Itoa(os.Getpid()), pgCtl: "exit 1", fehler: true},
		"leere PID-Datei nach Stromausfall": {pid: "\n", pgCtl: "exit 1"},
	} {
		t.Run(name, func(t *testing.T) {
			c := Cluster{Bin: t.TempDir(), Data: t.TempDir()}
			if tc.pid != "" {
				if err := os.WriteFile(filepath.Join(c.Data, "postmaster.pid"), []byte(tc.pid), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if tc.pgCtl != "" {
				if err := os.WriteFile(filepath.Join(c.Bin, "pg_ctl"), []byte("#!/bin/sh\n"+tc.pgCtl+"\n"), 0o700); err != nil { //nolint:gosec // G306: das Skript muss ausführbar sein
					t.Fatal(err)
				}
			}
			got, err := c.Running(t.Context())
			if got != tc.want || (err != nil) != tc.fehler {
				t.Errorf("got %t, %v; want %t, Fehler %t", got, err, tc.want, tc.fehler)
			}
		})
	}
}
