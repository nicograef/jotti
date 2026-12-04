package http

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nicograef/jotti/backend/api/stammdaten/tisch/application"
	dom "github.com/nicograef/jotti/backend/domain/tisch"
	"github.com/nicograef/jotti/backend/repository/repotest"
)

func TestGetAllTischeHandler_Success(t *testing.T) {
	repo := repotest.NewTischRepo([]dom.Tisch{
		{ID: 1, Name: "Tisch 1", Status: dom.ActiveStatus},
		{ID: 2, Name: "Tisch 2", Status: dom.ActiveStatus},
	}, nil)
	repo.SetOffenerSaldo(1, 9850)
	handler := &QueryHandler{Query: application.Query{TischRepo: repo}}

	req := httptest.NewRequest(http.MethodPost, "/get-all-tische", nil)
	rec := httptest.NewRecorder()

	handler.GetAllTischeHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	// saldoCents muss pro Tisch im JSON serialisiert werden — fängt eine
	// Regression, die das Feld beim DTO-Mapping wieder verliert.
	var body struct {
		Tische []struct {
			ID         int `json:"id"`
			SaldoCents int `json:"saldoCents"`
		} `json:"tische"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	saldi := map[int]int{}
	for _, t := range body.Tische {
		saldi[t.ID] = t.SaldoCents
	}
	if want := map[int]int{1: 9850, 2: 0}; !maps.Equal(saldi, want) {
		t.Errorf("expected saldoCents per tisch %v, got %v", want, saldi)
	}
}
