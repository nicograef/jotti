package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nicograef/jotti/backend/api/stammdaten/betreiber/application"
	"github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/backend/repository/repotest"
)

// Der Handler prüft die amtlichen Maximallängen aus domain/betreiber: Ein zu
// langer Vereinsname ist eine ungültige Eingabe und damit 400, kein Serverfehler.
func TestUpdateBetreiberHandler_ZuLangerVereinsname(t *testing.T) {
	repo := repotest.NewBetreiberRepo(nil, nil)
	handler := &CommandHandler{Command: application.Command{BetreiberRepo: repo}}
	body := `{"vereinsname":"` + strings.Repeat("a", 61) + `","strasse":"Musterstraße 1","plz":"12345","ort":"Musterstadt","steuernummer":null,"ustId":null}`
	req := httptest.NewRequest(http.MethodPost, "/update-betreiber", strings.NewReader(body))
	rec := httptest.NewRecorder()

	handler.UpdateBetreiberHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
	if _, err := repo.GetBetreiber(context.Background()); !errors.Is(err, db.ErrNotFound) {
		t.Errorf("expected no Betreiber stored, got err %v", err)
	}
}
