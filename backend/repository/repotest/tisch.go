package repotest

import (
	"context"
	"maps"

	"github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/backend/domain/tisch"
)

// NewTischRepo creates a new mock repository with the given tische and error.
func NewTischRepo(tische []tisch.Tisch, err error) *TischRepo {
	tischMap := make(map[int]tisch.Tisch)
	for _, t := range tische {
		tischMap[t.ID] = t
	}

	return &TischRepo{
		tische:      tischMap,
		offeneSaldi: make(map[int]int),
		err:         err,
	}
}

type TischRepo struct {
	tische map[int]tisch.Tisch
	// offeneSaldi enthält die offenen Saldi (tischID → saldoCents) der offenen
	// Kassensitzung — für die saldoCents-Projektion und den Schutz-Guard.
	offeneSaldi map[int]int
	err         error
}

// SetOffenerSaldo markiert einen Tisch mit einem offenen Saldo in der offenen
// Kassensitzung (Testhilfe für den tisch_saldo_offen-Pfad).
func (m *TischRepo) SetOffenerSaldo(tischID, saldoCents int) {
	m.offeneSaldi[tischID] = saldoCents
}

func (m *TischRepo) GetTischSaldiOffeneSitzung(ctx context.Context) (map[int]int, error) {
	if m.err != nil {
		return nil, m.err
	}
	result := make(map[int]int, len(m.offeneSaldi))
	maps.Copy(result, m.offeneSaldi)
	return result, nil
}

func (m *TischRepo) GetTisch(ctx context.Context, id int) (tisch.Tisch, error) {
	if m.err != nil {
		return tisch.Tisch{}, m.err
	}
	t, ok := m.tische[id]
	if !ok {
		return tisch.Tisch{}, db.ErrNotFound
	}
	return t, nil
}

// GetAlleTische mirrors the query: deleted Tische drop out.
func (m *TischRepo) GetAlleTische(ctx context.Context) ([]tisch.Tisch, error) {
	var result []tisch.Tisch
	for _, t := range m.tische {
		if t.Status != tisch.DeletedStatus {
			result = append(result, t)
		}
	}
	return result, m.err
}

func (m *TischRepo) CreateTisch(ctx context.Context, t tisch.Tisch) (int, error) {
	newID := len(m.tische) + 1
	t.ID = newID
	m.tische[newID] = t
	return newID, m.err
}

func (m *TischRepo) CreateTische(ctx context.Context, tische []tisch.Tisch) ([]int, error) {
	if m.err != nil {
		return nil, m.err
	}
	ids := make([]int, 0, len(tische))
	for _, t := range tische {
		id, err := m.CreateTisch(ctx, t)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func (m *TischRepo) UpdateTisch(ctx context.Context, t tisch.Tisch) error {
	m.tische[t.ID] = t
	return m.err
}

// AendereStatus mirrors the real transaction: an open saldo refuses the change under saldoSchutz.
func (m *TischRepo) AendereStatus(ctx context.Context, t tisch.Tisch, saldoSchutz bool) error {
	if m.err != nil {
		return m.err
	}
	if saldoSchutz && m.offeneSaldi[t.ID] > 0 {
		return tisch.ErrOffenerSaldo
	}
	m.tische[t.ID] = t
	return nil
}

// GetAlleTischNamen mirrors the query: every Tisch's name, deleted ones included.
func (m *TischRepo) GetAlleTischNamen(ctx context.Context) (map[int]string, error) {
	if m.err != nil {
		return nil, m.err
	}
	namen := make(map[int]string, len(m.tische))
	for id, t := range m.tische {
		namen[id] = t.Name
	}
	return namen, nil
}
