package produkt_repo

import (
	"context"
	"errors"
	"time"

	"github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/backend/domain/produkt"
	"github.com/nicograef/jotti/backend/sqlc/dbgen"
)

func (r Repository) GetProdukt(ctx context.Context, id int) (produkt.Produkt, error) {
	row, err := r.q.GetProdukt(ctx, id)
	if err != nil {
		return produkt.Produkt{}, db.Error(err)
	}

	return produktRowToDomain(row)
}

func (r Repository) GetAllProdukte(ctx context.Context) ([]produkt.Produkt, error) {
	rows, err := r.q.GetAlleProdukte(ctx)
	if err != nil {
		return nil, db.Error(err)
	}

	produkte := make([]produkt.Produkt, 0, len(rows))
	for i := range rows {
		p, err := produktRowToDomain(dbgen.GetProduktRow(rows[i]))
		if err != nil {
			return nil, err
		}
		produkte = append(produkte, p)
	}

	return produkte, nil
}

func (r Repository) GetActiveProdukte(ctx context.Context) ([]produkt.Produkt, error) {
	rows, err := r.q.GetAktiveProdukte(ctx)
	if err != nil {
		return nil, db.Error(err)
	}

	produkte := make([]produkt.Produkt, 0, len(rows))
	for i := range rows {
		p, err := produktRowToDomain(dbgen.GetProduktRow(rows[i]))
		if err != nil {
			return nil, err
		}
		produkte = append(produkte, p)
	}

	return produkte, nil
}

// CreateProdukt inserts p together with its Varianten in one transaction.
func (r Repository) CreateProdukt(ctx context.Context, p produkt.Produkt) (int, error) {
	var id int
	err := db.WithTx(ctx, r.db, func(qtx *dbgen.Queries) error {
		var err error
		id, err = qtx.CreateProdukt(ctx, dbgen.CreateProduktParams{
			Name:       p.Name,
			Kategorie:  dbgen.Produktkategorie(p.Kategorie),
			Steuersatz: dbgen.Steuersatz(p.Steuersatz),
			Pfand:      p.Pfand,
			Status:     dbgen.Entitystatus(p.Status),
			CreatedAt:  p.CreatedAt,
			UpdatedAt:  p.UpdatedAt,
		})
		if err != nil {
			return db.Error(err)
		}
		for _, v := range p.Varianten {
			if _, err := createVariante(ctx, qtx, id, v); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (r Repository) UpdateProdukt(ctx context.Context, p produkt.Produkt) error {
	result, err := r.q.UpdateProdukt(ctx, updateProduktParams(p))
	if err != nil {
		return db.Error(err)
	}

	return db.ResultError(result)
}

// VerschiebeProdukt swaps ranks with the adjacent row, inactive ones included; hoch moves towards the list start.
// At a category edge it is a no-op; see docs/handbuch.md §4.1.
func (r Repository) VerschiebeProdukt(ctx context.Context, produktID int, hoch bool) error {
	return db.WithTx(ctx, r.db, func(qtx *dbgen.Queries) error {
		vorher, err := qtx.GetProduktReihenfolge(ctx, produktID)
		if err != nil {
			return db.Error(err)
		}

		if err := qtx.NormalisiereProduktReihenfolge(ctx, vorher.Kategorie); err != nil {
			return db.Error(err)
		}

		aktuell, err := qtx.GetProduktReihenfolge(ctx, produktID)
		if err != nil {
			return db.Error(err)
		}

		nachbarID, nachbarReihenfolge, gefunden, err := produktNachbar(ctx, qtx, aktuell, hoch)
		if err != nil {
			return err
		}
		if !gefunden {
			return nil
		}

		now := time.Now().UTC()
		if err := setProduktReihenfolge(ctx, qtx, produktID, nachbarReihenfolge, now); err != nil {
			return err
		}

		return setProduktReihenfolge(ctx, qtx, nachbarID, aktuell.Reihenfolge, now)
	})
}

// VerschiebeVariante tauscht die Reihenfolge einer Variante mit der ihres
// unmittelbaren Nachbarn im selben Produkt. Verhalten wie VerschiebeProdukt,
// dichte Neunummerierung eingeschlossen.
func (r Repository) VerschiebeVariante(ctx context.Context, varianteID int, hoch bool) error {
	return db.WithTx(ctx, r.db, func(qtx *dbgen.Queries) error {
		vorher, err := qtx.GetVarianteReihenfolge(ctx, varianteID)
		if err != nil {
			return db.Error(err)
		}

		if err := qtx.NormalisiereVarianteReihenfolge(ctx, vorher.ProduktID); err != nil {
			return db.Error(err)
		}

		aktuell, err := qtx.GetVarianteReihenfolge(ctx, varianteID)
		if err != nil {
			return db.Error(err)
		}

		nachbarID, nachbarReihenfolge, gefunden, err := varianteNachbar(ctx, qtx, aktuell, hoch)
		if err != nil {
			return err
		}
		if !gefunden {
			return nil
		}

		now := time.Now().UTC()
		if err := setVarianteReihenfolge(ctx, qtx, varianteID, nachbarReihenfolge, now); err != nil {
			return err
		}

		return setVarianteReihenfolge(ctx, qtx, nachbarID, aktuell.Reihenfolge, now)
	})
}

// produktNachbar liefert id und reihenfolge des angrenzenden Produkts. Das
// Ausbleiben eines Nachbarn ist ein regulärer Randfall (gefunden = false), kein
// Fehler.
func produktNachbar(ctx context.Context, qtx *dbgen.Queries, aktuell dbgen.GetProduktReihenfolgeRow, hoch bool) (int, int, bool, error) {
	if hoch {
		nachbar, err := qtx.GetProduktVorgaenger(ctx, dbgen.GetProduktVorgaengerParams{
			Kategorie:   aktuell.Kategorie,
			Reihenfolge: aktuell.Reihenfolge,
			ID:          aktuell.ID,
		})
		if err != nil {
			return 0, 0, false, ignoriereRandfall(err)
		}
		return nachbar.ID, nachbar.Reihenfolge, true, nil
	}

	nachbar, err := qtx.GetProduktNachfolger(ctx, dbgen.GetProduktNachfolgerParams{
		Kategorie:   aktuell.Kategorie,
		Reihenfolge: aktuell.Reihenfolge,
		ID:          aktuell.ID,
	})
	if err != nil {
		return 0, 0, false, ignoriereRandfall(err)
	}
	return nachbar.ID, nachbar.Reihenfolge, true, nil
}

func varianteNachbar(ctx context.Context, qtx *dbgen.Queries, aktuell dbgen.GetVarianteReihenfolgeRow, hoch bool) (int, int, bool, error) {
	if hoch {
		nachbar, err := qtx.GetVarianteVorgaenger(ctx, dbgen.GetVarianteVorgaengerParams{
			ProduktID:   aktuell.ProduktID,
			Reihenfolge: aktuell.Reihenfolge,
			ID:          aktuell.ID,
		})
		if err != nil {
			return 0, 0, false, ignoriereRandfall(err)
		}
		return nachbar.ID, nachbar.Reihenfolge, true, nil
	}

	nachbar, err := qtx.GetVarianteNachfolger(ctx, dbgen.GetVarianteNachfolgerParams{
		ProduktID:   aktuell.ProduktID,
		Reihenfolge: aktuell.Reihenfolge,
		ID:          aktuell.ID,
	})
	if err != nil {
		return 0, 0, false, ignoriereRandfall(err)
	}
	return nachbar.ID, nachbar.Reihenfolge, true, nil
}

// ignoriereRandfall macht aus "kein Nachbar vorhanden" ein nil-Ergebnis und
// lässt jeden anderen Datenbankfehler durch.
func ignoriereRandfall(err error) error {
	mapped := db.Error(err)
	if errors.Is(mapped, db.ErrNotFound) {
		return nil
	}
	return mapped
}

func setProduktReihenfolge(ctx context.Context, qtx *dbgen.Queries, id int, reihenfolge int, aktualisiert time.Time) error {
	result, err := qtx.SetProduktReihenfolge(ctx, dbgen.SetProduktReihenfolgeParams{
		Reihenfolge: reihenfolge,
		UpdatedAt:   aktualisiert,
		ID:          id,
	})
	if err != nil {
		return db.Error(err)
	}
	return db.ResultError(result)
}

func setVarianteReihenfolge(ctx context.Context, qtx *dbgen.Queries, id int, reihenfolge int, aktualisiert time.Time) error {
	result, err := qtx.SetVarianteReihenfolge(ctx, dbgen.SetVarianteReihenfolgeParams{
		Reihenfolge: reihenfolge,
		UpdatedAt:   aktualisiert,
		ID:          id,
	})
	if err != nil {
		return db.Error(err)
	}
	return db.ResultError(result)
}

// DeleteProduktMitVarianten writes the status transitions of a produkt whose Delete() the caller
// already applied, together with its varianten, in one transaction. Every Pfand-Verknüpfung on one
// of the varianten goes in the same transaction.
func (r Repository) DeleteProduktMitVarianten(ctx context.Context, p produkt.Produkt) error {
	return db.WithTx(ctx, r.db, func(qtx *dbgen.Queries) error {
		for i := range p.Varianten {
			if err := deleteVariante(ctx, qtx, p.Varianten[i]); err != nil {
				return err
			}
		}

		result, err := qtx.UpdateProdukt(ctx, updateProduktParams(p))
		if err != nil {
			return db.Error(err)
		}
		return db.ResultError(result)
	})
}

// SortiereVariantenAlphabetisch needs no explicit transaction: a single UPDATE is atomic.
func (r Repository) SortiereVariantenAlphabetisch(ctx context.Context, produktID int) error {
	err := r.q.SortiereVariantenAlphabetisch(ctx, dbgen.SortiereVariantenAlphabetischParams{
		UpdatedAt: time.Now().UTC(),
		ProduktID: produktID,
	})
	if err != nil {
		return db.Error(err)
	}
	return nil
}

func updateProduktParams(p produkt.Produkt) dbgen.UpdateProduktParams {
	return dbgen.UpdateProduktParams{
		Name:       p.Name,
		Kategorie:  dbgen.Produktkategorie(p.Kategorie),
		Steuersatz: dbgen.Steuersatz(p.Steuersatz),
		Pfand:      p.Pfand,
		Status:     dbgen.Entitystatus(p.Status),
		UpdatedAt:  p.UpdatedAt,
		ID:         p.ID,
	}
}

func updateVarianteParams(v produkt.Variante) dbgen.UpdateVarianteParams {
	return dbgen.UpdateVarianteParams{
		Name:            v.Name,
		PreisCents:      v.PreisCents,
		Status:          dbgen.Entitystatus(v.Status),
		UpdatedAt:       v.UpdatedAt,
		ID:              v.ID,
		PfandVarianteID: toNullInt32(v.PfandVarianteID),
	}
}
