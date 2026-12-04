// Package dbreset returns the integration test database to its migrated state.
// It stands apart from repotest, which kassenjournal_repo's own tests could not import.
package dbreset

import (
	"context"
	"database/sql"
	"testing"
)

// resetStmts run children before parents. kassenidentitaet and schema_migrations stay untouched.
var resetStmts = []string{
	"DELETE FROM tse_signaturauftraege",
	"DELETE FROM tse_stoerungen",
	"DELETE FROM druckauftraege",
	"DELETE FROM zusatzdrucker",
	"DELETE FROM tisch_favoriten",
	"DELETE FROM tisch_sessions",
	"ALTER TABLE kassenjournal DISABLE TRIGGER kassenjournal_no_delete",
	"DELETE FROM kassenjournal",
	"ALTER TABLE kassenjournal ENABLE TRIGGER kassenjournal_no_delete",
	"DELETE FROM kassensitzungen",
	"DELETE FROM produkt_varianten",
	"DELETE FROM produkte",
	"DELETE FROM tische",
	"DELETE FROM betreiber",
	"DELETE FROM users",
	"UPDATE druckstationen SET drucker_ip = '', bonmodus = 'pro_position' WHERE kategorie IN ('essen', 'getraenk', 'sonstiges')",
	"UPDATE druckstationen SET drucker_ip = '', bonmodus = 'pro_bestellung' WHERE kategorie = 'abholbon'",
	"UPDATE druckstationen SET drucker_ip = '', bonmodus = NULL WHERE kategorie = 'kassenbeleg'",
	// A reset of the seed engine empties tse_konfiguration, so the singleton row is upserted.
	"INSERT INTO tse_konfiguration (id, api_key, api_secret, tss_id, client_id, updated_at) VALUES (1, '', '', '', '', NOW()) ON CONFLICT (id) DO UPDATE SET api_key = '', api_secret = '', tss_id = '', client_id = ''",
	"UPDATE tse_stammdaten SET seriennummer = '', signatur_algorithmus = '', public_key = '', zertifikat = '', log_time_format = '', updated_at = NOW() WHERE id = 1",
}

// ResetDB empties every table the integration tests write and restores the migrations' singleton rows.
func ResetDB(t testing.TB, db *sql.DB) {
	t.Helper()
	// Background, not t.Context(): cleanup functions call ResetDB after t.Context() is cancelled.
	ctx := context.Background()
	for _, stmt := range resetStmts {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("reset %q: %v", stmt, err)
		}
	}
}
