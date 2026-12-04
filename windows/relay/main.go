package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

type DruckAuftrag struct {
	ID      int    `json:"id"`
	ZielIP  string `json:"zielIp"`
	Payload string `json:"payload"`
}

type RelayConfig struct {
	BackendURL    string
	Token         string
	PollSeconds   int
	TLSSkipVerify bool
}

const defaultBackendURL = "https://localhost/api"
const defaultPollSeconds = 2

// version wird beim Release per -ldflags "-X main.version=vX.Y.Z" gesetzt.
var version = "dev"

// dialTimeout ist der TCP-Timeout für genau einen Zustellversuch pro Auftrag und
// Zyklus; ein nicht erreichbarer Drucker verzögert nur seine eigene IP-Gruppe.
const dialTimeout = 2 * time.Second

// readTimeout wartet auf die Antwort der Statusabfrage; eine Variable, damit der
// Test den Fall ohne Antwort nicht zwei Sekunden lang abwartet.
var readTimeout = 2 * time.Second

const writeTimeout = 10 * time.Second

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

func loadConfigFromEnv(getenv func(string) string) (RelayConfig, error) {
	token := strings.TrimSpace(getenv("RELAY_AUTH_TOKEN"))
	if token == "" {
		return RelayConfig{}, fmt.Errorf("RELAY_AUTH_TOKEN ist erforderlich")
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
			return RelayConfig{}, fmt.Errorf("RELAY_POLL_SECONDS muss eine positive Ganzzahl sein")
		}
		pollSeconds = parsedPollSeconds
	}

	tlsSkipRaw := strings.TrimSpace(getenv("RELAY_TLS_SKIP_VERIFY"))
	tlsSkipVerify, err := parseTLSSkipVerify(tlsSkipRaw)
	if err != nil {
		return RelayConfig{}, err
	}

	// Lokaler Standard (Einzelgerät hinter selbstsigniertem TLS auf localhost).
	if tlsSkipRaw == "" && backendURL == defaultBackendURL {
		tlsSkipVerify = true
	}

	return RelayConfig{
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

func main() {
	config, err := loadConfigFromEnv(envWithFileFallback(loadEnvFile()))
	if err != nil {
		// Beim Doppelklick schliesst das Konsolenfenster beim Exit sofort — die
		// Konfigurationsmeldung waere unlesbar. Deshalb auf Enter warten.
		fmt.Printf("jotti Print-Relay %s\n\n", version)
		fmt.Printf("Konfigurationsfehler: %v\n", err)
		fmt.Println(envHinweis())
		waitForEnter()
		os.Exit(1)
	}

	log.Printf("jotti Print-Relay %s gestartet | Backend: %s | Poll: %ds", version, config.BackendURL, config.PollSeconds)

	client := &http.Client{Timeout: 10 * time.Second}
	if config.TLSSkipVerify {
		client.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // opt-in RELAY_TLS_SKIP_VERIFY for a self-signed backend
		}
		log.Printf("TLS-Zertifikatspruefung deaktiviert (selbstsigniert)")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	// A started cycle runs to its report even after a signal: printed IDs the
	// backend never hears about print again on the next start.
	zyklusCtx := context.WithoutCancel(ctx)

	lastStatusLog := time.Now()

	for {
		auftraege, err := poll(zyklusCtx, client, config)
		switch {
		case err != nil:
			log.Printf("Fehler beim Poll: %v", err)
		case len(auftraege) == 0:
			if time.Since(lastStatusLog) > 5*time.Minute {
				log.Printf("Relay aktiv, keine offenen Auftraege")
				lastStatusLog = time.Now()
			}
		default:
			melde := func(ergebnis zyklusErgebnis) error {
				return meldeErgebnis(zyklusCtx, client, ergebnis, config)
			}
			ergebnis, meldeErr := fuehreZyklusAus(zyklusCtx, auftraege, druckeAuftrag, melde)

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
			lastStatusLog = time.Now()
		}

		select {
		case <-ctx.Done():
			log.Printf("Shutdown-Signal empfangen. Beende.")
			return
		case <-time.After(time.Duration(config.PollSeconds) * time.Second):
		}
	}
}

func waitForEnter() {
	fmt.Print("\nEnter druecken zum Schliessen ...")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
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
// bleiben offen und werden im nächsten Zyklus erneut versucht.
func verarbeiteGruppe(ctx context.Context, gruppe []DruckAuftrag, druck druckFunc) ([]int, *fehlversuch) {
	var gedruckteIDs []int
	for _, a := range gruppe {
		if err := druck(ctx, a); err != nil {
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

func druckeAuftrag(ctx context.Context, a DruckAuftrag) error {
	escposData, err := base64.StdEncoding.DecodeString(a.Payload)
	if err != nil {
		return fmt.Errorf("ungueltiges Base64: %w", err)
	}
	// Statusabfrage und Druckdaten teilen eine Verbindung: Drucker mit nur einem
	// TCP-Slot können die zweite Verbindung sonst noch ablehnen.
	conn, err := (&net.Dialer{Timeout: dialTimeout}).DialContext(ctx, "tcp", a.ZielIP+":9100")
	if err != nil {
		return fmt.Errorf("drucker %s: nicht erreichbar: %w", a.ZielIP, err)
	}
	defer func() { _ = conn.Close() }()
	return druckeUeber(conn, a.ZielIP, escposData)
}

// druckeUeber prüft den Drucker und sendet die Daten über dieselbe Verbindung.
func druckeUeber(conn net.Conn, ip string, escposData []byte) error {
	if err := checkPrinter(conn, ip); err != nil {
		return fmt.Errorf("drucker %s: %w", ip, err)
	}
	if err := sendToPrinter(conn, escposData); err != nil {
		return fmt.Errorf("drucker %s: senden fehlgeschlagen: %w", ip, err)
	}
	return nil
}

func poll(ctx context.Context, client *http.Client, config RelayConfig) ([]DruckAuftrag, error) {
	reqBody, _ := json.Marshal(pollRequest{Token: config.Token})
	resp, err := postJSON(ctx, client, config.BackendURL+"/relay/poll", reqBody)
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
func meldeErgebnis(ctx context.Context, client *http.Client, ergebnis zyklusErgebnis, config RelayConfig) error {
	gedruckteIDs := ergebnis.gedruckteIDs
	if gedruckteIDs == nil {
		gedruckteIDs = []int{}
	}
	fehlversuche := ergebnis.fehlversuche
	if fehlversuche == nil {
		fehlversuche = []fehlversuch{}
	}

	reqBody, _ := json.Marshal(ergebnisRequest{
		Token:        config.Token,
		GedruckteIDs: gedruckteIDs,
		Fehlversuche: fehlversuche,
	})
	resp, err := postJSON(ctx, client, config.BackendURL+"/relay/ergebnis", reqBody)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	return pruefeRelayStatus(resp)
}

func postJSON(ctx context.Context, client *http.Client, url string, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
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

func checkPrinter(conn net.Conn, ip string) error {
	if _, err := conn.Write([]byte{0x10, 0x04, 0x04}); err != nil {
		return fmt.Errorf("status-abfrage fehlgeschlagen: %w", err)
	}

	_ = conn.SetReadDeadline(time.Now().Add(readTimeout))
	reply := make([]byte, 1)
	if n, _ := conn.Read(reply); n == 0 {
		// Nicht jeder ESC/POS-Drucker beantwortet die DLE-EOT-Statusabfrage. Eine
		// ausbleibende Antwort gilt daher als erreichbar-und-OK: der TCP-Connect war
		// erfolgreich, mehr lässt sich ohne Antwort nicht prüfen.
		return nil
	}

	// DLE EOT n=4 liefert den Rollenpapier-Sensorstatus (ESC/POS). Bits 2,3
	// (Maske 0x0C) melden den Near-End-Sensor (Papier fast leer), Bits 5,6
	// (Maske 0x60) den End-Sensor (Papier leer). Die übrigen Bits sind fest.
	// Quelle: Epson ESC/POS DLE EOT, bestätigt via escpos.readthedocs.io.
	if reply[0]&0x60 != 0 {
		return fmt.Errorf("papier leer (status=0x%02X)", reply[0])
	}
	if reply[0]&0x0C != 0 {
		log.Printf("WARNUNG: Drucker %s meldet Papier fast leer", ip)
	}
	return nil
}

func sendToPrinter(conn net.Conn, data []byte) error {
	if err := conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return fmt.Errorf("set write deadline: %w", err)
	}
	_, err := conn.Write(data)
	return err
}
