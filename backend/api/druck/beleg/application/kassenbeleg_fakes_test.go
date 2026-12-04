package application

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/nicograef/jotti/backend/domain/betreiber"
	"github.com/nicograef/jotti/backend/domain/druckstation"
	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/domain/tisch"
	"github.com/nicograef/jotti/backend/domain/tse"
	"github.com/nicograef/jotti/backend/repository/repotest"
)

const testKassensitzungNr = 1

var testOpenKS = &kasse.Kassensitzung{
	ZNr:    testKassensitzungNr,
	Status: kasse.KassensitzungOffen,
}

var testActiveTisch = tisch.Tisch{
	ID:        1,
	Name:      "Tisch 1",
	Status:    tisch.ActiveStatus,
	CreatedAt: time.Now().UTC(),
	UpdatedAt: time.Now().UTC(),
}

var kassenbelegStationen = map[string]druckstation.Druckstation{
	"kassenbeleg": {DruckerIP: "192.168.1.80"},
}

// tseMitAuftraegen is a TSE fake with an initialised Kassenidentitaet and the Signaturauftrag of each
// event ID in staende.
func tseMitAuftraegen(staende map[int]tse.SignaturauftragStand) *repotest.TSERepo {
	repo := repotest.NewTSERepo(nil)
	repo.SetKassenidentitaet(tse.Kassenidentitaet{})
	for eventID, stand := range staende {
		repo.SetAuftragZuEvent(eventID, stand)
	}
	return repo
}

// belegZahlungFixture liefert einen Event-Mock mit einer kassierten Zahlung
// (Event-ID 1) und deren zahlungId — Fixture der Signaturstatus-Belegtests.
func belegZahlungFixture(t *testing.T) (*repotest.KassenjournalRepo, string) {
	t.Helper()
	eventMock := repotest.NewKassenjournalRepo(nil, nil)
	return eventMock, repotest.AddZahlung(t, eventMock, testKassensitzungNr, testActiveTisch.ID) // Event-ID 1
}

func belegTestCommand(eventMock *repotest.KassenjournalRepo, tseRepo *repotest.TSERepo, auftragMock *repotest.DruckauftragRepo) Command {
	return Command{
		EventRepo:           eventMock,
		KassensitzungenRepo: repotest.NewKassensitzungenRepo(testOpenKS, nil),
		DruckstationRepo:    repotest.NewDruckstationRepo(kassenbelegStationen, nil, nil),
		BetreiberRepo:       belegTestBetreiberMock(),
		DruckauftragRepo:    auftragMock,
		TSERepo:             tseRepo,
	}
}

func belegTestBetreiberMock() *repotest.BetreiberRepo {
	return repotest.NewBetreiberRepo(&betreiber.Betreiber{
		Vereinsname: "SV Musterstadt",
		Strasse:     "Musterstrasse 1",
		Plz:         "12345",
		Ort:         "Musterstadt",
		UpdatedAt:   time.Now(),
	}, nil)
}

// pfandBelegFixture stores a Rückgabe of two glasses (event ID 1) and the cancellation of one (event ID 2).
func pfandBelegFixture(t *testing.T) (cmd Command, auftragMock *repotest.DruckauftragRepo, rueckgabeID, stornierungID string) {
	t.Helper()
	eventMock := repotest.NewKassenjournalRepo(nil, nil)
	rueckgabeID, stornierungID = repotest.AddPfandrueckgabeMitStorno(t, eventMock, testKassensitzungNr)
	auftragMock = repotest.NewDruckauftragRepo(0, nil)
	cmd = belegTestCommand(eventMock, tseMitAuftraegen(nil), auftragMock)
	return cmd, auftragMock, rueckgabeID, stornierungID
}

func pfandBelegPayload(t *testing.T, auftragMock *repotest.DruckauftragRepo) string {
	t.Helper()
	if len(auftragMock.Eingereiht()) != 1 {
		t.Fatalf("erwartet 1 Druckauftrag, eingereiht: %d", len(auftragMock.Eingereiht()))
	}
	payload, err := base64.StdEncoding.DecodeString(auftragMock.Eingereiht()[0].Payload)
	if err != nil {
		t.Fatalf("payload: %v", err)
	}
	return string(payload)
}
