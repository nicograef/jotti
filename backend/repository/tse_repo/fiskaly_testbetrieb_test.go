//go:build integration

package tse_repo

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nicograef/jotti/backend/domain/tse"
)

// fakeTSS is one TSS of fakeFiskaly.
type fakeTSS struct {
	State        string
	Metadata     map[string]string
	TimeCreation int64
	pin          string
}

// fakeFiskaly follows fiskaly's rules for TSS states: the PUK shows only in CREATED, the PIN is set with
// it, and DISABLED needs an admin login. schreibzugriffe records every changed TSS.
type fakeFiskaly struct {
	t               *testing.T
	tss             map[string]*fakeTSS
	admin           string // TSS with a logged-in admin
	scheitert       string // path suffix answered with 400
	schreibzugriffe map[string]bool
	nachAnlegen     func() // runs after the TSS exists and before the answer
}

func (f *fakeFiskaly) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/api/v2/auth":
		writeJSON(f.t, w, map[string]any{"access_token": "token-1", "access_token_expires_in": 3600})
	case "/api/v2/tss":
		query := r.URL.Query()
		zustaende := []string{query.Get("states[0]"), query.Get("states[1]"), query.Get("states[2]")}
		var daten []map[string]any
		for id, tss := range f.tss {
			if slices.Contains(zustaende, tss.State) {
				daten = append(daten, tss.antwort(id))
			}
		}
		writeJSON(f.t, w, map[string]any{"_env": "TEST", "data": daten})
	default:
		id, rest, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/api/v2/tss/"), "/")
		if f.tss[id] == nil && r.Method != http.MethodPut {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if !f.bearbeite(r, id, rest) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		writeJSON(f.t, w, f.tss[id].antwort(id))
	}
}

const fakePUK = "puk-1"

func (tss *fakeTSS) antwort(id string) map[string]any {
	out := map[string]any{"_id": id, "state": tss.State, "metadata": tss.Metadata, "time_creation": tss.TimeCreation}
	if tss.State == "CREATED" {
		out["admin_puk"] = fakePUK
	}
	return out
}

// bearbeite applies one request to a TSS and reports whether fiskaly would allow it.
func (f *fakeFiskaly) bearbeite(r *http.Request, id, rest string) bool {
	var body struct {
		State       string            `json:"state"`
		Metadata    map[string]string `json:"metadata"`
		AdminPUK    string            `json:"admin_puk"`
		NewAdminPIN string            `json:"new_admin_pin"`
		AdminPIN    string            `json:"admin_pin"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if r.Method == http.MethodGet {
		return true
	}
	f.schreibzugriffe[id] = true
	tss := f.tss[id]
	switch {
	case f.scheitert != "" && strings.Contains(r.URL.Path, f.scheitert):
		return false
	case r.Method == http.MethodPut && rest == "":
		f.tss[id] = &fakeTSS{State: "CREATED", Metadata: body.Metadata}
		if f.nachAnlegen != nil {
			f.nachAnlegen()
			<-r.Context().Done()
		}
	case rest == "admin":
		tss.pin = body.NewAdminPIN
		return body.AdminPUK == fakePUK && tss.State != "CREATED"
	case rest == "admin/auth":
		f.admin = id
		return tss.pin != "" && body.AdminPIN == tss.pin
	case rest == "":
		if body.State != "UNINITIALIZED" && (f.admin != id || tss.State == "CREATED") {
			return false
		}
		tss.State = body.State
	}
	return true
}

func neuesFakeFiskaly(t *testing.T, tss map[string]*fakeTSS) (*fakeFiskaly, *FiskalyTSESetupClient) {
	t.Helper()
	fake := &fakeFiskaly{t: t, tss: tss, schreibzugriffe: map[string]bool{}}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	client, err := NewFiskalyTSESetupClient(server.URL, tse.SetupCredentials{ApiKey: "key", ApiSecret: "secret"}, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	return fake, client
}

func TestDeaktiviereAlteTestTSS(t *testing.T) {
	marke := map[string]string{"jotti": "testlauf"}
	alt := time.Now().Add(-3 * time.Hour).Unix()
	jung := time.Now().Add(-1 * time.Hour).Unix()
	fake, client := neuesFakeFiskaly(t, map[string]*fakeTSS{
		"alt":               {State: "INITIALIZED", Metadata: marke, TimeCreation: alt, pin: "1234567890"},
		"alt-uninitialized": {State: "UNINITIALIZED", Metadata: marke, TimeCreation: alt, pin: "1234567890"},
		"alt-created":       {State: "CREATED", Metadata: marke, TimeCreation: alt},
		"alt-andere-pin":    {State: "INITIALIZED", Metadata: marke, TimeCreation: alt, pin: "999999"},
		"jung":              {State: "INITIALIZED", Metadata: marke, TimeCreation: jung, pin: "1234567890"},
		"fremd":             {State: "INITIALIZED", TimeCreation: alt, pin: "1234567890"},
		"fremde-marke":      {State: "INITIALIZED", Metadata: map[string]string{"jotti": "verein"}, TimeCreation: alt, pin: "1234567890"},
	})

	if err := client.DeaktiviereAlteTestTSS(t.Context(), 2*time.Hour); err != nil {
		t.Fatalf("DeaktiviereAlteTestTSS: %v", err)
	}

	for id, want := range map[string]string{
		"alt": "DISABLED", "alt-uninitialized": "DISABLED", "alt-created": "DISABLED",
		"alt-andere-pin": "INITIALIZED", // only a warning, the rest still goes
		"jung":           "INITIALIZED", "fremd": "INITIALIZED", "fremde-marke": "INITIALIZED",
	} {
		if got := fake.tss[id].State; got != want {
			t.Errorf("TSS %s = %s, want %s", id, got, want)
		}
	}
	for _, id := range []string{"jung", "fremd", "fremde-marke"} {
		if fake.schreibzugriffe[id] {
			t.Errorf("TSS %s wurde angefasst", id)
		}
	}
}

// TestLegeTestTSSAn_ScheitertUndRaeumtAuf guards the five active slots: whichever step fails, no TSS stays active.
func TestLegeTestTSSAn_ScheitertUndRaeumtAuf(t *testing.T) {
	fake, client := neuesFakeFiskaly(t, map[string]*fakeTSS{})
	fake.scheitert = "/client/"

	if _, err := client.LegeTestTSSAn(t.Context(), "tss-1", "kasse-1"); err == nil {
		t.Fatal("erwartet einen Fehler")
	}
	if len(fake.tss) != 1 {
		t.Fatalf("%d TSS angelegt, want 1", len(fake.tss))
	}
	for id, tss := range fake.tss {
		if tss.State != "DISABLED" || tss.Metadata["jotti"] != "testlauf" {
			t.Errorf("TSS %s = %s mit Metadaten %v, want DISABLED mit jotti: testlauf", id, tss.State, tss.Metadata)
		}
	}
}

// A cancel while fiskaly creates the TSS loses the answer, not the TSS.
func TestLegeTestTSSAn_AbbruchBeimAnlegen(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	fake, client := neuesFakeFiskaly(t, map[string]*fakeTSS{})
	fake.nachAnlegen = cancel

	if _, err := client.LegeTestTSSAn(ctx, "tss-1", "kasse-1"); err == nil {
		t.Fatal("erwartet einen Fehler")
	}
	if got := fake.tss["tss-1"].State; got != "DISABLED" {
		t.Errorf("TSS = %s, want DISABLED", got)
	}
}

func TestDeaktiviereTSS_OhnePINNurEigene(t *testing.T) {
	fake, client := neuesFakeFiskaly(t, map[string]*fakeTSS{
		"fremd":    {State: "INITIALIZED", pin: "1234567890"},
		"ohne-pin": {State: "UNINITIALIZED"},
	})
	if err := client.DeaktiviereTSS(t.Context(), "fremd", "", ""); err == nil {
		t.Error("erwartet einen Fehler für eine fremde TSS ohne PIN")
	}
	if fake.schreibzugriffe["fremd"] {
		t.Error("fremde TSS wurde angefasst")
	}
	if err := client.DeaktiviereTSS(t.Context(), "nie-angelegt", "", ""); err != nil {
		t.Errorf("nicht vorhandene TSS: %v, want nil", err)
	}
	if err := client.DeaktiviereTSS(t.Context(), "fremd", "1234567890", ""); err != nil || fake.tss["fremd"].State != "DISABLED" {
		t.Errorf("mit PIN: Fehler %v, Zustand %s, want DISABLED", err, fake.tss["fremd"].State)
	}
	if err := client.DeaktiviereTSS(t.Context(), "ohne-pin", "4711", fakePUK); err != nil || fake.tss["ohne-pin"].State != "DISABLED" {
		t.Errorf("mit PUK vor der ersten PIN: Fehler %v, Zustand %s, want DISABLED", err, fake.tss["ohne-pin"].State)
	}
}
