package application

import (
	"context"
	"errors"

	"github.com/nicograef/jotti/backend/domain/tisch"
	"github.com/nicograef/jotti/backend/internal/logging"
)

type tischRepo interface {
	GetTisch(ctx context.Context, id int) (tisch.Tisch, error)
	GetAlleTische(ctx context.Context) ([]tisch.Tisch, error)
	CreateTisch(ctx context.Context, t tisch.Tisch) (int, error)
	CreateTische(ctx context.Context, tische []tisch.Tisch) ([]int, error)
	UpdateTisch(ctx context.Context, t tisch.Tisch) error
	AendereStatus(ctx context.Context, t tisch.Tisch, saldoSchutz bool) error
}

type favoritRepo interface {
	Add(ctx context.Context, userID, tischID int) error
	Remove(ctx context.Context, userID, tischID int) error
}

type Command struct {
	TischRepo   tischRepo
	FavoritRepo favoritRepo
}

func (c Command) FavoritHinzufuegen(ctx context.Context, userID, tischID int) error {
	log := logging.FromContext(ctx)

	t, err := c.TischRepo.GetTisch(ctx, tischID)
	if err != nil {
		return fromRepositoryError(err, log, tischID)
	}

	if t.Status != tisch.ActiveStatus {
		log.Warn("Tisch is not active", "tisch_id", tischID, "status", string(t.Status))
		return ErrTischNotActive
	}

	if err := c.FavoritRepo.Add(ctx, userID, tischID); err != nil {
		log.Error("Failed to add favorit", "error", err, "user_id", userID, "tisch_id", tischID)
		return ErrDatabase
	}

	log.Info("Favorit added", "user_id", userID, "tisch_id", tischID)
	return nil
}

func (c Command) FavoritEntfernen(ctx context.Context, userID, tischID int) error {
	log := logging.FromContext(ctx)

	if err := c.FavoritRepo.Remove(ctx, userID, tischID); err != nil {
		log.Error("Failed to remove favorit", "error", err, "user_id", userID, "tisch_id", tischID)
		return ErrDatabase
	}

	log.Info("Favorit removed", "user_id", userID, "tisch_id", tischID)
	return nil
}

func (c Command) TischErstellen(ctx context.Context, name string) (int, error) {
	log := logging.FromContext(ctx)

	tisch, err := tisch.NewTisch(name)
	if err != nil {
		log.Warn("Invalid tisch data", "error", err, "tisch_name", name)
		return 0, ErrInvalidTischData
	}

	id, err := c.TischRepo.CreateTisch(ctx, tisch)
	if err != nil {
		return 0, fromRepositoryError(err, log, 0)
	}

	log.Info("Tisch created", "tisch_id", id)
	return id, nil
}

// TischeErstellen creates anzahl numbered Tische, or none. The numbers continue the existing series;
// a name taken in the meantime fails the whole batch with ErrTischAlreadyExists.
func (c Command) TischeErstellen(ctx context.Context, basis string, anzahl int) ([]int, error) {
	log := logging.FromContext(ctx)

	alle, err := c.TischRepo.GetAlleTische(ctx)
	if err != nil {
		return nil, fromRepositoryError(err, log, 0)
	}
	vorhandene := make([]string, 0, len(alle))
	for _, t := range alle {
		vorhandene = append(vorhandene, t.Name)
	}

	tische := make([]tisch.Tisch, 0, anzahl)
	for _, name := range tisch.NaechsteNamen(basis, anzahl, vorhandene) {
		t, err := tisch.NewTisch(name)
		if err != nil {
			log.Warn("Invalid tisch data", "error", err, "tisch_name", name)
			return nil, ErrInvalidTischData
		}
		tische = append(tische, t)
	}

	ids, err := c.TischRepo.CreateTische(ctx, tische)
	if err != nil {
		return nil, fromRepositoryError(err, log, 0)
	}

	log.Info("Tische created", "tisch_ids", ids)
	return ids, nil
}

func (c Command) TischAktualisieren(ctx context.Context, id int, name string) error {
	log := logging.FromContext(ctx)

	tisch, err := c.TischRepo.GetTisch(ctx, id)
	if err != nil {
		return fromRepositoryError(err, log, id)
	}

	err = tisch.Rename(name)
	if err != nil {
		log.Warn("Invalid tisch data for update", "error", err, "tisch_id", id)
		return ErrInvalidTischData
	}

	err = c.TischRepo.UpdateTisch(ctx, tisch)
	if err != nil {
		return fromRepositoryError(err, log, id)
	}

	log.Info("Tisch updated", "tisch_id", id)
	return nil
}

func (c Command) TischAktivieren(ctx context.Context, id int) error {
	return c.applyTischStatusChange(ctx, id, false, "Tisch activated", func(t *tisch.Tisch) { t.Activate() })
}

func (c Command) TischDeaktivieren(ctx context.Context, id int) error {
	return c.applyTischStatusChange(ctx, id, true, "Tisch deactivated", func(t *tisch.Tisch) { t.Deactivate() })
}

func (c Command) TischLoeschen(ctx context.Context, id int) error {
	return c.applyTischStatusChange(ctx, id, true, "Tisch deleted", func(t *tisch.Tisch) { t.Delete() })
}

// applyTischStatusChange lehnt bei guardSaldo (Deaktivieren, Löschen) einen
// Tisch mit offenem Saldo in der offenen Kassensitzung ab — das Backend erzwingt
// den Schutz unabhängig davon, was das Frontend anbietet.
func (c Command) applyTischStatusChange(ctx context.Context, id int, guardSaldo bool, successMsg string, action func(*tisch.Tisch)) error {
	log := logging.FromContext(ctx)

	t, err := c.TischRepo.GetTisch(ctx, id)
	if err != nil {
		return fromRepositoryError(err, log, id)
	}

	action(&t)

	if err := c.TischRepo.AendereStatus(ctx, t, guardSaldo); err != nil {
		if errors.Is(err, tisch.ErrOffenerSaldo) {
			log.Warn("Cannot change status of tisch with open saldo", "tisch_id", id)
			return ErrTischSaldoOffen
		}
		return fromRepositoryError(err, log, id)
	}
	log.Info(successMsg, "tisch_id", id)
	return nil
}
