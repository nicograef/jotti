//go:build integration

package tisch_repo

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/nicograef/jotti/backend/repository/repotest/dbreset"

	_ "github.com/jackc/pgx/v5/stdlib"
	dbpkg "github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/backend/db/dbtest"
	"github.com/nicograef/jotti/backend/domain/event"
	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/domain/tisch"
	"github.com/nicograef/jotti/backend/repository/kassenjournal_repo"
)

func setup(t *testing.T) (Repository, func(t *testing.T)) {
	db := dbtest.Open(t.Context())

	clean := func() error {
		_, err := db.Exec("DELETE FROM tische")
		return err
	}

	if err := clean(); err != nil {
		t.Fatalf("Failed to clean tische table: %v", err)
	}

	return NewRepository(db), func(t *testing.T) {
		if err := clean(); err != nil {
			t.Fatalf("Failed to clean tische table: %v", err)
		}

		_ = db.Close()
	}
}

// tischStatus liest den Status direkt aus der Tabelle — GetTisch filtert
// 'deleted' weg und taugt deshalb nicht, um ein Soft-Delete nachzuweisen.
func tischStatus(t *testing.T, repo Repository, tischID int) string {
	t.Helper()

	var status string
	if err := repo.db.QueryRow("SELECT status FROM tische WHERE id = $1", tischID).Scan(&status); err != nil {
		t.Fatalf("Failed to read tisch status: %v", err)
	}
	return status
}

func TestCreateTische_AllesOderNichts(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()
	neu := func(name string) tisch.Tisch {
		now := time.Now().UTC()
		return tisch.Tisch{Name: name, Status: tisch.ActiveStatus, CreatedAt: now, UpdatedAt: now}
	}
	namen := func() []string {
		t.Helper()
		alle, err := repo.GetAlleTische(ctx)
		if err != nil {
			t.Fatalf("GetAlleTische: %v", err)
		}
		result := make([]string, 0, len(alle))
		for _, tbl := range alle {
			result = append(result, tbl.Name)
		}
		return result
	}

	if _, err := repo.CreateTisch(ctx, neu("Tisch 2")); err != nil {
		t.Fatalf("CreateTisch: %v", err)
	}

	_, err := repo.CreateTische(ctx, []tisch.Tisch{neu("Tisch 1"), neu("Tisch 2"), neu("Tisch 3")})
	if !errors.Is(err, dbpkg.ErrAlreadyExists) {
		t.Fatalf("expected ErrAlreadyExists, got %v", err)
	}
	if got, want := namen(), []string{"Tisch 2"}; !slices.Equal(got, want) {
		t.Fatalf("after the failed batch: expected %v, got %v", want, got)
	}

	ids, err := repo.CreateTische(ctx, []tisch.Tisch{neu("Tisch 3"), neu("Tisch 4")})
	if err != nil {
		t.Fatalf("CreateTische: %v", err)
	}
	if len(ids) != 2 {
		t.Errorf("expected 2 IDs, got %v", ids)
	}
	if got, want := namen(), []string{"Tisch 2", "Tisch 3", "Tisch 4"}; !slices.Equal(got, want) {
		t.Errorf("expected %v, got %v", want, got)
	}
}

func TestGetAlleTischeDB(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()
	now := time.Now().UTC()
	_, _ = repo.CreateTisch(ctx, tisch.Tisch{Name: "GetAll Test 1", Status: tisch.ActiveStatus, CreatedAt: now, UpdatedAt: now})
	_, _ = repo.CreateTisch(ctx, tisch.Tisch{Name: "GetAll Test 2", Status: tisch.ActiveStatus, CreatedAt: now, UpdatedAt: now})

	tables, err := repo.GetAlleTische(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(tables) != 2 {
		t.Errorf("expected exactly 2 tables, got %d", len(tables))
	}
}

func TestGetAlleTischNamenDB_EnthaeltGeloeschteTische(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()
	now := time.Now().UTC()
	aktivID, _ := repo.CreateTisch(ctx, tisch.Tisch{Name: "Zelt A1", Status: tisch.ActiveStatus, CreatedAt: now, UpdatedAt: now})
	geloeschtID, _ := repo.CreateTisch(ctx, tisch.Tisch{Name: "Stehtisch Bar", Status: tisch.DeletedStatus, CreatedAt: now, UpdatedAt: now})

	namen, err := repo.GetAlleTischNamen(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if namen[aktivID] != "Zelt A1" {
		t.Errorf("name of active tisch = %q, want Zelt A1", namen[aktivID])
	}
	if namen[geloeschtID] != "Stehtisch Bar" {
		t.Errorf("name of deleted tisch = %q, want Stehtisch Bar", namen[geloeschtID])
	}
}

func TestUpdateTischDB(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()
	now := time.Now().UTC()
	tableID, _ := repo.CreateTisch(ctx, tisch.Tisch{Name: "Update Test Table", Status: tisch.ActiveStatus, CreatedAt: now, UpdatedAt: now})

	err := repo.UpdateTisch(ctx, tisch.Tisch{ID: tableID, Name: "Updated Table Name", Status: tisch.ActiveStatus, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	tables, err := repo.GetAlleTische(ctx)
	if err != nil {
		t.Fatalf("expected no error getting table, got %v", err)
	}
	if tables[0].Name != "Updated Table Name" {
		t.Errorf("expected name 'Updated Table Name', got %s", tables[0].Name)
	}
}

func TestUpdateTischDB_NotFound(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()
	now := time.Now().UTC()
	err := repo.UpdateTisch(ctx, tisch.Tisch{ID: 999999, Name: "New Name", Status: tisch.ActiveStatus, CreatedAt: now, UpdatedAt: now})

	if !errors.Is(err, dbpkg.ErrNotFound) {
		t.Errorf("expected table not found error, got %v", err)
	}
}

// setupSaldo clears the journal so the tisch_sessions projection holds only each test's events.
// It returns a kassenjournal_repo to write those events, a fresh user and an offene Kassensitzung.
func setupSaldo(t *testing.T) (Repository, kassenjournal_repo.Repository, *sql.DB, int, int, func()) {
	t.Helper()
	db := dbtest.Open(t.Context())

	dbreset.ResetDB(t, db)

	var userID int
	if err := db.QueryRow(
		"INSERT INTO users (name, username, role, status, password_hash, onetime_password_hash, created_at, updated_at) VALUES ('nico', 'nico', 'admin', 'active', 'hash', 'hash', now(), now()) RETURNING id",
	).Scan(&userID); err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	var zNr int
	if err := db.QueryRow(
		"INSERT INTO kassensitzungen (datum, bezeichnung, status, created_at, updated_at) VALUES ((NOW() AT TIME ZONE 'Europe/Berlin')::date, 'Test-Sitzung', 'offen', NOW(), NOW()) RETURNING z_nr",
	).Scan(&zNr); err != nil {
		t.Fatalf("Failed to create kassensitzung: %v", err)
	}

	return NewRepository(db), kassenjournal_repo.NewRepository(db), db, userID, zNr, func() {
		dbreset.ResetDB(t, db)
		_ = db.Close()
	}
}

// writeBestellung writes a bestellung-aufgenommen:v1 event for the given tisch via
// the real WriteEvent path so the tisch_sessions projection (and its saldo_cents)
// is built exactly as in production.
func writeBestellung(t *testing.T, kjRepo kassenjournal_repo.Repository, userID, zNr, tischID, gesamtCents int) {
	t.Helper()
	subject := kasse.TischSessionSubject(zNr, tischID)
	data := map[string]any{
		"bestellungId": "b0000000-0000-0000-0000-00000000000" + itoaLast(tischID),
		"positionen": []map[string]any{{
			"positionId":       "p0000000-0000-0000-0000-00000000000" + itoaLast(tischID),
			"varianteId":       1,
			"produktName":      "Bier",
			"varianteName":     "0.5L",
			"kategorie":        "getraenk",
			"einzelpreisCents": gesamtCents,
			"menge":            1,
		}},
		"gesamtPreisCents": gesamtCents,
		"kommentar":        "",
	}
	e, err := event.New(userID, "nico", "bestellung-aufgenommen:v1", subject, data)
	if err != nil {
		t.Fatalf("Failed to build bestellung event: %v", err)
	}
	if _, err := kjRepo.WriteEvent(context.Background(), e, kasse.StreamTypeTischSession, zNr); err != nil {
		t.Fatalf("Failed to write bestellung event: %v", err)
	}
}

// itoaLast returns the last decimal digit of n as a string, keeping the fabricated
// UUIDs above unique per tisch.
func itoaLast(n int) string {
	return strconv.Itoa(n % 10)
}

func TestGetTischSaldiAktiveSitzungDB(t *testing.T) {
	repo, kjRepo, db, userID, zNr, teardown := setupSaldo(t)
	defer teardown()
	ctx := context.Background()

	tischMitSaldo, err := repo.CreateTisch(ctx, tisch.Tisch{Name: "Tisch mit Saldo", Status: tisch.ActiveStatus, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatalf("Failed to create tisch: %v", err)
	}
	tischOhneSaldo, err := repo.CreateTisch(ctx, tisch.Tisch{Name: "Tisch ohne Saldo", Status: tisch.ActiveStatus, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatalf("Failed to create tisch: %v", err)
	}

	// Nur der erste Tisch bekommt eine Bestellung → offener Saldo aus der Projektion.
	writeBestellung(t, kjRepo, userID, zNr, tischMitSaldo, 1250)

	saldi, err := repo.GetTischSaldiAktiveSitzung(ctx)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if saldi[tischMitSaldo] != 1250 {
		t.Errorf("expected saldo 1250 for tisch %d, got %d", tischMitSaldo, saldi[tischMitSaldo])
	}
	if _, ok := saldi[tischOhneSaldo]; ok {
		t.Errorf("tisch %d without a bestellung must not appear in the saldo map", tischOhneSaldo)
	}

	// Hinter der Abschluss-Barriere bleibt der Saldo sichtbar.
	if _, err := db.Exec("UPDATE kassensitzungen SET status = 'wird_abgeschlossen' WHERE z_nr = $1", zNr); err != nil {
		t.Fatalf("Failed to set the barrier: %v", err)
	}
	saldiHinterBarriere, err := repo.GetTischSaldiAktiveSitzung(ctx)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if saldiHinterBarriere[tischMitSaldo] != 1250 {
		t.Errorf("behind the barrier: expected saldo 1250, got %d", saldiHinterBarriere[tischMitSaldo])
	}

	// Der Saldo einer abgeschlossenen Sitzung darf nicht durchsickern.
	if _, err := db.Exec("UPDATE kassensitzungen SET status = 'abgeschlossen' WHERE z_nr = $1", zNr); err != nil {
		t.Fatalf("Failed to close kassensitzung: %v", err)
	}
	saldiNachAbschluss, err := repo.GetTischSaldiAktiveSitzung(ctx)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(saldiNachAbschluss) != 0 {
		t.Errorf("closed session must not leak a saldo, got %v", saldiNachAbschluss)
	}
}

// Deactivating or deleting refuses a Tisch with open saldo in the active Kassensitzung, also behind the
// barrier of a running Abschluss; the saldo of a closed session no longer blocks.
func TestAendereStatusDB_OffenerSaldo(t *testing.T) {
	repo, kjRepo, db, userID, zNr, teardown := setupSaldo(t)
	defer teardown()
	ctx := context.Background()

	now := time.Now().UTC()
	tischMitSaldo, err := repo.CreateTisch(ctx, tisch.Tisch{Name: "Tisch mit Saldo", Status: tisch.ActiveStatus, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatalf("Failed to create tisch: %v", err)
	}
	tischOhneSaldo, err := repo.CreateTisch(ctx, tisch.Tisch{Name: "Tisch ohne Saldo", Status: tisch.ActiveStatus, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatalf("Failed to create tisch: %v", err)
	}
	writeBestellung(t, kjRepo, userID, zNr, tischMitSaldo, 800)

	deaktiviert := func(id int, name string) tisch.Tisch {
		return tisch.Tisch{ID: id, Name: name, Status: tisch.InactiveStatus, CreatedAt: now, UpdatedAt: now}
	}
	if err := repo.AendereStatus(ctx, deaktiviert(tischMitSaldo, "Tisch mit Saldo"), true); !errors.Is(err, tisch.ErrOffenerSaldo) {
		t.Fatalf("expected ErrOffenerSaldo for tisch %d, got %v", tischMitSaldo, err)
	}
	if status := tischStatus(t, repo, tischMitSaldo); status != string(tisch.ActiveStatus) {
		t.Errorf("refused change must leave status active, got %q", status)
	}
	if err := repo.AendereStatus(ctx, deaktiviert(tischOhneSaldo, "Tisch ohne Saldo"), true); err != nil {
		t.Fatalf("expected tisch %d without saldo to deactivate, got %v", tischOhneSaldo, err)
	}
	if status := tischStatus(t, repo, tischOhneSaldo); status != string(tisch.InactiveStatus) {
		t.Errorf("expected status inactive, got %q", status)
	}

	if _, err := db.Exec("UPDATE kassensitzungen SET status = 'wird_abgeschlossen' WHERE z_nr = $1", zNr); err != nil {
		t.Fatalf("Failed to set the barrier: %v", err)
	}
	geloescht := tisch.Tisch{ID: tischMitSaldo, Name: "Tisch mit Saldo", Status: tisch.DeletedStatus, CreatedAt: now, UpdatedAt: now}
	if err := repo.AendereStatus(ctx, geloescht, true); !errors.Is(err, tisch.ErrOffenerSaldo) {
		t.Errorf("behind the barrier: expected ErrOffenerSaldo for tisch %d, got %v", tischMitSaldo, err)
	}
	if status := tischStatus(t, repo, tischMitSaldo); status != string(tisch.ActiveStatus) {
		t.Errorf("behind the barrier: refused delete must leave status active, got %q", status)
	}

	if _, err := db.Exec("UPDATE kassensitzungen SET status = 'abgeschlossen' WHERE z_nr = $1", zNr); err != nil {
		t.Fatalf("Failed to close kassensitzung: %v", err)
	}
	if err := repo.AendereStatus(ctx, deaktiviert(tischMitSaldo, "Tisch mit Saldo"), true); err != nil {
		t.Errorf("closed session must not block tisch %d, got %v", tischMitSaldo, err)
	}
}
