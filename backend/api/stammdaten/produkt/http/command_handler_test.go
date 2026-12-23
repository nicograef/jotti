package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/nicograef/jotti/backend/api/stammdaten/produkt/application"
	"github.com/nicograef/jotti/backend/db"
	dom "github.com/nicograef/jotti/backend/domain/produkt"
	"github.com/nicograef/jotti/backend/domain/steuer"
	"github.com/nicograef/jotti/backend/repository/repotest"
)

// newProduktRepo holds Bier (1) with a 0,5 l Variante and Glaspfand (2) with its Glas Variante (7).
func newProduktRepo() *repotest.ProduktRepo {
	bierVariante := dom.Variante{ID: 10, Name: "0,5 l", PreisCents: 400, Status: dom.ActiveStatus}
	glas := dom.Variante{ID: 7, Name: "Glas", PreisCents: 200, Status: dom.ActiveStatus}
	bier := dom.Produkt{ID: 1, Name: "Bier", Kategorie: dom.GetraenkKategorie, Steuersatz: steuer.RegelSteuersatz, Status: dom.ActiveStatus, Varianten: []dom.Variante{bierVariante}}
	glasPfand := dom.Produkt{ID: 2, Name: "Glaspfand", Kategorie: dom.SonstigesKategorie, Steuersatz: steuer.RegelSteuersatz, Pfand: true, Status: dom.ActiveStatus, Varianten: []dom.Variante{glas}}
	repo := repotest.NewProduktRepo([]dom.Produkt{bier, glasPfand}, nil)
	repo.AddVariante(bier.ID, bierVariante)
	repo.AddVariante(glasPfand.ID, glas)
	return repo
}

// Each row is a request the handler must refuse with 400 and its wire code: a body
// the schema rejects, or a domain error the handler maps.
func TestCommandHandler_Abweisungen(t *testing.T) {
	repo := newProduktRepo()
	repo.SetUpdateProduktError(db.ErrAlreadyExists)
	h := &CommandHandler{Command: application.Command{ProduktRepo: repo}}
	tests := []struct {
		name     string
		handler  http.HandlerFunc
		body     string
		wantCode string
	}{
		{"update-produkt: Name vergeben", h.UpdateProduktHandler(), `{"id":1,"name":"French Fries","kategorie":"essen","steuersatz":"ermaessigt"}`, "produkt_already_exists"},
		{"create-produkt: erste Variante ohne Preis", h.CreateProduktHandler(), `{"name":"Eistee","kategorie":"getraenk","steuersatz":"regel","variante":{"name":"Normal","preisCents":0}}`, "validation_error"},
		{"create-variante: ungültige Werte", h.CreateVarianteHandler(), `{"produktId":0,"name":"ab","preisCents":-1}`, "validation_error"},
		{"update-variante: ungültige Werte", h.UpdateVarianteHandler(), `{"id":0,"name":"ab","preisCents":-1}`, "validation_error"},
		{"verschiebe-produkt: unbekannte Richtung", h.VerschiebeProduktHandler(), `{"id":1,"richtung":"links"}`, "validation_error"},
		{"verschiebe-variante: unbekannte Richtung", h.VerschiebeVarianteHandler(), `{"id":1,"richtung":"links"}`, "validation_error"},
		{"sortiere-varianten: ungültige Produkt-ID", h.SortiereVariantenHandler(), `{"produktId":0}`, "validation_error"},
		{"deactivate-varianten: ungültige Produkt-ID", h.DeactivateAlleVariantenHandler(), `{"produktId":0}`, "validation_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			tt.handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400, got %d", rec.Code)
			}
			var body struct {
				Code string `json:"code"`
			}
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("failed to decode error body: %v", err)
			}
			if body.Code != tt.wantCode {
				t.Errorf("expected code %s, got %s", tt.wantCode, body.Code)
			}
		})
	}
}

func TestCreateProduktHandler_ErsteVariante(t *testing.T) {
	tests := []struct {
		name      string
		variante  string
		wantPreis []int
	}{
		{"ohne Feld", ``, []int{}},
		{"mit Variante", `,"variante":{"name":"Normal","preisCents":280}`, []int{280}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := repotest.NewProduktRepo(nil, nil)
			h := &CommandHandler{Command: application.Command{ProduktRepo: repo}}
			rec := httptest.NewRecorder()
			body := `{"name":"Eistee","kategorie":"getraenk","steuersatz":"regel","pfand":false` + tt.variante + `}`

			h.CreateProduktHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))

			if rec.Code != http.StatusOK {
				t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
			}
			created, err := repo.GetProdukt(context.Background(), 1)
			if err != nil {
				t.Fatalf("expected the created produkt to be stored: %v", err)
			}
			preise := make([]int, 0, len(created.Varianten))
			for _, v := range created.Varianten {
				preise = append(preise, v.PreisCents)
			}
			if !slices.Equal(preise, tt.wantPreis) {
				t.Errorf("expected Varianten with prices %v, got %v", tt.wantPreis, preise)
			}
		})
	}
}

// pfandVarianteId is optional: missing and null mean no Pfand, 0 is no ID.
func TestCommandHandler_PfandVarianteId(t *testing.T) {
	sieben := 7
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantPfand  *int
	}{
		{"ohne Feld", `{"produktId":1,"name":"0,5 l","preisCents":400}`, http.StatusOK, nil},
		{"null", `{"produktId":1,"name":"0,5 l","preisCents":400,"pfandVarianteId":null}`, http.StatusOK, nil},
		{"gesetzt", `{"produktId":1,"name":"0,5 l","preisCents":400,"pfandVarianteId":7}`, http.StatusOK, &sieben},
		{"null-ID", `{"produktId":1,"name":"0,5 l","preisCents":400,"pfandVarianteId":0}`, http.StatusBadRequest, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newProduktRepo()
			h := &CommandHandler{Command: application.Command{ProduktRepo: repo}}
			rec := httptest.NewRecorder()

			h.CreateVarianteHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body)))

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if tt.wantStatus != http.StatusOK {
				return
			}
			var created struct {
				ID int `json:"id"`
			}
			if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
				t.Fatalf("failed to decode response body: %v", err)
			}
			v, err := repo.GetVariante(context.Background(), created.ID)
			if err != nil {
				t.Fatalf("expected the created variante to be stored: %v", err)
			}
			if (v.PfandVarianteID == nil) != (tt.wantPfand == nil) || (v.PfandVarianteID != nil && *v.PfandVarianteID != *tt.wantPfand) {
				t.Errorf("expected pfandVarianteID %v, got %v", tt.wantPfand, v.PfandVarianteID)
			}
		})
	}
}
