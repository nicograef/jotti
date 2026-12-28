// Command jotti-reverse-proxy is the Caddy container entrypoint. PROXY_HTTP_ONLY (E2E, plain HTTP on :80)
// wins over JOTTI_DOMAIN (public, one Let's Encrypt site); with neither set it runs LAN mode.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/netip"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/nicograef/jotti/reverse-proxy/caddyconf"
	"github.com/nicograef/jotti/reverse-proxy/lan"
)

const (
	statePath     = "/state/install.json"
	statusAddr    = ":8484" // Compose mappt den Port nur an 127.0.0.1 des Kassenrechners.
	caddyfilePath = "/etc/caddy/Caddyfile"
	caddyBin      = "caddy"
)

type config struct {
	domain      string
	httpOnly    bool
	email       string
	wwwRedirect bool
	lanIPEnv    string
	acmeDNSURL  string
	leStaging   bool
	acmeCA      string // nur Tests; leer ⇒ Let's Encrypt
	acmeCARoot  string
}

// loadConfig verlangt für den LAN-Modus das gemountete State-Verzeichnis: Sonst fiele der Public-Stack ohne
// JOTTI_DOMAIN still in ihn und stellte bei grünem Healthcheck für jede SNI ein internes Zertifikat aus.
func loadConfig(getenv func(string) string, dirExists func(string) bool) (config, error) {
	cfg := config{
		domain:      strings.TrimSpace(getenv("JOTTI_DOMAIN")),
		httpOnly:    parseBool(getenv("PROXY_HTTP_ONLY")),
		email:       strings.TrimSpace(getenv("LETSENCRYPT_EMAIL")),
		wwwRedirect: parseBool(getenv("JOTTI_WWW_REDIRECT")),
		lanIPEnv:    strings.TrimSpace(getenv("LAN_IP")),
		acmeDNSURL:  valueOrDefault(getenv("ACMEDNS_BASE_URL"), lan.DefaultACMEDNSURL),
		leStaging:   parseBool(getenv("PROXY_LE_STAGING")),
		acmeCA:      strings.TrimSpace(getenv("PROXY_ACME_CA")),
		acmeCARoot:  strings.TrimSpace(getenv("PROXY_ACME_CA_ROOT")),
	}

	if !cfg.httpOnly && cfg.domain == "" {
		if stateDir := filepath.Dir(statePath); !dirExists(stateDir) {
			return config{}, fmt.Errorf("kein Modus bestimmbar: JOTTI_DOMAIN ist leer und das State-Verzeichnis %s des LAN-Modus fehlt", stateDir)
		}
	}

	return cfg, nil
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func main() {
	ctx := context.Background()
	cfg, err := loadConfig(os.Getenv, dirExists)
	if err != nil {
		log.Fatalf("Konfiguration: %v", err)
	}

	if cfg.httpOnly {
		runHTTPOnlyMode(ctx)
		return
	}

	if cfg.domain != "" {
		runPublicMode(ctx, cfg)
		return
	}

	runLANMode(ctx, cfg)
}

func runPublicMode(ctx context.Context, cfg config) {
	if cfg.email == "" {
		log.Fatalf("Public-Mode (JOTTI_DOMAIN=%s): LETSENCRYPT_EMAIL muss gesetzt sein", cfg.domain)
	}

	log.Printf("Public-Mode aktiv | Zugangsadresse: https://%s", cfg.domain)
	if cfg.wwwRedirect {
		log.Printf("www.%s leitet dauerhaft auf %s um", cfg.domain, cfg.domain)
	}
	if cfg.acmeCA != "" {
		log.Printf("ACME-CA: %s (Testmodus, kein vertrauenswürdiges Zertifikat)", cfg.acmeCA)
	} else if cfg.leStaging {
		log.Printf("ACME-CA: Let's-Encrypt-STAGING (Testmodus, kein vertrauenswürdiges Zertifikat)")
	}

	caddyfile := caddyconf.RenderPublic(caddyconf.PublicInput{
		Domain:      cfg.domain,
		Email:       cfg.email,
		WWWRedirect: cfg.wwwRedirect,
		LEStaging:   cfg.leStaging,
		ACMECA:      cfg.acmeCA,
		ACMECARoot:  cfg.acmeCARoot,
	})
	exitOnError(startCaddy(ctx, caddyfile))
}

func runHTTPOnlyMode(ctx context.Context) {
	log.Printf("HTTP-Only-Mode aktiv (nur E2E) | Zugangsadresse: http://<host>")

	caddyfile := caddyconf.RenderHTTPOnly()
	exitOnError(startCaddy(ctx, caddyfile))
}

// runLANMode nimmt die LAN-IP aus LAN_IP: Im Bridge-Netz zeigt die Default-Route nur auf die
// Docker-Bridge, die kein Smartphone erreicht.
func runLANMode(ctx context.Context, cfg config) {
	if ip, err := netip.ParseAddr(cfg.lanIPEnv); err != nil || !ip.Is4() {
		log.Printf("LAN_IP fehlt oder ist keine IPv4 — eine Zugangsadresse entsteht erst bei einem Neustart mit gesetztem LAN_IP")
	}
	exitOnError(lan.Run(ctx, lan.Options{
		StatePath:  statePath,
		StatusAddr: statusAddr,
		LANIP:      func(context.Context) string { return cfg.lanIPEnv },
		ACMEDNSURL: cfg.acmeDNSURL,
		LEStaging:  cfg.leStaging,
		Upstream:   caddyconf.ContainerUpstream,
		AppRoot:    caddyconf.ContainerAppRoot,
	}, startCaddy))
}

// Die LAN-Caddyfile trägt die acme-dns-Zugangsdaten im Klartext.
const caddyfileMode = 0o600

// writeCaddyfile chmodded explizit: os.WriteFile setzt den Modus nur beim Anlegen,
// eine bereits vorhandene Datei behielte ihren.
func writeCaddyfile(path, caddyfile string) error {
	if err := os.WriteFile(path, []byte(caddyfile), caddyfileMode); err != nil {
		return err
	}
	return os.Chmod(path, caddyfileMode)
}

func startCaddy(ctx context.Context, caddyfile string) error {
	if err := writeCaddyfile(caddyfilePath, caddyfile); err != nil {
		return fmt.Errorf("Caddyfile schreiben: %w", err) //nolint:staticcheck // Caddyfile ist ein Eigenname
	}
	return runCaddy(ctx, caddyBin, caddyfilePath)
}

func exitOnError(err error) {
	if err == nil {
		return
	}
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		os.Exit(exitErr.ExitCode())
	}
	log.Fatalf("Caddy konnte nicht gestartet werden: %v", err)
}

func runCaddy(ctx context.Context, bin, configPath string) error {
	cmd := exec.CommandContext(ctx, bin, "run", "--config", configPath, "--adapter", "caddyfile")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return err
	}

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		s := <-signals
		log.Printf("Signal %s empfangen, leite an Caddy weiter", s)
		_ = cmd.Process.Signal(s)
	}()

	return cmd.Wait()
}

func valueOrDefault(raw, fallback string) string {
	if v := strings.TrimSpace(raw); v != "" {
		return v
	}
	return fallback
}

func parseBool(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes":
		return true
	default:
		return false
	}
}
