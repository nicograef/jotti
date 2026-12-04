package repotest

import (
	"context"
	"time"

	"github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/backend/domain/betreiber"
)

// NewBetreiberRepo creates an in-memory Betreiber repository; nil b means no Betreiber is stored yet.
// A set err is returned by every method, which then changes nothing.
func NewBetreiberRepo(b *betreiber.Betreiber, err error) *BetreiberRepo {
	repo := &BetreiberRepo{err: err}
	if b != nil {
		kopie := *b
		repo.betreiber = &kopie
	}
	return repo
}

type BetreiberRepo struct {
	betreiber *betreiber.Betreiber
	err       error
}

func (m *BetreiberRepo) GetBetreiber(_ context.Context) (betreiber.Betreiber, error) {
	if m.err != nil {
		return betreiber.Betreiber{}, m.err
	}
	if m.betreiber == nil {
		return betreiber.Betreiber{}, db.ErrNotFound
	}
	return *m.betreiber, nil
}

// UpsertBetreiber keeps the ELSTER report date, as the real upsert leaves that column alone.
func (m *BetreiberRepo) UpsertBetreiber(_ context.Context, b betreiber.Betreiber) error {
	if m.err != nil {
		return m.err
	}
	if m.betreiber != nil {
		b.ElsterGemeldetAm = m.betreiber.ElsterGemeldetAm
	}
	m.betreiber = &b
	return nil
}

func (m *BetreiberRepo) SetElsterGemeldetAm(_ context.Context, gemeldetAm time.Time) error {
	if m.err != nil {
		return m.err
	}
	if m.betreiber != nil {
		m.betreiber.ElsterGemeldetAm = &gemeldetAm
	}
	return nil
}

func (m *BetreiberRepo) ClearElsterGemeldetAm(_ context.Context) error {
	if m.err != nil {
		return m.err
	}
	if m.betreiber != nil {
		m.betreiber.ElsterGemeldetAm = nil
	}
	return nil
}
