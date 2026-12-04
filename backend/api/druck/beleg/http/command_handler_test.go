package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nicograef/jotti/backend/api/druck/beleg/application"
	"github.com/nicograef/jotti/backend/domain/betreiber"
	"github.com/nicograef/jotti/backend/domain/druckstation"
	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/domain/tse"
	"github.com/nicograef/jotti/backend/repository/repotest"
)

const tischID = 1

// newCommand runs the real Command over journal with Kassensitzung 1 open, a configured
// Kassenbeleg printer, a Betreiber and the TSE fake tseRepo.
func newCommand(journal *repotest.KassenjournalRepo, tseRepo *repotest.TSERepo, auftraege *repotest.DruckauftragRepo) application.Command {
	tseRepo.SetKassenidentitaet(tse.Kassenidentitaet{})
	return application.Command{
		EventRepo:           journal,
		KassensitzungenRepo: repotest.NewKassensitzungenRepo(&kasse.Kassensitzung{ZNr: 1, Status: kasse.KassensitzungOffen}, nil),
		DruckstationRepo:    repotest.NewDruckstationRepo(map[string]druckstation.Druckstation{"kassenbeleg": {DruckerIP: "192.168.1.80"}}, nil, nil),
		DruckauftragRepo:    auftraege,
		BetreiberRepo: repotest.NewBetreiberRepo(&betreiber.Betreiber{
			Vereinsname: "SV Musterstadt", Strasse: "Musterstrasse 1", Plz: "12345", Ort: "Musterstadt", UpdatedAt: time.Now(),
		}, nil),
		TSERepo: tseRepo,
	}
}

func serveBelegDrucken(command application.Command, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/beleg-drucken", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	(&CommandHandler{Command: command}).KassenbelegDruckenHandler().ServeHTTP(rec, req)
	return rec
}

// Each body form prints the Beleg of exactly its stored Vorgang; a combination outside the forms
// is a validation error that prints nothing.
func TestKassenbelegDruckenHandler_Formen(t *testing.T) {
	const (
		zahlungID     = "11111111-1111-1111-1111-111111111111"
		verkaufID     = "22222222-2222-2222-2222-222222222222"
		stornierungID = "33333333-3333-3333-3333-333333333333"
	)
	tests := []struct {
		name string
		// arrange stores the Vorgang and returns the request body; nil stores nothing.
		arrange      func(t *testing.T, journal *repotest.KassenjournalRepo) string
		body         string
		wantReferenz string
	}{
		{"Zahlung", func(t *testing.T, j *repotest.KassenjournalRepo) string {
			return `{"tischId":1,"zahlungId":"` + repotest.AddZahlung(t, j, 1, tischID) + `"}`
		}, "", "zahlung-kassiert:"},
		{"Tisch-Storno", func(t *testing.T, j *repotest.KassenjournalRepo) string {
			_, storno := repotest.AddTischStorno(t, j, 1, tischID)
			return `{"tischId":1,"stornierungId":"` + storno + `"}`
		}, "", "stornierung-erteilt:"},
		{"Direktverkauf", func(t *testing.T, j *repotest.KassenjournalRepo) string {
			return `{"verkaufId":"` + repotest.AddDirektverkauf(t, j, 1) + `"}`
		}, "", "direktverkauf-getaetigt:"},
		{"Direktverkauf-Storno", func(t *testing.T, j *repotest.KassenjournalRepo) string {
			verkauf, storno := repotest.AddDirektverkaufStorno(t, j, 1)
			return `{"verkaufId":"` + verkauf + `","stornierungId":"` + storno + `"}`
		}, "", "direktverkauf-storniert:"},
		{"Pfandbeleg", func(t *testing.T, j *repotest.KassenjournalRepo) string {
			rueckgabe, _ := repotest.AddPfandrueckgabeMitStorno(t, j, 1)
			return `{"rueckgabeId":"` + rueckgabe + `"}`
		}, "", "pfand-zurueckgegeben:"},
		{"Pfand-Storno", func(t *testing.T, j *repotest.KassenjournalRepo) string {
			rueckgabe, storno := repotest.AddPfandrueckgabeMitStorno(t, j, 1)
			return `{"rueckgabeId":"` + rueckgabe + `","stornierungId":"` + storno + `"}`
		}, "", "pfandrueckgabe-storniert:"},
		{"Zahlung und Verkauf gemischt", nil, `{"tischId":1,"zahlungId":"` + zahlungID + `","verkaufId":"` + verkaufID + `"}`, ""},
		{"Stornierung ohne Vorgang", nil, `{"stornierungId":"` + stornierungID + `"}`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			journal := repotest.NewKassenjournalRepo(nil, nil)
			auftraege := repotest.NewDruckauftragRepo(0, nil)
			body := tt.body
			if tt.arrange != nil {
				body = tt.arrange(t, journal)
			}

			rec := serveBelegDrucken(newCommand(journal, repotest.NewTSERepo(nil), auftraege), body)

			if tt.wantReferenz == "" {
				if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"code":"validation_error"`) {
					t.Errorf("expected 400 validation_error, got %d: %s", rec.Code, rec.Body.String())
				}
				if n := len(auftraege.Eingereiht()); n != 0 {
					t.Errorf("expected nothing printed, got %d Druckaufträge", n)
				}
				return
			}
			if rec.Code != http.StatusOK {
				t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
			}
			if got := rec.Body.String(); !strings.Contains(got, `"status":"eingereiht"`) {
				t.Errorf("expected status eingereiht in response, got %s", got)
			}
			eingereiht := auftraege.Eingereiht()
			if len(eingereiht) != 1 || !strings.HasPrefix(eingereiht[0].Referenz, tt.wantReferenz) {
				t.Errorf("expected one Druckauftrag with Referenz %s…, got %+v", tt.wantReferenz, eingereiht)
			}
		})
	}
}

// Bei ausstehender TSE-Signatur antwortet der Endpunkt mit Status "ausstehend"
// (HTTP 200) — die UI fasst über denselben Endpunkt nach.
func TestKassenbelegDruckenHandler_Ausstehend(t *testing.T) {
	journal := repotest.NewKassenjournalRepo(nil, nil)
	zahlungID := repotest.AddZahlung(t, journal, 1, tischID) // Event-ID 1
	tseRepo := repotest.NewTSERepo(nil)
	tseRepo.SetAuftragZuEvent(1, tse.SignaturauftragStand{Status: tse.StatusOffen, ErstelltAm: time.Now().UTC()})

	rec := serveBelegDrucken(newCommand(journal, tseRepo, repotest.NewDruckauftragRepo(0, nil)), `{"tischId":1,"zahlungId":"`+zahlungID+`"}`)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
	if got := rec.Body.String(); !strings.Contains(got, `"status":"ausstehend"`) {
		t.Errorf("expected status ausstehend in response, got %s", got)
	}
}
