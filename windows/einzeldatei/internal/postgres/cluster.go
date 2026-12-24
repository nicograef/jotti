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
	"strings"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
)

// Cluster ist ein Datenverzeichnis samt Binaries; Postgres lauscht nur auf 127.0.0.1:Port.
type Cluster struct {
	Bin  string // Ordner mit initdb, pg_ctl und postgres
	Data string // Datenverzeichnis (pgdata)
	Logs string // Ordner für postgres.log, postgres-<Wochentag>.log und pg_ctl.log
	Temp string // privater Ordner, in dem initdb kurz das Passwort liest
	Port int
	// PrepareDir legt einen Ordner mit den Rechten von pgdata an.
	PrepareDir func(dir string) error
}

// Initialized meldet, ob Data schon einen Cluster trägt.
func (c Cluster) Initialized() bool {
	_, err := os.Stat(filepath.Join(c.Data, "PG_VERSION"))
	return err == nil
}

// Init legt den Cluster mit ICU-Sortierung en-US und SCRAM-Anmeldung an. initdb arbeitet in einem
// Ordner daneben, der erst fertig Data heißt: Ein Stromausfall hinterlässt so keinen halben Cluster.
func (c Cluster) Init(ctx context.Context, user, password string) error {
	// Nur ein leerer Ordner weicht; Dateien ohne PG_VERSION sind ein Fall für Menschen.
	if err := os.Remove(c.Data); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%s ist nicht leer, enthaelt aber keine Datenbank: %w", c.Data, err)
	}
	neu := c.Data + "-neu"
	if err := os.RemoveAll(neu); err != nil {
		return err
	}
	if err := c.PrepareDir(neu); err != nil {
		return err
	}
	if err := c.initdb(ctx, neu, user, password); err != nil {
		return err
	}
	return layout.Umbenennen(ctx, neu, c.Data)
}

func (c Cluster) initdb(ctx context.Context, dir, user, password string) error {
	pwfile, err := os.CreateTemp(c.Temp, "jotti-pw-*")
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
		"-D", dir,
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
	laeuft, err := c.Running(ctx)
	if err != nil || !laeuft {
		return err
	}
	if err := c.Stop(ctx); err != nil {
		return fmt.Errorf("verwaisten Postmaster stoppen: %w", err)
	}
	return nil
}

// Start startet den Postmaster und wartet, bis er Verbindungen annimmt.
func (c Cluster) Start(ctx context.Context) error {
	// Ohne Logging-Collector schriebe Postgres im Dienst in das Ereignisprotokoll von Windows.
	opts := "-p " + strconv.Itoa(c.Port) + " -c listen_addresses=127.0.0.1" +
		" -c logging_collector=on -c log_filename=postgres-%a.log -c log_truncate_on_rotation=on -c log_rotation_age=1d" +
		` -c log_directory="` + filepath.ToSlash(c.Logs) + `"`
	return c.run(ctx, "pg_ctl", "start", "-D", c.Data, "-w", "-t", "120", "-l", c.logFile(), "-o", opts)
}

// Stop fährt den Postmaster mit -m fast herunter und wartet auf das Ende.
func (c Cluster) Stop(ctx context.Context) error {
	return c.run(ctx, "pg_ctl", "stop", "-D", c.Data, "-m", "fast", "-w", "-t", "120")
}

// Watch liefert einen Kanal, der schließt, sobald der jetzt laufende Postmaster endet.
func (c Cluster) Watch() (<-chan struct{}, error) {
	pid, err := c.pid()
	if err != nil {
		return nil, err
	}
	return watchProcess(pid)
}

// pid liest postmaster.pid. Ein Stromausfall kann die Datei leer hinterlassen; das meldet errOhnePID.
func (c Cluster) pid() (int, error) {
	data, err := os.ReadFile(filepath.Join(c.Data, "postmaster.pid"))
	if err != nil {
		return 0, err
	}
	line, _, _ := strings.Cut(string(data), "\n")
	pid, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil {
		return 0, fmt.Errorf("%w: %w", errOhnePID, err)
	}
	return pid, nil
}

var errOhnePID = errors.New("postmaster.pid nennt keinen Prozess")

// statusSteht ist die Antwort von "pg_ctl status", wenn kein Postmaster läuft.
const statusSteht = 3

// Running meldet, ob auf Data ein Postmaster läuft. Nur eine Antwort von pg_ctl zählt als "steht"; ohne
// postmaster.pid oder mit der PID eines fremden Prozesses braucht es keine.
func (c Cluster) Running(ctx context.Context) (bool, error) {
	pid, err := c.pid()
	if errors.Is(err, os.ErrNotExist) || errors.Is(err, errOhnePID) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if fremd(pid, c.Bin) {
		return false, nil
	}
	cmd := exec.CommandContext(ctx, c.exe("pg_ctl"), "status", "-D", c.Data)
	cmd.Env = umgebung(c.Bin, c.Temp)
	err = cmd.Run()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == statusSteht {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("pg_ctl status: %w", err)
	}
	return true, nil
}

func (c Cluster) logFile() string {
	return filepath.Join(c.Logs, "postgres.log")
}

func (c Cluster) exe(name string) string {
	return filepath.Join(c.Bin, name+exeSuffix)
}

func (c Cluster) run(ctx context.Context, name string, args ...string) error {
	return c.runEnv(ctx, name, "pg_ctl.log", nil, args...)
}

// runEnv schreibt die Ausgabe in eine Datei statt in eine Pipe: Der Postmaster erbt die
// Ausgabe-Handles von pg_ctl und hielte eine Pipe offen, bis er endet.
func (c Cluster) runEnv(ctx context.Context, name, log string, env []string, args ...string) error {
	if err := os.MkdirAll(c.Logs, 0o750); err != nil {
		return err
	}
	outPath := filepath.Join(c.Logs, log)
	out, err := os.Create(outPath)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, c.exe(name), args...)
	cmd.Env = append(umgebung(c.Bin, c.Temp), env...)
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
