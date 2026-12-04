package repotest

import (
	"context"
	"slices"

	"github.com/nicograef/jotti/backend/domain/druckstation"
)

// NewDruckauftragRepo creates an in-memory Druckauftrag outbox holding fehlgeschlagen failed orders.
// A set err is returned by every method, which then changes nothing.
func NewDruckauftragRepo(fehlgeschlagen int64, err error) *DruckauftragRepo {
	return &DruckauftragRepo{fehlgeschlagen: fehlgeschlagen, err: err}
}

type DruckauftragRepo struct {
	eingereiht     []druckstation.NeuerDruckauftrag
	fehlgeschlagen int64
	versuche       int
	err            error
}

func (m *DruckauftragRepo) EnqueueDruckauftraege(_ context.Context, auftraege []druckstation.NeuerDruckauftrag) error {
	if m.err != nil {
		return m.err
	}
	m.eingereiht = append(m.eingereiht, auftraege...)
	return nil
}

// DiscardAlleFehlgeschlagenen moves every failed order to verworfen and returns their number.
func (m *DruckauftragRepo) DiscardAlleFehlgeschlagenen(_ context.Context) (int64, error) {
	m.versuche++
	if m.err != nil {
		return 0, m.err
	}
	verworfen := m.fehlgeschlagen
	m.fehlgeschlagen = 0
	return verworfen, nil
}

// Eingereiht returns the orders enqueued so far.
func (m *DruckauftragRepo) Eingereiht() []druckstation.NeuerDruckauftrag {
	return slices.Clone(m.eingereiht)
}

// Fehlgeschlagen returns the failed orders not yet discarded.
func (m *DruckauftragRepo) Fehlgeschlagen() int64 { return m.fehlgeschlagen }

// DiscardVersuche counts the DiscardAlleFehlgeschlagenen calls, failed ones included.
func (m *DruckauftragRepo) DiscardVersuche() int { return m.versuche }
