package application

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/backend/domain/betreiber"
	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/domain/tse"
	"github.com/nicograef/jotti/backend/internal/logging"
	"github.com/nicograef/jotti/backend/repository/repotest"
)

var testOpenKS = &kasse.Kassensitzung{
	ZNr:       1,
	Status:    kasse.KassensitzungOffen,
	CreatedAt: time.Now().UTC(),
	UpdatedAt: time.Now().UTC(),
}

// tseGate is a TSE fake for the Kassenabschluss gate: the session's open Signaturaufträge and the
// active Störung.
func tseGate(staende []tse.SignaturauftragStand, stoerung *tse.Stoerung) *repotest.TSERepo {
	repo := repotest.NewTSERepo(nil)
	repo.SetOffeneAuftraege(staende)
	repo.SetAktiveStoerung(stoerung)
	return repo
}

func newTestCommand(ks *kasse.Kassensitzung) Command {
	journalMock := repotest.NewKassenjournalRepo(nil, nil)
	sitzungMock := repotest.NewKassensitzungenRepo(ks, nil)
	return Command{
		KassenjournalRepo:   journalMock,
		KassensitzungenRepo: sitzungMock,
		BetreiberRepo:       repotest.NewBetreiberRepo(&betreiber.Betreiber{Vereinsname: "TestVerein", Strasse: "Teststraße 1", Plz: "12345", Ort: "Teststadt", UpdatedAt: time.Now()}, nil),
		TSERepo:             repotest.NewTSERepo(nil),
		DruckauftragRepo:    repotest.NewDruckauftragRepo(0, nil),
	}
}

func TestKassensitzungEroeffnen(t *testing.T) {
	ctx := context.Background()
	cmd := newTestCommand(nil) // no open KS
	journal := repotest.NewKassenjournalRepo(nil, nil)
	cmd.KassenjournalRepo = journal

	zNr, err := cmd.KassensitzungEroeffnen(ctx, 1, "Admin", "Vereinsfest 2026", 10000)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if zNr != 1 {
		t.Errorf("expected z_nr 1, got %d", zNr)
	}

	events, err := journal.ReadEventsBySubject(ctx, "kassensitzung-1")
	if err != nil {
		t.Fatalf("read events: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].Type != "kassensitzung-eroeffnet:v1" || events[0].Version != 1 {
		t.Errorf("type = %q, version = %d, want kassensitzung-eroeffnet:v1 and 1", events[0].Type, events[0].Version)
	}
	var data kasse.KassensitzungEroeffnetV1Data
	if err := json.Unmarshal(events[0].Data, &data); err != nil {
		t.Fatalf("event data: %v", err)
	}
	if data.BetragCents != 10000 || data.Bezeichnung != "Vereinsfest 2026" || data.EroeffnetVon != 1 {
		t.Errorf("data = %+v, want betragCents 10000, bezeichnung Vereinsfest 2026, eroeffnetVon 1", data)
	}
}

func TestKassensitzungEroeffnen_BetreiberNichtKonfiguriert(t *testing.T) {
	ctx := context.Background()
	cmd := Command{
		KassenjournalRepo:   repotest.NewKassenjournalRepo(nil, nil),
		KassensitzungenRepo: repotest.NewKassensitzungenRepo(nil, nil),
		BetreiberRepo:       repotest.NewBetreiberRepo(nil, nil),
	}

	_, err := cmd.KassensitzungEroeffnen(ctx, 1, "Admin", "Vereinsfest 2026", 10000)
	if !errors.Is(err, ErrBetreiberNichtKonfiguriert) {
		t.Errorf("expected ErrBetreiberNichtKonfiguriert, got %v", err)
	}
}

func TestKassensitzungEroeffnen_BetreiberDatabaseError(t *testing.T) {
	ctx := context.Background()
	cmd := Command{
		KassenjournalRepo:   repotest.NewKassenjournalRepo(nil, nil),
		KassensitzungenRepo: repotest.NewKassensitzungenRepo(nil, nil),
		BetreiberRepo:       repotest.NewBetreiberRepo(nil, db.ErrDatabase),
	}

	_, err := cmd.KassensitzungEroeffnen(ctx, 1, "Admin", "Vereinsfest 2026", 10000)
	if !errors.Is(err, ErrDatabase) {
		t.Errorf("expected ErrDatabase, got %v", err)
	}
}

func TestKassensitzungEroeffnen_AlreadyOpen(t *testing.T) {
	ctx := context.Background()
	cmd := newTestCommand(testOpenKS)

	_, err := cmd.KassensitzungEroeffnen(ctx, 1, "Admin", "Vereinsfest 2026", 10000)
	if !errors.Is(err, ErrKasseAlreadyOpen) {
		t.Errorf("expected ErrKasseAlreadyOpen, got %v", err)
	}
}

// A concurrent open that passed the active-session check hits idx_kassensitzungen_eine_aktiv.
func TestKassensitzungEroeffnen_ParalleleEroeffnung(t *testing.T) {
	ctx := context.Background()
	cmd := newTestCommand(nil)
	cmd.KassenjournalRepo = repotest.NewKassenjournalRepo(nil, db.ErrAlreadyExists)

	_, err := cmd.KassensitzungEroeffnen(ctx, 1, "Admin", "Vereinsfest 2026", 10000)
	if !errors.Is(err, ErrKasseAlreadyOpen) {
		t.Errorf("expected ErrKasseAlreadyOpen, got %v", err)
	}
}

func TestGeldtransitBuchen(t *testing.T) {
	tests := []struct {
		richtung    string
		betragCents int
		kommentar   string
	}{
		{richtung: "einlage", betragCents: 10000, kommentar: "Wechselgeld nachgelegt"},
		{richtung: "entnahme", betragCents: 2500, kommentar: "Abschöpfung"},
	}
	for _, tt := range tests {
		t.Run(tt.richtung, func(t *testing.T) {
			ctx := context.Background()
			cmd := newTestCommand(testOpenKS)
			journal := repotest.NewKassenjournalRepo(nil, nil)
			cmd.KassenjournalRepo = journal

			if err := cmd.GeldtransitBuchen(ctx, 1, "Admin", "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", tt.richtung, tt.betragCents, tt.kommentar); err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			events, err := journal.ReadEventsBySubject(ctx, "kassensitzung-1")
			if err != nil {
				t.Fatalf("read events: %v", err)
			}
			if len(events) != 1 || events[0].Type != "geldtransit-gebucht:v1" {
				t.Fatalf("expected one geldtransit-gebucht:v1 event, got %+v", events)
			}
			var data kasse.GeldtransitGebuchtV1Data
			if err := json.Unmarshal(events[0].Data, &data); err != nil {
				t.Fatalf("event data: %v", err)
			}
			want := kasse.GeldtransitGebuchtV1Data{GeldtransitID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", Richtung: tt.richtung, BetragCents: tt.betragCents, Kommentar: tt.kommentar, GebuchtVon: 1}
			if data != want {
				t.Errorf("data = %+v, want %+v", data, want)
			}
		})
	}
}

// Eine Buchung in eine Sitzung im Zwischenstatus wird mit ErrKasseWirdAbgeschlossen abgelehnt.
func TestGeldtransitBuchen_WirdAbgeschlossen(t *testing.T) {
	ctx := context.Background()
	imAbschluss := &kasse.Kassensitzung{ZNr: 1, Status: kasse.KassensitzungWirdAbgeschlossen, CreatedAt: time.Now().UTC()}
	cmd := newTestCommand(imAbschluss)

	err := cmd.GeldtransitBuchen(ctx, 1, "Admin", "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "einlage", 1000, "Wechselgeld")
	if !errors.Is(err, ErrKasseWirdAbgeschlossen) {
		t.Fatalf("expected ErrKasseWirdAbgeschlossen, got %v", err)
	}
}

// Eröffnen ohne konfigurierte TSE wird nicht gesperrt, aber im Log vermerkt.
func TestKassensitzungEroeffnen_OhneTSE_LoggtWarnung(t *testing.T) {
	var logbuf bytes.Buffer
	ctx := logging.WithContext(context.Background(), logging.New(&logbuf))
	cmd := newTestCommand(nil) // TSE-Fake ohne Konfiguration

	zNr, err := cmd.KassensitzungEroeffnen(ctx, 1, "Admin", "Vereinsfest 2026", 10000)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	var warnLine string
	for line := range strings.SplitSeq(strings.TrimSpace(logbuf.String()), "\n") {
		if strings.Contains(line, `"level":"WARN"`) && strings.Contains(line, "ohne TSE-Konfiguration") {
			warnLine = line
		}
	}
	if warnLine == "" {
		t.Fatalf("expected warning about missing TSE-Konfiguration, got logs: %s", logbuf.String())
	}
	if !strings.Contains(warnLine, fmt.Sprintf(`"z_nr":%d`, zNr)) {
		t.Errorf("expected z_nr %d in warning, got: %s", zNr, warnLine)
	}
}
