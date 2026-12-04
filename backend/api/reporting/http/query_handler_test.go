package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nicograef/jotti/backend/api/reporting/application"
	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/domain/reporting"
	"github.com/nicograef/jotti/backend/domain/steuer"
	"github.com/nicograef/jotti/backend/domain/tisch"
	"github.com/nicograef/jotti/backend/repository/repotest"
)

// newHandler runs the real Query over repotest fakes: Kassensitzung ks (nil for none), the canned
// reporting reads, the Tisch sessions of ks and Tisch 3.
func newHandler(ks *kasse.Kassensitzung, repo *repotest.ReportingRepo, sessions ...kasse.TischSession) QueryHandler {
	journal := repotest.NewKassenjournalRepo(nil, nil)
	for _, session := range sessions {
		session.KassensitzungNr = ks.ZNr
		session.Subject = kasse.TischSessionSubject(ks.ZNr, session.TischID)
		journal.SetTischSession(session.Subject, session)
	}
	return QueryHandler{Query: application.Query{
		ReportingRepo:       repo,
		KassensitzungenRepo: repotest.NewKassensitzungenRepo(ks, nil),
		TischSessionRepo:    journal,
		TischRepo:           repotest.NewTischRepo([]tisch.Tisch{{ID: 3, Name: "Tisch 3"}}, nil),
	}}
}

func TestGetReportingHandler_MissingKassensitzungNr(t *testing.T) {
	handler := newHandler(nil, &repotest.ReportingRepo{})

	body := `{}`
	req := httptest.NewRequest(http.MethodPost, "/get-reporting", strings.NewReader(body))
	rec := httptest.NewRecorder()

	handler.GetReportingHandler().ServeHTTP(rec, req)

	assertBadRequestCode(t, rec, "validation_error")
}

func assertBadRequestCode(t *testing.T, rec *httptest.ResponseRecorder, expectedCode string) {
	t.Helper()

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}

	var payload struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("expected valid JSON body: %v", err)
	}

	if payload.Code != expectedCode {
		t.Errorf("expected code %q, got %q", expectedCode, payload.Code)
	}
}

func TestGetReportingHandler_ValidRequest_ReturnsReportingData(t *testing.T) {
	eroeffnetAm := time.Date(2026, 7, 5, 9, 58, 0, 0, time.UTC)
	abgeschlossenAm := time.Date(2026, 7, 5, 23, 12, 0, 0, time.UTC)
	kassensturzDifferenz := -150
	mockData := reporting.ReportingData{
		KassensitzungNr: 1,
		Metadaten: reporting.Metadaten{
			EroeffnetAm:               &eroeffnetAm,
			AbgeschlossenAm:           &abgeschlossenAm,
			AbgeschlossenVon:          "nico",
			KassensturzDifferenzCents: &kassensturzDifferenz,
		},
		Summary: reporting.Summary{
			GesamtUmsatzCents:        10000,
			AnzahlBestellungen:       3,
			AnzahlDirektverkaeufe:    4,
			DirektverkaufUmsatzCents: 2750,
		},
		Breakdowns: reporting.Breakdowns{
			AbrechnungProServicekraft: []reporting.AbrechnungServicekraft{
				{UserID: 3, UserName: "felix", Name: "Felix W.", KassiertCents: 5000, RuecknahmenCents: 800, AnzahlStornierungen: 2},
			},
		},
		UmsatzProSteuersatz: []reporting.UmsatzSteuersatz{
			{Satz: steuer.RegelSteuersatz, BruttoCents: 1190, NettoCents: 1000, SteuerCents: 190},
		},
		Stornierungen: []reporting.StornierungDetail{},
	}
	zeilen := []reporting.ProduktStatistikZeile{
		{Kategorie: "essen", ProduktName: "Pommes", VarianteID: 10, VarianteName: "groß", AusgegebeneMenge: 4, UmsatzCents: 900},
	}
	handler := newHandler(nil, &repotest.ReportingRepo{Data: mockData, ProduktStatistik: zeilen})

	body := `{"kassensitzungNr": 1}`
	req := httptest.NewRequest(http.MethodPost, "/get-reporting", strings.NewReader(body))
	rec := httptest.NewRecorder()

	handler.GetReportingHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Metadaten struct {
			EroeffnetAm               *time.Time `json:"eroeffnetAm"`
			AbgeschlossenAm           *time.Time `json:"abgeschlossenAm"`
			AbgeschlossenVon          string     `json:"abgeschlossenVon"`
			KassensturzDifferenzCents *int       `json:"kassensturzDifferenzCents"`
		} `json:"metadaten"`
		Summary struct {
			GesamtUmsatzCents        int `json:"gesamtUmsatzCents"`
			AnzahlBestellungen       int `json:"anzahlBestellungen"`
			AnzahlDirektverkaeufe    int `json:"anzahlDirektverkaeufe"`
			DirektverkaufUmsatzCents int `json:"direktverkaufUmsatzCents"`
		} `json:"summary"`
		UmsatzProSteuersatz []struct {
			Satz        string `json:"satz"`
			BruttoCents int    `json:"bruttoCents"`
			NettoCents  int    `json:"nettoCents"`
			SteuerCents int    `json:"steuerCents"`
		} `json:"umsatzProSteuersatz"`
		Breakdowns struct {
			AbrechnungProServicekraft []struct {
				UserID              int `json:"userId"`
				KassiertCents       int `json:"kassiertCents"`
				RuecknahmenCents    int `json:"ruecknahmenCents"`
				AnzahlStornierungen int `json:"anzahlStornierungen"`
				AbzugebenCents      int `json:"abzugebenCents"`
			} `json:"abrechnungProServicekraft"`
		} `json:"breakdowns"`
		ProduktStatistik []struct {
			Kategorie        string `json:"kategorie"`
			ProduktName      string `json:"produktName"`
			AusgegebeneMenge int    `json:"ausgegebeneMenge"`
			UmsatzCents      int    `json:"umsatzCents"`
			Varianten        []struct {
				VarianteID       int    `json:"varianteId"`
				VarianteName     string `json:"varianteName"`
				AusgegebeneMenge int    `json:"ausgegebeneMenge"`
				UmsatzCents      int    `json:"umsatzCents"`
			} `json:"varianten"`
		} `json:"produktStatistik"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("expected valid JSON response: %v", err)
	}
	if len(resp.ProduktStatistik) != 1 {
		t.Fatalf("expected 1 produktStatistik row, got %+v", resp.ProduktStatistik)
	}
	if p := resp.ProduktStatistik[0]; p.Kategorie != "essen" || p.ProduktName != "Pommes" || p.AusgegebeneMenge != 4 || p.UmsatzCents != 900 {
		t.Errorf("unexpected produktStatistik row: %+v", resp.ProduktStatistik[0])
	}
	if v := resp.ProduktStatistik[0].Varianten; len(v) != 1 || v[0].VarianteID != 10 || v[0].VarianteName != "groß" {
		t.Errorf("unexpected produktStatistik varianten: %+v", resp.ProduktStatistik[0].Varianten)
	}
	if len(resp.Breakdowns.AbrechnungProServicekraft) != 1 {
		t.Fatalf("expected 1 abrechnungProServicekraft row, got %+v", resp.Breakdowns.AbrechnungProServicekraft)
	}
	if sk := resp.Breakdowns.AbrechnungProServicekraft[0]; sk.UserID != 3 || sk.KassiertCents != 5000 || sk.RuecknahmenCents != 800 || sk.AnzahlStornierungen != 2 || sk.AbzugebenCents != 4200 {
		t.Errorf("unexpected abrechnungProServicekraft row: %+v", resp.Breakdowns.AbrechnungProServicekraft[0])
	}
	if resp.Metadaten.EroeffnetAm == nil || !resp.Metadaten.EroeffnetAm.Equal(eroeffnetAm) {
		t.Errorf("expected eroeffnetAm %v, got %v", eroeffnetAm, resp.Metadaten.EroeffnetAm)
	}
	if resp.Metadaten.AbgeschlossenAm == nil || !resp.Metadaten.AbgeschlossenAm.Equal(abgeschlossenAm) {
		t.Errorf("expected abgeschlossenAm %v, got %v", abgeschlossenAm, resp.Metadaten.AbgeschlossenAm)
	}
	if resp.Metadaten.AbgeschlossenVon != "nico" {
		t.Errorf("expected abgeschlossenVon 'nico', got %q", resp.Metadaten.AbgeschlossenVon)
	}
	if resp.Metadaten.KassensturzDifferenzCents == nil || *resp.Metadaten.KassensturzDifferenzCents != -150 {
		t.Errorf("expected kassensturzDifferenzCents -150, got %v", resp.Metadaten.KassensturzDifferenzCents)
	}
	if resp.Summary.GesamtUmsatzCents != 10000 {
		t.Errorf("expected gesamtUmsatzCents 10000, got %d", resp.Summary.GesamtUmsatzCents)
	}
	if resp.Summary.AnzahlBestellungen != 3 {
		t.Errorf("expected anzahlBestellungen 3, got %d", resp.Summary.AnzahlBestellungen)
	}
	if resp.Summary.AnzahlDirektverkaeufe != 4 {
		t.Errorf("expected anzahlDirektverkaeufe 4, got %d", resp.Summary.AnzahlDirektverkaeufe)
	}
	if resp.Summary.DirektverkaufUmsatzCents != 2750 {
		t.Errorf("expected direktverkaufUmsatzCents 2750, got %d", resp.Summary.DirektverkaufUmsatzCents)
	}
	if len(resp.UmsatzProSteuersatz) != 1 {
		t.Fatalf("expected 1 umsatzProSteuersatz row, got %d", len(resp.UmsatzProSteuersatz))
	}
	if resp.UmsatzProSteuersatz[0].Satz != "regel" || resp.UmsatzProSteuersatz[0].BruttoCents != 1190 {
		t.Errorf("unexpected umsatzProSteuersatz row: %+v", resp.UmsatzProSteuersatz[0])
	}
}

func TestGetAbgeschlosseneKassensitzungenHandler_ReturnsItems(t *testing.T) {
	abgeschlossenAm := time.Date(2026, 7, 5, 23, 12, 0, 0, time.UTC)
	sitzungen := repotest.NewKassensitzungenRepo(nil, nil)
	handler := QueryHandler{Query: application.Query{KassensitzungenRepo: sitzungen}}
	sitzungen.SetAbgeschlossene([]reporting.AbgeschlosseneSitzung{
		{ZNr: 2, Datum: time.Date(2026, 7, 5, 0, 0, 0, 0, time.UTC), Bezeichnung: "Sommerfest Samstag", UmsatzGesamtCents: 341200, AbgeschlossenAm: &abgeschlossenAm},
	})

	req := httptest.NewRequest(http.MethodPost, "/get-abgeschlossene-kassensitzungen", strings.NewReader("{}"))
	rec := httptest.NewRecorder()

	handler.GetAbgeschlosseneKassensitzungenHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Kassensitzungen []struct {
			ZNr               int        `json:"zNr"`
			Datum             string     `json:"datum"`
			Bezeichnung       string     `json:"bezeichnung"`
			UmsatzGesamtCents int        `json:"umsatzGesamtCents"`
			AbgeschlossenAm   *time.Time `json:"abgeschlossenAm"`
		} `json:"kassensitzungen"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("expected valid JSON response: %v", err)
	}
	if len(resp.Kassensitzungen) != 1 {
		t.Fatalf("expected 1 kassensitzung, got %d", len(resp.Kassensitzungen))
	}
	item := resp.Kassensitzungen[0]
	if item.ZNr != 2 || item.Datum != "2026-07-05" || item.UmsatzGesamtCents != 341200 {
		t.Errorf("unexpected kassensitzung item: %+v", item)
	}
	if item.AbgeschlossenAm == nil || !item.AbgeschlossenAm.Equal(abgeschlossenAm) {
		t.Errorf("expected abgeschlossenAm %v, got %v", abgeschlossenAm, item.AbgeschlossenAm)
	}
}

func TestGetLiveReportingHandler_KeineOffeneSitzung_ReturnsNull(t *testing.T) {
	handler := newHandler(nil, &repotest.ReportingRepo{})

	req := httptest.NewRequest(http.MethodPost, "/get-live-reporting", strings.NewReader("{}"))
	rec := httptest.NewRecorder()

	handler.GetLiveReportingHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if strings.TrimSpace(rec.Body.String()) != "null" {
		t.Errorf("expected null response body, got %q", rec.Body.String())
	}
}

func TestGetLiveReportingHandler_OffeneSitzung_ReturnsDaten(t *testing.T) {
	liveData := reporting.LiveReportingData{
		KassensitzungNr:  42,
		OffeneSaldiCents: 1200,
		OffeneTische: []reporting.OffenerTisch{
			{TischID: 3, TischName: "Tisch 3", SaldoCents: 1200},
		},
		Summary: reporting.Summary{
			GesamtUmsatzCents:        45000,
			AnzahlDirektverkaeufe:    2,
			DirektverkaufUmsatzCents: 1800,
		},
		Breakdowns: reporting.Breakdowns{
			AbrechnungProServicekraft: []reporting.AbrechnungServicekraft{
				{UserID: 7, UserName: "Anna", KassiertCents: 1500, RuecknahmenCents: 250, AnzahlStornierungen: 1},
			},
		},
		Stornierungen: []reporting.StornierungDetail{},
	}
	ks := &kasse.Kassensitzung{ZNr: 42, Bezeichnung: "Sommerfest", Status: kasse.KassensitzungOffen}
	// Anna's open work: 900 cents unpaid at Tisch 3.
	offen := kasse.TischSession{TischID: 3, SaldoCents: 900, UnbezahltePositionen: []kasse.Position{
		{PositionID: "p1", Menge: 1, EinzelpreisCents: 900, BestellerUserID: 7, BestellerName: "Anna"},
	}}
	handler := newHandler(ks, &repotest.ReportingRepo{Live: liveData}, offen)

	req := httptest.NewRequest(http.MethodPost, "/get-live-reporting", strings.NewReader("{}"))
	rec := httptest.NewRecorder()

	handler.GetLiveReportingHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Bezeichnung      string `json:"bezeichnung"`
		OffeneSaldiCents int    `json:"offeneSaldiCents"`
		OffeneTische     []struct {
			TischID    int    `json:"tischId"`
			TischName  string `json:"tischName"`
			SaldoCents int    `json:"saldoCents"`
		} `json:"offeneTische"`
		Summary struct {
			GesamtUmsatzCents        int `json:"gesamtUmsatzCents"`
			AnzahlDirektverkaeufe    int `json:"anzahlDirektverkaeufe"`
			DirektverkaufUmsatzCents int `json:"direktverkaufUmsatzCents"`
		} `json:"summary"`
		Breakdowns struct {
			Servicekraefte []struct {
				UserID              int  `json:"userId"`
				KassiertCents       int  `json:"kassiertCents"`
				RuecknahmenCents    int  `json:"ruecknahmenCents"`
				AnzahlStornierungen int  `json:"anzahlStornierungen"`
				AbzugebenCents      int  `json:"abzugebenCents"`
				Erledigt            bool `json:"erledigt"`
				OffenCents          int  `json:"offenCents"`
				OffeneTische        []struct {
					TischName string `json:"tischName"`
				} `json:"offeneTische"`
			} `json:"servicekraefte"`
		} `json:"breakdowns"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("expected valid JSON response: %v", err)
	}
	if resp.Bezeichnung != "Sommerfest" {
		t.Errorf("expected Bezeichnung 'Sommerfest', got %q", resp.Bezeichnung)
	}
	if resp.OffeneSaldiCents != 1200 {
		t.Errorf("expected offeneSaldiCents 1200, got %d", resp.OffeneSaldiCents)
	}
	if len(resp.OffeneTische) != 1 || resp.OffeneTische[0].TischName != "Tisch 3" {
		t.Errorf("expected 1 offener Tisch named 'Tisch 3', got %+v", resp.OffeneTische)
	}
	if resp.Summary.GesamtUmsatzCents != 45000 {
		t.Errorf("expected gesamtUmsatzCents 45000, got %d", resp.Summary.GesamtUmsatzCents)
	}
	if resp.Summary.AnzahlDirektverkaeufe != 2 {
		t.Errorf("expected anzahlDirektverkaeufe 2, got %d", resp.Summary.AnzahlDirektverkaeufe)
	}
	if resp.Summary.DirektverkaufUmsatzCents != 1800 {
		t.Errorf("expected direktverkaufUmsatzCents 1800, got %d", resp.Summary.DirektverkaufUmsatzCents)
	}
	if len(resp.Breakdowns.Servicekraefte) != 1 {
		t.Fatalf("expected 1 servicekraft, got %+v", resp.Breakdowns.Servicekraefte)
	}
	sk := resp.Breakdowns.Servicekraefte[0]
	if sk.UserID != 7 || sk.Erledigt {
		t.Errorf("expected servicekraft 7 with open work, got %+v", sk)
	}
	if sk.KassiertCents != 1500 || sk.RuecknahmenCents != 250 || sk.AnzahlStornierungen != 1 || sk.AbzugebenCents != 1250 {
		t.Errorf("expected the live row to carry the abrechnung, got %+v", sk)
	}
	if sk.OffenCents != 900 {
		t.Errorf("expected servicekraft offenCents 900, got %d", sk.OffenCents)
	}
	if len(sk.OffeneTische) != 1 || sk.OffeneTische[0].TischName != "Tisch 3" {
		t.Errorf("expected open work at 'Tisch 3', got %+v", sk.OffeneTische)
	}
}
