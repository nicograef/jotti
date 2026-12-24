package application

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nicograef/jotti/backend/domain/tse"
	"github.com/nicograef/jotti/backend/domain/tse/tsetest"
	"github.com/nicograef/jotti/backend/repository/tse_repo"
)

type stubTSERepo struct {
	konfiguration tse.Konfiguration
	identitaet    tse.Kassenidentitaet
}

func (s stubTSERepo) GetKassenidentitaet(context.Context) (tse.Kassenidentitaet, error) {
	return s.identitaet, nil
}

func (s stubTSERepo) GetTSEKonfiguration(context.Context) (tse.Konfiguration, error) {
	return s.konfiguration, nil
}

func konfiguriert() tse.Konfiguration {
	return tse.Konfiguration{
		ApiKey:    "api-key",
		ApiSecret: "api-secret",
		TssID:     "tss-1",
		ClientID:  "client-1",
		UpdatedAt: time.Now(),
	}
}

func testerLiefert(status tse.VerbindungStatus) NewTSEConnectionTester {
	return func(tse.Credentials) (tse.ConnectionTester, error) {
		return tsetest.FakeClient{ConnectionResponse: status}, nil
	}
}

func setupClientLiefert(client tse.SetupClient) NewTSESetupClient {
	return func(tse.SetupCredentials) (tse.SetupClient, error) {
		return client, nil
	}
}

func gueltigeZugangsdaten() tse.SetupCredentials {
	return tse.SetupCredentials{ApiKey: "api-key", ApiSecret: "api-secret"}
}

// A client whose serial_number equals the Kassen-Seriennummer counts as matching.
func TestCheckTSESetup_ErkenntPassendenClient(t *testing.T) {
	seriennummer := uuid.New()
	q := Query{
		TSERepo: stubTSERepo{
			identitaet: tse.Kassenidentitaet{Seriennummer: seriennummer},
		},
		NewTSESetupClient: setupClientLiefert(&tsetest.FakeSetupClient{
			UmgebungResponse: tse.UmgebungTest,
			TSSResponse: []tse.TSSInfo{
				{ID: "tss-1", State: "INITIALIZED"},
				{ID: "tss-2", State: "CREATED"},
			},
			ClientsByTSS: map[string][]tse.ClientInfo{
				"tss-1": {
					{ID: "client-fremd", SerialNumber: "andere-serial", State: "REGISTERED"},
					{ID: "client-passt", SerialNumber: seriennummer.String(), State: "REGISTERED"},
				},
			},
		}),
	}

	befund, err := q.CheckTSESetup(context.Background(), gueltigeZugangsdaten())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if befund.Umgebung != "TEST" {
		t.Errorf("expected TEST environment, got %q", befund.Umgebung)
	}
	if len(befund.VorhandeneTSS) != 2 {
		t.Fatalf("expected two TSS in befund, got %d", len(befund.VorhandeneTSS))
	}
	tss1 := befund.VorhandeneTSS[0]
	if tss1.State != "INITIALIZED" {
		t.Errorf("expected TSS state INITIALIZED, got %q", tss1.State)
	}
	if tss1.PassenderClient == nil || tss1.PassenderClient.ID != "client-passt" {
		t.Errorf("expected matching client client-passt, got %+v", tss1.PassenderClient)
	}
	if befund.VorhandeneTSS[1].PassenderClient != nil {
		t.Errorf("expected no matching client for tss-2, got %+v", befund.VorhandeneTSS[1].PassenderClient)
	}
	if want := (Uebernahme{Moeglich: true, Einsatzbereit: true}); tss1.Uebernahme != want {
		t.Errorf("expected tss-1 Uebernahme %+v, got %+v", want, tss1.Uebernahme)
	}
	if befund.NeuanlageMoeglich {
		t.Error("expected no new setup while an active TSS exists")
	}
}

func TestBewerteUebernahme(t *testing.T) {
	registriert := &ClientBefund{State: tse.ClientRegistered}
	abgemeldet := &ClientBefund{State: tse.ClientDeregistered}
	cases := []struct {
		state     tse.TSSZustand
		passender *ClientBefund
		want      Uebernahme
	}{
		{tse.TSSCreated, nil, Uebernahme{Moeglich: true}},
		{tse.TSSUninitialized, nil, Uebernahme{Moeglich: true, PINErforderlich: true}},
		{tse.TSSInitialized, registriert, Uebernahme{Moeglich: true, Einsatzbereit: true}},
		{tse.TSSInitialized, abgemeldet, Uebernahme{Moeglich: true, PINErforderlich: true}},
		{tse.TSSInitialized, nil, Uebernahme{Moeglich: true, PINErforderlich: true}},
		{tse.TSSDisabled, nil, Uebernahme{}},
		{tse.TSSDefective, registriert, Uebernahme{}},
	}
	for _, tc := range cases {
		if got := bewerteUebernahme(tc.state, tc.passender); got != tc.want {
			t.Errorf("bewerteUebernahme(%s, %+v) = %+v, want %+v", tc.state, tc.passender, got, tc.want)
		}
	}
}

// ErrTSESetupZugangsdaten drives the wizard's readable error message.
func TestCheckTSESetup_FalscheZugangsdaten(t *testing.T) {
	q := Query{
		TSERepo: stubTSERepo{},
		NewTSESetupClient: setupClientLiefert(&tsetest.FakeSetupClient{
			TSSErr: tse.ErrSetupAuthFehlgeschlagen,
		}),
	}

	_, err := q.CheckTSESetup(context.Background(), gueltigeZugangsdaten())
	if !errors.Is(err, ErrTSESetupZugangsdaten) {
		t.Errorf("expected ErrTSESetupZugangsdaten, got %v", err)
	}
}

// An empty account yields an empty, non-nil TSS slice and no error.
func TestCheckTSESetup_LeeresKonto(t *testing.T) {
	q := Query{
		TSERepo: stubTSERepo{identitaet: tse.Kassenidentitaet{Seriennummer: uuid.New()}},
		NewTSESetupClient: setupClientLiefert(&tsetest.FakeSetupClient{
			UmgebungResponse: tse.UmgebungLive,
		}),
	}

	befund, err := q.CheckTSESetup(context.Background(), gueltigeZugangsdaten())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if befund.Umgebung != "LIVE" {
		t.Errorf("expected LIVE environment, got %q", befund.Umgebung)
	}
	if len(befund.VorhandeneTSS) != 0 {
		t.Errorf("expected no TSS for an empty account, got %d", len(befund.VorhandeneTSS))
	}
	if !befund.NeuanlageMoeglich {
		t.Error("expected a new setup to be possible on an empty account")
	}
}

// The fake fails TestConnection on purpose: the status must use the light tester.Umgebung path.
func TestGetTSEStatus_NutztLeichtenUmgebungsPfad(t *testing.T) {
	q := Query{
		TSERepo: stubTSERepo{konfiguration: konfiguriert()},
		NewTSEConnectionTester: func(tse.Credentials) (tse.ConnectionTester, error) {
			return tsetest.FakeClient{
				UmgebungResponse: tse.UmgebungLive,
				ConnectionErr:    errors.New("voller Verbindungstest darf hier nicht laufen"),
			}, nil
		},
	}

	status, err := q.GetTSEStatus(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !status.IstKonfiguriert {
		t.Error("expected IstKonfiguriert to be true")
	}
	if status.Umgebung != "LIVE" {
		t.Errorf("expected LIVE environment, got %q", status.Umgebung)
	}
}

// The environment of a key pair never changes: only the first status request authenticates at fiskaly.
func TestGetTSEStatus_MerktSichDieUmgebung(t *testing.T) {
	anmeldungen := 0
	q := Query{
		TSERepo: stubTSERepo{konfiguration: konfiguriert()},
		NewTSEConnectionTester: func(tse.Credentials) (tse.ConnectionTester, error) {
			anmeldungen++
			return tsetest.FakeClient{UmgebungResponse: tse.UmgebungLive}, nil
		},
		Umgebungen: &UmgebungsCache{},
	}

	for range 2 {
		status, err := q.GetTSEStatus(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if status.Umgebung != "LIVE" {
			t.Errorf("expected LIVE environment, got %q", status.Umgebung)
		}
	}
	if anmeldungen != 1 {
		t.Errorf("expected 1 fiskaly authentication, got %d", anmeldungen)
	}
}

func TestTestTSEVerbindung_SeriennummerAbweichung(t *testing.T) {
	seriennummer := uuid.New()
	q := Query{
		TSERepo: stubTSERepo{
			konfiguration: konfiguriert(),
			identitaet:    tse.Kassenidentitaet{Seriennummer: seriennummer},
		},
		NewTSEConnectionTester: testerLiefert(tse.VerbindungStatus{
			Umgebung:           tse.UmgebungTest,
			TSSState:           "INITIALIZED",
			ClientState:        "REGISTERED",
			ClientSerialNumber: "eine-andere-seriennummer",
		}),
	}

	status, err := q.TestTSEVerbindung(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status.SeriennummerKorrekt {
		t.Error("expected SeriennummerKorrekt to be false for a deviating serial number")
	}
}

func TestTestTSEVerbindung_SeriennummerStimmtUeberein(t *testing.T) {
	seriennummer := uuid.New()
	q := Query{
		TSERepo: stubTSERepo{
			konfiguration: konfiguriert(),
			identitaet:    tse.Kassenidentitaet{Seriennummer: seriennummer},
		},
		NewTSEConnectionTester: testerLiefert(tse.VerbindungStatus{
			Umgebung:           tse.UmgebungTest,
			TSSState:           "INITIALIZED",
			ClientState:        "REGISTERED",
			ClientSerialNumber: seriennummer.String(),
		}),
	}

	status, err := q.TestTSEVerbindung(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !status.SeriennummerKorrekt {
		t.Error("expected SeriennummerKorrekt to be true for a matching serial number")
	}
}

// A hanging fiskaly must not use up the server's write deadline, and the missing answer is asked for again.
func TestGetTSEStatus_WartetNurBisZurFrist(t *testing.T) {
	var haengt atomic.Bool
	haengt.Store(true)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if haengt.Load() {
			// The server notices the closed connection only once the body is read.
			_, _ = io.Copy(io.Discard, r.Body)
			<-r.Context().Done()
			return
		}
		_, _ = io.WriteString(w, `{"access_token":"t","access_token_expires_in":3600,"access_token_claims":{"env":"LIVE"}}`)
	}))
	defer server.Close()

	q := Query{
		TSERepo: stubTSERepo{konfiguration: konfiguriert()},
		NewTSEConnectionTester: func(credentials tse.Credentials) (tse.ConnectionTester, error) {
			return tse_repo.NewFiskalyTSEClient(server.URL, credentials, nil)
		},
		Umgebungen:  &UmgebungsCache{},
		StatusFrist: 50 * time.Millisecond,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	status, err := q.GetTSEStatus(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ctx.Err() != nil {
		t.Fatal("expected an answer within StatusFrist, the request ran into its own deadline")
	}
	if !status.IstKonfiguriert || status.Umgebung != "" {
		t.Errorf("expected a configured TSE without environment, got %+v", status)
	}

	haengt.Store(false)
	q.StatusFrist = 0
	status, err = q.GetTSEStatus(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status.Umgebung != "LIVE" {
		t.Errorf("expected LIVE after fiskaly recovered, got %q", status.Umgebung)
	}
}
