package transport

import (
	"bytes"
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

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name        string
		env         map[string]string
		wantConfig  Config
		wantErr     bool
		errContains string
	}{
		{
			name: "uses defaults when optional values are missing",
			env: map[string]string{
				"RELAY_AUTH_TOKEN": "devrelay",
			},
			wantConfig: Config{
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
			wantConfig: Config{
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
			wantConfig: Config{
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
			wantConfig: Config{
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
			wantConfig: Config{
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
			config, err := LoadConfig(func(key string) string {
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
			if config != tt.wantConfig {
				t.Fatalf("config: got %+v, want %+v", config, tt.wantConfig)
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

func TestVerarbeiteGruppeStopptNachKontextende(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var versuche []int
	druck := func(druckCtx context.Context, a DruckAuftrag) error {
		versuche = append(versuche, a.ID)
		if a.ID == 2 {
			cancel()
		}
		return druckCtx.Err()
	}

	gedruckte, fehler := verarbeiteGruppe(ctx, []DruckAuftrag{{ID: 1}, {ID: 2}, {ID: 3}}, druck)

	if want := []int{1, 2}; !reflect.DeepEqual(gedruckte, want) || !reflect.DeepEqual(versuche, want) {
		t.Fatalf("gedruckt %v, versucht %v, want beide %v", gedruckte, versuche, want)
	}
	if fehler != nil {
		t.Fatalf("fehler: got %+v, want none", fehler)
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

	auftraege, err := poll(t.Context(), srv.Client(), Config{BackendURL: srv.URL, Token: "relay-secret"})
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

			if err := meldeErgebnis(t.Context(), srv.Client(), tt.ergebnis, Config{BackendURL: srv.URL, Token: "relay-secret"}); err != nil {
				t.Fatalf("meldeErgebnis: %v", err)
			}
			if *got != tt.want {
				t.Fatalf("Request: got %s, want %s", *got, tt.want)
			}
		})
	}
}

// The first poll cancels ctx: the first Auftrag is still handled and reported, then Run returns.
func TestRun_EndetMitKontext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var gemeldet string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/relay/poll" {
			cancel()
			_, _ = w.Write([]byte(`{"auftraege":[{"id":7,"zielIp":"10.0.0.9","payload":"kein Base64"}]}`))
			return
		}
		raw, _ := io.ReadAll(r.Body)
		gemeldet = string(raw)
	}))
	defer srv.Close()

	ende := make(chan error, 1)
	go func() { ende <- Run(ctx, Config{BackendURL: srv.URL, Token: "relay-secret", PollSeconds: 3600}) }()

	select {
	case err := <-ende:
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Run laeuft nach dem Ende des Kontexts weiter")
	}
	if want := `"fehlversuche":[{"id":7,"fehler":"ungueltiges Base64`; !strings.Contains(gemeldet, want) {
		t.Errorf("gemeldet %s, want %s", gemeldet, want)
	}
}

// spieleDrucker prints one Bon over net.Pipe. The printer answers one status query per entry of
// antworten, nil stands for silence, takes everything after that as print data and confirms a query behind it.
func spieleDrucker(t *testing.T, flotte *druckerflotte, antworten [][]byte) (abfragen [][]byte, gedruckt []byte, druckErr error) {
	t.Helper()
	relaySeite, druckerSeite := net.Pipe()
	fertig := make(chan error, 1)
	go func() {
		defer func() { _ = druckerSeite.Close() }()
		for _, antwort := range antworten {
			abfrage := make([]byte, 3)
			if _, err := io.ReadFull(druckerSeite, abfrage); err != nil {
				fertig <- err
				return
			}
			abfragen = append(abfragen, abfrage)
			if antwort == nil {
				continue
			}
			if _, err := druckerSeite.Write(antwort); err != nil {
				fertig <- err
				return
			}
		}
		puffer := make([]byte, 16)
		for {
			n, err := druckerSeite.Read(puffer)
			gedruckt = append(gedruckt, puffer[:n]...)
			if ohne, ok := bytes.CutSuffix(gedruckt, []byte{0x10, 0x04, 0x01}); ok {
				gedruckt = ohne
				_, _ = druckerSeite.Write([]byte{0x12})
			}
			if err != nil {
				fertig <- nil
				return
			}
		}
	}()

	druckErr = flotte.druckeUeber(relaySeite, "10.0.0.5", []byte{0x1B, 0x40})
	_ = relaySeite.Close()
	if err := <-fertig; err != nil {
		t.Fatalf("Drucker-Seite: %v", err)
	}
	return abfragen, gedruckt, druckErr
}

func TestDruckeUeber(t *testing.T) {
	alt := readTimeout
	readTimeout = 50 * time.Millisecond
	t.Cleanup(func() { readTimeout = alt })

	var (
		bon           = []byte{0x1B, 0x40}
		statusAbfrage = []byte{0x10, 0x04, 0x01}
		papierAbfrage = []byte{0x10, 0x04, 0x04}
		beide         = [][]byte{statusAbfrage, papierAbfrage}
	)
	tests := []struct {
		name         string
		vorher       [][]byte // answers to an earlier Bon of the same printer
		antworten    [][]byte
		wantErr      string
		wantAbfragen [][]byte
		wantGedruckt []byte
	}{
		{name: "Papier ok", antworten: [][]byte{{0x12}, {0x12}}, wantAbfragen: beide, wantGedruckt: bon},
		{name: "Papier fast leer druckt mit Warnung", antworten: [][]byte{{0x12}, {0x1E}}, wantAbfragen: beide, wantGedruckt: bon},
		{name: "Papier leer bricht vor dem Senden ab", antworten: [][]byte{{0x12}, {0x72}}, wantErr: "drucker 10.0.0.5: papier leer (status=0x72)", wantAbfragen: beide},
		{name: "offline", antworten: [][]byte{{0x1A}, {0x12}}, wantErr: "drucker 10.0.0.5: offline (status=0x1A)", wantAbfragen: beide},
		{name: "offline ohne Papier nennt das Papier", antworten: [][]byte{{0x1A}, {0x72}}, wantErr: "drucker 10.0.0.5: papier leer (status=0x72)", wantAbfragen: beide},
		{name: "offline ohne Papierantwort", antworten: [][]byte{{0x1A}, nil}, wantErr: "drucker 10.0.0.5: offline (status=0x1A)", wantAbfragen: beide},
		{name: "kennt nur den Offline-Status", antworten: [][]byte{{0x12}, nil}, wantAbfragen: beide, wantGedruckt: bon},
		{name: "antwortet nie", vorher: [][]byte{nil}, antworten: [][]byte{nil}, wantAbfragen: [][]byte{statusAbfrage}, wantGedruckt: bon},
		{name: "verstummt", vorher: [][]byte{{0x12}, {0x12}}, antworten: [][]byte{nil}, wantErr: "drucker 10.0.0.5: antwortet nicht mehr", wantAbfragen: [][]byte{statusAbfrage}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flotte := &druckerflotte{}
			if tt.vorher != nil {
				if _, _, err := spieleDrucker(t, flotte, tt.vorher); err != nil {
					t.Fatalf("erster Bon: %v", err)
				}
			}

			abfragen, gedruckt, err := spieleDrucker(t, flotte, tt.antworten)

			fehler := ""
			if err != nil {
				fehler = err.Error()
			}
			if fehler != tt.wantErr {
				t.Fatalf("Fehler: got %q, want %q", fehler, tt.wantErr)
			}
			if !reflect.DeepEqual(abfragen, tt.wantAbfragen) {
				t.Errorf("Statusabfragen: got % X, want % X", abfragen, tt.wantAbfragen)
			}
			if !bytes.Equal(gedruckt, tt.wantGedruckt) {
				t.Errorf("gedruckt: got % X, want % X", gedruckt, tt.wantGedruckt)
			}
		})
	}
}

// The printer answers the status query only after the Bon arrives. An unread answer turns the
// close into a TCP reset, and the part of the Bon still in flight is lost.
func TestDruckeUeber_SpaeteAntwortSchneidetBonNichtAb(t *testing.T) {
	alt := readTimeout
	readTimeout = 300 * time.Millisecond
	t.Cleanup(func() { readTimeout = alt })

	listener, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()

	bon := bytes.Repeat([]byte{0x41}, 60000)
	type empfang struct {
		daten []byte
		err   error
	}
	ergebnis := make(chan empfang, 1)
	go func() {
		conn, err := listener.AcceptTCP()
		if err != nil {
			ergebnis <- empfang{err: err}
			return
		}
		defer func() { _ = conn.Close() }()
		_ = conn.SetReadBuffer(2304)
		// Three query bytes and the first byte of the Bon: the relay has given up on the answer.
		anfang := make([]byte, 4)
		if _, err := io.ReadFull(conn, anfang); err != nil {
			ergebnis <- empfang{err: err}
			return
		}
		_, _ = conn.Write([]byte{0x12})
		time.Sleep(50 * time.Millisecond) // a relay that does not wait has closed by now
		rest, err := io.ReadAll(conn)
		ergebnis <- empfang{daten: append(anfang[3:], rest...), err: err}
	}()

	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	druckErr := (&druckerflotte{}).druckeUeber(conn, "127.0.0.1", bon)
	_ = conn.Close()

	got := <-ergebnis
	if druckErr != nil || got.err != nil || !bytes.Equal(got.daten, bon) {
		t.Errorf("Relay: %v; Drucker: %d von %d Bytes, Fehler %v", druckErr, len(got.daten), len(bon), got.err)
	}
}
