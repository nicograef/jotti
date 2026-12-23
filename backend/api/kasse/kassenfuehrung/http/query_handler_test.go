package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nicograef/jotti/backend/api/kasse/kassenfuehrung/application"
	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/repository/repotest"
)

// newQueryHandler runs the real Query without an active Kassensitzung: a rejected body that still
// reached it would answer 200.
func newQueryHandler() *QueryHandler {
	return &QueryHandler{Query: application.Query{
		KassenjournalRepo:   repotest.NewKassenjournalRepo(nil, nil),
		KassensitzungenRepo: repotest.NewKassensitzungenRepo(nil, nil),
	}}
}

func TestGetAktiveKassensitzungHandler_KeineOffeneSitzung_ReturnsNull(t *testing.T) {
	handler := newQueryHandler()

	req := httptest.NewRequest(http.MethodPost, "/get-aktive-kassensitzung", nil)
	rec := httptest.NewRecorder()

	handler.GetAktiveKassensitzungHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != "null" {
		t.Errorf("expected null, got %s", got)
	}
}

func TestGetKassenstatus(t *testing.T) {
	tests := []struct {
		name string
		ks   *kasse.Kassensitzung
		want string
	}{
		{"offen", &kasse.Kassensitzung{ZNr: 1, Status: kasse.KassensitzungOffen}, `{"status":"offen"}`},
		{"wird abgeschlossen", &kasse.Kassensitzung{ZNr: 1, Status: kasse.KassensitzungWirdAbgeschlossen}, `{"status":"wird_abgeschlossen"}`},
		{"abgeschlossen", &kasse.Kassensitzung{ZNr: 1, Status: kasse.KassensitzungAbgeschlossen}, `{"status":"geschlossen"}`},
		{"keine Kassensitzung", nil, `{"status":"geschlossen"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := &QueryHandler{Query: application.Query{
				KassenjournalRepo:   repotest.NewKassenjournalRepo(nil, nil),
				KassensitzungenRepo: repotest.NewKassensitzungenRepo(tt.ks, nil),
			}}
			rec := httptest.NewRecorder()

			handler.GetKassenstatusHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/get-kassenstatus", nil))

			if rec.Code != http.StatusOK {
				t.Errorf("expected 200, got %d", rec.Code)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tt.want {
				t.Errorf("expected %s, got %s", tt.want, got)
			}
		})
	}
}

func TestGetKassenbestandHandler_InvalidNr(t *testing.T) {
	handler := newQueryHandler()

	body := `{"kassensitzungNr":0}`
	req := httptest.NewRequest(http.MethodPost, "/get-kassenbestand", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.GetKassenbestandHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestGetGeldtransitListeHandler_InvalidNr(t *testing.T) {
	handler := newQueryHandler()

	body := `{"kassensitzungNr":0}`
	req := httptest.NewRequest(http.MethodPost, "/get-geldtransit-liste", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.GetGeldtransitListeHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}
