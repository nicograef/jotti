package kassensitzungen_repo

import (
	"context"
	"database/sql"
	"errors"

	"github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/domain/reporting"
)

func (r Repository) GetAllKassensitzungen(ctx context.Context) ([]kasse.Kassensitzung, error) {
	rows, err := r.q.GetAllKassensitzungen(ctx)
	if err != nil {
		return nil, db.Error(err)
	}

	kassensitzungen := make([]kasse.Kassensitzung, 0, len(rows))
	for _, row := range rows {
		kassensitzungen = append(kassensitzungen, kassensitzungRowToDomain(row))
	}

	return kassensitzungen, nil
}

// GetAbgeschlosseneKassensitzungen excludes the transient 'wird_abgeschlossen' status.
// Revenue and close timestamp come from the tagesabschluss-erstellt:v1 journal event.
func (r Repository) GetAbgeschlosseneKassensitzungen(ctx context.Context) ([]reporting.AbgeschlosseneSitzung, error) {
	rows, err := r.q.GetAbgeschlosseneKassensitzungen(ctx)
	if err != nil {
		return nil, db.Error(err)
	}

	sitzungen := make([]reporting.AbgeschlosseneSitzung, 0, len(rows))
	for _, row := range rows {
		sitzung := reporting.AbgeschlosseneSitzung{
			ZNr:               row.ZNr,
			Datum:             row.Datum,
			Bezeichnung:       row.Bezeichnung,
			UmsatzGesamtCents: row.UmsatzGesamtCents,
		}
		if row.AbgeschlossenAm.Valid {
			abgeschlossenAm := row.AbgeschlossenAm.Time
			sitzung.AbgeschlossenAm = &abgeschlossenAm
		}
		sitzungen = append(sitzungen, sitzung)
	}

	return sitzungen, nil
}

// GetAktiveKassensitzung returns the Kassensitzung in 'offen' or 'wird_abgeschlossen', or nil.
// idx_kassensitzungen_eine_aktiv guarantees at most one.
func (r Repository) GetAktiveKassensitzung(ctx context.Context) (*kasse.Kassensitzung, error) {
	row, err := r.q.GetAktiveKassensitzung(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, db.Error(err)
	}

	ks := kassensitzungRowToDomain(row)
	return &ks, nil
}

// SetKassensitzungWirdAbgeschlossen waits for in-flight bookings holding FOR SHARE and is resumable.
// It affects 0 rows when the Kassensitzung is already closed (docs/handbuch.md §3.7).
func (r Repository) SetKassensitzungWirdAbgeschlossen(ctx context.Context, zNr int) (int64, error) {
	rows, err := r.q.SetKassensitzungWirdAbgeschlossen(ctx, zNr)
	if err != nil {
		return 0, db.Error(err)
	}
	return rows, nil
}

// SetKassensitzungOffen resets the barrier status to 'offen' after a failed close (best effort).
// It only affects a Kassensitzung still in 'wird_abgeschlossen'.
func (r Repository) SetKassensitzungOffen(ctx context.Context, zNr int) (int64, error) {
	rows, err := r.q.SetKassensitzungOffen(ctx, zNr)
	if err != nil {
		return 0, db.Error(err)
	}
	return rows, nil
}
