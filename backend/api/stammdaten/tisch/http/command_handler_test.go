package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nicograef/jotti/backend/api/stammdaten/tisch/application"
	"github.com/nicograef/jotti/backend/db"
	dom "github.com/nicograef/jotti/backend/domain/tisch"
	"github.com/nicograef/jotti/backend/repository/repotest"
)

// newTischRepo holds Tisch 1, active, with an open saldo; Tisch 999 does not exist.
func newTischRepo(err error) *repotest.TischRepo {
	repo := repotest.NewTischRepo([]dom.Tisch{{ID: 1, Name: "Tisch 1", Status: dom.ActiveStatus}}, err)
	repo.SetOffenerSaldo(1, 500)
	return repo
}

// Each row is a request the handler must refuse with 400 and its wire code: a body
// the schema rejects, or a domain error the handler maps.
func TestCommandHandler_Abweisungen(t *testing.T) {
	tests := []struct {
		name     string
		handler  func(*CommandHandler) http.HandlerFunc
		repoErr  error
		body     string
		wantCode string
	}{
		{"erstellen: Name zu kurz", (*CommandHandler).TischErstellenHandler, nil, `{"name":"ab"}`, "validation_error"},
		{"erstellen: Anzahl 0", (*CommandHandler).TischErstellenHandler, nil, `{"name":"Tisch","anzahl":0}`, "validation_error"},
		{"erstellen: Anzahl über 50", (*CommandHandler).TischErstellenHandler, nil, `{"name":"Tisch","anzahl":51}`, "validation_error"},
		{"aktualisieren: ungültige Werte", (*CommandHandler).TischAktualisierenHandler, nil, `{"id":0,"name":"ab"}`, "validation_error"},
		{"aktualisieren: unbekannter Tisch", (*CommandHandler).TischAktualisierenHandler, nil, `{"id":999,"name":"Aktualisierter Tisch"}`, "tisch_not_found"},
		{"aktualisieren: Name vergeben", (*CommandHandler).TischAktualisierenHandler, db.ErrAlreadyExists, `{"id":1,"name":"Bereits vergebener Name"}`, "tisch_already_exists"},
		{"aktivieren: unbekannter Tisch", (*CommandHandler).TischAktivierenHandler, nil, `{"id":999}`, "tisch_not_found"},
		{"deaktivieren: unbekannter Tisch", (*CommandHandler).TischDeaktivierenHandler, nil, `{"id":999}`, "tisch_not_found"},
		{"deaktivieren: Saldo offen", (*CommandHandler).TischDeaktivierenHandler, nil, `{"id":1}`, "tisch_saldo_offen"},
		{"löschen: Saldo offen", (*CommandHandler).TischLoeschenHandler, nil, `{"id":1}`, "tisch_saldo_offen"},
		{"favorit: ungültige Tisch-ID", (*CommandHandler).FavoritHinzufuegenHandler, nil, `{"tischId":0}`, "validation_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			command := application.Command{TischRepo: newTischRepo(tt.repoErr), FavoritRepo: repotest.NewFavoritRepo(nil, nil)}
			handler := tt.handler(&CommandHandler{Command: command})
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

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

// Without anzahl the name stays as entered; with it, even for one Tisch, a number follows.
func TestTischErstellenHandler_Anzahl(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		wantBody string
		wantName string
	}{
		{"ohne Anzahl", `{"name":"Biertisch"}`, `{"ids":[2]}`, "Biertisch"},
		{"Anzahl 1", `{"name":"Biertisch","anzahl":1}`, `{"ids":[2]}`, "Biertisch 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newTischRepo(nil)
			h := &CommandHandler{Command: application.Command{TischRepo: repo}}
			rec := httptest.NewRecorder()

			h.TischErstellenHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body)))

			if rec.Code != http.StatusOK {
				t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tt.wantBody {
				t.Errorf("expected body %s, got %s", tt.wantBody, got)
			}
			created, err := repo.GetTisch(t.Context(), 2)
			if err != nil {
				t.Fatalf("expected the created tisch to be stored: %v", err)
			}
			if created.Name != tt.wantName {
				t.Errorf("expected name %q, got %q", tt.wantName, created.Name)
			}
		})
	}
}
