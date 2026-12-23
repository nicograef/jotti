// Package schema legt die Datenbank an und spielt die Migrationen mit golang-migrate ein,
// in dieselbe Tabelle schema_migrations wie das Migrate-Image.
package schema

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5" // registriert pgx5://
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib" // registriert den Treiber "pgx"
)

// EnsureDatabase legt die Datenbank name an, falls sie fehlt; dsn zeigt auf die Datenbank postgres.
func EnsureDatabase(ctx context.Context, dsn, name string) error {
	found, err := DatabaseExists(ctx, dsn, name)
	if err != nil || found {
		return err
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return err
	}
	defer db.Close() //nolint:errcheck // nur ein CREATE DATABASE
	if _, err := db.ExecContext(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
		return fmt.Errorf("neue Datenbank anlegen: %w", err)
	}
	return nil
}

// DatabaseExists sucht die Datenbank name; dsn zeigt auf die Datenbank postgres.
func DatabaseExists(ctx context.Context, dsn, name string) (found bool, err error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return false, err
	}
	defer db.Close() //nolint:errcheck // nur gelesen
	if err := db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)", name).Scan(&found); err != nil {
		return false, fmt.Errorf("bestehende Datenbank suchen: %w", err)
	}
	return found, nil
}

// CreateMigrated legt die Datenbank name fertig migriert an, falls sie fehlt. Bis dahin heißt sie
// <name>_neu: Ein Stromausfall mitten in den ersten Migrationen hinterlässt so nichts, was bleibt.
func CreateMigrated(ctx context.Context, adminDSN, name string, migrationsDSN func(db string) string, src fs.FS) error {
	found, err := DatabaseExists(ctx, adminDSN, name)
	if err != nil || found {
		return err
	}
	neu := name + "_neu"
	quoted := pgx.Identifier{neu}.Sanitize()
	db, err := sql.Open("pgx", adminDSN)
	if err != nil {
		return err
	}
	defer db.Close() //nolint:errcheck // nur ein Handle
	if _, err := db.ExecContext(ctx, "DROP DATABASE IF EXISTS "+quoted+" WITH (FORCE)"); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, "CREATE DATABASE "+quoted); err != nil {
		return err
	}
	if err := Migrate(ctx, migrationsDSN(neu), src); err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, "ALTER DATABASE "+quoted+" RENAME TO "+pgx.Identifier{name}.Sanitize())
	return err
}

// Stand liest die letzte Migration und ob sie abbrach; ohne Tabelle oder Eintrag sind beide leer.
func Stand(ctx context.Context, dsn string) (version int, dirty bool, err error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return 0, false, err
	}
	defer db.Close() //nolint:errcheck // nur gelesen
	var table sql.NullString
	if err := db.QueryRowContext(ctx, "SELECT to_regclass('public.schema_migrations')::text").Scan(&table); err != nil || !table.Valid {
		return 0, false, err
	}
	err = db.QueryRowContext(ctx, "SELECT version, dirty FROM public.schema_migrations").Scan(&version, &dirty)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	return version, dirty, err
}

// Migrate spielt alle Migrationen aus src (NN_name.up.sql) ein; dsn hat das Schema pgx5://.
func Migrate(ctx context.Context, dsn string, src fs.FS) error {
	source, err := iofs.New(src, ".")
	if err != nil {
		return err
	}
	m, err := migrate.NewWithSourceInstance("iofs", source, dsn)
	if err != nil {
		return err
	}
	defer m.Close() //nolint:errcheck // Fehler beim Schließen ändern das Ergebnis nicht

	done := make(chan error, 1)
	go func() { done <- m.Up() }()
	select {
	case err := <-done:
		if err != nil && !errors.Is(err, migrate.ErrNoChange) {
			return err
		}
		return nil
	case <-ctx.Done():
		m.GracefulStop <- true
		// The run stops after its current migration; a failure in that one still counts.
		if err := <-done; err != nil && !errors.Is(err, migrate.ErrNoChange) {
			return errors.Join(ctx.Err(), err)
		}
		return ctx.Err()
	}
}
