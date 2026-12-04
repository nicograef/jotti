package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/nicograef/jotti/backend/api/kasse/enrichment"
	"github.com/nicograef/jotti/backend/api/kasse/tischgeschaeft/application"
	"github.com/nicograef/jotti/backend/api/middleware"
	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/domain/tisch"
	"github.com/nicograef/jotti/backend/repository/repotest"
)

// newQuery runs the real Query over Tisch 1, a Favorit of user 7. bestellen has user 7 order one
// Bratwurst through the real Command and projects the Tisch session like the repository does.
func newQuery(t *testing.T, bestellen bool) application.Query {
	t.Helper()
	ctx := context.Background()
	journal := repotest.NewKassenjournalRepo(nil, nil)
	journal.SetTischName(1, "Tisch 1")
	if bestellen {
		positionen := []enrichment.PositionInput{{ProduktID: 1, VarianteID: 1, Menge: 2}}
		if err := newCommand(journal).BestellungAufnehmen(ctx, 7, "Test User", "6f9619ff-8b86-d011-b42d-00cf4fc964ff", 1, positionen, ""); err != nil {
			t.Fatalf("arrange Bestellung: %v", err)
		}
		subject := kasse.TischSessionSubject(1, 1)
		events, err := journal.ReadEventsBySubject(ctx, subject)
		if err != nil {
			t.Fatalf("read Bestellung: %v", err)
		}
		session := kasse.TischSession{Subject: subject, TischID: 1, KassensitzungNr: 1}
		for _, evt := range events {
			if session, err = kasse.ApplyEvent(session, evt); err != nil {
				t.Fatalf("project Bestellung: %v", err)
			}
		}
		journal.SetTischSession(subject, session)
	}
	return application.Query{
		TischRepo:           repotest.NewTischRepo([]tisch.Tisch{{ID: 1, Name: "Tisch 1", Status: tisch.ActiveStatus}}, nil),
		EventRepo:           journal,
		FavoritRepo:         repotest.NewFavoritRepo(map[int][]int{7: {1}}, nil),
		KassensitzungenRepo: repotest.NewKassensitzungenRepo(&kasse.Kassensitzung{ZNr: 1, Status: kasse.KassensitzungOffen, CreatedAt: time.Now().UTC()}, nil),
	}
}

func TestToStornierungExposesBarRueckgabe(t *testing.T) {
	t.Parallel()

	warenruecknahme := toStornierung(kasse.Stornierung{BarRueckgabe: true})
	if !warenruecknahme.BarRueckgabe {
		t.Error("expected barRueckgabe true to be exposed for Warenrücknahme")
	}

	korrektur := toStornierung(kasse.Stornierung{BarRueckgabe: false})
	if korrektur.BarRueckgabe {
		t.Error("expected barRueckgabe false for geldneutrale Korrektur")
	}

	raw, err := json.Marshal(warenruecknahme)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if !bytes.Contains(raw, []byte(`"barRueckgabe":true`)) {
		t.Errorf("expected barRueckgabe field in JSON, got %s", raw)
	}
}

func TestPositionResponsesIncludeSteuersatz(t *testing.T) {
	t.Parallel()

	handler := &QueryHandler{Query: newQuery(t, true)}

	t.Run("get-tisch-state", func(t *testing.T) {
		body := []byte(`{"tischId":1}`)
		req := httptest.NewRequest(http.MethodPost, "/get-tisch-state", bytes.NewReader(body))
		req = req.WithContext(context.WithValue(req.Context(), middleware.UserIDKey, 7))
		rec := httptest.NewRecorder()

		handler.GetTischStateHandler().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}

		var resp tischState
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("expected valid response body, got %v", err)
		}

		if len(resp.UnbezahltePositionen) == 0 {
			t.Fatal("expected unbezahltePositionen to contain at least one position")
		}
		if resp.UnbezahltePositionen[0].Steuersatz == "" {
			t.Error("expected steuersatz in unbezahltePositionen[0] to be present")
		}
	})

	t.Run("get-tisch-historie", func(t *testing.T) {
		body := []byte(`{"tischId":1}`)
		req := httptest.NewRequest(http.MethodPost, "/get-tisch-historie", bytes.NewReader(body))
		rec := httptest.NewRecorder()

		handler.GetTischHistorieHandler().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}

		var resp struct {
			Historie []struct {
				Positionen []position `json:"positionen"`
			} `json:"historie"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("expected valid response body, got %v", err)
		}

		if len(resp.Historie) == 0 || len(resp.Historie[0].Positionen) == 0 {
			t.Fatal("expected historie entry with at least one position")
		}
		if resp.Historie[0].Positionen[0].Steuersatz == "" {
			t.Error("expected steuersatz in historie[0].positionen[0] to be present")
		}
	})

	t.Run("get-meine-tische-state", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/get-meine-tische-state", nil)
		req = req.WithContext(context.WithValue(req.Context(), middleware.UserIDKey, 7))
		rec := httptest.NewRecorder()

		handler.GetMeineTischeStateHandler().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}

		var resp getMeineTischeStateResponse
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("expected valid response body, got %v", err)
		}

		if len(resp.Tische) == 0 || len(resp.Tische[0].UnbezahltePositionen) == 0 {
			t.Fatal("expected at least one tisch with unbezahltePositionen")
		}
		if resp.Tische[0].UnbezahltePositionen[0].Steuersatz == "" {
			t.Error("expected steuersatz in tische[0].unbezahltePositionen[0] to be present")
		}
	})
}

func TestGetTischStateHandler_Fehler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCode   string
	}{
		{name: "unbekannter Tisch", body: `{"tischId":99}`, wantStatus: http.StatusBadRequest, wantCode: "tisch_not_found"},
		{name: "tischId 0", body: `{"tischId":0}`, wantStatus: http.StatusBadRequest, wantCode: "validation_error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handler := &QueryHandler{Query: newQuery(t, false)}
			req := httptest.NewRequest(http.MethodPost, "/get-tisch-state", bytes.NewReader([]byte(tt.body)))
			req = req.WithContext(context.WithValue(req.Context(), middleware.UserIDKey, 7))
			rec := httptest.NewRecorder()

			handler.GetTischStateHandler().ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			var resp struct {
				Code string `json:"code"`
			}
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
				t.Fatalf("expected valid response body, got %v", err)
			}
			if resp.Code != tt.wantCode {
				t.Errorf("code = %q, want %q", resp.Code, tt.wantCode)
			}
		})
	}
}

func TestBestellungResponseTraegtPositionskommentar(t *testing.T) {
	t.Parallel()

	b := toBestellung(kasse.HistorieEintrag{Art: kasse.HistorieEintragBestellung, Bestellung: &kasse.Bestellung{
		Positionen: []kasse.Position{
			{PositionID: "123e4567-e89b-42d3-a456-426614174000", ProduktName: "Zwiebelkuchen", Kommentar: "ohne Kümmel"},
			{PositionID: "123e4567-e89b-42d3-a456-426614174001", ProduktName: "Bier"},
		},
	}})

	raw, err := json.Marshal(b.Positionen)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var positionen []map[string]any
	if err := json.Unmarshal(raw, &positionen); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got := positionen[0]["kommentar"]; got != "ohne Kümmel" {
		t.Errorf("positionen[0].kommentar = %v, want %q", got, "ohne Kümmel")
	}
	if got, ok := positionen[1]["kommentar"]; !ok || got != "" {
		t.Errorf("positionen[1].kommentar = %v (present %v), want empty string", got, ok)
	}
	if got := positionen[0]["produktName"]; got != "Zwiebelkuchen" {
		t.Errorf("positionen[0].produktName = %v, want Zwiebelkuchen", got)
	}
}
