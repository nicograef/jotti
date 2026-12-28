// Package lan betreibt den LAN-Modus: Install-State mit grüner Adresse, LAN-Caddyfile und
// Status-Seite. Der Container startet Caddy als Kindprozess, die Einzeldatei im eigenen Prozess.
package lan

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/nicograef/jotti/reverse-proxy/caddyconf"
)

// lanZone muss zur Zone des jotti-Resolvers passen, darum ist sie nicht konfigurierbar.
const lanZone = "lokal.jotti.rocks"

const DefaultACMEDNSURL = "https://auth.jotti.rocks"

const registerTimeout = 30 * time.Second

// Options sind die Werte, in denen sich Container und Einzeldatei unterscheiden.
type Options struct {
	StatePath  string
	StatusAddr string
	// LANIP ist Pflicht und liefert die aktuelle LAN-IP, leer wenn unbekannt; gefragt wird bei jedem Seitenaufruf.
	LANIP       func(ctx context.Context) string
	ACMEDNSURL  string
	LEStaging   bool
	Upstream    string // host:port des Backends
	AppRoot     string
	StorageRoot string // Caddys Speicherort; leer ⇒ Caddys Vorgabe
	// AnmeldeCode liefert den Code, solange der Admin kein Passwort hat; gesperrt heißt, einen gültigen gibt nur
	// noch das Menü von jotti.exe aus. nil ⇒ der Code steht wie im Container im Backend-Log.
	AnmeldeCode func() (code string, gesperrt bool)
}

// Run blockiert, bis startCaddy zurückkehrt, und beendet dann auch die Status-Seite.
func Run(ctx context.Context, opts Options, startCaddy func(ctx context.Context, caddyfile string) error) error {
	state, err := ensureState(stateDeps{
		path:      opts.StatePath,
		readFile:  os.ReadFile,
		writeFile: os.WriteFile,
		register: func() (InstallState, error) {
			return registerWithACMEDNS(ctx, &http.Client{Timeout: registerTimeout}, opts.ACMEDNSURL)
		},
	})
	hasState := err == nil
	if hasState {
		log.Printf("Installations-State geladen | Install-ID: %s", state.Subdomain)
	} else {
		log.Printf("Kein nutzbarer Installations-State (%v) — Start nur mit der Fallback-Adresse; die grüne Adresse entsteht erst bei einem Neustart mit gültigem State", err)
	}

	if lanIP, ok := resolveLANIP(opts.LANIP(ctx)); ok {
		if hasState {
			log.Printf("Vertrauenswürdige Adresse: https://%s", deriveHostname(lanIP, state.Subdomain, lanZone))
		}
		log.Printf("Fallback-Adresse: https://%s", lanIP)
	} else {
		log.Printf("LAN-IP unbekannt — die Status-Seite nennt keine Zugangsadresse")
	}

	if opts.LEStaging {
		log.Printf("ACME-CA: Let's-Encrypt-STAGING (Testmodus, kein vertrauenswürdiges Zertifikat)")
	}

	caddyfile := caddyconf.RenderLAN(caddyconf.LANInput{
		HasState:    hasState,
		Username:    state.Username,
		Password:    state.Password,
		Subdomain:   state.Subdomain,
		Zone:        lanZone,
		ACMEDNSURL:  opts.ACMEDNSURL,
		LEStaging:   opts.LEStaging,
		Upstream:    opts.Upstream,
		AppRoot:     opts.AppRoot,
		StorageRoot: opts.StorageRoot,
	})

	status := newStatusServer(statusConfig{
		zone:      lanZone,
		state:     state,
		hasState:  hasState,
		lanIP:     opts.LANIP,
		leStaging: opts.LEStaging,

		anmeldeCode: opts.AnmeldeCode,
	}).httpServer(opts.StatusAddr)
	defer status.Close() //nolint:errcheck // Caddy ist schon beendet
	go func() {
		if err := status.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("Status-Seite beendet: %v", err)
		}
	}()
	if _, port, err := net.SplitHostPort(opts.StatusAddr); err == nil {
		log.Printf("Status & Zugangsadresse: http://localhost:%s", port)
	}

	return startCaddy(ctx, caddyfile)
}
