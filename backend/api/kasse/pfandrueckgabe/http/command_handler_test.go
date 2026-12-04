package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nicograef/jotti/backend/api/kasse/enrichment"
	"github.com/nicograef/jotti/backend/api/kasse/pfandrueckgabe/application"
	"github.com/nicograef/jotti/backend/api/middleware"
	"github.com/nicograef/jotti/backend/domain/kasse"
	dom "github.com/nicograef/jotti/backend/domain/produkt"
	"github.com/nicograef/jotti/backend/domain/steuer"
	"github.com/nicograef/jotti/backend/repository/repotest"
)

const (
	rueckgabeID   = "22222222-2222-4222-8222-222222222222"
	stornierungID = "11111111-1111-4111-8111-111111111111"
)

// newServices runs the real Command and Query over one Kassenjournal: Kassensitzung 1 is open and
// Glaspfand (1/1) is the only Produkt.
func newServices() (application.Command, application.Query, *repotest.KassenjournalRepo) {
	glas := dom.Variante{ID: 1, Name: "Glas", PreisCents: 200, Status: dom.ActiveStatus}
	produkte := repotest.NewProduktRepo([]dom.Produkt{
		{ID: 1, Name: "Glaspfand", Kategorie: dom.SonstigesKategorie, Steuersatz: steuer.RegelSteuersatz, Pfand: true, Status: dom.ActiveStatus, Varianten: []dom.Variante{glas}},
	}, nil)
	produkte.AddVariante(1, glas)
	journal := repotest.NewKassenjournalRepo(nil, nil)
	sitzungen := repotest.NewKassensitzungenRepo(&kasse.Kassensitzung{ZNr: 1, Status: kasse.KassensitzungOffen, CreatedAt: time.Now().UTC()}, nil)
	command := application.Command{EventRepo: journal, ProduktRepo: produkte, KassensitzungenRepo: sitzungen, TischRepo: repotest.NewTischRepo(nil, nil)}
	query := application.Query{EventRepo: journal, KassensitzungenRepo: sitzungen}
	return command, query, journal
}

func requestWithUser(body string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, 1)
	ctx = context.WithValue(ctx, middleware.UserNameKey, "Test User")
	return req.WithContext(ctx)
}

// rueckgabe books Rückgabe rueckgabeID of two Glas at the Direktverkauf.
func rueckgabe(t *testing.T, command application.Command, _ *repotest.KassenjournalRepo) {
	t.Helper()
	if err := command.PfandZurueckgeben(context.Background(), 1, "Test User", rueckgabeID, 0, []enrichment.PositionInput{{ProduktID: 1, VarianteID: 1, Menge: 2}}, ""); err != nil {
		t.Fatalf("arrange Pfandrückgabe: %v", err)
	}
}

// rueckgabeStorniert books Rückgabe rueckgabeID and Stornierung stornierungID of one Glas.
func rueckgabeStorniert(t *testing.T, command application.Command, journal *repotest.KassenjournalRepo) {
	t.Helper()
	rueckgabe(t, command, journal)
	gebucht, _, err := journal.GetPfandrueckgabe(context.Background(), rueckgabeID)
	var data kasse.PfandZurueckgegebenV1Data
	if err != nil || json.Unmarshal(gebucht.Data, &data) != nil {
		t.Fatalf("read arranged Pfandrückgabe: %v", err)
	}
	positionen := []kasse.PositionRef{{PositionID: data.Positionen[0].PositionID, Menge: 1}}
	if err := command.PfandrueckgabeStornieren(context.Background(), 2, "Leitung", stornierungID, rueckgabeID, positionen, "Falsch gezählt"); err != nil {
		t.Fatalf("arrange Stornierung: %v", err)
	}
}

// Each row is a request the handler must refuse: a body the schema rejects, or a domain error and
// the status and wire code it maps to, raised by the state vorher books.
func TestCommandHandler_Abweisungen(t *testing.T) {
	zurueckgeben := (*CommandHandler).PfandZurueckgebenHandler
	stornieren := (*CommandHandler).PfandrueckgabeStornierenHandler
	tests := []struct {
		name       string
		handler    func(*CommandHandler) http.HandlerFunc
		body       string
		wantStatus int
		wantCode   string
		vorher     func(*testing.T, application.Command, *repotest.KassenjournalRepo)
	}{
		{"zurückgeben: Rückgabe-ID mit anderer Menge gebucht", zurueckgeben, `{"rueckgabeId":"22222222-2222-4222-8222-222222222222","tischId":0,"positionen":[{"produktId":1,"varianteId":1,"menge":1}]}`, http.StatusConflict, "pfandrueckgabe_abweichend", rueckgabe},
		{"stornieren: Storno-ID mit anderen Positionen gebucht", stornieren, `{"stornierungId":"11111111-1111-4111-8111-111111111111","rueckgabeId":"22222222-2222-4222-8222-222222222222","positionen":[{"positionId":"33333333-3333-4333-8333-333333333333","menge":1}],"kommentar":"Falsch gezählt"}`, http.StatusConflict, "pfandrueckgabe_abweichend", rueckgabeStorniert},
		{"stornieren: Stornierungs-ID gleich Rückgabe-ID", stornieren, `{"stornierungId":"22222222-2222-4222-8222-222222222222","rueckgabeId":"22222222-2222-4222-8222-222222222222","positionen":[{"positionId":"33333333-3333-4333-8333-333333333333","menge":1}],"kommentar":"Falsch gezählt"}`, http.StatusBadRequest, "validation_error", nil},
		{"stornieren: Kommentar zu kurz", stornieren, `{"stornierungId":"11111111-1111-4111-8111-111111111111","rueckgabeId":"22222222-2222-4222-8222-222222222222","positionen":[{"positionId":"33333333-3333-4333-8333-333333333333","menge":1}],"kommentar":"ab"}`, http.StatusBadRequest, "validation_error", nil},
		{"stornieren: Kommentar leer", stornieren, `{"stornierungId":"11111111-1111-4111-8111-111111111111","rueckgabeId":"22222222-2222-4222-8222-222222222222","positionen":[{"positionId":"33333333-3333-4333-8333-333333333333","menge":1}],"kommentar":""}`, http.StatusBadRequest, "validation_error", nil},
		{"stornieren: ohne Kommentar", stornieren, `{"stornierungId":"11111111-1111-4111-8111-111111111111","rueckgabeId":"22222222-2222-4222-8222-222222222222","positionen":[{"positionId":"33333333-3333-4333-8333-333333333333","menge":1}]}`, http.StatusBadRequest, "validation_error", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			command, _, journal := newServices()
			if tt.vorher != nil {
				tt.vorher(t, command, journal)
			}
			tt.handler(&CommandHandler{Command: command}).ServeHTTP(rec, requestWithUser(tt.body))

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), `"code":"`+tt.wantCode+`"`) {
				t.Errorf("expected code %s, got %s", tt.wantCode, rec.Body.String())
			}
		})
	}
}

// tischId 0 is the Direktverkauf and reaches the application as 0; a missing tischId is a
// validation error. The pointer schema exists because zog counts a required 0 as missing.
func TestPfandHandler_TischID(t *testing.T) {
	// Each serve returns whether the response or the journal holds the Rückgabe at tischId 0.
	zurueckgeben := func(rec *httptest.ResponseRecorder, body string) bool {
		command, _, journal := newServices()
		(&CommandHandler{Command: command}).PfandZurueckgebenHandler().ServeHTTP(rec, requestWithUser(body))
		e, ok, err := journal.GetPfandrueckgabe(context.Background(), rueckgabeID)
		return err == nil && ok && strings.Contains(string(e.Data), `"tischId":0`)
	}
	historie := func(rec *httptest.ResponseRecorder, body string) bool {
		command, query, _ := newServices()
		positionen := []enrichment.PositionInput{{ProduktID: 1, VarianteID: 1, Menge: 2}}
		if err := command.PfandZurueckgeben(context.Background(), 1, "Test User", rueckgabeID, 0, positionen, ""); err != nil {
			t.Fatalf("arrange Pfandrückgabe: %v", err)
		}
		(&QueryHandler{Query: query}).GetPfandrueckgabeHistorieHandler().ServeHTTP(rec, requestWithUser(body))
		return strings.Contains(rec.Body.String(), rueckgabeID)
	}
	const positionen = `"rueckgabeId":"` + rueckgabeID + `","positionen":[{"produktId":1,"varianteId":1,"menge":2}]`
	tests := []struct {
		name       string
		serve      func(*httptest.ResponseRecorder, string) bool
		body       string
		wantStatus int
		wantTisch0 bool
	}{
		{"zurückgeben: Direktverkauf", zurueckgeben, `{` + positionen + `,"tischId":0}`, http.StatusOK, true},
		{"zurückgeben: ohne tischId", zurueckgeben, `{` + positionen + `}`, http.StatusBadRequest, false},
		{"Historie: Direktverkauf", historie, `{"tischId":0}`, http.StatusOK, true},
		{"Historie: ohne tischId", historie, `{}`, http.StatusBadRequest, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			gotTisch0 := tt.serve(rec, tt.body)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if gotTisch0 != tt.wantTisch0 {
				t.Errorf("expected a Rückgabe at tischId 0: %v, got %v", tt.wantTisch0, gotTisch0)
			}
			if tt.wantStatus == http.StatusBadRequest && !strings.Contains(rec.Body.String(), `"code":"validation_error"`) {
				t.Errorf("expected validation_error, got %s", rec.Body.String())
			}
		})
	}
}
