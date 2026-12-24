package postgres

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/sicherung"
)

const sicherungLog = "sicherung.log"

// Zugang ist die Anmeldung an der Datenbank DB.
type Zugang struct {
	User     string
	Password string
	DB       string
}

// Dump sichert die Datenbank nach ziel. Die Datei bekommt ihren Namen erst, wenn pg_restore sie
// von Anfang bis Ende gelesen hat: Was unter ziel liegt, ist vollständig.
func (c Cluster) Dump(ctx context.Context, z Zugang, ziel string) error {
	teil := ziel + sicherung.TeilEndung
	err := c.client(ctx, z, "pg_dump", "-Fc", "-f", teil)
	if err == nil {
		err = c.Abschliessen(ctx, ziel)
	}
	if err != nil {
		if rmErr := os.Remove(teil); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
			err = errors.Join(err, rmErr)
		}
		return fmt.Errorf("backup: %w", err)
	}
	return nil
}

// Abschliessen prüft den fertig geschriebenen Dump <ziel>.teil und gibt ihm seinen Namen.
func (c Cluster) Abschliessen(ctx context.Context, ziel string) error {
	teil := ziel + sicherung.TeilEndung
	if err := c.Lesbar(ctx, teil); err != nil {
		return err
	}
	if err := aufDiePlatte(teil); err != nil {
		return err
	}
	return layout.Umbenennen(ctx, teil, ziel)
}

// Lesbar liest eine .dump-Datei von Anfang bis Ende.
func (c Cluster) Lesbar(ctx context.Context, quelle string) error {
	return c.runEnv(ctx, "pg_restore", sicherungLog, nil, "-f", os.DevNull, quelle)
}

// Restore spielt quelle (.dump oder .sql) in einer Transaktion in die leere Datenbank ein.
func (c Cluster) Restore(ctx context.Context, z Zugang, quelle string) error {
	if istSQL(quelle) {
		return c.client(ctx, z, "psql", "-X", "-q", "-1", "-v", "ON_ERROR_STOP=1", "-f", quelle)
	}
	return c.client(ctx, z, "pg_restore", "-1", "--exit-on-error", quelle)
}

// SchemaVersion liest die Nummer der letzten Migration aus einer .dump- oder .sql-Datei.
func (c Cluster) SchemaVersion(ctx context.Context, quelle string) (int, error) {
	sql := quelle
	if !istSQL(quelle) {
		sql = filepath.Join(c.Temp, "schema-version.sql")
		defer os.Remove(sql) //nolint:errcheck // nur eine Zwischendatei
		if err := c.runEnv(ctx, "pg_restore", sicherungLog, nil, "-a", "-n", "public", "-t", "schema_migrations", "-f", sql, quelle); err != nil {
			return 0, err
		}
	}
	f, err := os.Open(sql)
	if err != nil {
		return 0, err
	}
	defer f.Close() //nolint:errcheck // nur gelesen
	return sicherung.SchemaVersion(f)
}

func istSQL(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".sql")
}

// client gibt das Passwort über die Umgebung weiter; Argumente stünden in der Prozessliste.
func (c Cluster) client(ctx context.Context, z Zugang, name string, args ...string) error {
	verbindung := []string{"-w", "-h", "127.0.0.1", "-p", strconv.Itoa(c.Port), "-U", z.User, "-d", z.DB}
	return c.runEnv(ctx, name, sicherungLog, []string{"PGPASSWORD=" + z.Password}, append(verbindung, args...)...)
}

func aufDiePlatte(path string) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	return errors.Join(f.Sync(), f.Close())
}
