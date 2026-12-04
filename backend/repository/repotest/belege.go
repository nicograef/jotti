package repotest

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/nicograef/jotti/backend/domain/event"
	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/domain/produkt"
	"github.com/nicograef/jotti/backend/domain/steuer"
)

// The Beleg fixtures add one printable Vorgang each to a Kassenjournal fake and return its IDs.
// Every event takes the journal's next event ID, so a fixture on an empty journal starts at 1.

// cola is the Position every Beleg fixture sells: one 0,5l Cola at 3,50 €, Regelsteuersatz.
func cola(menge int) kasse.Position {
	return kasse.Position{VarianteID: 1, ProduktName: "Cola", VarianteName: "0,5l", Kategorie: string(produkt.GetraenkKategorie), Steuersatz: string(steuer.RegelSteuersatz), EinzelpreisCents: 350, Menge: menge}
}

// mustEvent wraps an event constructor's results and fails the test on its error.
func mustEvent(t testing.TB) func(event.Event, error) event.Event {
	return func(evt event.Event, err error) event.Event {
		t.Helper()
		if err != nil {
			t.Fatalf("build event: %v", err)
		}
		return evt
	}
}

// AddZahlung adds a kassierte Zahlung of one Cola at Tisch tischID; one event.
func AddZahlung(t testing.TB, journal *KassenjournalRepo, zNr, tischID int) (zahlungID string) {
	t.Helper()
	zahlungID = uuid.NewString()
	position := cola(1)
	position.PositionID = "11111111-1111-4111-8111-111111111111"
	subject := kasse.TischSessionSubject(zNr, tischID)
	journal.AddEvent(mustEvent(t)(kasse.NewZahlungKassiertEvent(subject, zahlungID, 1, "Test User", []kasse.Position{position}, 350, "")))
	return zahlungID
}

// AddTischStorno adds a Bestellung of two Cola, its Zahlung and the Stornierung of both; three events.
func AddTischStorno(t testing.TB, journal *KassenjournalRepo, zNr, tischID int) (zahlungID, stornierungID string) {
	t.Helper()
	subject := kasse.TischSessionSubject(zNr, tischID)
	bestellung := mustEvent(t)(kasse.NewBestellungAufgenommenEvent(subject, 1, "Test User", uuid.NewString(), []kasse.Position{cola(2)}, ""))
	var data kasse.BestellungAufgenommenV1Data
	if err := json.Unmarshal(bestellung.Data, &data); err != nil {
		t.Fatalf("decode Bestellung: %v", err)
	}
	position := cola(2)
	position.PositionID = data.Positionen[0].PositionID
	zahlungID, stornierungID = uuid.NewString(), uuid.NewString()
	journal.AddEvent(bestellung)
	journal.AddEvent(mustEvent(t)(kasse.NewZahlungKassiertEvent(subject, zahlungID, 1, "Test User", []kasse.Position{position}, 700, "")))
	journal.AddEvent(mustEvent(t)(kasse.NewStornierungErteiltEvent(subject, stornierungID, 2, "Leitung", zahlungID, []kasse.Position{position}, 700, "Rückgabe")))
	return zahlungID, stornierungID
}

// AddDirektverkauf adds a Direktverkauf of two Cola; one event.
func AddDirektverkauf(t testing.TB, journal *KassenjournalRepo, zNr int) (verkaufID string) {
	t.Helper()
	verkaufID = uuid.NewString()
	subject := kasse.DirektverkaufSubject(zNr, verkaufID)
	journal.AddEvent(mustEvent(t)(kasse.NewDirektverkaufGetaetigtEvent(subject, verkaufID, 1, "Test User", []kasse.Position{cola(2)}, "")))
	return verkaufID
}

// AddDirektverkaufStorno adds a Direktverkauf of two Cola and the Stornierung of both; two events.
func AddDirektverkaufStorno(t testing.TB, journal *KassenjournalRepo, zNr int) (verkaufID, stornierungID string) {
	t.Helper()
	verkaufID = AddDirektverkauf(t, journal, zNr)
	position := cola(2)
	position.PositionID = "11111111-1111-4111-8111-111111111111"
	stornierungID = uuid.NewString()
	subject := kasse.DirektverkaufSubject(zNr, verkaufID)
	journal.AddEvent(mustEvent(t)(kasse.NewDirektverkaufStorniertEvent(subject, stornierungID, verkaufID, 2, "Leitung", []kasse.Position{position}, 700, "Rückgabe")))
	return verkaufID, stornierungID
}

// AddPfandrueckgabeMitStorno adds a Rückgabe of two glasses at the Direktverkauf and the cancellation
// of one; two events.
func AddPfandrueckgabeMitStorno(t testing.TB, journal *KassenjournalRepo, zNr int) (rueckgabeID, stornierungID string) {
	t.Helper()
	rueckgabeID, stornierungID = uuid.NewString(), uuid.NewString()
	subject := kasse.PfandrueckgabeSubject(zNr, rueckgabeID)
	rueckgabe := mustEvent(t)(kasse.NewPfandZurueckgegebenEvent(subject, rueckgabeID, 0, 1, "Test User", []kasse.Position{{
		VarianteID: 2, ProduktName: "Pfand", VarianteName: "Glas", Kategorie: string(produkt.SonstigesKategorie), Steuersatz: string(steuer.RegelSteuersatz), EinzelpreisCents: 200, Menge: 2,
	}}, ""))
	var data kasse.PfandZurueckgegebenV1Data
	if err := json.Unmarshal(rueckgabe.Data, &data); err != nil {
		t.Fatalf("decode Rückgabe: %v", err)
	}
	glas := kasse.PositionFromEventData(data.Positionen[0])
	glas.Menge = 1
	journal.AddEvent(rueckgabe)
	journal.AddEvent(mustEvent(t)(kasse.NewPfandrueckgabeStorniertEvent(subject, stornierungID, rueckgabeID, 0, 2, "Leitung", []kasse.Position{glas}, 200, "Falsch gezählt")))
	return rueckgabeID, stornierungID
}
