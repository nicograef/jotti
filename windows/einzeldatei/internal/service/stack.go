package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/nicograef/jotti/backend/app"
	"github.com/nicograef/jotti/backend/config"
	dbpkg "github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/backend/repository/user_repo"
	"github.com/nicograef/jotti/reverse-proxy/lan"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/host"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/postgres"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/proxy"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/schema"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/sicherung"
	"github.com/nicograef/jotti/windows/relay/transport"
)

// Stack ist alles, was der Dienst betreibt.
type Stack struct {
	Paths      layout.Paths
	Version    string
	Migrations fs.FS
	// PrepareDir legt einen privaten Ordner mit den Rechten des Dienstkontos an.
	PrepareDir func(dir string) error
}

// Run fährt den Stack hoch und hält ihn, bis ctx endet. Danach enden Relay, Caddy, Backend und
// zuletzt Postgres; ein Fehler eines Teils beendet alle.
func (s Stack) Run(ctx context.Context) (err error) {
	cfg, err := LoadConfig(s.Paths.Env)
	if err != nil {
		return err
	}

	cluster := postgres.Cluster{
		Bin: s.Paths.PostgresBin, Data: s.Paths.PGData, Logs: s.Paths.Logs, Temp: s.Paths.Auftraege,
		Port: PostgresPort, PrepareDir: s.PrepareDir,
	}
	// Init und Start laufen immer zu Ende: Ein abgebrochener Start hinterließe einen verwaisten Postmaster.
	bootCtx := context.WithoutCancel(ctx)
	defer func() {
		if !cluster.Running(bootCtx) {
			return
		}
		if stopErr := cluster.Stop(bootCtx); stopErr != nil {
			err = errors.Join(err, fmt.Errorf("datenbank liess sich nicht sauber stoppen: %w", stopErr))
		}
	}()
	db, err := s.oeffneDatenbank(ctx, cfg, cluster)
	if errors.Is(err, errHalbeMigration) {
		if err = s.verwirfHalbeMigration(bootCtx, cluster); err == nil {
			db, err = s.oeffneDatenbank(ctx, cfg, cluster)
		}
	}
	if err != nil {
		if ctx.Err() != nil {
			return nil
		}
		return fmt.Errorf("datenbank nicht bereit: %w", err)
	}
	defer db.Close() //nolint:errcheck // Postgres stoppt direkt danach

	return s.betreiben(ctx, cfg, db, cluster)
}

// oeffneDatenbank bringt pgdata auf den Stand dieser Version und lässt Postgres laufen.
func (s Stack) oeffneDatenbank(ctx context.Context, cfg config.Config, cluster postgres.Cluster) (*sql.DB, error) {
	hatDaten, err := s.bereiteDatenVor(ctx, cfg, cluster)
	if err == nil {
		err = ctx.Err()
	}
	if err != nil {
		return nil, err
	}
	if err := cluster.Start(context.WithoutCancel(ctx)); err != nil {
		return nil, fmt.Errorf("postgres startet nicht: %w", err)
	}
	return s.prepareDatabase(ctx, cfg, cluster, hatDaten)
}

// prepareDatabase sichert die Datenbank vor einem Versionswechsel oder legt sie an, migriert sie und
// öffnet den Pool des Backends.
func (s Stack) prepareDatabase(ctx context.Context, cfg config.Config, cluster postgres.Cluster, hatDaten bool) (*sql.DB, error) {
	halb, err := s.pruefeSchema(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if halb { // Vor dem Backup: Eine halbe Migration gehört in keines.
		return nil, errHalbeMigration
	}
	if err := s.sichereVorUpdate(ctx, cfg, cluster, hatDaten); err != nil {
		return nil, fmt.Errorf("ohne Backup keine Migration: %w", err)
	}
	pg := cfg.Postgres
	migrationsDSN := func(db string) string {
		dsn := url.URL{
			Scheme:   "pgx5",
			User:     url.UserPassword(pg.User, pg.Password),
			Host:     net.JoinHostPort(pg.Host, strconv.Itoa(pg.Port)),
			Path:     "/" + db,
			RawQuery: "sslmode=disable",
		}
		return dsn.String()
	}
	if err := schema.CreateMigrated(ctx, ConnString(cfg, "postgres"), pg.DBName, migrationsDSN, s.Migrations); err != nil {
		return nil, fmt.Errorf("neue Datenbank: %w", err)
	}
	// Ab hier darf keine ältere Version diese Datenbank mehr öffnen.
	if err := sicherung.SchreibeDatenVersion(ctx, s.Paths.PGData, s.Version); err != nil {
		return nil, err
	}
	if err := schema.Migrate(ctx, migrationsDSN(pg.DBName), s.Migrations); err != nil {
		return nil, fmt.Errorf("migrationen: %w", err)
	}
	return dbpkg.Open(ctx, ConnString(cfg, pg.DBName))
}

// teil ist ein laufender Bestandteil; ende liefert sein Ergebnis einmal und ist danach geschlossen.
type teil struct {
	name string
	stop context.CancelFunc
	ende chan error
}

// starte lässt run laufen, bis beende es anhält; parent trägt kein eigenes Ende.
func starte(parent context.Context, name string, run func(ctx context.Context) error) *teil {
	ctx, cancel := context.WithCancel(parent)
	t := &teil{name: name, stop: cancel, ende: make(chan error, 1)}
	go func() {
		t.ende <- run(ctx)
		close(t.ende)
	}()
	return t
}

func (t *teil) beende() error {
	t.stop()
	if err := <-t.ende; err != nil {
		return fmt.Errorf("%s: %w", t.name, err)
	}
	return nil
}

func (t *teil) unerwartet(err error) error {
	if err == nil {
		err = errors.New("ohne Fehler")
	}
	return fmt.Errorf("%s ist unerwartet beendet: %w", t.name, err)
}

// betrieb sind die Teile eines laufenden Stacks und die Aufsicht darüber.
type betrieb struct {
	backend, caddy *teil
	relay          *teil // leer bis zum ersten gesunden Zustand
	gesund         chan error
	postgresEnde   <-chan struct{}
	cluster        postgres.Cluster
	zaehler        neustarts
}

// betreiben startet Backend und Caddy, nach dem ersten gesunden Zustand das Relay, und
// beaufsichtigt alles, bis ctx endet.
func (s Stack) betreiben(ctx context.Context, cfg config.Config, db *sql.DB, cluster postgres.Cluster) error {
	code := &anmeldeCode{repo: user_repo.NewRepository(db)}
	cfg.OnInitialAdmin = code.merken
	relayConfig, err := transport.LoadConfig(relayEnv(cfg.RelayToken))
	if err != nil {
		return err
	}
	postgresEnde, err := cluster.Watch()
	if err != nil {
		return fmt.Errorf("aufsicht ueber die Datenbank: %w", err)
	}

	teile := context.WithoutCancel(ctx)
	// Seit der Prüfung der Konsole kann beim Einspielen eine Minute vergangen sein.
	if msg := host.CheckPorts(teile, Ports()); msg != "" {
		return errors.New(msg)
	}
	lauf, err := neuerLauf(ctx, s.Paths, s.Version)
	if err != nil {
		return err
	}
	geladen := make(chan struct{})

	b := &betrieb{
		backend:      starte(teile, "backend", func(ctx context.Context) error { return app.Serve(ctx, cfg, db, s.Version) }),
		caddy:        starte(teile, "caddy", func(ctx context.Context) error { return s.caddy(ctx, code, lauf.Wert, func() { close(geladen) }) }),
		relay:        &teil{},
		gesund:       make(chan error, 1),
		postgresEnde: postgresEnde,
		cluster:      cluster,
	}
	healthCtx, stopHealth := context.WithCancel(ctx)
	defer stopHealth()
	go func() {
		select {
		case <-geladen:
			b.gesund <- WaitHealthy(healthCtx, s.Paths)
		case <-healthCtx.Done():
		}
	}()

	err = b.beaufsichtigen(ctx, func() error {
		slog.Info("jotti antwortet")
		if err := s.raeumeAuf(ctx); err != nil {
			return fmt.Errorf("versionsmarker: %w", err)
		}
		b.relay = starte(teile, "relay", func(ctx context.Context) error { return transport.Run(ctx, relayConfig) })
		return nil
	})
	return errors.Join(err, b.beende())
}

func relayEnv(token string) func(name string) string {
	return func(name string) string {
		switch name {
		case "RELAY_AUTH_TOKEN":
			return token
		case "RELAY_BACKEND_URL":
			return "http://" + LoopbackAddr(BackendPort)
		}
		return ""
	}
}

// beaufsichtigen kehrt zurück, wenn ctx endet oder ein Teil ausfällt, und ruft wennGesund einmal
// nach der ersten gesunden Antwort. Einen Ausfall durch das Ende von ctx meldet es nicht.
func (b *betrieb) beaufsichtigen(ctx context.Context, wennGesund func() error) error {
	for {
		var err error
		select {
		case <-ctx.Done():
			return nil
		case err = <-b.backend.ende:
			err = b.backend.unerwartet(err)
		case err = <-b.caddy.ende:
			err = b.caddy.unerwartet(err)
		case err = <-b.relay.ende:
			err = b.relay.unerwartet(err)
		case err = <-b.gesund:
			if err != nil {
				err = fmt.Errorf("jotti antwortet nicht: %w", err)
			} else {
				err = wennGesund()
			}
		case <-b.postgresEnde:
			slog.Error(logDatenbankEnde)
			err = b.neuStarten(ctx)
		}
		if err != nil && ctx.Err() == nil {
			return err
		}
	}
}

// beende hält zuerst das Relay an und Caddy vor dem Backend, damit kein Handy eine halbe Antwort bekommt.
func (b *betrieb) beende() error {
	var relayErr error
	if b.relay.ende != nil {
		relayErr = b.relay.beende()
	}
	return errors.Join(relayErr, b.caddy.beende(), b.backend.beende())
}

// neuStarten versucht es, bis Postgres läuft, ctx endet oder das Fenster der Neustarts voll ist.
func (b *betrieb) neuStarten(ctx context.Context) error {
	bootCtx := context.WithoutCancel(ctx)
	for {
		if !b.zaehler.erlaubt(time.Now()) {
			return fmt.Errorf("datenbank ist nach %d Neustarts in %s wieder ausgefallen", maxNeustarts, neustartFenster)
		}
		slog.Warn(logNeustart, "versuch", len(b.zaehler.zeiten))
		err := b.cluster.StopOrphan(bootCtx)
		if err == nil {
			err = b.cluster.Start(bootCtx)
		}
		if err == nil {
			b.postgresEnde, err = b.cluster.Watch()
		}
		if err == nil {
			return nil
		}
		// Reste des abgestürzten Postmasters halten den Speicherbereich noch kurz fest.
		slog.Error("Datenbank startet nicht", "error", err)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(neustartAbstand):
		}
	}
}

func (s Stack) caddy(ctx context.Context, code *anmeldeCode, lauf string, geladen func()) error {
	logFile := filepath.Join(s.Paths.Logs, "caddy.log")
	return lan.Run(ctx, lan.Options{
		StatePath:   s.Paths.InstallState,
		StatusAddr:  LoopbackAddr(StatusPort),
		LANIP:       lanIP,
		ACMEDNSURL:  acmeDNSURL(),
		LEStaging:   leStaging(),
		Upstream:    LoopbackAddr(BackendPort),
		AppRoot:     s.Paths.App,
		StorageRoot: s.Paths.Caddy,
		AnmeldeCode: code.zeigen,
	}, func(ctx context.Context, caddyfile string) error {
		return proxy.Run(ctx, caddyfile, logFile, lauf, geladen)
	})
}

// Ports sind die Adressen, die der Dienst neben der Datenbank belegt.
func Ports() []string {
	return []string{":80", ":443", LoopbackAddr(StatusPort), LoopbackAddr(BackendPort)}
}

// LoopbackAddr ist die Adresse eines Ports, den nur dieser Rechner erreicht.
func LoopbackAddr(port int) string {
	return net.JoinHostPort(Loopback, strconv.Itoa(port))
}

// lanIP liefert die aktuelle LAN-IP; leer heißt unbekannt.
func lanIP(ctx context.Context) string {
	ip, err := host.LANIP(ctx)
	if err != nil {
		return ""
	}
	return ip
}

// TestEnv sind die Variablen, die die Konsole aus ihrer Umgebung an den Dienst weiterreicht.
var TestEnv = []string{"ACMEDNS_BASE_URL", "PROXY_LE_STAGING"}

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

// ReadLastVersion liefert die zuletzt gesund gestartete Version, leer ohne Marker.
func ReadLastVersion(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}
