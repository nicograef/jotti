package repotest

import (
	"context"

	"github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/backend/domain/tse"
)

// NewTSERepo creates an in-memory TSE repository: no configuration, no Störung, no Signaturaufträge.
// Each setter arranges one part; a set err is returned by every method.
func NewTSERepo(err error) *TSERepo {
	return &TSERepo{auftraege: map[int]tse.SignaturauftragStand{}, err: err}
}

type TSERepo struct {
	konfiguration    *tse.Konfiguration
	kassenidentitaet *tse.Kassenidentitaet
	stoerung         *tse.Stoerung
	// offene holds the Kassensitzung's Signaturaufträge not yet erledigt, for the Kassenabschluss gate.
	offene []tse.SignaturauftragStand
	// auftraege maps an event ID to its Signaturauftrag; an event without one is not signaturpflichtig.
	auftraege map[int]tse.SignaturauftragStand
	err       error
}

func (m *TSERepo) SetKonfiguration(k tse.Konfiguration)            { m.konfiguration = &k }
func (m *TSERepo) SetKassenidentitaet(k tse.Kassenidentitaet)      { m.kassenidentitaet = &k }
func (m *TSERepo) SetAktiveStoerung(s *tse.Stoerung)               { m.stoerung = s }
func (m *TSERepo) SetOffeneAuftraege(s []tse.SignaturauftragStand) { m.offene = s }
func (m *TSERepo) SetAuftragZuEvent(eventID int, s tse.SignaturauftragStand) {
	m.auftraege[eventID] = s
}

func (m *TSERepo) GetTSEKonfiguration(_ context.Context) (tse.Konfiguration, error) {
	if m.err != nil {
		return tse.Konfiguration{}, m.err
	}
	if m.konfiguration == nil {
		return tse.Konfiguration{}, db.ErrNotFound
	}
	return *m.konfiguration, nil
}

func (m *TSERepo) GetKassenidentitaet(_ context.Context) (tse.Kassenidentitaet, error) {
	if m.err != nil {
		return tse.Kassenidentitaet{}, m.err
	}
	if m.kassenidentitaet == nil {
		return tse.Kassenidentitaet{}, db.ErrNotFound
	}
	return *m.kassenidentitaet, nil
}

func (m *TSERepo) GetAktiveTSEStoerung(_ context.Context) (*tse.Stoerung, error) {
	return m.stoerung, m.err
}

func (m *TSERepo) GetOffeneSignaturauftragStaendeFuerKassensitzung(_ context.Context, _ int) ([]tse.SignaturauftragStand, error) {
	return m.offene, m.err
}

func (m *TSERepo) GetSignaturauftragZuEvent(_ context.Context, eventID int) (tse.SignaturauftragStand, error) {
	if m.err != nil {
		return tse.SignaturauftragStand{}, m.err
	}
	s, ok := m.auftraege[eventID]
	if !ok {
		return tse.SignaturauftragStand{}, db.ErrNotFound
	}
	return s, nil
}
