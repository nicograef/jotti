package main

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestPruefeRelayStatus(t *testing.T) {
	tests := []struct {
		name        string
		statusCode  int
		body        string
		wantErr     bool
		errContains string
	}{
		{
			name:       "200 ist kein Fehler",
			statusCode: http.StatusOK,
			body:       `{"auftraege":[]}`,
		},
		{
			name:        "400 mit code unauthorized ergibt Token-Hinweis",
			statusCode:  http.StatusBadRequest,
			body:        `{"code":"unauthorized"}`,
			wantErr:     true,
			errContains: "Token",
		},
		{
			name:        "anderer Fehlercode meldet nur den HTTP-Status",
			statusCode:  http.StatusBadRequest,
			body:        `{"code":"invalid_json"}`,
			wantErr:     true,
			errContains: "400",
		},
		{
			name:        "Serverfehler ohne Body meldet nur den HTTP-Status",
			statusCode:  http.StatusInternalServerError,
			body:        "",
			wantErr:     true,
			errContains: "500",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := &http.Response{
				StatusCode: tt.statusCode,
				Body:       io.NopCloser(strings.NewReader(tt.body)),
			}

			err := pruefeRelayStatus(resp)

			if !tt.wantErr {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.errContains) {
				t.Fatalf("expected error to contain %q, got %q", tt.errContains, err.Error())
			}
		})
	}
}

func TestLoadConfigFromEnv(t *testing.T) {
	tests := []struct {
		name        string
		env         map[string]string
		wantConfig  RelayConfig
		wantErr     bool
		errContains string
	}{
		{
			name: "uses defaults when optional values are missing",
			env: map[string]string{
				"RELAY_AUTH_TOKEN": "devrelay",
			},
			wantConfig: RelayConfig{
				Token:         "devrelay",
				BackendURL:    defaultBackendURL,
				PollSeconds:   defaultPollSeconds,
				TLSSkipVerify: true,
			},
		},
		{
			name: "uses overridden backend url and poll interval",
			env: map[string]string{
				"RELAY_AUTH_TOKEN":   "devrelay",
				"RELAY_BACKEND_URL":  "https://example.org/api",
				"RELAY_POLL_SECONDS": "5",
			},
			wantConfig: RelayConfig{
				Token:         "devrelay",
				BackendURL:    "https://example.org/api",
				PollSeconds:   5,
				TLSSkipVerify: false,
			},
		},
		{
			name: "trims trailing slash from backend url",
			env: map[string]string{
				"RELAY_AUTH_TOKEN":  "devrelay",
				"RELAY_BACKEND_URL": "https://example.org/api/",
			},
			wantConfig: RelayConfig{
				Token:         "devrelay",
				BackendURL:    "https://example.org/api",
				PollSeconds:   defaultPollSeconds,
				TLSSkipVerify: false,
			},
		},
		{
			name: "accepts explicit TLS skip true",
			env: map[string]string{
				"RELAY_AUTH_TOKEN":      "devrelay",
				"RELAY_BACKEND_URL":     "https://example.org/api",
				"RELAY_TLS_SKIP_VERIFY": "true",
			},
			wantConfig: RelayConfig{
				Token:         "devrelay",
				BackendURL:    "https://example.org/api",
				PollSeconds:   defaultPollSeconds,
				TLSSkipVerify: true,
			},
		},
		{
			name: "accepts explicit TLS skip false on localhost",
			env: map[string]string{
				"RELAY_AUTH_TOKEN":      "devrelay",
				"RELAY_TLS_SKIP_VERIFY": "0",
			},
			wantConfig: RelayConfig{
				Token:         "devrelay",
				BackendURL:    defaultBackendURL,
				PollSeconds:   defaultPollSeconds,
				TLSSkipVerify: false,
			},
		},
		{
			name: "fails on invalid TLS skip value",
			env: map[string]string{
				"RELAY_AUTH_TOKEN":      "devrelay",
				"RELAY_TLS_SKIP_VERIFY": "ja",
			},
			wantErr:     true,
			errContains: "RELAY_TLS_SKIP_VERIFY",
		},
		{
			name: "fails when token is missing",
			env: map[string]string{
				"RELAY_BACKEND_URL": "https://example.org/api",
			},
			wantErr:     true,
			errContains: "RELAY_AUTH_TOKEN",
		},
		{
			name: "fails when poll is not a positive integer",
			env: map[string]string{
				"RELAY_AUTH_TOKEN":   "devrelay",
				"RELAY_POLL_SECONDS": "0",
			},
			wantErr:     true,
			errContains: "RELAY_POLL_SECONDS",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, err := loadConfigFromEnv(func(key string) string {
				return tt.env[key]
			})

			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if tt.errContains != "" && !strings.Contains(err.Error(), tt.errContains) {
					t.Fatalf("expected error to contain %q, got %q", tt.errContains, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if config.Token != tt.wantConfig.Token {
				t.Fatalf("token mismatch: got %q, want %q", config.Token, tt.wantConfig.Token)
			}
			if config.BackendURL != tt.wantConfig.BackendURL {
				t.Fatalf("backend url mismatch: got %q, want %q", config.BackendURL, tt.wantConfig.BackendURL)
			}
			if config.PollSeconds != tt.wantConfig.PollSeconds {
				t.Fatalf("poll seconds mismatch: got %d, want %d", config.PollSeconds, tt.wantConfig.PollSeconds)
			}
			if config.TLSSkipVerify != tt.wantConfig.TLSSkipVerify {
				t.Fatalf("tls skip verify mismatch: got %t, want %t", config.TLSSkipVerify, tt.wantConfig.TLSSkipVerify)
			}
		})
	}
}

type fakePrinter struct {
	mu        sync.Mutex
	callsByIP map[string][]int
	failIDs   map[int]string
}

func newFakePrinter(failIDs map[int]string) *fakePrinter {
	return &fakePrinter{
		callsByIP: make(map[string][]int),
		failIDs:   failIDs,
	}
}

func (f *fakePrinter) druck(_ context.Context, a DruckAuftrag) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.callsByIP[a.ZielIP] = append(f.callsByIP[a.ZielIP], a.ID)
	if msg, ok := f.failIDs[a.ID]; ok {
		return errors.New(msg)
	}
	return nil
}

func TestVerarbeiteZyklusGruppiertUndHaeltReihenfolge(t *testing.T) {
	auftraege := []DruckAuftrag{
		{ID: 1, ZielIP: "10.0.0.1"},
		{ID: 2, ZielIP: "10.0.0.2"},
		{ID: 3, ZielIP: "10.0.0.1"},
		{ID: 4, ZielIP: "10.0.0.2"},
		{ID: 5, ZielIP: "10.0.0.1"},
	}
	printer := newFakePrinter(nil)

	ergebnis := verarbeiteZyklus(t.Context(), auftraege, printer.druck)

	if want := []int{1, 2, 3, 4, 5}; !reflect.DeepEqual(ergebnis.gedruckteIDs, want) {
		t.Fatalf("gedruckteIDs: got %v, want %v", ergebnis.gedruckteIDs, want)
	}
	if len(ergebnis.fehlversuche) != 0 {
		t.Fatalf("fehlversuche: got %v, want none", ergebnis.fehlversuche)
	}
	if want := []int{1, 3, 5}; !reflect.DeepEqual(printer.callsByIP["10.0.0.1"], want) {
		t.Fatalf("Reihenfolge IP1: got %v, want %v", printer.callsByIP["10.0.0.1"], want)
	}
	if want := []int{2, 4}; !reflect.DeepEqual(printer.callsByIP["10.0.0.2"], want) {
		t.Fatalf("Reihenfolge IP2: got %v, want %v", printer.callsByIP["10.0.0.2"], want)
	}
}

func TestVerarbeiteZyklusSkipNachErstfehler(t *testing.T) {
	auftraege := []DruckAuftrag{
		{ID: 1, ZielIP: "10.0.0.1"},
		{ID: 2, ZielIP: "10.0.0.1"},
		{ID: 3, ZielIP: "10.0.0.1"},
		{ID: 4, ZielIP: "10.0.0.2"},
		{ID: 5, ZielIP: "10.0.0.2"},
	}
	printer := newFakePrinter(map[int]string{1: "nicht erreichbar"})

	ergebnis := verarbeiteZyklus(t.Context(), auftraege, printer.druck)

	if want := []int{4, 5}; !reflect.DeepEqual(ergebnis.gedruckteIDs, want) {
		t.Fatalf("gedruckteIDs: got %v, want %v", ergebnis.gedruckteIDs, want)
	}
	if want := []fehlversuch{{ID: 1, Fehler: "nicht erreichbar"}}; !reflect.DeepEqual(ergebnis.fehlversuche, want) {
		t.Fatalf("fehlversuche: got %v, want %v", ergebnis.fehlversuche, want)
	}
	if want := []int{1}; !reflect.DeepEqual(printer.callsByIP["10.0.0.1"], want) {
		t.Fatalf("IP1-Versuche: got %v, want %v", printer.callsByIP["10.0.0.1"], want)
	}
	// Der tote Drucker blockiert IP2 nicht.
	if want := []int{4, 5}; !reflect.DeepEqual(printer.callsByIP["10.0.0.2"], want) {
		t.Fatalf("IP2-Versuche: got %v, want %v", printer.callsByIP["10.0.0.2"], want)
	}
}

func TestVerarbeiteGruppeFehlerInMitteUeberspringtRest(t *testing.T) {
	gruppe := []DruckAuftrag{
		{ID: 1, ZielIP: "10.0.0.1"},
		{ID: 2, ZielIP: "10.0.0.1"},
		{ID: 3, ZielIP: "10.0.0.1"},
	}
	printer := newFakePrinter(map[int]string{2: "senden fehlgeschlagen"})

	gedruckte, fehler := verarbeiteGruppe(t.Context(), gruppe, printer.druck)

	if want := []int{1}; !reflect.DeepEqual(gedruckte, want) {
		t.Fatalf("gedruckte: got %v, want %v", gedruckte, want)
	}
	if fehler == nil || fehler.ID != 2 || fehler.Fehler != "senden fehlgeschlagen" {
		t.Fatalf("fehler: got %+v, want {2 senden fehlgeschlagen}", fehler)
	}
	if want := []int{1, 2}; !reflect.DeepEqual(printer.callsByIP["10.0.0.1"], want) {
		t.Fatalf("Versuche: got %v, want %v", printer.callsByIP["10.0.0.1"], want)
	}
}

func TestFuehreZyklusAusMeldetErfolgeUndFehlversuche(t *testing.T) {
	auftraege := []DruckAuftrag{
		{ID: 1, ZielIP: "10.0.0.1"},
		{ID: 2, ZielIP: "10.0.0.1"},
		{ID: 3, ZielIP: "10.0.0.2"},
		{ID: 4, ZielIP: "10.0.0.2"},
	}
	printer := newFakePrinter(map[int]string{3: "kaputt"})

	var gemeldet []zyklusErgebnis
	melde := func(ergebnis zyklusErgebnis) error {
		gemeldet = append(gemeldet, ergebnis)
		return nil
	}

	ergebnis, err := fuehreZyklusAus(t.Context(), auftraege, printer.druck, melde)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(gemeldet) != 1 {
		t.Fatalf("melde calls: got %d, want 1", len(gemeldet))
	}
	if !reflect.DeepEqual(gemeldet[0], ergebnis) {
		t.Fatalf("gemeldetes Ergebnis weicht ab: got %+v, want %+v", gemeldet[0], ergebnis)
	}
	if want := []int{1, 2}; !reflect.DeepEqual(ergebnis.gedruckteIDs, want) {
		t.Fatalf("gedruckteIDs: got %v, want %v", ergebnis.gedruckteIDs, want)
	}
	if want := []fehlversuch{{ID: 3, Fehler: "kaputt"}}; !reflect.DeepEqual(ergebnis.fehlversuche, want) {
		t.Fatalf("fehlversuche: got %v, want %v", ergebnis.fehlversuche, want)
	}
}

func TestFuehreZyklusAusOhneAuftraegeMeldetNicht(t *testing.T) {
	printer := newFakePrinter(nil)

	called := false
	melde := func(zyklusErgebnis) error {
		called = true
		return nil
	}

	ergebnis, err := fuehreZyklusAus(t.Context(), nil, printer.druck, melde)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if called {
		t.Fatalf("melde wurde ohne Auftraege aufgerufen")
	}
	if len(ergebnis.gedruckteIDs) != 0 || len(ergebnis.fehlversuche) != 0 {
		t.Fatalf("Ergebnis nicht leer: %+v", ergebnis)
	}
}

func TestFuehreZyklusAusGibtMeldefehlerWeiter(t *testing.T) {
	auftraege := []DruckAuftrag{{ID: 1, ZielIP: "10.0.0.1"}}
	printer := newFakePrinter(nil)

	melde := func(zyklusErgebnis) error {
		return errors.New("backend nicht erreichbar")
	}

	_, err := fuehreZyklusAus(t.Context(), auftraege, printer.druck, melde)
	if err == nil || !strings.Contains(err.Error(), "backend nicht erreichbar") {
		t.Fatalf("expected melde error, got %v", err)
	}
}

// captureServer antwortet mit status und body und hält den letzten Request-Body fest.
func captureServer(t *testing.T, status int, body string) (*httptest.Server, *string) {
	t.Helper()
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		got = r.URL.Path + " " + string(raw)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, &got
}

// Die Literale entsprechen den Bodies, die backend/api/druck/relay/http/handler_test.go decodiert.
func TestPollSendetTokenUndLiestAuftraege(t *testing.T) {
	srv, got := captureServer(t, http.StatusOK, `{"auftraege":[{"id":7,"zielIp":"10.0.0.9","payload":"AQI="}]}`)

	auftraege, err := poll(t.Context(), srv.Client(), RelayConfig{BackendURL: srv.URL, Token: "relay-secret"})
	if err != nil {
		t.Fatalf("poll: %v", err)
	}
	if want := `/relay/poll {"token":"relay-secret"}`; *got != want {
		t.Fatalf("Request: got %s, want %s", *got, want)
	}
	if want := []DruckAuftrag{{ID: 7, ZielIP: "10.0.0.9", Payload: "AQI="}}; !reflect.DeepEqual(auftraege, want) {
		t.Fatalf("auftraege: got %+v, want %+v", auftraege, want)
	}
}

func TestMeldeErgebnisSendetErfolgeUndFehlversuche(t *testing.T) {
	tests := []struct {
		name     string
		ergebnis zyklusErgebnis
		want     string
	}{
		{
			name: "Erfolge und Fehlversuche",
			ergebnis: zyklusErgebnis{
				gedruckteIDs: []int{4, 5},
				fehlversuche: []fehlversuch{{ID: 9, Fehler: "drucker nicht erreichbar"}},
			},
			want: `/relay/ergebnis {"token":"relay-secret","gedruckteIds":[4,5],"fehlversuche":[{"id":9,"fehler":"drucker nicht erreichbar"}]}`,
		},
		{
			name:     "leere Listen statt null",
			ergebnis: zyklusErgebnis{},
			want:     `/relay/ergebnis {"token":"relay-secret","gedruckteIds":[],"fehlversuche":[]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, got := captureServer(t, http.StatusOK, `{}`)

			if err := meldeErgebnis(t.Context(), srv.Client(), tt.ergebnis, RelayConfig{BackendURL: srv.URL, Token: "relay-secret"}); err != nil {
				t.Fatalf("meldeErgebnis: %v", err)
			}
			if *got != tt.want {
				t.Fatalf("Request: got %s, want %s", *got, tt.want)
			}
		})
	}
}

// TestDruckeUeber spielt den Drucker über net.Pipe: DLE-EOT-Statusabfrage, Antwort
// (oder keine), danach die Druckdaten auf derselben Verbindung.
func TestDruckeUeber(t *testing.T) {
	alt := readTimeout
	readTimeout = 50 * time.Millisecond
	t.Cleanup(func() { readTimeout = alt })

	tests := []struct {
		name         string
		antwort      []byte // nil: der Drucker antwortet nicht
		wantErr      string
		wantGedruckt []byte
	}{
		{name: "Papier ok", antwort: []byte{0x12}, wantGedruckt: []byte{0x1B, 0x40}},
		{name: "Papier fast leer druckt mit Warnung", antwort: []byte{0x1E}, wantGedruckt: []byte{0x1B, 0x40}},
		{name: "Papier leer bricht vor dem Senden ab", antwort: []byte{0x72}, wantErr: "drucker 10.0.0.5: papier leer (status=0x72)", wantGedruckt: []byte{}},
		{name: "keine Antwort gilt als ok", antwort: nil, wantGedruckt: []byte{0x1B, 0x40}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			relaySeite, druckerSeite := net.Pipe()
			type druckerErgebnis struct {
				abfrage, gedruckt []byte
				err               error
			}
			ergebnis := make(chan druckerErgebnis, 1)
			go func() {
				defer func() { _ = druckerSeite.Close() }()
				abfrage := make([]byte, 3)
				if _, err := io.ReadFull(druckerSeite, abfrage); err != nil {
					ergebnis <- druckerErgebnis{err: err}
					return
				}
				if tt.antwort != nil {
					if _, err := druckerSeite.Write(tt.antwort); err != nil {
						ergebnis <- druckerErgebnis{err: err}
						return
					}
				}
				gedruckt, err := io.ReadAll(druckerSeite)
				ergebnis <- druckerErgebnis{abfrage: abfrage, gedruckt: gedruckt, err: err}
			}()

			err := druckeUeber(relaySeite, "10.0.0.5", []byte{0x1B, 0x40})
			_ = relaySeite.Close()
			got := <-ergebnis

			if tt.wantErr == "" && err != nil {
				t.Fatalf("unerwarteter Fehler: %v", err)
			}
			if tt.wantErr != "" && (err == nil || err.Error() != tt.wantErr) {
				t.Fatalf("Fehler: got %v, want %q", err, tt.wantErr)
			}
			if got.err != nil {
				t.Fatalf("Drucker-Seite: %v", got.err)
			}
			if !reflect.DeepEqual(got.abfrage, []byte{0x10, 0x04, 0x04}) {
				t.Errorf("Statusabfrage: got % X, want 10 04 04", got.abfrage)
			}
			if !reflect.DeepEqual(got.gedruckt, tt.wantGedruckt) {
				t.Errorf("gedruckt: got % X, want % X", got.gedruckt, tt.wantGedruckt)
			}
		})
	}
}
