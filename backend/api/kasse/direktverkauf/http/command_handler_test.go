package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nicograef/jotti/backend/api/kasse/direktverkauf/application"
	"github.com/nicograef/jotti/backend/api/kasse/enrichment"
	"github.com/nicograef/jotti/backend/api/middleware"
	"github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/backend/domain/kasse"
	dom "github.com/nicograef/jotti/backend/domain/produkt"
	"github.com/nicograef/jotti/backend/domain/steuer"
	"github.com/nicograef/jotti/backend/repository/repotest"
)

// newCommand runs the real Command over Bratwurst (1/1), Pommes (2/2) and Glaspfand (3/3); offen opens
// Kassensitzung 1.
func newCommand(offen bool, journal *repotest.KassenjournalRepo) application.Command {
	bratwurst := dom.Variante{ID: 1, Name: "Bratwurst", PreisCents: 350, Status: dom.ActiveStatus}
	pommes := dom.Variante{ID: 2, Name: "Pommes", PreisCents: 300, Status: dom.ActiveStatus}
	glas := dom.Variante{ID: 3, Name: "Glas", PreisCents: 200, Status: dom.ActiveStatus}
	produkte := repotest.NewProduktRepo([]dom.Produkt{
		{ID: 1, Name: "Bratwurst", Kategorie: dom.EssenKategorie, Steuersatz: steuer.ErmaessigtSteuersatz, Status: dom.ActiveStatus, Varianten: []dom.Variante{bratwurst}},
		{ID: 2, Name: "Pommes", Kategorie: dom.EssenKategorie, Steuersatz: steuer.ErmaessigtSteuersatz, Status: dom.ActiveStatus, Varianten: []dom.Variante{pommes}},
		{ID: 3, Name: "Glaspfand", Kategorie: dom.SonstigesKategorie, Steuersatz: steuer.RegelSteuersatz, Pfand: true, Status: dom.ActiveStatus, Varianten: []dom.Variante{glas}},
	}, nil)
	produkte.AddVariante(1, bratwurst)
	produkte.AddVariante(2, pommes)
	produkte.AddVariante(3, glas)
	var aktive *kasse.Kassensitzung
	if offen {
		aktive = &kasse.Kassensitzung{ZNr: 1, Status: kasse.KassensitzungOffen, CreatedAt: time.Now().UTC()}
	}
	return application.Command{
		EventRepo:           journal,
		ProduktRepo:         produkte,
		KassensitzungenRepo: repotest.NewKassensitzungenRepo(aktive, nil),
		DruckstationRepo:    repotest.NewDruckstationRepo(nil, nil, nil),
	}
}

func requestWithUser(body string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, 1)
	ctx = context.WithValue(ctx, middleware.UserNameKey, "Test User")
	return req.WithContext(ctx)
}

const (
	verkaufID      = "6f9619ff-8b86-d011-b42d-00cf4fc964ff"
	stornierungID  = "0b6a3f1e-2c4d-4e5f-8a9b-1c2d3e4f5a6b"
	validBody      = `{"verkaufId":"6f9619ff-8b86-d011-b42d-00cf4fc964ff","positionen":[{"produktId":1,"varianteId":1,"menge":2}],"kommentar":""}`
	validStornoBod = `{"stornierungId":"0b6a3f1e-2c4d-4e5f-8a9b-1c2d3e4f5a6b","verkaufId":"6f9619ff-8b86-d011-b42d-00cf4fc964ff","positionen":[{"positionId":"6f9619ff-8b86-d011-b42d-00cf4fc964ff","menge":1}],"kommentar":"Rueckgabe"}`
)

// verkauf books Verkauf verkaufID of two Bratwurst, with a Rückgabe of one Glas when mitPfand.
func verkauf(mitPfand bool) func(*testing.T, application.Command, *repotest.KassenjournalRepo) {
	return func(t *testing.T, command application.Command, _ *repotest.KassenjournalRepo) {
		t.Helper()
		var pfand *enrichment.PfandEingabe
		if mitPfand {
			pfand = &enrichment.PfandEingabe{RueckgabeID: "22222222-2222-4222-8222-222222222222", Positionen: []enrichment.PositionInput{{ProduktID: 3, VarianteID: 3, Menge: 1}}}
		}
		if err := command.DirektverkaufTaetigen(context.Background(), 1, "Test User", verkaufID, []enrichment.PositionInput{{ProduktID: 1, VarianteID: 1, Menge: 2}}, "", pfand); err != nil {
			t.Fatalf("arrange Direktverkauf: %v", err)
		}
	}
}

// verkaufStorniert books Verkauf verkaufID and Stornierung stornierungID of both its Bratwurst.
func verkaufStorniert(t *testing.T, command application.Command, journal *repotest.KassenjournalRepo) {
	t.Helper()
	verkauf(false)(t, command, journal)
	gebucht, _, err := journal.GetDirektverkauf(context.Background(), verkaufID)
	var data kasse.DirektverkaufGetaetigtV1Data
	if err != nil || json.Unmarshal(gebucht.Data, &data) != nil {
		t.Fatalf("read arranged Direktverkauf: %v", err)
	}
	positionen := []kasse.PositionRef{{PositionID: data.Positionen[0].PositionID, Menge: 2}}
	if err := command.DirektverkaufStornieren(context.Background(), 2, "Leitung", stornierungID, verkaufID, positionen, "Rueckgabe"); err != nil {
		t.Fatalf("arrange Stornierung: %v", err)
	}
}

// Each row is a request the handler must refuse: a body the schema rejects, or a domain error and
// the status and wire code it maps to, raised by the state it arranges or vorher books.
func TestCommandHandler_Abweisungen(t *testing.T) {
	taetigen := (*CommandHandler).DirektverkaufTaetigenHandler
	stornieren := (*CommandHandler).DirektverkaufStornierenHandler
	tests := []struct {
		name       string
		handler    func(*CommandHandler) http.HandlerFunc
		offen      bool
		writeErr   error
		body       string
		wantStatus int
		wantCode   string
		vorher     func(*testing.T, application.Command, *repotest.KassenjournalRepo)
	}{
		{"tätigen: Kasse nicht geöffnet", taetigen, false, nil, validBody, http.StatusConflict, "kasse_nicht_geoeffnet", nil},
		{"tätigen: Konflikt", taetigen, true, db.ErrConflict, validBody, http.StatusConflict, "conflict", nil},
		{"tätigen: Produkt unbekannt", taetigen, true, nil, strings.Replace(validBody, `"produktId":1,"varianteId":1`, `"produktId":9,"varianteId":9`, 1), http.StatusBadRequest, "produkt_not_found", nil},
		{"tätigen: ohne Verkaufs-ID und Positionen", taetigen, true, nil, `{"positionen":[],"kommentar":""}`, http.StatusBadRequest, "validation_error", nil},
		{"tätigen: Verkaufs-ID keine UUID", taetigen, true, nil, `{"verkaufId":"nicht-eine-uuid","positionen":[{"produktId":1,"varianteId":1,"menge":1}],"kommentar":""}`, http.StatusBadRequest, "validation_error", nil},
		{"tätigen: Menge über 999", taetigen, true, nil, `{"verkaufId":"6f9619ff-8b86-d011-b42d-00cf4fc964ff","positionen":[{"produktId":1,"varianteId":1,"menge":1000}],"kommentar":""}`, http.StatusBadRequest, "validation_error", nil},
		{"tätigen: Pfand ohne Rückgabe-ID", taetigen, true, nil, `{"verkaufId":"6f9619ff-8b86-d011-b42d-00cf4fc964ff","positionen":[{"produktId":1,"varianteId":1,"menge":2}],"kommentar":"","pfand":{"positionen":[{"produktId":2,"varianteId":2,"menge":1}]}}`, http.StatusBadRequest, "validation_error", nil},
		{"tätigen: Rückgabe-ID gleich Verkaufs-ID", taetigen, true, nil, `{"verkaufId":"6f9619ff-8b86-d011-b42d-00cf4fc964ff","positionen":[{"produktId":1,"varianteId":1,"menge":2}],"kommentar":"","pfand":{"rueckgabeId":"6f9619ff-8b86-d011-b42d-00cf4fc964ff","positionen":[{"produktId":2,"varianteId":2,"menge":1}]}}`, http.StatusBadRequest, "validation_error", nil},
		{"tätigen: Positionskommentar über 100 Zeichen", taetigen, true, nil, `{"verkaufId":"6f9619ff-8b86-d011-b42d-00cf4fc964ff","positionen":[{"produktId":1,"varianteId":1,"menge":1,"kommentar":"` + strings.Repeat("ä", 101) + `"}],"kommentar":""}`, http.StatusBadRequest, "validation_error", nil},
		{"tätigen: Verkaufs-ID mit Pfand gebucht", taetigen, true, nil, validBody, http.StatusConflict, "pfandrueckgabe_abweichend", verkauf(true)},
		{"stornieren: Verkauf unbekannt", stornieren, true, nil, validStornoBod, http.StatusBadRequest, "verkauf_not_found", nil},
		{"stornieren: ohne Storno-ID", stornieren, true, nil, `{"verkaufId":"6f9619ff-8b86-d011-b42d-00cf4fc964ff","positionen":[{"positionId":"6f9619ff-8b86-d011-b42d-00cf4fc964ff","menge":1}],"kommentar":"Rueckgabe"}`, http.StatusBadRequest, "validation_error", nil},
		{"stornieren: Storno-ID mit anderen Positionen gebucht", stornieren, true, nil, validStornoBod, http.StatusConflict, "vorgang_abweichend", verkaufStorniert},
		{"stornieren: Kommentar zu kurz", stornieren, true, nil, `{"stornierungId":"0b6a3f1e-2c4d-4e5f-8a9b-1c2d3e4f5a6b","verkaufId":"6f9619ff-8b86-d011-b42d-00cf4fc964ff","positionen":[{"positionId":"6f9619ff-8b86-d011-b42d-00cf4fc964ff","menge":1}],"kommentar":"ab"}`, http.StatusBadRequest, "validation_error", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			journal := repotest.NewKassenjournalRepoWithWriteErr(nil, tt.writeErr)
			command := newCommand(tt.offen, journal)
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

func TestDirektverkaufTaetigenHandler_ReichtPositionskommentarDurch(t *testing.T) {
	body := `{"verkaufId":"6f9619ff-8b86-d011-b42d-00cf4fc964ff","positionen":[` +
		`{"produktId":1,"varianteId":1,"menge":2,"kommentar":"1 davon ohne Senf"},` +
		`{"produktId":2,"varianteId":2,"menge":1}],"kommentar":""}`
	rec := httptest.NewRecorder()
	journal := repotest.NewKassenjournalRepo(nil, nil)

	(&CommandHandler{Command: newCommand(true, journal)}).DirektverkaufTaetigenHandler().ServeHTTP(rec, requestWithUser(body))

	if rec.Code >= http.StatusBadRequest {
		t.Fatalf("expected success, got %d: %s", rec.Code, rec.Body.String())
	}
	events, err := journal.ReadEventsBySubject(context.Background(), kasse.DirektverkaufSubject(1, "6f9619ff-8b86-d011-b42d-00cf4fc964ff"))
	if err != nil || len(events) != 1 {
		t.Fatalf("expected one Direktverkauf event, got %d (err %v)", len(events), err)
	}
	if !strings.Contains(string(events[0].Data), `"kommentar":"1 davon ohne Senf"`) {
		t.Errorf("expected the Positionskommentar in the event, got %s", events[0].Data)
	}
}
