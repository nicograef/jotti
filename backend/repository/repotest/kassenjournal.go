package repotest

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"time"

	"github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/backend/domain/druckstation"
	"github.com/nicograef/jotti/backend/domain/event"
	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/repository/kassenjournal_repo"
)

func NewKassenjournalRepo(events []event.Event, err error) *KassenjournalRepo {
	eventMap := make(map[int]event.Event)
	for _, e := range events {
		eventMap[e.ID] = e
	}

	return &KassenjournalRepo{
		events: eventMap,
		err:    err,
	}
}

func NewKassenjournalRepoWithWriteErr(events []event.Event, writeErr error) *KassenjournalRepo {
	m := NewKassenjournalRepo(events, nil)
	m.writeErr = writeErr
	return m
}

type KassenjournalRepo struct {
	NextZNr                int // z_nr, die EroeffneKassensitzung vergibt (0 → 1)
	events                 map[int]event.Event
	err                    error
	writeErr               error
	kassensitzungEventsErr error
	tischSessions          map[string]kasse.TischSession
	tischNames             map[int]string
	tischSessionErr        error
	kassenbestand          int
	druckauftraege         []druckstation.NeuerDruckauftrag
}

// versionConflict mirrors the UNIQUE(subject, version) constraint of the kassenjournal.
func (m *KassenjournalRepo) versionConflict(e event.Event) bool {
	for _, existing := range m.events {
		if existing.Subject == e.Subject && existing.Version == e.Version {
			return true
		}
	}
	return false
}

// nextEventID mirrors the DB sequence: max(existing)+1, not len+1 — a mock seeded
// with non-contiguous IDs would otherwise reuse an id.
func (m *KassenjournalRepo) nextEventID() int {
	maxID := 0
	for id := range m.events {
		if id > maxID {
			maxID = id
		}
	}
	return maxID + 1
}

func (m *KassenjournalRepo) EroeffneKassensitzung(ctx context.Context, _ time.Time, _ string, build func(zNr int) (event.Event, error)) (int, error) {
	if m.err != nil {
		return 0, m.err
	}
	zNr := m.NextZNr
	if zNr == 0 {
		zNr = 1
	}
	evt, err := build(zNr)
	if err != nil {
		return 0, err
	}
	if _, err := m.WriteEvent(ctx, evt, kasse.StreamTypeKassensitzung, zNr); err != nil {
		return 0, err
	}
	return zNr, nil
}

func (m *KassenjournalRepo) WriteEvent(_ context.Context, e event.Event, _ kasse.StreamType, _ int) (int, error) {
	if m.writeErr != nil {
		return 0, m.writeErr
	}
	if m.err != nil {
		return 0, m.err
	}
	if m.versionConflict(e) {
		return 0, db.ErrAlreadyExists
	}
	newID := m.nextEventID()
	e.ID = newID
	m.events[newID] = e
	return newID, nil
}

// WriteAbschlussEvent mirrors the event count check of the real repository, not the barrier status.
func (m *KassenjournalRepo) WriteAbschlussEvent(ctx context.Context, e event.Event, kassensitzungNr, erwarteteEvents int) error {
	anzahl, err := m.CountKassensitzungEvents(ctx, kassensitzungNr)
	if err != nil {
		return err
	}
	if anzahl != erwarteteEvents {
		return db.ErrConflict
	}
	_, err = m.WriteEvent(ctx, e, kasse.StreamTypeKassensitzung, kassensitzungNr)
	return err
}

func (m *KassenjournalRepo) CountKassensitzungEvents(_ context.Context, kassensitzungNr int) (int, error) {
	if m.err != nil {
		return 0, m.err
	}
	subject := kasse.KassensitzungSubject(kassensitzungNr)
	anzahl := 0
	for _, e := range m.events {
		if e.Subject == subject || strings.HasPrefix(e.Subject, subject+"/") {
			anzahl++
		}
	}
	return anzahl, nil
}

// WriteEventsAtomic stores all events or none, like the transaction of the real repository.
func (m *KassenjournalRepo) WriteEventsAtomic(_ context.Context, _ int, events []kassenjournal_repo.NeuesEvent) error {
	if m.writeErr != nil {
		return m.writeErr
	}
	if m.err != nil {
		return m.err
	}

	for i, neu := range events {
		if m.versionConflict(neu.Event) {
			return db.ErrAlreadyExists
		}
		for _, vorgaenger := range events[:i] {
			if vorgaenger.Event.Subject == neu.Event.Subject && vorgaenger.Event.Version == neu.Event.Version {
				return db.ErrAlreadyExists
			}
		}
	}

	for _, neu := range events {
		evt := neu.Event
		evt.ID = m.nextEventID()
		m.events[evt.ID] = evt
		if neu.BuildAuftraege != nil {
			m.druckauftraege = append(m.druckauftraege, neu.BuildAuftraege(evt)...)
		}
	}

	return nil
}

func (m *KassenjournalRepo) CapturedDruckauftraege() []druckstation.NeuerDruckauftrag {
	return m.druckauftraege
}

func (m *KassenjournalRepo) GetMaxVersion(_ context.Context, subject string) (int, error) {
	if m.err != nil {
		return 0, m.err
	}
	maxVersion := 0
	for _, e := range m.events {
		if e.Subject == subject && e.Version > maxVersion {
			maxVersion = e.Version
		}
	}
	return maxVersion, nil
}

func (m *KassenjournalRepo) ReadEventsBySubject(_ context.Context, subject string) ([]event.Event, error) {
	events := []event.Event{}
	for _, e := range m.events {
		if e.Subject == subject {
			events = append(events, e)
		}
	}
	sort.Slice(events, func(i, j int) bool {
		return events[i].ID < events[j].ID
	})
	return events, m.err
}

func (m *KassenjournalRepo) ReadTischSession(_ context.Context, subject string) (kasse.TischSession, error) {
	if m.tischSessionErr != nil {
		return kasse.TischSession{}, m.tischSessionErr
	}
	if m.err != nil {
		return kasse.TischSession{}, m.err
	}
	if m.tischSessions != nil {
		if state, ok := m.tischSessions[subject]; ok {
			return state, nil
		}
	}
	return kasse.TischSession{}, nil
}

func (m *KassenjournalRepo) SetTischSession(subject string, state kasse.TischSession) {
	if m.tischSessions == nil {
		m.tischSessions = make(map[string]kasse.TischSession)
	}
	m.tischSessions[subject] = state
}

// A tisch id without a registered name counts as deleted/unknown in ReadFavoritenTischStates.
func (m *KassenjournalRepo) SetTischName(tischID int, name string) {
	if m.tischNames == nil {
		m.tischNames = make(map[int]string)
	}
	m.tischNames[tischID] = name
}

func (m *KassenjournalRepo) ReadFavoritenTischStates(_ context.Context, tischIDs []int, kassensitzungNr int) (map[int]kassenjournal_repo.TischNameUndSession, error) {
	if m.err != nil {
		return nil, m.err
	}
	result := make(map[int]kassenjournal_repo.TischNameUndSession, len(tischIDs))
	for _, tischID := range tischIDs {
		name, ok := m.tischNames[tischID]
		if !ok {
			continue
		}
		var session kasse.TischSession
		if m.tischSessions != nil {
			if s, ok := m.tischSessions[kasse.TischSessionSubject(kassensitzungNr, tischID)]; ok {
				session = s
			}
		}
		result[tischID] = kassenjournal_repo.TischNameUndSession{Name: name, Session: session}
	}
	return result, nil
}

func (m *KassenjournalRepo) GetKassenbestand(_ context.Context, _ int) (kasse.Kassenbestand, error) {
	if m.err != nil {
		return kasse.Kassenbestand{}, m.err
	}
	soll := m.kassenbestand
	for _, e := range m.events {
		if e.Type != string(kasse.EventTypeDifferenzSollIstGebuchtV1) {
			continue
		}
		data, err := event.Decode[kasse.DifferenzSollIstGebuchtV1Data](e)
		if err != nil {
			return kasse.Kassenbestand{}, err
		}
		soll -= data.BetragCents
	}
	return kasse.Kassenbestand{SollBestandCents: soll}, nil
}

// SetKassenbestand sets the Soll-Bestand before booked Differenzen, which GetKassenbestand subtracts.
func (m *KassenjournalRepo) SetKassenbestand(cents int) {
	m.kassenbestand = cents
}

func (m *KassenjournalRepo) GetGeldtransitListe(_ context.Context, _ int) ([]kasse.Geldtransit, error) {
	if m.err != nil {
		return nil, m.err
	}
	return nil, nil
}

func (m *KassenjournalRepo) AddEvent(e event.Event) {
	newID := m.nextEventID()
	e.ID = newID
	m.events[newID] = e
}

func (m *KassenjournalRepo) GetTischSessionsByKassensitzungNr(_ context.Context, kassensitzungNr int) ([]kasse.TischSession, error) {
	if m.err != nil {
		return nil, m.err
	}
	var sessions []kasse.TischSession
	for _, s := range m.tischSessions {
		if s.KassensitzungNr == kassensitzungNr {
			sessions = append(sessions, s)
		}
	}
	return sessions, nil
}

// SetReadKassensitzungEventsErr triggers a post-barrier failure without affecting other
// journal operations.
func (m *KassenjournalRepo) SetReadKassensitzungEventsErr(err error) {
	m.kassensitzungEventsErr = err
}

func (m *KassenjournalRepo) IstBestellungGebucht(_ context.Context, bestellungID string) (bool, error) {
	return m.istGebucht("bestellung-aufgenommen:v1", "bestellungId", bestellungID)
}

func (m *KassenjournalRepo) IstGeldtransitGebucht(_ context.Context, geldtransitID string) (bool, error) {
	return m.istGebucht("geldtransit-gebucht:v1", "geldtransitId", geldtransitID)
}

func (m *KassenjournalRepo) istGebucht(eventType, jsonKey, vorgangsID string) (bool, error) {
	if m.err != nil {
		return false, m.err
	}
	for _, e := range m.events {
		if e.Type != eventType {
			continue
		}
		var data map[string]json.RawMessage
		if err := json.Unmarshal(e.Data, &data); err != nil {
			continue
		}
		val, ok := data[jsonKey]
		if !ok {
			continue
		}
		var s string
		if err := json.Unmarshal(val, &s); err != nil {
			continue
		}
		if s == vorgangsID {
			return true, nil
		}
	}
	return false, nil
}

func (m *KassenjournalRepo) GetPfandrueckgabe(_ context.Context, rueckgabeID string) (event.Event, bool, error) {
	if m.err != nil {
		return event.Event{}, false, m.err
	}
	for _, e := range m.events {
		if e.Type != string(kasse.EventTypePfandZurueckgegebenV1) {
			continue
		}
		var data kasse.PfandZurueckgegebenV1Data
		if err := json.Unmarshal(e.Data, &data); err == nil && data.RueckgabeID == rueckgabeID {
			return e, true, nil
		}
	}
	return event.Event{}, false, nil
}

// ReadPfandrueckgabeEvents mirrors the query: the Kassensitzung's Rückgaben and their cancellations
// at one table, by ID ascending.
func (m *KassenjournalRepo) ReadPfandrueckgabeEvents(_ context.Context, kassensitzungNr int, tischID int) ([]event.Event, error) {
	if m.err != nil {
		return nil, m.err
	}
	prefix := kasse.KassensitzungSubject(kassensitzungNr) + "/"
	events := []event.Event{}
	for _, e := range m.events {
		if !strings.HasPrefix(e.Subject, prefix) {
			continue
		}
		if e.Type != string(kasse.EventTypePfandZurueckgegebenV1) && e.Type != string(kasse.EventTypePfandrueckgabeStorniertV1) {
			continue
		}
		var data struct {
			TischID int `json:"tischId"`
		}
		if err := json.Unmarshal(e.Data, &data); err == nil && data.TischID == tischID {
			events = append(events, e)
		}
	}
	sort.Slice(events, func(i, j int) bool {
		return events[i].ID < events[j].ID
	})
	return events, nil
}

func (m *KassenjournalRepo) GetPfandrueckgabeStornierung(_ context.Context, stornierungID string) (event.Event, bool, error) {
	if m.err != nil {
		return event.Event{}, false, m.err
	}
	for _, e := range m.events {
		if e.Type != string(kasse.EventTypePfandrueckgabeStorniertV1) {
			continue
		}
		var data kasse.PfandrueckgabeStorniertV1Data
		if err := json.Unmarshal(e.Data, &data); err == nil && data.StornierungID == stornierungID {
			return e, true, nil
		}
	}
	return event.Event{}, false, nil
}

func (m *KassenjournalRepo) ReadKassensitzungEvents(_ context.Context, kassensitzungNr int) ([]event.Event, error) {
	if m.kassensitzungEventsErr != nil {
		return nil, m.kassensitzungEventsErr
	}
	if m.err != nil {
		return nil, m.err
	}
	prefix := kasse.KassensitzungSubject(kassensitzungNr)
	var events []event.Event
	for _, e := range m.events {
		if e.Subject == prefix || strings.HasPrefix(e.Subject, prefix+"/") {
			events = append(events, e)
		}
	}
	sort.Slice(events, func(i, j int) bool {
		return events[i].ID < events[j].ID
	})
	return events, nil
}

// GetDirektverkauf mirrors the query: the sale event of verkaufID, v1 or v2, from any Kassensitzung.
func (m *KassenjournalRepo) GetDirektverkauf(_ context.Context, verkaufID string) (event.Event, bool, error) {
	if m.err != nil {
		return event.Event{}, false, m.err
	}
	for _, e := range m.events {
		if e.Type != string(kasse.EventTypeDirektverkaufGetaetigtV1) && e.Type != string(kasse.EventTypeDirektverkaufGetaetigtV2) {
			continue
		}
		var data struct {
			VerkaufID string `json:"verkaufId"`
		}
		if err := json.Unmarshal(e.Data, &data); err == nil && data.VerkaufID == verkaufID {
			return e, true, nil
		}
	}
	return event.Event{}, false, nil
}

// ReadDirektverkaufEvents mirrors the query: the Kassensitzung's sales and their cancellations, by ID ascending.
func (m *KassenjournalRepo) ReadDirektverkaufEvents(_ context.Context, kassensitzungNr int) ([]event.Event, error) {
	if m.err != nil {
		return nil, m.err
	}
	prefix := kasse.KassensitzungSubject(kassensitzungNr) + "/"
	events := []event.Event{}
	for _, e := range m.events {
		if !strings.HasPrefix(e.Subject, prefix) {
			continue
		}
		switch e.Type {
		case string(kasse.EventTypeDirektverkaufGetaetigtV1), string(kasse.EventTypeDirektverkaufGetaetigtV2), string(kasse.EventTypeDirektverkaufStorniertV1):
			events = append(events, e)
		}
	}
	sort.Slice(events, func(i, j int) bool {
		return events[i].ID < events[j].ID
	})
	return events, nil
}
