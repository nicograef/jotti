package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nicograef/jotti/backend/api/kasse/kassenfuehrung/application"
	"github.com/nicograef/jotti/backend/api/middleware"
	"github.com/nicograef/jotti/backend/domain/betreiber"
	dom "github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/domain/tse"
	"github.com/nicograef/jotti/backend/repository/repotest"
)

// stand arranges the state one row runs against; every row starts from a configured
// Betreiber, a Kassenbestand of 0 and an empty TSE queue.
type stand struct {
	offen           bool
	ohneBetreiber   bool
	offeneAuftraege []tse.SignaturauftragStand
	tischSaldo      bool
}

func (k stand) command(t *testing.T) (application.Command, *repotest.KassenjournalRepo) {
	t.Helper()
	journal := repotest.NewKassenjournalRepo(nil, nil)
	var aktive *dom.Kassensitzung
	if k.offen {
		aktive = &dom.Kassensitzung{ZNr: 1, Status: dom.KassensitzungOffen, CreatedAt: time.Now().UTC()}
	}
	betreiberRepo := repotest.NewBetreiberRepo(&betreiber.Betreiber{Vereinsname: "SV Musterstadt", Strasse: "Musterstraße 1", Plz: "12345", Ort: "Musterstadt", UpdatedAt: time.Now().UTC()}, nil)
	if k.ohneBetreiber {
		betreiberRepo = repotest.NewBetreiberRepo(nil, nil)
	}
	tseRepo := repotest.NewTSERepo(nil)
	tseRepo.SetOffeneAuftraege(k.offeneAuftraege)
	if k.tischSaldo {
		journal.SetTischSession(dom.TischSessionSubject(1, 42), dom.TischSession{TischID: 42, KassensitzungNr: 1, SaldoCents: 350})
	}
	return application.Command{
		KassenjournalRepo:   journal,
		KassensitzungenRepo: repotest.NewKassensitzungenRepo(aktive, nil),
		BetreiberRepo:       betreiberRepo,
		TSERepo:             tseRepo,
		DruckauftragRepo:    repotest.NewDruckauftragRepo(0, nil),
	}, journal
}

func requestWithUser(body string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, 1)
	ctx = context.WithValue(ctx, middleware.UserNameKey, "Tester")
	return req.WithContext(ctx)
}

const geldtransitID = `"geldtransitId":"6f9619ff-8b86-d011-b42d-00cf4fc964ff"`

// Each row pins one decision of a handler: a boundary the schema accepts or
// rejects, or a domain error and the status and wire code it maps to. An accepted
// row must also write to the Kassenjournal.
func TestCommandHandler_Entscheidungen(t *testing.T) {
	eroeffnen := (*CommandHandler).KassensitzungEroeffnenHandler
	geldtransit := (*CommandHandler).GeldtransitBuchenHandler
	abschliessen := (*CommandHandler).KasseAbschliessenHandler
	jetzt := time.Now().UTC()
	offen := tse.SignaturauftragStand{Status: tse.StatusOffen, ErstelltAm: jetzt}
	fehlgeschlagen := tse.SignaturauftragStand{Status: tse.StatusFehlgeschlagen, ErstelltAm: jetzt}
	ohneKonfiguration := tse.SignaturauftragStand{Status: tse.StatusTSENichtKonfiguriert, ErstelltAm: jetzt}
	tests := []struct {
		name       string
		handler    func(*CommandHandler) http.HandlerFunc
		stand      stand
		body       string
		wantStatus int
		wantInBody []string
	}{
		{"eröffnen: Anfangsbestand 0", eroeffnen, stand{}, `{"bezeichnung":"Maihock","betragCents":0}`, http.StatusOK, nil},
		{"eröffnen: Anfangsbestand fehlt", eroeffnen, stand{}, `{"bezeichnung":"Maihock"}`, http.StatusBadRequest, []string{"Anfangsbestand ist erforderlich"}},
		{"eröffnen: Anfangsbestand negativ", eroeffnen, stand{}, `{"bezeichnung":"Maihock","betragCents":-1}`, http.StatusBadRequest, []string{"Anfangsbestand darf nicht negativ sein"}},
		{"eröffnen: Anfangsbestand über der Obergrenze", eroeffnen, stand{}, `{"bezeichnung":"Maihock","betragCents":100000000}`, http.StatusBadRequest, []string{"Betrag darf höchstens 999.999,99 € sein"}},
		{"eröffnen: Anfangsbestand an der Obergrenze", eroeffnen, stand{}, `{"bezeichnung":"Maihock","betragCents":99999999}`, http.StatusOK, nil},
		{"eröffnen: Kasse schon offen", eroeffnen, stand{offen: true}, `{"bezeichnung":"Maihock","betragCents":10000}`, http.StatusBadRequest, []string{"kasse_bereits_geoeffnet"}},
		{"eröffnen: Betreiber fehlt", eroeffnen, stand{ohneBetreiber: true}, `{"bezeichnung":"Maihock","betragCents":10000}`, http.StatusBadRequest, []string{"betreiber_nicht_konfiguriert"}},
		{"geldtransit: Richtung fehlt", geldtransit, stand{}, `{` + geldtransitID + `,"richtung":"","betragCents":500,"kommentar":"Initialbestand"}`, http.StatusBadRequest, []string{"validation_error"}},
		{"geldtransit: Kommentar zu kurz", geldtransit, stand{}, `{` + geldtransitID + `,"richtung":"einlage","betragCents":500,"kommentar":"ab"}`, http.StatusBadRequest, []string{"validation_error"}},
		{"geldtransit: Betrag 0", geldtransit, stand{}, `{` + geldtransitID + `,"richtung":"einlage","betragCents":0,"kommentar":"Initialbestand"}`, http.StatusBadRequest, []string{"validation_error"}},
		{"geldtransit: Betrag über der Obergrenze", geldtransit, stand{offen: true}, `{` + geldtransitID + `,"richtung":"einlage","betragCents":100000000,"kommentar":"Initialbestand"}`, http.StatusBadRequest, []string{"Betrag darf höchstens 999.999,99 € sein"}},
		{"geldtransit: Betrag an der Obergrenze", geldtransit, stand{offen: true}, `{` + geldtransitID + `,"richtung":"einlage","betragCents":99999999,"kommentar":"Initialbestand"}`, http.StatusOK, nil},
		{"geldtransit: ID keine UUID", geldtransit, stand{}, `{"geldtransitId":"nicht-eine-uuid","richtung":"einlage","betragCents":500,"kommentar":"Test"}`, http.StatusBadRequest, []string{"validation_error"}},
		{"abschließen: Ist-Bestand 0", abschliessen, stand{offen: true}, `{"istBestandCents":0,"sollBestandCents":0}`, http.StatusOK, nil},
		{"abschließen: Ist-Bestand fehlt", abschliessen, stand{}, `{"sollBestandCents":0}`, http.StatusBadRequest, []string{"Ist-Bestand ist erforderlich"}},
		{"abschließen: Soll-Bestand fehlt", abschliessen, stand{}, `{"istBestandCents":0}`, http.StatusBadRequest, []string{"Soll-Bestand ist erforderlich"}},
		{"abschließen: Ist-Bestand negativ", abschliessen, stand{}, `{"istBestandCents":-1,"sollBestandCents":0}`, http.StatusBadRequest, []string{"Ist-Bestand darf nicht negativ sein"}},
		{"abschließen: Ist-Bestand über der Obergrenze", abschliessen, stand{offen: true}, `{"istBestandCents":100000000,"sollBestandCents":0}`, http.StatusBadRequest, []string{"Betrag darf höchstens 999.999,99 € sein"}},
		{"abschließen: Ist-Bestand an der Obergrenze", abschliessen, stand{offen: true}, `{"istBestandCents":99999999,"sollBestandCents":0}`, http.StatusOK, nil},
		{"abschließen: Kasse nicht geöffnet", abschliessen, stand{}, `{"istBestandCents":10000,"sollBestandCents":0}`, http.StatusConflict, []string{"kasse_nicht_geoeffnet"}},
		{"abschließen: Signaturen ausstehend", abschliessen, stand{offen: true, offeneAuftraege: []tse.SignaturauftragStand{offen, offen}}, `{"istBestandCents":10000,"sollBestandCents":0}`, http.StatusConflict, []string{"signaturen_ausstehend", `"anzahl":2`}},
		{"abschließen: Tische mit Saldo", abschliessen, stand{offen: true, tischSaldo: true}, `{"istBestandCents":10000,"sollBestandCents":0}`, http.StatusBadRequest, []string{"tische_saldo_offen"}},
		{"abschließen: Buchungen seit der Zählung", abschliessen, stand{offen: true}, `{"istBestandCents":10000,"sollBestandCents":-400}`, http.StatusBadRequest, []string{"buchungen_nach_kassensturz"}},
		{"abschließen: Vorgänge ohne Signatur im Body", abschliessen, stand{offen: true, offeneAuftraege: []tse.SignaturauftragStand{fehlgeschlagen, fehlgeschlagen, fehlgeschlagen, ohneKonfiguration}}, `{"istBestandCents":10000,"sollBestandCents":0}`, http.StatusOK, []string{`"ausfallResteAnzahl":0`, `"fehlgeschlagenAnzahl":3`, `"ohneKonfigurationAnzahl":1`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd, journal := tt.stand.command(t)
			rec := httptest.NewRecorder()

			tt.handler(&CommandHandler{Command: cmd}).ServeHTTP(rec, requestWithUser(tt.body))

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected %d, got %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			for _, want := range tt.wantInBody {
				if !strings.Contains(rec.Body.String(), want) {
					t.Errorf("expected %s in body, got %s", want, rec.Body.String())
				}
			}
			if tt.wantStatus == http.StatusOK {
				events, err := journal.ReadEventsBySubject(context.Background(), dom.KassensitzungSubject(1))
				if err != nil || len(events) == 0 {
					t.Errorf("expected Kassensitzung events, got %d (err %v)", len(events), err)
				}
			}
		})
	}
}
