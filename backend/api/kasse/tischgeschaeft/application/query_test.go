package application

import (
	"context"
	"slices"
	"testing"

	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/domain/tisch"
	"github.com/nicograef/jotti/backend/repository/repotest"
)

func TestGetTischState(t *testing.T) {
	positions := []kasse.Position{
		{PositionID: "p1", ProduktName: "Cola", VarianteName: "0,5l", EinzelpreisCents: 350, Menge: 2, BestellerUserID: 5, BestellerName: "Anna"},
	}
	eventMock := repotest.NewKassenjournalRepo(nil, nil)
	sitzungMock := repotest.NewKassensitzungenRepo(&kasse.Kassensitzung{ZNr: 1, Status: kasse.KassensitzungOffen}, nil)
	subject := kasse.TischSessionSubject(1, 1)
	eventMock.SetTischSession(subject, kasse.TischSession{
		SaldoCents:           700,
		UnbezahltePositionen: positions,
		GesamtZahlungenCents: 0,
	})
	query := Query{
		TischRepo:           repotest.NewTischRepo([]tisch.Tisch{{ID: 1, Name: "Tisch 1", Status: tisch.ActiveStatus}}, nil),
		EventRepo:           eventMock,
		KassensitzungenRepo: sitzungMock,
	}

	state, err := query.GetTischState(context.Background(), 1, 5)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if state.SaldoCents != 700 {
		t.Errorf("expected saldo 700, got %d", state.SaldoCents)
	}
	if len(state.UnbezahltePositionen) != 1 {
		t.Fatalf("expected 1 unbezahlte position, got %d", len(state.UnbezahltePositionen))
	}
	if state.UnbezahltePositionen[0].Menge != 2 {
		t.Errorf("expected menge 2, got %d", state.UnbezahltePositionen[0].Menge)
	}
	if state.UnbezahltePositionen[0].BestellerName != "Anna" {
		t.Errorf("expected besteller Anna, got %q", state.UnbezahltePositionen[0].BestellerName)
	}
	// Anna hat eigene offene Positionen an diesem Tisch.
	if state.AnzahlEigeneOffen != 1 || !state.UnbezahltePositionen[0].Eigene {
		t.Errorf("expected Anna's position to count as her own, got %d / %+v", state.AnzahlEigeneOffen, state.UnbezahltePositionen[0])
	}

	// Eine andere Servicekraft (ohne eigene Positionen) sieht den Tisch als erledigt.
	stateAndere, err := query.GetTischState(context.Background(), 1, 99)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if stateAndere.AnzahlEigeneOffen != 0 || stateAndere.UnbezahltePositionen[0].Eigene {
		t.Errorf("expected no own positions for another servicekraft, got %d / %+v", stateAndere.AnzahlEigeneOffen, stateAndere.UnbezahltePositionen[0])
	}
}

func TestGetTischState_NoState(t *testing.T) {
	eventMock := repotest.NewKassenjournalRepo(nil, nil)
	sitzungMock := repotest.NewKassensitzungenRepo(&kasse.Kassensitzung{ZNr: 1, Status: kasse.KassensitzungOffen}, nil)
	query := Query{
		TischRepo:           repotest.NewTischRepo([]tisch.Tisch{{ID: 999, Name: "Tisch 999", Status: tisch.ActiveStatus}}, nil),
		EventRepo:           eventMock,
		KassensitzungenRepo: sitzungMock,
	}

	state, err := query.GetTischState(context.Background(), 999, 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if state.SaldoCents != 0 {
		t.Errorf("expected saldo 0, got %d", state.SaldoCents)
	}
	if state.UnbezahltePositionen != nil {
		t.Errorf("expected nil unbezahlt, got %v", state.UnbezahltePositionen)
	}
}

func TestGetAktiveTische(t *testing.T) {
	position := func(id string, bestellerUserID int) kasse.Position {
		return kasse.Position{PositionID: id, EinzelpreisCents: 350, Menge: 1, BestellerUserID: bestellerUserID}
	}
	eventMock := repotest.NewKassenjournalRepo(nil, nil)
	for id, name := range map[int]string{1: "Tisch 10", 2: "Tisch 2", 3: "Zelt A1", 4: "Tisch 12", 5: "Tisch 3", 6: "Ährenbar"} {
		eventMock.SetTischName(id, name)
	}
	eventMock.SetTischSession(kasse.TischSessionSubject(1, 4), kasse.TischSession{
		SaldoCents: 1050, UnbezahltePositionen: []kasse.Position{position("p1", 7), position("p2", 7), position("p3", 8)},
	})
	eventMock.SetTischSession(kasse.TischSessionSubject(1, 5), kasse.TischSession{
		SaldoCents: 350, UnbezahltePositionen: []kasse.Position{position("p4", 7)},
	})
	eventMock.SetTischSession(kasse.TischSessionSubject(1, 1), kasse.TischSession{
		SaldoCents: 700, UnbezahltePositionen: []kasse.Position{position("p5", 8), position("p6", 8)},
	})
	query := Query{
		TischRepo:           repotest.NewTischRepo(nil, nil),
		EventRepo:           eventMock,
		KassensitzungenRepo: repotest.NewKassensitzungenRepo(&kasse.Kassensitzung{ZNr: 1, Status: kasse.KassensitzungOffen}, nil),
	}

	got, err := query.GetAktiveTische(context.Background(), 7)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	want := []AktiverTisch{
		{ID: 5, Name: "Tisch 3", SaldoCents: 350, AnzahlEigeneOffen: 1},
		{ID: 4, Name: "Tisch 12", SaldoCents: 1050, AnzahlEigeneOffen: 2},
		{ID: 6, Name: "Ährenbar"},
		{ID: 2, Name: "Tisch 2"},
		{ID: 1, Name: "Tisch 10", SaldoCents: 700},
		{ID: 3, Name: "Zelt A1"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("GetAktiveTische:\n got  %+v\n want %+v", got, want)
	}
}

func TestGetTischHistorie_ReturnsEmptyForTischWithNoEvents(t *testing.T) {
	eventMock := repotest.NewKassenjournalRepo(nil, nil)
	sitzungMock := repotest.NewKassensitzungenRepo(&kasse.Kassensitzung{ZNr: 1, Status: kasse.KassensitzungOffen}, nil)
	query := Query{
		TischRepo:           repotest.NewTischRepo(nil, nil),
		EventRepo:           eventMock,
		KassensitzungenRepo: sitzungMock,
	}

	historie, err := query.GetTischHistorie(context.Background(), 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(historie) != 0 {
		t.Errorf("expected empty historie, got %d entries", len(historie))
	}
}
