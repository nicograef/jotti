// Package transport carries Bons from the backend to the printers: it polls open Druckaufträge,
// prints them over TCP and reports each result.
package transport

import (
	"bytes"
	"cmp"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type DruckAuftrag struct {
	ID      int    `json:"id"`
	ZielIP  string `json:"zielIp"`
	Payload string `json:"payload"`
}

type Config struct {
	BackendURL    string
	Token         string
	PollSeconds   int
	TLSSkipVerify bool

	druckerPort string // set by tests only
}

const defaultBackendURL = "https://localhost/api"
const defaultPollSeconds = 2
const defaultDruckerPort = "9100"

// druckFunc stellt einen einzelnen Auftrag zu; injizierbar, damit die Zyklus-Logik
// ohne echte Drucker testbar ist.
type druckFunc func(ctx context.Context, a DruckAuftrag) error

// meldeFunc meldet das Ergebnis eines Zyklus ans Backend; injizierbar für Tests.
type meldeFunc func(ergebnis zyklusErgebnis) error

type fehlversuch struct {
	ID     int    `json:"id"`
	Fehler string `json:"fehler"`
}

// pollRequest und ergebnisRequest sind die Request-Bodies von /relay/poll und
// /relay/ergebnis; das Backend decodiert sie in api/druck/relay/http.
type pollRequest struct {
	Token string `json:"token"`
}

type ergebnisRequest struct {
	Token        string        `json:"token"`
	GedruckteIDs []int         `json:"gedruckteIds"`
	Fehlversuche []fehlversuch `json:"fehlversuche"`
}

type zyklusErgebnis struct {
	gedruckteIDs []int
	fehlversuche []fehlversuch
}

func LoadConfig(getenv func(string) string) (Config, error) {
	token := strings.TrimSpace(getenv("RELAY_AUTH_TOKEN"))
	if token == "" {
		return Config{}, fmt.Errorf("RELAY_AUTH_TOKEN ist erforderlich")
	}

	backendURL := strings.TrimRight(strings.TrimSpace(getenv("RELAY_BACKEND_URL")), "/")
	if backendURL == "" {
		backendURL = defaultBackendURL
	}

	pollSeconds := defaultPollSeconds
	pollSecondsRaw := strings.TrimSpace(getenv("RELAY_POLL_SECONDS"))
	if pollSecondsRaw != "" {
		parsedPollSeconds, err := strconv.Atoi(pollSecondsRaw)
		if err != nil || parsedPollSeconds < 1 {
			return Config{}, fmt.Errorf("RELAY_POLL_SECONDS muss eine positive Ganzzahl sein")
		}
		pollSeconds = parsedPollSeconds
	}

	tlsSkipRaw := strings.TrimSpace(getenv("RELAY_TLS_SKIP_VERIFY"))
	tlsSkipVerify, err := parseTLSSkipVerify(tlsSkipRaw)
	if err != nil {
		return Config{}, err
	}

	// Lokaler Standard (Einzelgerät hinter selbstsigniertem TLS auf localhost).
	if tlsSkipRaw == "" && backendURL == defaultBackendURL {
		tlsSkipVerify = true
	}

	return Config{
		BackendURL:    backendURL,
		Token:         token,
		PollSeconds:   pollSeconds,
		TLSSkipVerify: tlsSkipVerify,
	}, nil
}

func parseTLSSkipVerify(raw string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "":
		return false, nil
	case "1", "true":
		return true, nil
	case "0", "false":
		return false, nil
	default:
		return false, fmt.Errorf("RELAY_TLS_SKIP_VERIFY muss 1/true oder 0/false sein")
	}
}

// Run polls and prints until ctx ends and then returns nil.
func Run(ctx context.Context, cfg Config) error {
	if cfg.PollSeconds < 1 {
		return fmt.Errorf("poll-abstand von %d Sekunden ist ungueltig", cfg.PollSeconds)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	if cfg.TLSSkipVerify {
		client.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // opt-in RELAY_TLS_SKIP_VERIFY for a self-signed backend
		}
		log.Printf("TLS-Zertifikatspruefung deaktiviert (selbstsigniert)")
	}

	defer client.CloseIdleConnections()

	drucker := &druckerflotte{port: cmp.Or(cfg.druckerPort, defaultDruckerPort)}
	lastStatusLog := time.Now()

	for {
		auftraege, err := poll(context.WithoutCancel(ctx), client, cfg)
		switch {
		case err != nil:
			log.Printf("Fehler beim Poll: %v", err)
		case len(auftraege) == 0:
			if time.Since(lastStatusLog) > 5*time.Minute {
				log.Printf("Relay aktiv, keine offenen Auftraege")
				lastStatusLog = time.Now()
			}
		default:
			druckeUndMelde(ctx, client, cfg, auftraege, drucker.druckeAuftrag)
			lastStatusLog = time.Now()
		}

		select {
		case <-ctx.Done():
			return nil
		case <-time.After(time.Duration(cfg.PollSeconds) * time.Second):
		}
	}
}

func druckeUndMelde(ctx context.Context, client *http.Client, cfg Config, auftraege []DruckAuftrag, druck druckFunc) {
	// The report goes out even after ctx ends: printed IDs the backend never hears about print again.
	melde := func(ergebnis zyklusErgebnis) error {
		return meldeErgebnis(context.WithoutCancel(ctx), client, ergebnis, cfg)
	}
	ergebnis, meldeErr := fuehreZyklusAus(ctx, auftraege, druck, melde)

	for _, id := range ergebnis.gedruckteIDs {
		log.Printf("Auftrag %d erfolgreich gedruckt", id)
	}
	for _, f := range ergebnis.fehlversuche {
		log.Printf("Auftrag %d fehlgeschlagen: %s", f.ID, f.Fehler)
	}
	if meldeErr != nil {
		log.Printf("Ergebnis-Meldung fehlgeschlagen: %v", meldeErr)
	} else if len(ergebnis.gedruckteIDs) > 0 || len(ergebnis.fehlversuche) > 0 {
		log.Printf("Zyklus gemeldet: %d gedruckt, %d Fehlversuche",
			len(ergebnis.gedruckteIDs), len(ergebnis.fehlversuche))
	}
}

func fuehreZyklusAus(ctx context.Context, auftraege []DruckAuftrag, druck druckFunc, melde meldeFunc) (zyklusErgebnis, error) {
	ergebnis := verarbeiteZyklus(ctx, auftraege, druck)
	if len(ergebnis.gedruckteIDs) == 0 && len(ergebnis.fehlversuche) == 0 {
		return ergebnis, nil
	}
	return ergebnis, melde(ergebnis)
}

// verarbeiteZyklus gruppiert die Aufträge eines Polls nach Ziel-IP; die Gruppen
// laufen parallel (ein toter Drucker blockiert keinen anderen), das Ergebnis ist
// nach ID sortiert.
func verarbeiteZyklus(ctx context.Context, auftraege []DruckAuftrag, druck druckFunc) zyklusErgebnis {
	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		ergebnis zyklusErgebnis
	)

	for _, gruppe := range gruppiereNachIP(auftraege) {
		wg.Add(1)
		go func(gruppe []DruckAuftrag) {
			defer wg.Done()
			gedruckte, fehler := verarbeiteGruppe(ctx, gruppe, druck)

			mu.Lock()
			defer mu.Unlock()
			ergebnis.gedruckteIDs = append(ergebnis.gedruckteIDs, gedruckte...)
			if fehler != nil {
				ergebnis.fehlversuche = append(ergebnis.fehlversuche, *fehler)
			}
		}(gruppe)
	}
	wg.Wait()

	sort.Ints(ergebnis.gedruckteIDs)
	sort.Slice(ergebnis.fehlversuche, func(i, j int) bool {
		return ergebnis.fehlversuche[i].ID < ergebnis.fehlversuche[j].ID
	})
	return ergebnis
}

// verarbeiteGruppe stellt die Aufträge einer Ziel-IP in ID-Reihenfolge zu — genau
// ein Versuch pro Auftrag. Beim ersten Fehler bricht die Gruppe ab: die übrigen
// bleiben offen und werden im nächsten Zyklus erneut versucht. Endet ctx, stoppt die
// Gruppe nach dem laufenden Bon; ein begonnener Bon wird nie abgebrochen.
func verarbeiteGruppe(ctx context.Context, gruppe []DruckAuftrag, druck druckFunc) ([]int, *fehlversuch) {
	var gedruckteIDs []int
	for i, a := range gruppe {
		if i > 0 && ctx.Err() != nil {
			break
		}
		if err := druck(context.WithoutCancel(ctx), a); err != nil {
			return gedruckteIDs, &fehlversuch{ID: a.ID, Fehler: err.Error()}
		}
		gedruckteIDs = append(gedruckteIDs, a.ID)
	}
	return gedruckteIDs, nil
}

// gruppiereNachIP gruppiert nach Ziel-IP; innerhalb einer Gruppe bleibt die
// Eingabe-Reihenfolge (älteste ID zuerst) erhalten.
func gruppiereNachIP(auftraege []DruckAuftrag) map[string][]DruckAuftrag {
	gruppen := make(map[string][]DruckAuftrag)
	for _, a := range auftraege {
		gruppen[a.ZielIP] = append(gruppen[a.ZielIP], a)
	}
	return gruppen
}

func poll(ctx context.Context, client *http.Client, config Config) ([]DruckAuftrag, error) {
	resp, err := postJSON(ctx, client, config.BackendURL+"/relay/poll", pollRequest{Token: config.Token})
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if err := pruefeRelayStatus(resp); err != nil {
		return nil, err
	}

	var result struct {
		Auftraege []DruckAuftrag `json:"auftraege"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("JSON-Decode fehlgeschlagen: %w", err)
	}
	return result.Auftraege, nil
}

// meldeErgebnis meldet Erfolge und Fehlversuche eines Zyklus in einem Request. Die
// Fehlversuchs-Logik liegt im Backend (zählt hoch, markiert nach
// druckauftrag_repo.MaxDruckversuche Versuchen als fehlgeschlagen).
func meldeErgebnis(ctx context.Context, client *http.Client, ergebnis zyklusErgebnis, config Config) error {
	gedruckteIDs := ergebnis.gedruckteIDs
	if gedruckteIDs == nil {
		gedruckteIDs = []int{}
	}
	fehlversuche := ergebnis.fehlversuche
	if fehlversuche == nil {
		fehlversuche = []fehlversuch{}
	}

	resp, err := postJSON(ctx, client, config.BackendURL+"/relay/ergebnis", ergebnisRequest{
		Token:        config.Token,
		GedruckteIDs: gedruckteIDs,
		Fehlversuche: fehlversuche,
	})
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	return pruefeRelayStatus(resp)
}

func postJSON(ctx context.Context, client *http.Client, url string, body any) (*http.Response, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return client.Do(req)
}

// pruefeRelayStatus übersetzt den HTTP-Status in einen Fehler. Einen falschen Token
// meldet das Backend als 400 mit {"code":"unauthorized"} — die häufigste
// Fehlkonfiguration vor Ort, daher ein eigener Hinweis.
func pruefeRelayStatus(resp *http.Response) error {
	if resp.StatusCode == http.StatusOK {
		return nil
	}

	var errResp struct {
		Code string `json:"code"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&errResp)
	if errResp.Code == "unauthorized" {
		return fmt.Errorf("ungueltiger Token -- Relay-Token pruefen")
	}
	return fmt.Errorf("unerwarteter HTTP-Status: %d", resp.StatusCode)
}
