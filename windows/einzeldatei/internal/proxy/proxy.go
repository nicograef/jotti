// Package proxy betreibt Caddy als Bibliothek im Prozess, mit denselben Plugins wie das Proxy-Image.
package proxy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"log/slog"

	_ "github.com/caddy-dns/acmedns"
	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig"
	_ "github.com/caddyserver/caddy/v2/caddyconfig/caddyfile" // Caddyfile-Adapter
	_ "github.com/caddyserver/caddy/v2/modules/standard"
	_ "github.com/mholt/caddy-ratelimit"
)

// LaufHeader trägt in der Antwort auf /api/health die Kennung des Laufs.
const LaufHeader = "X-Jotti-Lauf"

// Run adaptiert caddyfile, lädt die Konfiguration, ruft geladen und hält Caddy, bis ctx endet. Caddy
// schreibt sein Log nach logFile, denn ein Dienst hat kein stderr. lauf steht in LaufHeader.
func Run(ctx context.Context, caddyfile, logFile, lauf string, geladen func()) error {
	cfgJSON, err := adapt(caddyfile, logFile, lauf)
	if err != nil {
		return err
	}
	// Caddy lenkt das Standard-Log des ganzen Prozesses auf sich um; Relay und Status-Seite nutzen es auch.
	stdLog, flags := log.Writer(), log.Flags()
	err = caddy.Load(cfgJSON, true)
	log.SetOutput(stdLog)
	log.SetFlags(flags)
	if err != nil {
		return fmt.Errorf("caddy starten: %w", err)
	}
	geladen()
	<-ctx.Done()
	if err := caddy.Stop(); err != nil {
		return fmt.Errorf("caddy stoppen: %w", err)
	}
	return nil
}

// auslauf begrenzt das Warten auf offene Anfragen beim Stopp: Ohne Grenze hält ein Handy, das mitten
// im Laden das WLAN verliert, Postgres beim Herunterfahren von Windows auf.
const auslauf = "10s"

// ergaenzeHTTP setzt auslauf und stellt jedem Server die Route voran, die /api/health mit lauf kennzeichnet.
func ergaenzeHTTP(cfg *caddy.Config, lauf string) error {
	var httpApp map[string]any
	if err := json.Unmarshal(cfg.AppsRaw["http"], &httpApp); err != nil {
		return fmt.Errorf("http-App der Caddy-Konfiguration: %w", err)
	}
	httpApp["grace_period"] = auslauf
	server, _ := httpApp["servers"].(map[string]any)
	if len(server) == 0 {
		return errors.New("die Caddy-Konfiguration enthaelt keinen Server")
	}
	kennung := map[string]any{
		"match": []any{map[string]any{"path": []string{"/api/health"}}},
		"handle": []any{map[string]any{
			"handler": "headers", "response": map[string]any{"set": map[string][]string{LaufHeader: {lauf}}},
		}},
	}
	for name, s := range server {
		eigenschaften, ok := s.(map[string]any)
		if !ok {
			return fmt.Errorf("der Server %s der Caddy-Konfiguration ist kein Objekt", name)
		}
		routen, _ := eigenschaften["routes"].([]any)
		eigenschaften["routes"] = append([]any{kennung}, routen...)
	}
	raw, err := json.Marshal(httpApp)
	if err != nil {
		return err
	}
	cfg.AppsRaw["http"] = raw
	return nil
}

// adapt wandelt den Caddyfile in JSON. Die Einzeldatei speichert keine Autosave-Kopie der
// Konfiguration im Benutzerprofil; sie erzeugt sie bei jedem Start neu.
func adapt(caddyfile, logFile, lauf string) ([]byte, error) {
	adapter := caddyconfig.GetAdapter("caddyfile")
	if adapter == nil {
		return nil, fmt.Errorf("kein Caddyfile-Adapter registriert")
	}
	raw, warnings, err := adapter.Adapt([]byte(caddyfile), map[string]any{"filename": "Caddyfile"})
	if err != nil {
		return nil, fmt.Errorf("caddyfile adaptieren: %w", err)
	}
	for _, w := range warnings {
		slog.Warn("Caddyfile", "warnung", w.String())
	}

	var cfg caddy.Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, err
	}
	if cfg.Admin == nil {
		cfg.Admin = &caddy.AdminConfig{}
	}
	if cfg.Admin.Config == nil {
		cfg.Admin.Config = &caddy.ConfigSettings{}
	}
	if err := ergaenzeHTTP(&cfg, lauf); err != nil {
		return nil, err
	}
	persist := false
	cfg.Admin.Config.Persist = &persist

	writer, err := json.Marshal(map[string]any{
		"output": "file", "filename": logFile, "roll_size_mb": 5, "roll_keep": 2, "roll_compression": "none",
	})
	if err != nil {
		return nil, err
	}
	cfg.Logging = &caddy.Logging{Logs: map[string]*caddy.CustomLog{
		caddy.DefaultLoggerName: {BaseLog: caddy.BaseLog{WriterRaw: writer}},
	}}
	return json.Marshal(cfg)
}
