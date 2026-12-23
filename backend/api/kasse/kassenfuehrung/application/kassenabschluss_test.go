package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/nicograef/jotti/backend/db"
	e "github.com/nicograef/jotti/backend/domain/event"
	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/repository/repotest"
)

func assertSitzungStatus(t *testing.T, repo *repotest.KassensitzungenRepo, want kasse.KassensitzungStatus) {
	t.Helper()
	ks, err := repo.GetAktiveKassensitzung(context.Background())
	if err != nil || ks == nil {
		t.Fatalf("expected an active Kassensitzung, got %v (err %v)", ks, err)
	}
	if ks.Status != want {
		t.Errorf("Kassensitzung status = %q, want %q", ks.Status, want)
	}
}

func TestKasseAbschliessen_OhneDifferenz(t *testing.T) {
	ctx := context.Background()
	journalMock := repotest.NewKassenjournalRepo(nil, nil)
	journalMock.SetKassenbestand(50000) // Soll = Ist
	cmd := Command{
		KassenjournalRepo:   journalMock,
		KassensitzungenRepo: repotest.NewKassensitzungenRepo(testOpenKS, nil),
		TSERepo:             repotest.NewTSERepo(nil),
		DruckauftragRepo:    repotest.NewDruckauftragRepo(0, nil),
	}

	_, err := cmd.KasseAbschliessen(ctx, 1, "Admin", 50000, 50000)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	events, err := journalMock.ReadEventsBySubject(ctx, kasse.KassensitzungSubject(testOpenKS.ZNr))
	if err != nil {
		t.Fatalf("expected no read error, got %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected two events (kassensturz + tagesabschluss), got %d", len(events))
	}
	if events[0].Type != string(kasse.EventTypeKassensturzDurchgefuehrtV1) {
		t.Errorf("expected first event kassensturz, got %q", events[0].Type)
	}
	if events[1].Type != string(kasse.EventTypeTagesabschlussErstelltV1) {
		t.Errorf("expected second event tagesabschluss, got %q", events[1].Type)
	}
}

func TestKasseAbschliessen_MitDifferenz(t *testing.T) {
	ctx := context.Background()
	journalMock := repotest.NewKassenjournalRepo(nil, nil)
	journalMock.SetKassenbestand(50000) // Soll = 500 EUR
	cmd := Command{
		KassenjournalRepo:   journalMock,
		KassensitzungenRepo: repotest.NewKassensitzungenRepo(testOpenKS, nil),
		TSERepo:             repotest.NewTSERepo(nil),
		DruckauftragRepo:    repotest.NewDruckauftragRepo(0, nil),
	}

	_, err := cmd.KasseAbschliessen(ctx, 1, "Admin", 49500, 50000) // Ist = 495 EUR, Differenz = 500
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	events, err := journalMock.ReadEventsBySubject(ctx, kasse.KassensitzungSubject(testOpenKS.ZNr))
	if err != nil {
		t.Fatalf("expected no read error, got %v", err)
	}
	if len(events) != 3 {
		t.Fatalf("expected three events (kassensturz + differenz + tagesabschluss), got %d", len(events))
	}
	if events[0].Type != string(kasse.EventTypeKassensturzDurchgefuehrtV1) {
		t.Errorf("expected first event kassensturz, got %q", events[0].Type)
	}
	if events[1].Type != string(kasse.EventTypeDifferenzSollIstGebuchtV1) {
		t.Errorf("expected second event differenz, got %q", events[1].Type)
	}
	if events[2].Type != string(kasse.EventTypeTagesabschlussErstelltV1) {
		t.Errorf("expected third event tagesabschluss, got %q", events[2].Type)
	}
}

func TestKasseAbschliessen_RaeumtFehlgeschlageneDruckauftraegeAuf(t *testing.T) {
	ctx := context.Background()
	journalMock := repotest.NewKassenjournalRepo(nil, nil)
	journalMock.SetKassenbestand(50000) // Soll = Ist
	cleaner := repotest.NewDruckauftragRepo(2, nil)
	cmd := Command{
		KassenjournalRepo:   journalMock,
		KassensitzungenRepo: repotest.NewKassensitzungenRepo(testOpenKS, nil),
		TSERepo:             repotest.NewTSERepo(nil),
		DruckauftragRepo:    cleaner,
	}

	_, err := cmd.KasseAbschliessen(ctx, 1, "Admin", 50000, 50000)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if cleaner.Fehlgeschlagen() != 0 {
		t.Errorf("expected the failed Druckaufträge to be discarded, %d remain", cleaner.Fehlgeschlagen())
	}

	events, err := journalMock.ReadEventsBySubject(ctx, kasse.KassensitzungSubject(testOpenKS.ZNr))
	if err != nil {
		t.Fatalf("expected no read error, got %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected two events (kassensturz + tagesabschluss), got %d", len(events))
	}
	if events[1].Type != string(kasse.EventTypeTagesabschlussErstelltV1) {
		t.Errorf("expected second event tagesabschluss, got %q", events[1].Type)
	}
}

func TestKasseAbschliessen_CleanerFehlerBleibtBestEffort(t *testing.T) {
	ctx := context.Background()
	journalMock := repotest.NewKassenjournalRepo(nil, nil)
	journalMock.SetKassenbestand(50000) // Soll = Ist
	cleaner := repotest.NewDruckauftragRepo(2, fmt.Errorf("cleanup kaputt"))
	sitzungMock := repotest.NewKassensitzungenRepo(testOpenKS, nil)
	cmd := Command{
		KassenjournalRepo:   journalMock,
		KassensitzungenRepo: sitzungMock,
		TSERepo:             repotest.NewTSERepo(nil),
		DruckauftragRepo:    cleaner,
	}

	_, err := cmd.KasseAbschliessen(ctx, 1, "Admin", 50000, 50000)
	if err != nil {
		t.Fatalf("expected Abschluss to stay successful despite cleaner error, got %v", err)
	}
	if cleaner.DiscardVersuche() != 1 {
		t.Errorf("expected one discard attempt, got %d", cleaner.DiscardVersuche())
	}
	// The cleaner error must not reach the named return err. The mock status proves the defer reset did not run.
	assertSitzungStatus(t, sitzungMock, kasse.KassensitzungWirdAbgeschlossen)

	events, err := journalMock.ReadEventsBySubject(ctx, kasse.KassensitzungSubject(testOpenKS.ZNr))
	if err != nil {
		t.Fatalf("expected no read error, got %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected two events (kassensturz + tagesabschluss) despite cleaner error, got %d", len(events))
	}
	if events[1].Type != string(kasse.EventTypeTagesabschlussErstelltV1) {
		t.Errorf("expected second event tagesabschluss, got %q", events[1].Type)
	}
}

// The three Tagesabschluss sums come from the session's journal events. The mock also returns the
// Kassensturz events written in the same run, since they are committed when read.
func TestKasseAbschliessen_TagesabschlussMitEchtenSummen(t *testing.T) {
	ctx := context.Background()
	journalMock := repotest.NewKassenjournalRepo(nil, nil)
	journalMock.SetKassenbestand(50000)

	// Pre-load events that ComputeAbschlussSummen should aggregate.
	// zahlung: umsatz +12345
	zahlungRaw, _ := json.Marshal(map[string]int{"gesamtZahlungCents": 12345})
	journalMock.AddEvent(e.Event{
		UserID:   1,
		UserName: "Test",
		Type:     string(kasse.EventTypeZahlungKassiertV1),
		Subject:  kasse.TischSessionSubject(testOpenKS.ZNr, 99),
		Data:     zahlungRaw,
	})
	// korrektur (geldneutral): stornierungen +200, umsatz unverändert
	korrekturRaw, _ := json.Marshal(map[string]int{"gesamtCents": 200})
	journalMock.AddEvent(e.Event{
		UserID:   1,
		UserName: "Test",
		Type:     string(kasse.EventTypeBestellungKorrigiertV1),
		Subject:  kasse.TischSessionSubject(testOpenKS.ZNr, 99),
		Data:     korrekturRaw,
	})
	// geldtransit einlage: geldtransit +400
	transitRaw, _ := json.Marshal(map[string]any{"richtung": "einlage", "betragCents": 400})
	journalMock.AddEvent(e.Event{
		UserID:   1,
		UserName: "Test",
		Type:     string(kasse.EventTypeGeldtransitGebuchtV1),
		Subject:  kasse.KassensitzungSubject(testOpenKS.ZNr),
		Data:     transitRaw,
	})

	cmd := Command{
		KassenjournalRepo:   journalMock,
		KassensitzungenRepo: repotest.NewKassensitzungenRepo(testOpenKS, nil),
		TSERepo:             repotest.NewTSERepo(nil),
		DruckauftragRepo:    repotest.NewDruckauftragRepo(0, nil),
	}

	_, err := cmd.KasseAbschliessen(ctx, 1, "Admin", 50000, 50000)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	allEvents, err := journalMock.ReadKassensitzungEvents(ctx, testOpenKS.ZNr)
	if err != nil {
		t.Fatalf("expected no read error, got %v", err)
	}
	tagesabschluss := allEvents[len(allEvents)-1]

	var data kasse.TagesabschlussErstelltV1Data
	if err := json.Unmarshal(tagesabschluss.Data, &data); err != nil {
		t.Fatalf("expected no unmarshal error, got %v", err)
	}
	if data.UmsatzGesamtCents != 12345 {
		t.Errorf("expected UmsatzGesamtCents 12345, got %d", data.UmsatzGesamtCents)
	}
	if data.StornierungCents != 200 {
		t.Errorf("expected StornierungCents 200, got %d", data.StornierungCents)
	}
	if data.GeldtransitCents != 400 {
		t.Errorf("expected GeldtransitCents 400, got %d", data.GeldtransitCents)
	}
}

func TestKasseAbschliessen_TischSaldoSperre(t *testing.T) {
	ctx := context.Background()
	journalMock := repotest.NewKassenjournalRepo(nil, nil)
	journalMock.SetKassenbestand(50000)

	// A tisch session with non-zero saldo must block the Kassenabschluss before any event is written.
	tischSubject := kasse.TischSessionSubject(testOpenKS.ZNr, 42)
	journalMock.SetTischSession(tischSubject, kasse.TischSession{
		TischID:         42,
		KassensitzungNr: testOpenKS.ZNr,
		SaldoCents:      350,
	})

	cmd := Command{
		KassenjournalRepo:   journalMock,
		KassensitzungenRepo: repotest.NewKassensitzungenRepo(testOpenKS, nil),
		TSERepo:             repotest.NewTSERepo(nil),
		DruckauftragRepo:    repotest.NewDruckauftragRepo(0, nil),
	}

	_, err := cmd.KasseAbschliessen(ctx, 1, "Admin", 50000, 50000)
	if !errors.Is(err, ErrTischeSaldoOffen) {
		t.Errorf("expected ErrTischeSaldoOffen, got %v", err)
	}

	events, err := journalMock.ReadEventsBySubject(ctx, kasse.KassensitzungSubject(testOpenKS.ZNr))
	if err != nil {
		t.Fatalf("expected no read error, got %v", err)
	}
	if len(events) != 0 {
		t.Errorf("expected no events written when saldo blocks, got %d", len(events))
	}
}

func TestKasseAbschliessen_KasseNichtGeoeffnet(t *testing.T) {
	ctx := context.Background()
	cmd := newTestCommand(nil)

	_, err := cmd.KasseAbschliessen(ctx, 1, "Admin", 50000, 50000)
	if !errors.Is(err, ErrKasseNichtGeoeffnet) {
		t.Errorf("expected ErrKasseNichtGeoeffnet, got %v", err)
	}
}

// Der Abschluss setzt die Barriere ('wird_abgeschlossen') als ersten Schritt und
// setzt sie bei Erfolg nicht zurück.
func TestKasseAbschliessen_SetztBarriere(t *testing.T) {
	ctx := context.Background()
	journalMock := repotest.NewKassenjournalRepo(nil, nil)
	journalMock.SetKassenbestand(50000)
	sitzungMock := repotest.NewKassensitzungenRepo(testOpenKS, nil)
	cmd := Command{
		KassenjournalRepo:   journalMock,
		KassensitzungenRepo: sitzungMock,
		TSERepo:             repotest.NewTSERepo(nil),
		DruckauftragRepo:    repotest.NewDruckauftragRepo(0, nil),
	}

	if _, err := cmd.KasseAbschliessen(ctx, 1, "Admin", 50000, 50000); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	assertSitzungStatus(t, sitzungMock, kasse.KassensitzungWirdAbgeschlossen)
}

// Schlägt der Abschluss nach dem Statuswechsel fehl, wird die Sitzung best effort auf 'offen'
// zurückgesetzt, damit sie nicht im Zwischenstatus hängen bleibt.
func TestKasseAbschliessen_FehlerSetztStatusZurueck(t *testing.T) {
	ctx := context.Background()
	journalMock := repotest.NewKassenjournalRepo(nil, nil)
	journalMock.SetKassenbestand(50000)
	// ReadKassensitzungEvents scheitert nach der Barriere und den Kassensturz-Writes.
	journalMock.SetReadKassensitzungEventsErr(db.ErrDatabase)
	sitzungMock := repotest.NewKassensitzungenRepo(testOpenKS, nil)
	cmd := Command{
		KassenjournalRepo:   journalMock,
		KassensitzungenRepo: sitzungMock,
		TSERepo:             repotest.NewTSERepo(nil),
		DruckauftragRepo:    repotest.NewDruckauftragRepo(0, nil),
	}

	if _, err := cmd.KasseAbschliessen(ctx, 1, "Admin", 50000, 50000); err == nil {
		t.Error("expected an error, got nil")
	}
	assertSitzungStatus(t, sitzungMock, kasse.KassensitzungOffen)
	want := []kasse.KassensitzungStatus{kasse.KassensitzungWirdAbgeschlossen, kasse.KassensitzungOffen}
	if !slices.Equal(sitzungMock.Statuswechsel, want) {
		t.Errorf("expected barrier set then reset %v, got %v", want, sitzungMock.Statuswechsel)
	}
}

// Ein Versionskonflikt bedeutet einen konkurrierenden zweiten Abschluss — die unterlegene
// Instanz darf die Barriere nicht unter dem gewinnenden Abschluss wegräumen.
func TestKasseAbschliessen_KonfliktSetztStatusNichtZurueck(t *testing.T) {
	ctx := context.Background()
	journalMock := repotest.NewKassenjournalRepoWithWriteErr(nil, db.ErrAlreadyExists)
	journalMock.SetKassenbestand(50000)
	sitzungMock := repotest.NewKassensitzungenRepo(testOpenKS, nil)
	cmd := Command{
		KassenjournalRepo:   journalMock,
		KassensitzungenRepo: sitzungMock,
		TSERepo:             repotest.NewTSERepo(nil),
		DruckauftragRepo:    repotest.NewDruckauftragRepo(0, nil),
	}

	if _, err := cmd.KasseAbschliessen(ctx, 1, "Admin", 50000, 50000); !errors.Is(err, ErrConflict) {
		t.Errorf("expected ErrConflict, got %v", err)
	}
	assertSitzungStatus(t, sitzungMock, kasse.KassensitzungWirdAbgeschlossen)
}

// Ein Deadlock (40P01) beim Event-Write wird wie ein Konflikt behandelt (409 statt 500);
// die Barriere bleibt stehen, ein erneuter Aufruf setzt den Abschluss fort.
func TestKasseAbschliessen_DeadlockMapsToKonflikt(t *testing.T) {
	ctx := context.Background()
	journalMock := repotest.NewKassenjournalRepoWithWriteErr(nil, db.ErrConflict)
	journalMock.SetKassenbestand(50000)
	sitzungMock := repotest.NewKassensitzungenRepo(testOpenKS, nil)
	cmd := Command{
		KassenjournalRepo:   journalMock,
		KassensitzungenRepo: sitzungMock,
		TSERepo:             repotest.NewTSERepo(nil),
		DruckauftragRepo:    repotest.NewDruckauftragRepo(0, nil),
	}

	if _, err := cmd.KasseAbschliessen(ctx, 1, "Admin", 50000, 50000); !errors.Is(err, ErrConflict) {
		t.Errorf("expected ErrConflict, got %v", err)
	}
}

// Wiederanlauf: Steht die Sitzung nach einem Abbruch noch auf 'wird_abgeschlossen', schließt
// ein erneuter Aufruf sie erfolgreich ab.
func TestKasseAbschliessen_WiederanlaufImZwischenstatus(t *testing.T) {
	ctx := context.Background()
	imAbschluss := &kasse.Kassensitzung{ZNr: 1, Status: kasse.KassensitzungWirdAbgeschlossen, CreatedAt: time.Now().UTC()}
	journalMock := repotest.NewKassenjournalRepo(nil, nil)
	journalMock.SetKassenbestand(50000)
	cmd := Command{
		KassenjournalRepo:   journalMock,
		KassensitzungenRepo: repotest.NewKassensitzungenRepo(imAbschluss, nil),
		TSERepo:             repotest.NewTSERepo(nil),
		DruckauftragRepo:    repotest.NewDruckauftragRepo(0, nil),
	}

	if _, err := cmd.KasseAbschliessen(ctx, 1, "Admin", 50000, 50000); err != nil {
		t.Fatalf("expected resume to succeed, got %v", err)
	}

	events, err := journalMock.ReadEventsBySubject(ctx, kasse.KassensitzungSubject(imAbschluss.ZNr))
	if err != nil {
		t.Fatalf("expected no read error, got %v", err)
	}
	if len(events) != 2 {
		t.Errorf("expected kassensturz + tagesabschluss, got %d", len(events))
	}
}

// teilfehlerJournalRepo wraps a repository and fails one write of failType, like an Abschluss that
// dies between two of its events.
type teilfehlerJournalRepo struct {
	kassenjournalRepo
	failType   string
	failedOnce bool
}

func (f *teilfehlerJournalRepo) WriteAbschlussEvent(ctx context.Context, evt e.Event, kassensitzungNr, erwarteteEvents int) error {
	if !f.failedOnce && evt.Type == f.failType {
		f.failedOnce = true
		return errors.New("injizierter Teilfehler")
	}
	return f.kassenjournalRepo.WriteAbschlussEvent(ctx, evt, kassensitzungNr, erwarteteEvents)
}

// abschlussProtokoll renders the closing events of the Kassensitzung stream with their amounts.
func abschlussProtokoll(t *testing.T, journal *repotest.KassenjournalRepo) []string {
	t.Helper()
	events, err := journal.ReadEventsBySubject(context.Background(), kasse.KassensitzungSubject(testOpenKS.ZNr))
	if err != nil {
		t.Fatalf("expected no read error, got %v", err)
	}
	protokoll := []string{}
	for _, evt := range events {
		switch evt.Type {
		case string(kasse.EventTypeKassensturzDurchgefuehrtV1):
			data, err := e.Decode[kasse.KassensturzDurchgefuehrtV1Data](evt)
			if err != nil {
				t.Fatalf("decode kassensturz: %v", err)
			}
			protokoll = append(protokoll, fmt.Sprintf("sturz %d/%d/%d", data.SollBestandCents, data.IstBestandCents, data.DifferenzCents))
		case string(kasse.EventTypeDifferenzSollIstGebuchtV1):
			data, err := e.Decode[kasse.DifferenzSollIstGebuchtV1Data](evt)
			if err != nil {
				t.Fatalf("decode differenz: %v", err)
			}
			protokoll = append(protokoll, fmt.Sprintf("differenz %d", data.BetragCents))
		case string(kasse.EventTypeTagesabschlussErstelltV1):
			protokoll = append(protokoll, "tagesabschluss")
		default:
			protokoll = append(protokoll, evt.Type)
		}
	}
	return protokoll
}

// versuch is one Abschluss attempt: abbruch names the event type whose write fails, vorher books in between.
type versuch struct {
	vorher    func(*testing.T, *repotest.KassenjournalRepo)
	abbruch   string
	ist, soll int
	wantErr   error
}

func bestand(cents int) func(*testing.T, *repotest.KassenjournalRepo) {
	return func(_ *testing.T, journal *repotest.KassenjournalRepo) { journal.SetKassenbestand(cents) }
}

func geldtransit(bestandCents int) func(*testing.T, *repotest.KassenjournalRepo) {
	return func(t *testing.T, journal *repotest.KassenjournalRepo) {
		t.Helper()
		subject := kasse.KassensitzungSubject(testOpenKS.ZNr)
		version, err := journal.GetMaxVersion(context.Background(), subject)
		if err != nil {
			t.Fatalf("max version: %v", err)
		}
		evt, err := kasse.NewGeldtransitGebuchtEvent(subject, 1, "Admin", "6f9619ff-8b86-d011-b42d-00cf4fc964ff", "einlage", 400, "Wechselgeld")
		if err != nil {
			t.Fatalf("geldtransit event: %v", err)
		}
		evt.Version = version + 1
		journal.AddEvent(evt)
		journal.SetKassenbestand(bestandCents)
	}
}

func (v versuch) pruefe(t *testing.T, nr int, journal *repotest.KassenjournalRepo, sitzungen *repotest.KassensitzungenRepo) {
	t.Helper()
	ctx := context.Background()
	if v.vorher != nil {
		v.vorher(t, journal)
	}
	cmd := Command{
		KassenjournalRepo:   &teilfehlerJournalRepo{kassenjournalRepo: journal, failType: v.abbruch},
		KassensitzungenRepo: sitzungen,
		TSERepo:             repotest.NewTSERepo(nil),
		DruckauftragRepo:    repotest.NewDruckauftragRepo(0, nil),
	}
	_, err := cmd.KasseAbschliessen(ctx, 1, "Admin", v.ist, v.soll)
	if !errors.Is(err, v.wantErr) {
		t.Fatalf("Versuch %d: err = %v, want %v", nr, err, v.wantErr)
	}
	if v.wantErr != nil {
		assertSitzungStatus(t, sitzungen, kasse.KassensitzungOffen)
		return
	}
	nachher, err := journal.GetKassenbestand(ctx, testOpenKS.ZNr)
	if err != nil {
		t.Fatalf("Kassenbestand: %v", err)
	}
	if nachher.SollBestandCents != v.ist {
		t.Errorf("Soll nach Differenzen = %d, want Ist %d", nachher.SollBestandCents, v.ist)
	}
}

// The decision between Wiederanlauf and Neuzählung (docs/handbuch.md §3.10). Each row runs its attempts
// against a Bestand of 50000; a Kassensturz reads soll/ist/differenz, with differenz = Soll − Ist.
func TestKasseAbschliessen_Neuzaehlung(t *testing.T) {
	const (
		vorDifferenz      = string(kasse.EventTypeDifferenzSollIstGebuchtV1)
		vorTagesabschluss = string(kasse.EventTypeTagesabschlussErstelltV1)
	)
	cases := []struct {
		name     string
		versuche []versuch
		want     []string
	}{
		{
			"verlorene Antwort vor der Differenz: Kassensturz gilt, Differenz folgt",
			[]versuch{{abbruch: vorDifferenz, ist: 49500, soll: 50000, wantErr: ErrDatabase}, {ist: 49500, soll: 50000}},
			[]string{"sturz 50000/49500/500", "differenz 500", "tagesabschluss"},
		},
		{
			"verlorene Antwort nach der Differenz: keine zweite Differenz, alter Soll zählt nicht",
			[]versuch{{abbruch: vorTagesabschluss, ist: 49500, soll: 50000, wantErr: ErrDatabase}, {ist: 49500, soll: 50000}},
			[]string{"sturz 50000/49500/500", "differenz 500", "tagesabschluss"},
		},
		{
			"korrigierte Zählung vor der Differenz",
			[]versuch{{abbruch: vorDifferenz, ist: 49500, soll: 50000, wantErr: ErrDatabase}, {ist: 49800, soll: 50000}},
			[]string{"sturz 50000/49500/500", "sturz 50000/49800/200", "differenz 200", "tagesabschluss"},
		},
		{
			"korrigierte Zählung nach der Differenz bucht nur den Rest",
			[]versuch{{abbruch: vorTagesabschluss, ist: 49500, soll: 50000, wantErr: ErrDatabase}, {ist: 49800, soll: 49500}},
			[]string{"sturz 50000/49500/500", "differenz 500", "sturz 49500/49800/-300", "differenz -300", "tagesabschluss"},
		},
		{
			"korrigierte Zählung nach der Differenz mit veraltetem Soll",
			[]versuch{{abbruch: vorTagesabschluss, ist: 49500, soll: 50000, wantErr: ErrDatabase}, {ist: 49800, soll: 50000, wantErr: ErrBuchungenNachKassensturz}},
			[]string{"sturz 50000/49500/500", "differenz 500"},
		},
		{
			"Tischzahlung dazwischen: alter Soll scheitert, neue Zählung gelingt",
			[]versuch{
				{abbruch: vorTagesabschluss, ist: 49500, soll: 50000, wantErr: ErrDatabase},
				{vorher: bestand(50350), ist: 49500, soll: 49500, wantErr: ErrBuchungenNachKassensturz},
				{ist: 49850, soll: 49850},
			},
			[]string{"sturz 50000/49500/500", "differenz 500", "sturz 49850/49850/0", "tagesabschluss"},
		},
		{
			"Tischzahlung vor der Differenz, Ist unverändert",
			[]versuch{{abbruch: vorDifferenz, ist: 49500, soll: 50000, wantErr: ErrDatabase}, {vorher: bestand(50350), ist: 49500, soll: 50350}},
			[]string{"sturz 50000/49500/500", "sturz 50350/49500/850", "differenz 850", "tagesabschluss"},
		},
		{
			"Geldtransit dazwischen verlangt einen neuen Kassensturz, auch bei gleichem Soll",
			[]versuch{{abbruch: vorDifferenz, ist: 49500, soll: 50000, wantErr: ErrDatabase}, {vorher: geldtransit(50000), ist: 49500, soll: 50000}},
			[]string{"sturz 50000/49500/500", "geldtransit-gebucht:v1", "sturz 50000/49500/500", "differenz 500", "tagesabschluss"},
		},
		{
			"der letzte Kassensturz gilt: Buchungen davor stören nicht",
			[]versuch{
				{abbruch: vorDifferenz, ist: 49500, soll: 50000, wantErr: ErrDatabase},
				{vorher: geldtransit(50400), abbruch: vorTagesabschluss, ist: 50300, soll: 50400, wantErr: ErrDatabase},
				{ist: 50300, soll: 50300},
			},
			[]string{"sturz 50000/49500/500", "geldtransit-gebucht:v1", "sturz 50400/50300/100", "differenz 100", "tagesabschluss"},
		},
		{
			"veralteter Soll beim ersten Versuch",
			[]versuch{{ist: 49500, soll: 49900, wantErr: ErrBuchungenNachKassensturz}},
			[]string{},
		},
		{
			"negativer Soll nach zu hoher Entnahme",
			[]versuch{{vorher: bestand(-1000), ist: 0, soll: -1000}},
			[]string{"sturz -1000/0/-1000", "differenz -1000", "tagesabschluss"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			journal := repotest.NewKassenjournalRepo(nil, nil)
			journal.SetKassenbestand(50000)
			sitzungen := repotest.NewKassensitzungenRepo(testOpenKS, nil)

			for i, v := range tc.versuche {
				v.pruefe(t, i+1, journal, sitzungen)
			}
			if got := abschlussProtokoll(t, journal); !slices.Equal(got, tc.want) {
				t.Errorf("Journal = %q, want %q", got, tc.want)
			}
		})
	}
}

// An unparsable sum-relevant event aborts the Tagesabschluss without writing its event: wrong Z-Bon
// sums are worse than a blocked Abschluss. Reachable only with a corrupt store.
func TestKasseAbschliessen_KorruptesEventBrichtAbschlussAb(t *testing.T) {
	ctx := context.Background()
	journalMock := repotest.NewKassenjournalRepo(nil, nil)
	journalMock.SetKassenbestand(50000)

	// Korruptes zahlung-kassiert-Event mit ungültigem JSON.
	journalMock.AddEvent(e.Event{
		UserID:   1,
		UserName: "Test",
		Type:     string(kasse.EventTypeZahlungKassiertV1),
		Subject:  kasse.TischSessionSubject(testOpenKS.ZNr, 99),
		Data:     json.RawMessage(`{"fehlerhaft": true`), // ungültiges JSON
	})

	cmd := Command{
		KassenjournalRepo:   journalMock,
		KassensitzungenRepo: repotest.NewKassensitzungenRepo(testOpenKS, nil),
		TSERepo:             repotest.NewTSERepo(nil),
		DruckauftragRepo:    repotest.NewDruckauftragRepo(0, nil),
	}

	_, err := cmd.KasseAbschliessen(ctx, 1, "Admin", 50000, 50000)
	if err == nil {
		t.Error("expected error for corrupt event, got nil")
	}

	// Kein tagesabschluss-Event darf trotz des Fehlers geschrieben worden sein.
	allEvents, readErr := journalMock.ReadKassensitzungEvents(ctx, testOpenKS.ZNr)
	if readErr != nil {
		t.Fatalf("expected no read error, got %v", readErr)
	}
	for _, evt := range allEvents {
		if evt.Type == string(kasse.EventTypeTagesabschlussErstelltV1) {
			t.Errorf("tagesabschluss-Event wurde trotz korruptem Event geschrieben")
		}
	}
}
