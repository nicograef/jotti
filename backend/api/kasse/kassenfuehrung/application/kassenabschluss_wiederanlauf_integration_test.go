//go:build integration

package application

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/nicograef/jotti/backend/domain/event"
	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/repository/kassenjournal_repo"
	"github.com/nicograef/jotti/backend/repository/kassensitzungen_repo"
	"github.com/nicograef/jotti/backend/repository/repotest"
	"github.com/nicograef/jotti/backend/repository/tse_repo"
)

func countJournalEvents(t *testing.T, db *sql.DB, eventType string) int {
	t.Helper()
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM kassenjournal WHERE type = $1", eventType).Scan(&count); err != nil {
		t.Fatalf("kassenjournal zaehlen (%s): %v", eventType, err)
	}
	return count
}

// The first attempt writes the Kassensturz and fails at the Differenzbuchung. The retry skips the
// existing Kassensturz and completes, leaving exactly one kassensturz-durchgefuehrt:v1.
func TestKasseAbschliessen_RetryNachTeilfehler_KeinZweiterKassensturz(t *testing.T) {
	ctx, _, db, userID := setupKassenfuehrungIntegration(t)

	failing := &teilfehlerJournalRepo{
		kassenjournalRepo: kassenjournal_repo.NewRepository(db),
		failType:          string(kasse.EventTypeDifferenzSollIstGebuchtV1),
	}
	cmd := Command{
		KassenjournalRepo:   failing,
		KassensitzungenRepo: kassensitzungen_repo.NewRepository(db),
		TSERepo:             tse_repo.NewRepository(db),
		DruckauftragRepo:    repotest.NewDruckauftragRepo(0, nil),
	}

	// Soll-Bestand ist 0 (keine Buchungen); Ist-Bestand 500 erzwingt eine
	// Differenzbuchung — genau dort schlägt der erste Versuch fehl.
	if _, err := cmd.KasseAbschliessen(ctx, userID, "test", 500, 0); err == nil {
		t.Fatal("erster Versuch: Teilfehler erwartet, bekam nil")
	}

	if count := countJournalEvents(t, db, string(kasse.EventTypeKassensturzDurchgefuehrtV1)); count != 1 {
		t.Fatalf("nach Teilfehler: erwartet 1 kassensturz-Event, gespeichert: %d", count)
	}
	if count := countJournalEvents(t, db, string(kasse.EventTypeTagesabschlussErstelltV1)); count != 0 {
		t.Fatalf("nach Teilfehler: erwartet 0 tagesabschluss-Events, gespeichert: %d", count)
	}

	// Wiederanlauf: erkennt den vorhandenen Kassensturz und schließt ab.
	if _, err := cmd.KasseAbschliessen(ctx, userID, "test", 500, 0); err != nil {
		t.Fatalf("Wiederanlauf erwartet Erfolg, bekam: %v", err)
	}

	if count := countJournalEvents(t, db, string(kasse.EventTypeKassensturzDurchgefuehrtV1)); count != 1 {
		t.Errorf("nach Wiederanlauf: erwartet genau 1 kassensturz-Event, gespeichert: %d", count)
	}
	if count := countJournalEvents(t, db, string(kasse.EventTypeDifferenzSollIstGebuchtV1)); count != 1 {
		t.Errorf("nach Wiederanlauf: erwartet genau 1 differenz-Event, gespeichert: %d", count)
	}
	if count := countJournalEvents(t, db, string(kasse.EventTypeTagesabschlussErstelltV1)); count != 1 {
		t.Errorf("nach Wiederanlauf: erwartet genau 1 tagesabschluss-Event, gespeichert: %d", count)
	}

	// Die Differenz rechnet gegen den im Kassensturz dokumentierten Ist-Bestand
	// (Soll 0 − Ist 500 = −500, Überschuss).
	var differenzCents int
	if err := db.QueryRow(
		"SELECT (data->>'betragCents')::int FROM kassenjournal WHERE type = $1",
		string(kasse.EventTypeDifferenzSollIstGebuchtV1),
	).Scan(&differenzCents); err != nil {
		t.Fatalf("differenz-Betrag lesen: %v", err)
	}
	if differenzCents != -500 {
		t.Errorf("erwartet Differenz -500, gespeichert: %d", differenzCents)
	}

	var status string
	if err := db.QueryRow("SELECT status FROM kassensitzungen").Scan(&status); err != nil {
		t.Fatalf("kassensitzung status lesen: %v", err)
	}
	if status != string(kasse.KassensitzungAbgeschlossen) {
		t.Errorf("erwartet Status %q, gespeichert: %q", kasse.KassensitzungAbgeschlossen, status)
	}
}

// abbruchVorDifferenz runs a first Abschluss (Soll 0, Ist 500) that dies at the Differenzbuchung and
// leaves the reopened session with its Kassensturz.
func abbruchVorDifferenz(ctx context.Context, t *testing.T, db *sql.DB, userID int) Command {
	t.Helper()
	cmd := Command{
		KassenjournalRepo: &teilfehlerJournalRepo{
			kassenjournalRepo: kassenjournal_repo.NewRepository(db),
			failType:          string(kasse.EventTypeDifferenzSollIstGebuchtV1),
		},
		KassensitzungenRepo: kassensitzungen_repo.NewRepository(db),
		TSERepo:             tse_repo.NewRepository(db),
		DruckauftragRepo:    repotest.NewDruckauftragRepo(0, nil),
	}
	if _, err := cmd.KasseAbschliessen(ctx, userID, "test", 500, 0); err == nil {
		t.Fatal("erster Versuch: Teilfehler erwartet, bekam nil")
	}
	if status := kassensitzungStatus(t, db); status != string(kasse.KassensitzungOffen) {
		t.Fatalf("nach Teilfehler erwartet Status 'offen', gespeichert: %q", status)
	}
	return cmd
}

// pruefeNeueZaehlung: the outdated count aborts without a closing event and reopens the session; the new
// count closes with a second Kassensturz, and the Soll-Bestand after Differenzen equals its Ist-Bestand.
func pruefeNeueZaehlung(ctx context.Context, t *testing.T, db *sql.DB, cmd Command, userID, sollCents, istCents int) {
	t.Helper()

	if _, err := cmd.KasseAbschliessen(ctx, userID, "test", 500, 0); !errors.Is(err, ErrBuchungenNachKassensturz) {
		t.Fatalf("veraltete Zaehlung erwartet ErrBuchungenNachKassensturz, bekam: %v", err)
	}
	if status := kassensitzungStatus(t, db); status != string(kasse.KassensitzungOffen) {
		t.Fatalf("nach Abbruch erwartet Status 'offen', gespeichert: %q", status)
	}
	if count := countJournalEvents(t, db, string(kasse.EventTypeKassensturzDurchgefuehrtV1)); count != 1 {
		t.Fatalf("nach Abbruch erwartet 1 kassensturz-Event, gespeichert: %d", count)
	}

	if _, err := cmd.KasseAbschliessen(ctx, userID, "test", istCents, sollCents); err != nil {
		t.Fatalf("neue Zaehlung erwartet Erfolg, bekam: %v", err)
	}
	for typ, want := range map[kasse.EventType]int{
		kasse.EventTypeKassensturzDurchgefuehrtV1: 2,
		kasse.EventTypeDifferenzSollIstGebuchtV1:  1,
		kasse.EventTypeTagesabschlussErstelltV1:   1,
	} {
		if count := countJournalEvents(t, db, string(typ)); count != want {
			t.Errorf("erwartet %d %s-Events, gespeichert: %d", want, typ, count)
		}
	}
	if status := kassensitzungStatus(t, db); status != string(kasse.KassensitzungAbgeschlossen) {
		t.Errorf("erwartet Status 'abgeschlossen', gespeichert: %q", status)
	}

	var zNr int
	if err := db.QueryRow("SELECT z_nr FROM kassensitzungen").Scan(&zNr); err != nil {
		t.Fatalf("z_nr lesen: %v", err)
	}
	bestand, err := kassenjournal_repo.NewRepository(db).GetKassenbestand(ctx, zNr)
	if err != nil {
		t.Fatalf("Kassenbestand lesen: %v", err)
	}
	if bestand.SollBestandCents != istCents {
		t.Errorf("Soll nach Differenzen = %d, erwartet Ist %d", bestand.SollBestandCents, istCents)
	}
}

// An Einlage of 1000 between two attempts sits in the Kassensitzung stream.
func TestKasseAbschliessen_NeueZaehlungNachGeldbewegung(t *testing.T) {
	ctx, _, db, userID := setupKassenfuehrungIntegration(t)
	cmd := abbruchVorDifferenz(ctx, t, db, userID)

	if err := cmd.GeldtransitBuchen(ctx, userID, "test", uuid.NewString(), "einlage", 1000, "Wechselgeld nachgelegt"); err != nil {
		t.Fatalf("Zwischenbuchung fehlgeschlagen: %v", err)
	}
	signaturauftraegeErledigen(t, db)

	pruefeNeueZaehlung(ctx, t, db, cmd, userID, 1000, 1450)
}

// signaturauftraegeErledigen stands in for the signature worker, so the gate passes and the retry
// reaches the check for intermediate bookings.
func signaturauftraegeErledigen(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec("UPDATE tse_signaturauftraege SET status = 'erledigt', erledigt_am = now() WHERE status = 'offen'"); err != nil {
		t.Fatalf("Signaturauftraege als erledigt markieren: %v", err)
	}
}

// bezahlteBestellungAmTisch books and pays an order on a fresh Tisch, leaving Saldo 0. Both events
// sit in the Tisch sub-stream, so only the Soll-Kassenbestand reveals the payment to the retry.
func bezahlteBestellungAmTisch(ctx context.Context, t *testing.T, db *sql.DB, userID, betragCents int) {
	t.Helper()

	var zNr int
	if err := db.QueryRow("SELECT z_nr FROM kassensitzungen").Scan(&zNr); err != nil {
		t.Fatalf("z_nr lesen: %v", err)
	}
	var tischID int
	if err := db.QueryRow(
		"INSERT INTO tische (name, status, created_at, updated_at) VALUES ('Tisch 1', 'active', now(), now()) RETURNING id",
	).Scan(&tischID); err != nil {
		t.Fatalf("Tisch anlegen: %v", err)
	}

	repo := kassenjournal_repo.NewRepository(db)
	subject := kasse.TischSessionSubject(zNr, tischID)
	bestellt := []kasse.Position{{
		VarianteID:       1,
		ProduktName:      "Bier",
		VarianteName:     "0,5 l",
		Kategorie:        "getraenk",
		Steuersatz:       "regel",
		EinzelpreisCents: betragCents,
		Menge:            1,
	}}

	bestellung, err := kasse.NewBestellungAufgenommenEvent(subject, userID, "test", uuid.NewString(), bestellt, "")
	if err != nil {
		t.Fatalf("bestellung-aufgenommen bauen: %v", err)
	}
	bestellung.Version = 1
	if _, err := repo.WriteEvent(ctx, bestellung, kasse.StreamTypeTischSession, zNr); err != nil {
		t.Fatalf("bestellung-aufgenommen schreiben: %v", err)
	}

	// Die Zahlung muss die Positionen samt der beim Bestellen erzeugten PositionIDs
	// nennen, sonst weist die Projektion sie ab.
	var bestellungData kasse.BestellungAufgenommenV1Data
	if err := json.Unmarshal(bestellung.Data, &bestellungData); err != nil {
		t.Fatalf("bestellung-aufgenommen lesen: %v", err)
	}
	bezahlt := make([]kasse.Position, 0, len(bestellungData.Positionen))
	for _, pos := range bestellungData.Positionen {
		bezahlt = append(bezahlt, kasse.PositionFromEventData(pos.PositionEventData))
	}

	zahlung, err := kasse.NewZahlungKassiertEvent(subject, uuid.NewString(), userID, "test", bezahlt, betragCents, "")
	if err != nil {
		t.Fatalf("zahlung-kassiert bauen: %v", err)
	}
	zahlung.Version = 2
	if _, err := repo.WriteEvent(ctx, zahlung, kasse.StreamTypeTischSession, zNr); err != nil {
		t.Fatalf("zahlung-kassiert schreiben: %v", err)
	}
}

// A Tisch payment of 350 between two attempts sits in a sub-stream; only the Soll-Bestand reveals it.
func TestKasseAbschliessen_NeueZaehlungNachTischzahlung(t *testing.T) {
	ctx, _, db, userID := setupKassenfuehrungIntegration(t)
	cmd := abbruchVorDifferenz(ctx, t, db, userID)

	bezahlteBestellungAmTisch(ctx, t, db, userID, 350)
	signaturauftraegeErledigen(t, db)

	pruefeNeueZaehlung(ctx, t, db, cmd, userID, 350, 850)
}

// The first attempt fails after the Differenzbuchung. Comparing the Soll-Bestand without that
// Differenz finds no intermediate booking, so the retry completes.
func TestKasseAbschliessen_RetryNachDifferenzbuchung_LaeuftDurch(t *testing.T) {
	ctx, _, db, userID := setupKassenfuehrungIntegration(t)

	failing := &teilfehlerJournalRepo{
		kassenjournalRepo: kassenjournal_repo.NewRepository(db),
		failType:          string(kasse.EventTypeTagesabschlussErstelltV1),
	}
	cmd := Command{
		KassenjournalRepo:   failing,
		KassensitzungenRepo: kassensitzungen_repo.NewRepository(db),
		TSERepo:             tse_repo.NewRepository(db),
		DruckauftragRepo:    repotest.NewDruckauftragRepo(0, nil),
	}

	if _, err := cmd.KasseAbschliessen(ctx, userID, "test", 500, 0); err == nil {
		t.Fatal("erster Versuch: Teilfehler erwartet, bekam nil")
	}
	if count := countJournalEvents(t, db, string(kasse.EventTypeDifferenzSollIstGebuchtV1)); count != 1 {
		t.Fatalf("nach Teilfehler: erwartet 1 differenz-Event, gespeichert: %d", count)
	}

	signaturauftraegeErledigen(t, db)

	if _, err := cmd.KasseAbschliessen(ctx, userID, "test", 500, 0); err != nil {
		t.Fatalf("Wiederanlauf erwartet Erfolg, bekam: %v", err)
	}

	if count := countJournalEvents(t, db, string(kasse.EventTypeKassensturzDurchgefuehrtV1)); count != 1 {
		t.Errorf("nach Wiederanlauf: erwartet genau 1 kassensturz-Event, gespeichert: %d", count)
	}
	if count := countJournalEvents(t, db, string(kasse.EventTypeDifferenzSollIstGebuchtV1)); count != 1 {
		t.Errorf("nach Wiederanlauf: erwartet genau 1 differenz-Event, gespeichert: %d", count)
	}
	if count := countJournalEvents(t, db, string(kasse.EventTypeTagesabschlussErstelltV1)); count != 1 {
		t.Errorf("nach Wiederanlauf: erwartet genau 1 tagesabschluss-Event, gespeichert: %d", count)
	}

	var status string
	if err := db.QueryRow("SELECT status FROM kassensitzungen").Scan(&status); err != nil {
		t.Fatalf("kassensitzung status lesen: %v", err)
	}
	if status != string(kasse.KassensitzungAbgeschlossen) {
		t.Errorf("erwartet Status %q, gespeichert: %q", kasse.KassensitzungAbgeschlossen, status)
	}
}

// unterbrochenesJournalRepo runs unterbrechung once, right before the closing event vorTyp is written:
// after the Abschluss has read what the event states.
type unterbrochenesJournalRepo struct {
	kassenjournalRepo
	vorTyp        kasse.EventType
	unterbrechung func()
	unterbrochen  bool
}

func (u *unterbrochenesJournalRepo) WriteAbschlussEvent(ctx context.Context, e event.Event, kassensitzungNr, erwarteteEvents int) error {
	if e.Type == string(u.vorTyp) && !u.unterbrochen {
		u.unterbrochen = true
		u.unterbrechung()
	}
	return u.kassenjournalRepo.WriteAbschlussEvent(ctx, e, kassensitzungNr, erwarteteEvents)
}

// The client drops the connection behind the barrier, so the request context dies. Nothing gets booked, and
// the reset still reopens the session.
func TestKasseAbschliessen_VerbindungsabbruchSetztStatusZurueck(t *testing.T) {
	ctx, _, db, userID := setupKassenfuehrungIntegration(t)
	anfrage, abbrechen := context.WithCancel(ctx)
	defer abbrechen()
	cmd := gateCommand(db)
	cmd.KassenjournalRepo = &unterbrochenesJournalRepo{
		kassenjournalRepo: cmd.KassenjournalRepo,
		vorTyp:            kasse.EventTypeKassensturzDurchgefuehrtV1,
		unterbrechung: func() {
			if status := kassensitzungStatus(t, db); status != string(kasse.KassensitzungWirdAbgeschlossen) {
				t.Errorf("vor dem Abbruch: Status = %q, erwartet 'wird_abgeschlossen'", status)
			}
			abbrechen()
		},
	}

	if _, err := cmd.KasseAbschliessen(anfrage, userID, "test", 500, 0); err == nil {
		t.Error("abgebrochene Anfrage: Fehler erwartet, bekam nil")
	}
	if count := countJournalEvents(t, db, string(kasse.EventTypeKassensturzDurchgefuehrtV1)); count != 0 {
		t.Errorf("erwartet kein kassensturz-Event, gespeichert: %d", count)
	}
	if status := kassensitzungStatus(t, db); status != string(kasse.KassensitzungOffen) {
		t.Errorf("Status = %q, erwartet 'offen'", status)
	}
}

// wartendesJournalRepo holds the first journal read behind the barrier until the request is dead, so a round
// never closes the session.
type wartendesJournalRepo struct {
	kassenjournalRepo
}

func (w wartendesJournalRepo) CountKassensitzungEvents(ctx context.Context, kassensitzungNr int) (int, error) {
	<-ctx.Done()
	return w.kassenjournalRepo.CountKassensitzungEvents(ctx, kassensitzungNr)
}

// wartetAufBarriere waits until the barrier UPDATE queues behind the row lock of a booking.
func wartetAufBarriere(t *testing.T, db *sql.DB) {
	t.Helper()
	for frist := time.Now().Add(5 * time.Second); time.Now().Before(frist); time.Sleep(time.Millisecond) {
		var wartet bool
		if err := db.QueryRow(
			"SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock' AND query LIKE '%UPDATE kassensitzungen%')",
		).Scan(&wartet); err != nil {
			t.Fatalf("pg_stat_activity lesen: %v", err)
		}
		if wartet {
			return
		}
	}
	t.Fatal("die Barriere wartet nicht auf die Buchung")
}

// The client drops the connection while the barrier UPDATE commits, so its answer may be lost. Each round
// hits that window only by chance.
func TestKasseAbschliessen_VerbindungsabbruchAnDerBarriere(t *testing.T) {
	ctx, _, db, userID := setupKassenfuehrungIntegration(t)
	cmd := gateCommand(db)
	cmd.KassenjournalRepo = wartendesJournalRepo{cmd.KassenjournalRepo}

	for runde := range 40 {
		buchung, err := db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("Buchung beginnen: %v", err)
		}
		if _, err := buchung.ExecContext(ctx, "SELECT status FROM kassensitzungen FOR SHARE"); err != nil {
			t.Fatalf("Zeile sperren: %v", err)
		}

		anfrage, abbrechen := context.WithCancel(ctx)
		fertig := make(chan error, 1)
		go func() {
			_, err := cmd.KasseAbschliessen(anfrage, userID, "test", 500, 0)
			fertig <- err
		}()
		wartetAufBarriere(t, db)
		if err := buchung.Commit(); err != nil {
			t.Errorf("Buchung committen: %v", err)
		}
		abbrechen()

		if err := <-fertig; err == nil {
			t.Fatalf("Runde %d: abgebrochene Anfrage: Fehler erwartet, bekam nil", runde)
		}
		if status := kassensitzungStatus(t, db); status != string(kasse.KassensitzungOffen) {
			t.Fatalf("Runde %d: Status = %q, erwartet 'offen'", runde, status)
		}
	}
}

// verkaufNachAbbruch: an Abschluss with an outdated Soll fails and lifts the barrier; a sale of 350 follows.
func verkaufNachAbbruch(ctx context.Context, t *testing.T, db *sql.DB, userID int) {
	t.Helper()
	signaturauftraegeErledigen(t, db)
	if _, err := gateCommand(db).KasseAbschliessen(ctx, userID, "B", 600, 9999); !errors.Is(err, ErrBuchungenNachKassensturz) {
		t.Fatalf("zweiter Abschluss: erwartet ErrBuchungenNachKassensturz, bekam %v", err)
	}
	bezahlteBestellungAmTisch(ctx, t, db, userID, 350)
}

func setzeBarriere(ctx context.Context, t *testing.T, db *sql.DB) {
	t.Helper()
	sitzungen := kassensitzungen_repo.NewRepository(db)
	ks, err := sitzungen.GetAktiveKassensitzung(ctx)
	if err != nil || ks == nil {
		t.Fatalf("aktive Sitzung: %v (err %v)", ks, err)
	}
	if _, err := sitzungen.SetKassensitzungWirdAbgeschlossen(ctx, ks.ZNr); err != nil {
		t.Fatalf("Barriere setzen: %v", err)
	}
}

// A second Abschluss with an outdated Soll fails and lifts the barrier under the first one, and a sale of
// 350 gets in. The first Abschluss must not write figures read before that sale: neither into the open
// session nor behind the barrier a third Abschluss has set again.
func TestKasseAbschliessen_VerkaufNachFremdemAbbruch(t *testing.T) {
	for _, tc := range []struct {
		name         string
		vorTyp       kasse.EventType
		neueBarriere bool
		wantStatus   kasse.KassensitzungStatus
	}{
		{"vor dem Kassensturz, Sitzung offen", kasse.EventTypeKassensturzDurchgefuehrtV1, false, kasse.KassensitzungOffen},
		{"vor dem Kassensturz, Barriere wieder gesetzt", kasse.EventTypeKassensturzDurchgefuehrtV1, true, kasse.KassensitzungWirdAbgeschlossen},
		{"vor dem Tagesabschluss, Sitzung offen", kasse.EventTypeTagesabschlussErstelltV1, false, kasse.KassensitzungOffen},
		{"vor dem Tagesabschluss, Barriere wieder gesetzt", kasse.EventTypeTagesabschlussErstelltV1, true, kasse.KassensitzungWirdAbgeschlossen},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, _, db, userID := setupKassenfuehrungIntegration(t)
			erster := gateCommand(db)
			erster.KassenjournalRepo = &unterbrochenesJournalRepo{
				kassenjournalRepo: erster.KassenjournalRepo,
				vorTyp:            tc.vorTyp,
				unterbrechung: func() {
					verkaufNachAbbruch(ctx, t, db, userID)
					if tc.neueBarriere {
						setzeBarriere(ctx, t, db)
					}
				},
			}

			_, err := erster.KasseAbschliessen(ctx, userID, "A", 500, 0)
			if !errors.Is(err, ErrConflict) {
				t.Errorf("erster Abschluss: erwartet ErrConflict, bekam %v", err)
			}
			if count := countJournalEvents(t, db, string(tc.vorTyp)); count != 0 {
				t.Errorf("erwartet kein %s-Event, gespeichert: %d", tc.vorTyp, count)
			}
			if status := kassensitzungStatus(t, db); status != string(tc.wantStatus) {
				t.Errorf("Status = %q, erwartet %q", status, tc.wantStatus)
			}
		})
	}
}
