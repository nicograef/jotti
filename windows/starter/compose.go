package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"time"
)

// Grosszuegig fuer die Erst-Migrationen auf Altgeraeten.
const healthTimeout = 120 * time.Second

// composeUp faehrt den Stack hoch und reicht die Ausgabe live durch; --remove-orphans
// entfernt Container von Diensten, die die Compose-Datei des neuen Release nicht mehr
// kennt. Der Proxy wird danach neu erzeugt, weil das Caddyfile nur im Entrypoint aus
// LAN_IP gerendert wird.
func composeUp(ctx context.Context, composePath, envPath, lanIP string) error {
	env := os.Environ()
	if lanIP != "" {
		env = append(env, "LAN_IP="+lanIP)
	}
	if err := runCompose(ctx, env, composePath, envPath, "up", "-d", "--build", "--remove-orphans"); err != nil {
		return err
	}
	return runCompose(ctx, env, composePath, envPath, "up", "-d", "--no-deps", "--force-recreate", "reverse-proxy")
}

// runCompose benennt die .env-Quelle explizit per --env-file: nach der
// UAC-Elevation ist das Arbeitsverzeichnis System32, nicht das Projektverzeichnis.
func runCompose(ctx context.Context, env []string, composePath, envPath string, args ...string) error {
	full := append([]string{"compose", "-f", composePath, "--env-file", envPath}, args...)
	cmd := exec.CommandContext(ctx, "docker", full...)
	cmd.Env = env
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// waitForHealth pollt https://localhost/api/health (TLS-Verify aus — localhost
// trifft Caddys interne CA), bis HTTP 200 kommt oder healthTimeout ablaeuft. Nur
// 200 gilt als bereit; das Backend liefert 503, solange die DB nicht antwortet.
func waitForHealth(ctx context.Context) error {
	client := &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // localhost meets Caddy's internal CA, see above
		},
	}

	fmt.Print("Warte darauf, dass jotti bereit ist ")
	deadline := time.Now().Add(healthTimeout)
	for time.Now().Before(deadline) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://localhost/api/health", nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				fmt.Println(" bereit.")
				return nil
			}
		}
		fmt.Print(".")
		time.Sleep(2 * time.Second)
	}
	fmt.Println()
	return fmt.Errorf("jotti wurde nicht innerhalb von %s bereit. Bitte die Logs pruefen "+
		"(docker compose logs) und jotti erneut starten", healthTimeout)
}
