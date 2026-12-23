package application

import (
	"cmp"
	"context"
	"slices"

	"github.com/nicograef/jotti/backend/domain/event"
	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/domain/tisch"
	"github.com/nicograef/jotti/backend/internal/logging"
	"github.com/nicograef/jotti/backend/repository/kassenjournal_repo"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

// TischStateView is the Tisch as the requesting Servicekraft sees it: Eigene and AnzahlEigeneOffen
// follow kasse.IstEigenePosition, so the frontend needs no notion of "mine".
type TischStateView struct {
	TischID              int
	TischName            string
	SaldoCents           int
	UnbezahltePositionen []UnbezahltePosition
	AnzahlEigeneOffen    int
}

// AktiverTisch is a tile of the Tischübersicht; AnzahlEigeneOffen counts as in TischStateView.
type AktiverTisch struct {
	ID                int
	Name              string
	SaldoCents        int
	AnzahlEigeneOffen int
}

type UnbezahltePosition struct {
	kasse.Position
	Eigene bool
}

func unbezahltePositionenFuer(state kasse.TischSession, userID int) []UnbezahltePosition {
	var positionen []UnbezahltePosition
	for _, pos := range state.UnbezahltePositionen {
		positionen = append(positionen, UnbezahltePosition{Position: pos, Eigene: kasse.IstEigenePosition(pos, userID)})
	}
	return positionen
}

type tischQueryRepo interface {
	GetTisch(ctx context.Context, id int) (tisch.Tisch, error)
}

type eventQueryRepo interface {
	ReadTischSession(ctx context.Context, subject string) (kasse.TischSession, error)
	ReadAktiveTischStates(ctx context.Context, kassensitzungNr int) ([]kassenjournal_repo.AktiverTischState, error)
	ReadEventsBySubject(ctx context.Context, subject string) ([]event.Event, error)
}

type Query struct {
	TischRepo           tischQueryRepo
	EventRepo           eventQueryRepo
	KassensitzungenRepo kassensitzungenRepo
}

func (q Query) aktiveKassensitzungNr(ctx context.Context) (int, error) {
	ks, err := q.KassensitzungenRepo.GetAktiveKassensitzung(ctx)
	if err != nil {
		return 0, err
	}
	if ks == nil {
		return 0, nil
	}
	return ks.ZNr, nil
}

func (q Query) GetTischState(ctx context.Context, tischID int, userID int) (TischStateView, error) {
	log := logging.FromContext(ctx)

	gefunden, err := q.TischRepo.GetTisch(ctx, tischID)
	if err != nil {
		return TischStateView{}, fromRepositoryError(err, log, tischID)
	}

	kassensitzungNr, err := q.aktiveKassensitzungNr(ctx)
	if err != nil {
		log.Error("Failed to get aktive kassensitzung", "error", err, "tisch_id", tischID)
		return TischStateView{}, ErrDatabase
	}

	subject := kasse.TischSessionSubject(kassensitzungNr, tischID)

	state, err := q.EventRepo.ReadTischSession(ctx, subject)
	if err != nil {
		log.Error("Failed to read tisch session", "error", err, "tisch_id", tischID)
		return TischStateView{}, ErrDatabase
	}

	log.Info("Retrieved tisch state", "tisch_id", tischID, "saldo_cents", state.SaldoCents)
	return TischStateView{
		TischID:              gefunden.ID,
		TischName:            gefunden.Name,
		SaldoCents:           state.SaldoCents,
		UnbezahltePositionen: unbezahltePositionenFuer(state, userID),
		AnzahlEigeneOffen:    kasse.AnzahlEigeneOffenePositionen(state, userID),
	}, nil
}

// GetAktiveTische lists the Tische with own open positions first, both groups by name.
func (q Query) GetAktiveTische(ctx context.Context, userID int) ([]AktiverTisch, error) {
	log := logging.FromContext(ctx)

	kassensitzungNr, err := q.aktiveKassensitzungNr(ctx)
	if err != nil {
		log.Error("Failed to get aktive kassensitzung", "error", err, "user_id", userID)
		return nil, ErrDatabase
	}

	states, err := q.EventRepo.ReadAktiveTischStates(ctx, kassensitzungNr)
	if err != nil {
		log.Error("Failed to read aktive tisch states", "error", err, "user_id", userID)
		return nil, ErrDatabase
	}

	tische := make([]AktiverTisch, 0, len(states))
	for _, state := range states {
		session := kasse.TischSession{UnbezahltePositionen: state.UnbezahltePositionen}
		tische = append(tische, AktiverTisch{
			ID:                state.TischID,
			Name:              state.Name,
			SaldoCents:        state.SaldoCents,
			AnzahlEigeneOffen: kasse.AnzahlEigeneOffenePositionen(session, userID),
		})
	}
	sortiereAktiveTische(tische)

	log.Info("Retrieved aktive tische", "user_id", userID, "count", len(tische))
	return tische, nil
}

// sortiereAktiveTische compares names in German with numbers by value: "Tisch 2" precedes "Tisch 10".
func sortiereAktiveTische(tische []AktiverTisch) {
	namen := collate.New(language.German, collate.Numeric)
	rang := func(t AktiverTisch) int {
		if t.AnzahlEigeneOffen > 0 {
			return 0
		}
		return 1
	}
	slices.SortFunc(tische, func(a, b AktiverTisch) int {
		return cmp.Or(cmp.Compare(rang(a), rang(b)), namen.CompareString(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})
}

func (q Query) GetTischHistorie(ctx context.Context, tischID int) ([]kasse.HistorieEintrag, error) {
	log := logging.FromContext(ctx)

	kassensitzungNr, err := q.aktiveKassensitzungNr(ctx)
	if err != nil {
		log.Error("Failed to get aktive kassensitzung for historie", "error", err, "tisch_id", tischID)
		return nil, ErrDatabase
	}

	subject := kasse.TischSessionSubject(kassensitzungNr, tischID)
	events, err := q.EventRepo.ReadEventsBySubject(ctx, subject)
	if err != nil {
		log.Error("Failed to read events for tisch", "error", err, "tisch_id", tischID)
		return nil, ErrDatabase
	}

	historie, err := kasse.GetHistorieFromEvents(events)
	if err != nil {
		log.Error("Failed to build historie from events", "tisch_id", tischID, "error", err)
		return nil, err
	}

	log.Info("Retrieved historie for tisch", "tisch_id", tischID, "historie_count", len(historie))
	return historie, nil
}
