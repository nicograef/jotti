package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nicograef/jotti/backend/api/kasse/tischgeschaeft/application"
	"github.com/nicograef/jotti/backend/api/middleware"
	"github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/backend/domain/kasse"
	dom "github.com/nicograef/jotti/backend/domain/produkt"
	"github.com/nicograef/jotti/backend/domain/steuer"
	"github.com/nicograef/jotti/backend/domain/tisch"
	"github.com/nicograef/jotti/backend/repository/repotest"
)

// newCommand runs the real Command against Kassensitzung 1, open, with Tisch 1 and 2 and the
// Produkte Bratwurst (1/1) and Pommes (2/2).
func newCommand(journal *repotest.KassenjournalRepo) application.Command {
	bratwurst := dom.Variante{ID: 1, Name: "Bratwurst", PreisCents: 350, Status: dom.ActiveStatus}
	pommes := dom.Variante{ID: 2, Name: "Pommes", PreisCents: 300, Status: dom.ActiveStatus}
	produkte := repotest.NewProduktRepo([]dom.Produkt{
		{ID: 1, Name: "Bratwurst", Kategorie: dom.EssenKategorie, Steuersatz: steuer.ErmaessigtSteuersatz, Status: dom.ActiveStatus, Varianten: []dom.Variante{bratwurst}},
		{ID: 2, Name: "Pommes", Kategorie: dom.EssenKategorie, Steuersatz: steuer.ErmaessigtSteuersatz, Status: dom.ActiveStatus, Varianten: []dom.Variante{pommes}},
	}, nil)
	produkte.AddVariante(1, bratwurst)
	produkte.AddVariante(2, pommes)
	return application.Command{
		TischRepo: repotest.NewTischRepo([]tisch.Tisch{
			{ID: 1, Name: "Tisch 1", Status: tisch.ActiveStatus},
			{ID: 2, Name: "Tisch 2", Status: tisch.ActiveStatus},
		}, nil),
		EventRepo:           journal,
		ProduktRepo:         produkte,
		KassensitzungenRepo: repotest.NewKassensitzungenRepo(&kasse.Kassensitzung{ZNr: 1, Status: kasse.KassensitzungOffen, CreatedAt: time.Now().UTC()}, nil),
		DruckstationRepo:    repotest.NewDruckstationRepo(nil, nil, nil),
	}
}

const (
	bestellungBody = `{"bestellungId":"6f9619ff-8b86-d011-b42d-00cf4fc964ff","tischId":1,"positionen":[{"produktId":1,"varianteId":1,"menge":2}],"kommentar":""}`
	positionRef    = `"positionen":[{"positionId":"a87f1b2c-3d4e-5f6a-7b8c-9d0e1f2a3b4c","menge":1}]`
	pfandPosition  = `"positionen":[{"produktId":2,"varianteId":2,"menge":1}]`
	zahlungBody    = `{"zahlungId":"0b6a3f1e-2c4d-4e5f-8a9b-1c2d3e4f5a6b","tischId":1,` + positionRef + `,"kommentar":""}`
	stornoBody     = `{"stornoId":"0b6a3f1e-2c4d-4e5f-8a9b-1c2d3e4f5a6b","tischId":1,` + positionRef + `,"kommentar":"Reklamation"}`
)

// Each row is a request the handler must refuse: a body the schema rejects, or a
// domain error and the status and wire code it maps to, raised by the state it arranges.
func TestCommandHandler_Abweisungen(t *testing.T) {
	aufnehmen := (*CommandHandler).BestellungAufnehmenHandler
	umbuchen := (*CommandHandler).BestellungUmbuchenHandler
	tests := []struct {
		name       string
		handler    func(*CommandHandler) http.HandlerFunc
		writeErr   error
		body       string
		wantStatus int
		wantCode   string
	}{
		{"aufnehmen: Konflikt", aufnehmen, db.ErrConflict, bestellungBody, http.StatusConflict, "conflict"},
		{"aufnehmen: Produkt unbekannt", aufnehmen, nil, strings.Replace(bestellungBody, `"produktId":1,"varianteId":1`, `"produktId":9,"varianteId":9`, 1), http.StatusBadRequest, "produkt_not_found"},
		{"aufnehmen: Bestell-ID keine UUID", aufnehmen, nil, `{"bestellungId":"nicht-eine-uuid","tischId":1,"positionen":[{"produktId":1,"varianteId":1,"menge":1}],"kommentar":""}`, http.StatusBadRequest, "validation_error"},
		{"aufnehmen: Positionskommentar über 100 Zeichen", aufnehmen, nil, `{"bestellungId":"6f9619ff-8b86-d011-b42d-00cf4fc964ff","tischId":1,"positionen":[{"produktId":1,"varianteId":1,"menge":1,"kommentar":"` + strings.Repeat("ä", 101) + `"}],"kommentar":""}`, http.StatusBadRequest, "validation_error"},
		{"aufnehmen: Menge über 999", aufnehmen, nil, `{"bestellungId":"6f9619ff-8b86-d011-b42d-00cf4fc964ff","tischId":1,"positionen":[{"produktId":1,"varianteId":1,"menge":1000}],"kommentar":""}`, http.StatusBadRequest, "validation_error"},
		{"kassieren: ohne Zahlungs-ID", (*CommandHandler).ZahlungKassierenHandler, nil, `{"tischId":1,` + positionRef + `,"kommentar":""}`, http.StatusBadRequest, "validation_error"},
		{"kassieren: Pfand ohne Rückgabe-ID", (*CommandHandler).ZahlungKassierenHandler, nil, `{"zahlungId":"0b6a3f1e-2c4d-4e5f-8a9b-1c2d3e4f5a6b","tischId":1,` + positionRef + `,"kommentar":"","pfand":{` + pfandPosition + `}}`, http.StatusBadRequest, "validation_error"},
		{"stornieren: ohne Storno-ID", (*CommandHandler).StornierungErteilenHandler, nil, `{"tischId":1,` + positionRef + `,"kommentar":"Reklamation"}`, http.StatusBadRequest, "validation_error"},
		{"stornieren: Kommentar zu kurz", (*CommandHandler).StornierungErteilenHandler, nil, `{"stornoId":"0b6a3f1e-2c4d-4e5f-8a9b-1c2d3e4f5a6b","tischId":1,` + positionRef + `,"kommentar":"ab"}`, http.StatusBadRequest, "validation_error"},
		{"stornieren: Kommentar leer", (*CommandHandler).StornierungErteilenHandler, nil, `{"stornoId":"0b6a3f1e-2c4d-4e5f-8a9b-1c2d3e4f5a6b","tischId":1,` + positionRef + `,"kommentar":""}`, http.StatusBadRequest, "validation_error"},
		{"stornieren: ohne Kommentar", (*CommandHandler).StornierungErteilenHandler, nil, `{"stornoId":"0b6a3f1e-2c4d-4e5f-8a9b-1c2d3e4f5a6b","tischId":1,` + positionRef + `}`, http.StatusBadRequest, "validation_error"},
		{"umbuchen: gleicher Tisch", umbuchen, nil, `{"umbuchungId":"0b6a3f1e-2c4d-4e5f-8a9b-1c2d3e4f5a6b","quellTischId":1,"zielTischId":1,` + positionRef + `}`, http.StatusBadRequest, "umbuchung_gleicher_tisch"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req = req.WithContext(context.WithValue(context.WithValue(req.Context(), middleware.UserIDKey, 1), middleware.UserNameKey, "Test User"))
			rec := httptest.NewRecorder()

			tt.handler(&CommandHandler{Command: newCommand(repotest.NewKassenjournalRepoWithWriteErr(nil, tt.writeErr))}).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), `"code":"`+tt.wantCode+`"`) {
				t.Errorf("expected code %s, got %s", tt.wantCode, rec.Body.String())
			}
		})
	}
}

func TestBestellungAufnehmenHandler_ReichtPositionskommentarDurch(t *testing.T) {
	body := `{"bestellungId":"6f9619ff-8b86-d011-b42d-00cf4fc964ff","tischId":1,"positionen":[` +
		`{"produktId":1,"varianteId":1,"menge":1,"kommentar":"ohne Kümmel"},` +
		`{"produktId":2,"varianteId":2,"menge":1}],"kommentar":""}`
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req = req.WithContext(context.WithValue(context.WithValue(req.Context(), middleware.UserIDKey, 1), middleware.UserNameKey, "Test User"))
	rec := httptest.NewRecorder()
	journal := repotest.NewKassenjournalRepo(nil, nil)

	(&CommandHandler{Command: newCommand(journal)}).BestellungAufnehmenHandler().ServeHTTP(rec, req)

	if rec.Code >= http.StatusBadRequest {
		t.Fatalf("expected success, got %d: %s", rec.Code, rec.Body.String())
	}
	events, err := journal.ReadEventsBySubject(context.Background(), kasse.TischSessionSubject(1, 1))
	if err != nil || len(events) != 1 {
		t.Fatalf("expected one Bestellung event, got %d (err %v)", len(events), err)
	}
	if !strings.Contains(string(events[0].Data), `"kommentar":"ohne Kümmel"`) {
		t.Errorf("expected the Positionskommentar in the event, got %s", events[0].Data)
	}
}
