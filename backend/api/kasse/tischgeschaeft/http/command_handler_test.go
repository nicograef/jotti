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
	"github.com/nicograef/jotti/backend/domain/event"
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

// bucht writes evt into the journal as the first event of its stream.
func bucht(t *testing.T, journal *repotest.KassenjournalRepo, evt event.Event, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("arrange event: %v", err)
	}
	evt.Version = 1
	journal.AddEvent(evt)
}

// pommes is one Pommes as Tisch 1 booked it, under a PositionID that positionRef does not name.
var pommes = kasse.Position{PositionID: "11111111-1111-4111-8111-111111111111", VarianteID: 2, ProduktName: "Pommes", VarianteName: "Pommes",
	Kategorie: string(dom.EssenKategorie), Steuersatz: string(steuer.ErmaessigtSteuersatz), EinzelpreisCents: 300, Menge: 1}

// zahlungGebucht books Zahlung 0b6a… of one Pommes at Tisch 1.
func zahlungGebucht(t *testing.T, journal *repotest.KassenjournalRepo) {
	t.Helper()
	evt, err := kasse.NewZahlungKassiertEvent(kasse.TischSessionSubject(1, 1), "0b6a3f1e-2c4d-4e5f-8a9b-1c2d3e4f5a6b", 1, "Test User", []kasse.Position{pommes}, 300, "")
	bucht(t, journal, evt, err)
}

// rueckgabeGebucht books a pure Rückgabe 2222… of two Pommes at Tisch 1.
func rueckgabeGebucht(t *testing.T, journal *repotest.KassenjournalRepo) {
	t.Helper()
	zwei := pommes
	zwei.Menge = 2
	evt, err := kasse.NewPfandZurueckgegebenEvent(kasse.PfandrueckgabeSubject(1, "22222222-2222-4222-8222-222222222222"), "22222222-2222-4222-8222-222222222222", 1, 1, "Test User", []kasse.Position{zwei}, "")
	bucht(t, journal, evt, err)
}

// Each row is a request the handler must refuse: a body the schema rejects, or a domain error and
// the status and wire code it maps to, raised by the state it arranges or vorher books.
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
		vorher     func(*testing.T, *repotest.KassenjournalRepo)
	}{
		{"aufnehmen: Konflikt", aufnehmen, db.ErrConflict, bestellungBody, http.StatusConflict, "conflict", nil},
		{"aufnehmen: Produkt unbekannt", aufnehmen, nil, strings.Replace(bestellungBody, `"produktId":1,"varianteId":1`, `"produktId":9,"varianteId":9`, 1), http.StatusBadRequest, "produkt_not_found", nil},
		{"aufnehmen: Bestell-ID keine UUID", aufnehmen, nil, `{"bestellungId":"nicht-eine-uuid","tischId":1,"positionen":[{"produktId":1,"varianteId":1,"menge":1}],"kommentar":""}`, http.StatusBadRequest, "validation_error", nil},
		{"aufnehmen: Positionskommentar über 100 Zeichen", aufnehmen, nil, `{"bestellungId":"6f9619ff-8b86-d011-b42d-00cf4fc964ff","tischId":1,"positionen":[{"produktId":1,"varianteId":1,"menge":1,"kommentar":"` + strings.Repeat("ä", 101) + `"}],"kommentar":""}`, http.StatusBadRequest, "validation_error", nil},
		{"aufnehmen: Menge über 999", aufnehmen, nil, `{"bestellungId":"6f9619ff-8b86-d011-b42d-00cf4fc964ff","tischId":1,"positionen":[{"produktId":1,"varianteId":1,"menge":1000}],"kommentar":""}`, http.StatusBadRequest, "validation_error", nil},
		{"kassieren: ohne Zahlungs-ID", (*CommandHandler).ZahlungKassierenHandler, nil, `{"tischId":1,` + positionRef + `,"kommentar":""}`, http.StatusBadRequest, "validation_error", nil},
		{"kassieren: Pfand ohne Rückgabe-ID", (*CommandHandler).ZahlungKassierenHandler, nil, `{"zahlungId":"0b6a3f1e-2c4d-4e5f-8a9b-1c2d3e4f5a6b","tischId":1,` + positionRef + `,"kommentar":"","pfand":{` + pfandPosition + `}}`, http.StatusBadRequest, "validation_error", nil},
		{"kassieren: Zahlungs-ID mit anderen Positionen gebucht", (*CommandHandler).ZahlungKassierenHandler, nil, zahlungBody, http.StatusConflict, "vorgang_abweichend", zahlungGebucht},
		{"kassieren: Rückgabe-ID mit anderer Menge gebucht", (*CommandHandler).ZahlungKassierenHandler, nil, `{"zahlungId":"0b6a3f1e-2c4d-4e5f-8a9b-1c2d3e4f5a6b","tischId":1,` + positionRef + `,"kommentar":"","pfand":{"rueckgabeId":"22222222-2222-4222-8222-222222222222",` + pfandPosition + `}}`, http.StatusConflict, "pfandrueckgabe_abweichend", rueckgabeGebucht},
		{"stornieren: ohne Storno-ID", (*CommandHandler).StornierungErteilenHandler, nil, `{"tischId":1,` + positionRef + `,"kommentar":"Reklamation"}`, http.StatusBadRequest, "validation_error", nil},
		{"stornieren: Kommentar zu kurz", (*CommandHandler).StornierungErteilenHandler, nil, `{"stornoId":"0b6a3f1e-2c4d-4e5f-8a9b-1c2d3e4f5a6b","tischId":1,` + positionRef + `,"kommentar":"ab"}`, http.StatusBadRequest, "validation_error", nil},
		{"stornieren: Kommentar leer", (*CommandHandler).StornierungErteilenHandler, nil, `{"stornoId":"0b6a3f1e-2c4d-4e5f-8a9b-1c2d3e4f5a6b","tischId":1,` + positionRef + `,"kommentar":""}`, http.StatusBadRequest, "validation_error", nil},
		{"stornieren: ohne Kommentar", (*CommandHandler).StornierungErteilenHandler, nil, `{"stornoId":"0b6a3f1e-2c4d-4e5f-8a9b-1c2d3e4f5a6b","tischId":1,` + positionRef + `}`, http.StatusBadRequest, "validation_error", nil},
		{"umbuchen: gleicher Tisch", umbuchen, nil, `{"umbuchungId":"0b6a3f1e-2c4d-4e5f-8a9b-1c2d3e4f5a6b","quellTischId":1,"zielTischId":1,` + positionRef + `}`, http.StatusBadRequest, "umbuchung_gleicher_tisch", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req = req.WithContext(context.WithValue(context.WithValue(req.Context(), middleware.UserIDKey, 1), middleware.UserNameKey, "Test User"))
			rec := httptest.NewRecorder()
			journal := repotest.NewKassenjournalRepoWithWriteErr(nil, tt.writeErr)
			if tt.vorher != nil {
				tt.vorher(t, journal)
			}

			tt.handler(&CommandHandler{Command: newCommand(journal)}).ServeHTTP(rec, req)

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
