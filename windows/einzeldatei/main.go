// Command jotti ist die Windows-Einzeldatei: Postgres, Migrationen, Backend und Caddy mit
// der App laufen in diesem einen Prozess. Stufe 1 startet alles in der Konsole; Enter beendet
// in der Reihenfolge Caddy, Backend, Postgres.
package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/nicograef/jotti/backend/app"
	"github.com/nicograef/jotti/backend/config"
	dbpkg "github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/reverse-proxy/lan"
	"github.com/nicograef/jotti/windows/einzeldatei/assets"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/laufzeit"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/postgres"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/proxy"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/schema"
	"github.com/nicograef/jotti/windows/starter/core"
	"github.com/nicograef/jotti/windows/starter/host"
)

// version wird beim Build per -ldflags "-X main.version=vX.Y.Z" gesetzt.
var version = "dev"

// Feste Loopback-Ports unterhalb des dynamischen Portbereichs von Windows (ab 49152).
const (
	backendPort  = 13000
	postgresPort = 15432
	statusPort   = 8484
	loopback     = "127.0.0.1"
	databaseName = "jotti"
	healthURL    = "https://127.0.0.1/api/health"
	statusURL    = "http://localhost:8484"
	firewallRule = "jotti-einzeldatei"
)

// healthTimeout deckt den Start von Backend und Caddy samt erstem Zertifikat ab.
const healthTimeout = 3 * time.Minute

func main() {
	// Schließen des Konsolenfensters kommt unter Windows als SIGTERM an; Windows lässt
	// dann einige Sekunden, um Caddy, Backend und Postgres zu beenden.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	enter := watchEnter(os.Stdin)
	code := run(ctx, enter)
	stop()
	if code != 0 {
		// Ein per Doppelklick geöffnetes Fenster schließt beim Exit; die Meldung bleibt bis Enter lesbar.
		fmt.Println("\nEnter schliesst dieses Fenster.")
		select {
		case <-enter.Pressed():
		case <-ctx.Done():
		}
	}
	os.Exit(code)
}

// enterKey meldet Zeilen auf stdin erst, nachdem Pressed() aufgerufen wurde: Enter
// während des minutenlangen ersten Starts beendet jotti nicht gleich nach dem Start.
type enterKey struct {
	armed   atomic.Bool
	pressed chan struct{}
}

// watchEnter liest stdin bis zum Ende; ein geschlossenes stdin zählt wie Enter.
func watchEnter(r io.Reader) *enterKey {
	k := &enterKey{pressed: make(chan struct{}, 1)}
	go func() {
		scanner := bufio.NewScanner(r)
		for scanner.Scan() {
			if k.armed.Load() {
				select {
				case k.pressed <- struct{}{}:
				default:
				}
			}
		}
		close(k.pressed)
	}()
	return k
}

// Pressed schaltet die Taste scharf: Nur Enter nach diesem Aufruf zählt.
func (k *enterKey) Pressed() <-chan struct{} {
	k.armed.Store(true)
	return k.pressed
}

// Wait wartet auf Enter und schaltet die Taste danach wieder ab, damit sie für Pressed() nicht zählt.
// false heißt: ctx endete vorher.
func (k *enterKey) Wait(ctx context.Context) bool {
	defer k.armed.Store(false)
	select {
	case <-k.Pressed():
		return true
	case <-ctx.Done():
		return false
	}
}

func run(ctx context.Context, enter *enterKey) int {
	fmt.Printf("jotti %s\n\n", version)

	programFiles := os.Getenv("ProgramFiles")
	dataDir := core.StateDir(runtime.GOOS, os.Getenv("PROGRAMDATA"), "")
	if programFiles == "" || dataDir == "" {
		fmt.Println("Diese Datei laeuft nur unter Windows (ProgramFiles und PROGRAMDATA fehlen).")
		return 1
	}
	paths := layout.NewPaths(programFiles, dataDir, version)

	if err := host.PrepareStateDir(paths.Data, "jotti.exe"); err != nil {
		fmt.Println(err)
		return 1
	}
	docker, err := layout.DockerInstallation(paths.Data)
	if err != nil {
		fmt.Printf("Datenverzeichnis %s nicht lesbar: %v\n", paths.Data, err)
		return 1
	}
	if docker {
		fmt.Printf("Start verweigert: In %s liegt eine jotti-Installation mit Docker.\n", paths.Data)
		fmt.Println("  Ihre Daten liegen im Docker-Volume; diese Datei kann sie noch nicht uebernehmen.")
		fmt.Println("  Bitte weiter jotti-start.exe aus dem ZIP nutzen: https://github.com/nicograef/jotti/releases/latest")
		return 1
	}
	// Eigene DACL ohne den angemeldeten Benutzer: pgdata und Caddys CA-Schlüssel ließen ihn
	// sonst Code als Administrator ausführen. Postgres schreibt pgdata und logs als Prozessbenutzer.
	for _, dir := range []string{paths.PGData, paths.Logs, paths.Caddy} {
		if err := host.PreparePrivateDir(dir); err != nil {
			fmt.Printf("Start verweigert: %v\n", err)
			return 1
		}
	}

	created, err := core.MaterializeEnv(paths.Env, fileExists, writePrivate)
	if err != nil {
		fmt.Printf("Konfiguration (.env) konnte nicht erstellt werden: %v\n", err)
		return 1
	}
	if created {
		fmt.Println("Konfiguration (.env) mit frischen Zugangsdaten erstellt.")
	}
	env, err := readEnv(paths.Env)
	if err != nil {
		fmt.Printf("Konfiguration (.env) nicht lesbar: %v\n", err)
		return 1
	}

	if lv := readLastVersion(paths.LastVersion); core.IsDowngrade(version, lv) {
		fmt.Printf("Start verweigert: Diese Version (%s) ist aelter als die zuletzt gestartete (%s).\n", version, lv)
		fmt.Println("  Neuere Daten lassen sich nicht auf aeltere Versionen zurueckrollen.")
		fmt.Println("  Neue Version herunterladen: https://github.com/nicograef/jotti/releases/latest")
		return 1
	}

	files, err := fs.Sub(assets.FS, "files")
	if err != nil {
		fmt.Println(err)
		return 1
	}
	fmt.Printf("Programmdateien: %s\n", paths.Program)
	if err := layout.Extract(files, paths.Program); err != nil {
		fmt.Printf("Programmdateien konnten nicht entpackt werden: %v\n", err)
		return 1
	}
	exe, err := os.Executable()
	if err != nil {
		fmt.Printf("Ordner von jotti.exe nicht ermittelbar: %v\n", err)
		return 1
	}
	if err := laufzeit.New(filepath.Dir(exe), paths.Laufzeit, os.Stdout, enter.Wait).Sicherstellen(ctx); err != nil {
		fmt.Printf("Visual-C++-Laufzeit fehlt: %v.\n", err)
		return 1
	}

	if msg := host.CheckPorts(ctx, []string{":80", ":443", loopbackAddr(statusPort), loopbackAddr(backendPort)}); msg != "" {
		fmt.Println(msg)
		return 1
	}
	host.EnsureFirewallRule(ctx, host.FirewallRule{Name: firewallRule, Ports: []int{80, 443}})

	cfg := config.Config{
		ListenHost:     loopback,
		Port:           backendPort,
		JWTSecret:      env["JWT_SECRET"],
		RelayToken:     env["RELAY_AUTH_TOKEN"],
		FiskalyBaseURL: config.DefaultFiskalyBaseURL,
	}
	cfg.Postgres.Host = loopback
	cfg.Postgres.Port = postgresPort
	cfg.Postgres.User = env["POSTGRES_USER"]
	cfg.Postgres.Password = env["POSTGRES_PASSWORD"]
	cfg.Postgres.DBName = databaseName
	if err := config.ValidateSecrets(cfg); err != nil {
		fmt.Printf("Konfiguration (%s) ungueltig: %v\n", paths.Env, err)
		return 1
	}

	cluster := postgres.Cluster{Bin: paths.PostgresBin, Data: paths.PGData, Logs: paths.Logs, Port: postgresPort}
	// Init and Start run to their end: a cancelled initdb leaves a broken data
	// directory, a cancelled Start an orphaned postmaster before Stop is deferred.
	bootCtx := context.WithoutCancel(ctx)
	if !cluster.Initialized() {
		fmt.Println("Datenbank wird angelegt ...")
		if err := cluster.Init(bootCtx, cfg.Postgres.User, cfg.Postgres.Password); err != nil {
			fmt.Printf("Datenbank konnte nicht angelegt werden: %v\n", err)
			return 1
		}
	}
	if err := cluster.StopOrphan(bootCtx); err != nil {
		fmt.Printf("Datenbank startet nicht: %v\n", err)
		return 1
	}
	if msg := host.CheckPorts(bootCtx, []string{loopbackAddr(postgresPort)}); msg != "" {
		fmt.Println(msg)
		return 1
	}
	if err := cluster.Start(bootCtx); err != nil {
		fmt.Printf("Datenbank startet nicht: %v\n", err)
		return 1
	}
	defer func() {
		if err := cluster.Stop(bootCtx); err != nil {
			fmt.Printf("Datenbank liess sich nicht sauber stoppen: %v\n", err)
		}
	}()

	db, err := prepareDatabase(ctx, cfg, files)
	if err != nil {
		fmt.Printf("Datenbank nicht bereit: %v\n", err)
		return 1
	}
	defer db.Close() //nolint:errcheck // Postgres stoppt direkt danach

	return serve(ctx, enter, cfg, db, paths)
}

// prepareDatabase legt die Datenbank an, migriert sie und öffnet den Pool des Backends.
func prepareDatabase(ctx context.Context, cfg config.Config, files fs.FS) (*sql.DB, error) {
	pg := cfg.Postgres
	port := strconv.Itoa(pg.Port)
	if err := schema.EnsureDatabase(ctx, dbpkg.ConnString(pg.Host, port, pg.User, pg.Password, "postgres"), pg.DBName); err != nil {
		return nil, err
	}
	migrations, err := fs.Sub(files, "migrations")
	if err != nil {
		return nil, err
	}
	dsn := url.URL{
		Scheme:   "pgx5",
		User:     url.UserPassword(pg.User, pg.Password),
		Host:     net.JoinHostPort(pg.Host, port),
		Path:     "/" + pg.DBName,
		RawQuery: "sslmode=disable",
	}
	if err := schema.Migrate(ctx, dsn.String(), migrations); err != nil {
		return nil, fmt.Errorf("migrationen: %w", err)
	}
	return dbpkg.Open(ctx, dbpkg.ConnString(pg.Host, port, pg.User, pg.Password, pg.DBName))
}

// serve startet Backend und Caddy, wartet auf Enter und beendet Caddy vor dem Backend.
func serve(ctx context.Context, enter *enterKey, cfg config.Config, db *sql.DB, paths layout.Paths) int {
	backendCtx, stopBackend := context.WithCancel(context.Background())
	defer stopBackend()
	backendDone := make(chan error, 1)
	go func() { backendDone <- app.Serve(backendCtx, cfg, db, version) }()

	lanOpts := lan.Options{
		StatePath:   paths.InstallState,
		StatusAddr:  loopbackAddr(statusPort),
		LANIP:       lanIP,
		ACMEDNSURL:  acmeDNSURL(),
		LEStaging:   leStaging(),
		Upstream:    loopbackAddr(backendPort),
		AppRoot:     paths.App,
		StorageRoot: paths.Caddy,
	}
	proxyCtx, stopProxy := context.WithCancel(context.Background())
	defer stopProxy()
	proxyDone := make(chan error, 1)
	go func() { proxyDone <- lan.Run(proxyCtx, lanOpts, proxy.Run) }()

	code := 0
	healthCtx, stopHealth := context.WithCancel(ctx)
	defer stopHealth()
	healthy := make(chan error, 1)
	go func() { healthy <- waitHealthy(healthCtx, paths.Caddy) }()
	select {
	case err := <-healthy:
		if err != nil {
			fmt.Printf("jotti antwortet nicht: %v\n", err)
			code = 1
			break
		}
		if err := writePrivate(paths.LastVersion, []byte(version+"\n")); err != nil {
			fmt.Printf("Hinweis: Versionsmarker konnte nicht geschrieben werden (%v).\n", err)
		}
		pressed := enter.Pressed()
		fmt.Println("\njotti laeuft.")
		fmt.Println("Status & Zugangsadresse: " + statusURL)
		fmt.Println("  Dort stehen die Zugangsadresse fuers WLAN und ein QR-Code fuer die Helfer-Handys.")
		fmt.Println("Enter beendet jotti.")
		code = waitForEnd(ctx, pressed, backendDone, proxyDone)
	case err := <-backendDone:
		fmt.Printf("Backend beendet: %v\n", err)
		backendDone <- err
		code = 1
	case err := <-proxyDone:
		fmt.Printf("Caddy beendet: %v\n", err)
		proxyDone <- err
		code = 1
	}

	fmt.Println("jotti wird beendet ...")
	stopProxy()
	if err := <-proxyDone; err != nil {
		fmt.Printf("Caddy: %v\n", err)
		code = 1
	}
	stopBackend()
	if err := <-backendDone; err != nil {
		fmt.Printf("Backend: %v\n", err)
		code = 1
	}
	return code
}

func loopbackAddr(port int) string {
	return net.JoinHostPort(loopback, strconv.Itoa(port))
}

// lanIP liefert die aktuelle LAN-IP; leer heißt unbekannt.
func lanIP(ctx context.Context) string {
	ip, err := host.LANIP(ctx)
	if err != nil {
		return ""
	}
	return ip
}

func acmeDNSURL() string {
	if v := strings.TrimSpace(os.Getenv("ACMEDNS_BASE_URL")); v != "" {
		return v
	}
	return lan.DefaultACMEDNSURL
}

func leStaging() bool {
	on, err := strconv.ParseBool(strings.TrimSpace(os.Getenv("PROXY_LE_STAGING")))
	return err == nil && on
}

// waitForEnd wartet auf Enter oder Strg+C; endet vorher Backend oder Caddy, ist das ein Fehler.
func waitForEnd(ctx context.Context, enter <-chan struct{}, backendDone, proxyDone chan error) int {
	select {
	case <-enter:
		return 0
	case <-ctx.Done():
		return 0
	case err := <-backendDone:
		fmt.Printf("Backend unerwartet beendet: %v\n", err)
		backendDone <- err
		return 1
	case err := <-proxyDone:
		fmt.Printf("Caddy unerwartet beendet: %v\n", err)
		proxyDone <- err
		return 1
	}
}

// waitHealthy fragt /api/health über Caddy ab und vertraut dabei nur Caddys lokaler CA.
func waitHealthy(ctx context.Context, caddyStorage string) error {
	ctx, cancel := context.WithTimeout(ctx, healthTimeout)
	defer cancel()
	rootCert := filepath.Join(caddyStorage, "pki", "authorities", "local", "root.crt")
	var lastErr error
	for {
		if lastErr = probeHealth(ctx, rootCert); lastErr == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%s nach %s: %w", healthURL, healthTimeout, lastErr)
		case <-time.After(time.Second):
		}
	}
}

func probeHealth(ctx context.Context, rootCert string) error {
	pem, err := os.ReadFile(rootCert) //nolint:gosec // G703: Pfad aus %PROGRAMDATA%, nicht aus Eingaben
	if err != nil {
		return err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		return fmt.Errorf("%s enthaelt kein Zertifikat", rootCert)
	}
	client := &http.Client{
		Timeout:   5 * time.Second,
		Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}},
	}
	defer client.CloseIdleConnections()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, healthURL, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close() //nolint:errcheck // nur der Status zählt
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}

// readEnv liest KEY=VALUE-Zeilen; Kommentare, Leerzeilen und ein UTF-8-BOM zählen nicht.
func readEnv(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	env := map[string]string{}
	for line := range strings.Lines(strings.TrimPrefix(string(data), "\xef\xbb\xbf")) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		env[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	return env, nil
}

func readLastVersion(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func writePrivate(path string, data []byte) error {
	return os.WriteFile(path, data, 0o600)
}

func fileExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}
