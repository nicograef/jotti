// Package postgres steuert den eingebetteten Postgres-Cluster über initdb und pg_ctl.
// pg_ctl startet den Postmaster unter Administratorrechten mit eingeschränktem Token.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

// Cluster ist ein Datenverzeichnis samt Binaries; Postgres lauscht nur auf 127.0.0.1:Port.
type Cluster struct {
	Bin  string // Ordner mit initdb, pg_ctl und postgres
	Data string // Datenverzeichnis (pgdata)
	Logs string // Ordner für postgres.log und pg_ctl.log
	Port int
}

// Initialized meldet, ob Data schon einen Cluster trägt.
func (c Cluster) Initialized() bool {
	_, err := os.Stat(filepath.Join(c.Data, "PG_VERSION"))
	return err == nil
}

// Init legt den Cluster mit ICU-Sortierung en-US und SCRAM-Anmeldung an.
func (c Cluster) Init(ctx context.Context, user, password string) error {
	pwfile, err := os.CreateTemp("", "jotti-pw-*")
	if err != nil {
		return err
	}
	defer os.Remove(pwfile.Name()) //nolint:errcheck // Aufräumen nach initdb
	if _, err := pwfile.WriteString(password); err != nil {
		_ = pwfile.Close()
		return err
	}
	if err := pwfile.Close(); err != nil {
		return err
	}
	return c.run(ctx, "initdb",
		"-D", c.Data,
		"-U", user,
		"--pwfile="+pwfile.Name(),
		"-E", "UTF8",
		"--locale=C",
		"--locale-provider=icu",
		"--icu-locale=en-US",
		"--auth=scram-sha-256",
	)
}

// StopOrphan stoppt einen verwaisten Postmaster, etwa nach einem abgestürzten Lauf.
// Erst danach ist Port wieder frei, wenn kein fremdes Programm ihn hält.
func (c Cluster) StopOrphan(ctx context.Context) error {
	if !c.Running(ctx) {
		return nil
	}
	if err := c.Stop(ctx); err != nil {
		return fmt.Errorf("verwaisten Postmaster stoppen: %w", err)
	}
	return nil
}

// Start startet den Postmaster und wartet, bis er Verbindungen annimmt.
func (c Cluster) Start(ctx context.Context) error {
	opts := "-p " + strconv.Itoa(c.Port) + " -c listen_addresses=127.0.0.1"
	return c.run(ctx, "pg_ctl", "start", "-D", c.Data, "-w", "-t", "120", "-l", c.logFile(), "-o", opts)
}

// Stop fährt den Postmaster mit -m fast herunter und wartet auf das Ende.
func (c Cluster) Stop(ctx context.Context) error {
	return c.run(ctx, "pg_ctl", "stop", "-D", c.Data, "-m", "fast", "-w", "-t", "120")
}

// Running meldet, ob pg_ctl einen laufenden Postmaster für Data findet.
func (c Cluster) Running(ctx context.Context) bool {
	cmd := exec.CommandContext(ctx, c.exe("pg_ctl"), "status", "-D", c.Data)
	return cmd.Run() == nil
}

func (c Cluster) logFile() string {
	return filepath.Join(c.Logs, "postgres.log")
}

func (c Cluster) exe(name string) string {
	return filepath.Join(c.Bin, name+exeSuffix)
}

// run schreibt die Ausgabe in eine Datei statt in eine Pipe: Der Postmaster erbt die
// Ausgabe-Handles von pg_ctl und hielte eine Pipe offen, bis er endet.
func (c Cluster) run(ctx context.Context, name string, args ...string) error {
	if err := os.MkdirAll(c.Logs, 0o750); err != nil {
		return err
	}
	outPath := filepath.Join(c.Logs, "pg_ctl.log")
	out, err := os.Create(outPath)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, c.exe(name), args...)
	cmd.Stdout = out
	cmd.Stderr = out
	runErr := cmd.Run()
	if err := out.Close(); err != nil && runErr == nil {
		return err
	}
	if runErr == nil {
		return nil
	}
	var exitErr *exec.ExitError
	if !errors.As(runErr, &exitErr) {
		return fmt.Errorf("%s: %w", name, runErr)
	}
	output, _ := os.ReadFile(outPath)
	return fmt.Errorf("%s: %w\n%s", name, runErr, output)
}
