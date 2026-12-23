package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/nicograef/jotti/backend/config"
	dbpkg "github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/postgres"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/schema"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/sicherung"
	"github.com/nicograef/jotti/windows/starter/core"
	"github.com/nicograef/jotti/windows/starter/host"
)

// Zugang ist die Anmeldung an der Datenbank von jotti.
func Zugang(cfg config.Config) postgres.Zugang {
	return postgres.Zugang{User: cfg.Postgres.User, Password: cfg.Postgres.Password, DB: cfg.Postgres.DBName}
}

// sichereVorUpdate zieht nach einem Versionswechsel das Backup, bevor eine Migration läuft. Scheitert
// ein Start danach, gilt beim nächsten Versuch weiter dieses Backup: Ein neues enthielte schon die
// Migrationen der neuen Version.
func (s Stack) sichereVorUpdate(ctx context.Context, cfg config.Config, cluster postgres.Cluster, hatDaten bool) error {
	lv := ReadLastVersion(s.Paths.LastVersion)
	if !core.ShouldBackup(lv, s.Version, hatDaten) {
		return nil
	}
	da, err := schema.DatabaseExists(ctx, ConnString(cfg, "postgres"), cfg.Postgres.DBName)
	if err != nil || !da {
		return err
	}
	update, err := sicherung.LiesUpdate(s.Paths)
	if err != nil {
		return err
	}
	if update == nil || update.Nach != s.Version {
		update = &sicherung.Update{Von: lv, Nach: s.Version}
	}
	if update.Dump != "" {
		if _, err := os.Stat(update.Dump); err == nil {
			return nil
		}
	}
	if err := sicherung.RaeumeTeile(s.Paths.Backups); err != nil {
		return err
	}
	ziel := filepath.Join(s.Paths.Backups, sicherung.Name(time.Now(), lv))
	if err := cluster.Dump(ctx, Zugang(cfg), ziel); err != nil {
		return err
	}
	update.Dump = ziel
	if err := sicherung.SchreibeUpdate(ctx, s.Paths, *update); err != nil {
		return err
	}
	slog.Info("Backup vor dem Update liegt bereit", "datei", ziel)
	if err := sicherung.Rotiere(s.Paths.Backups); err != nil {
		slog.Warn("Alte Backups lassen sich nicht aufraeumen", "error", err)
	}
	return nil
}

// spieleEin führt einen offenen Auftrag aus. Der Dump läuft in einen eigenen Cluster neben pgdata,
// das erst bei Erfolg weicht: Ein Dump, der sich nicht einspielen lässt, ändert nichts.
func (s Stack) spieleEin(ctx context.Context, cfg config.Config, cluster postgres.Cluster) error {
	auftrag, err := sicherung.LiesAuftrag(s.Paths)
	if err != nil || auftrag == nil {
		return err
	}
	if auftrag.Version != s.Version {
		return fmt.Errorf("der Auftrag zum Einspielen gilt fuer Version %s, es laeuft %s", auftrag.Version, s.Version)
	}
	if !auftrag.Getauscht(s.Paths) {
		neu := cluster
		neu.Data = einspielOrdner(s.Paths)
		if err := s.fuelle(ctx, cfg, neu, auftrag.Datei); err != nil {
			return fmt.Errorf("backup %s nicht einspielbar: %w", auftrag.Datei, err)
		}
		if err := sicherung.Tausche(context.WithoutCancel(ctx), s.Paths, auftrag, neu.Data); err != nil {
			return err
		}
		slog.Info("Backup ist eingespielt", "datei", auftrag.Datei, "abgeloest", auftrag.Verworfen)
	}
	if auftrag.Wiederholung {
		return sicherung.LoescheAuftrag(s.Paths)
	}
	return sicherung.SchreibeLetzteVersion(ctx, s.Paths, s.Version)
}

// errHalbeMigration heißt: Ein Stromausfall hat eine Migration unterbrochen.
var errHalbeMigration = errors.New("eine Migration wurde unterbrochen")

// verwirfHalbeMigration bereitet den Weg zurück vor die unterbrochene Migration; der nächste Aufruf
// von oeffneDatenbank geht ihn. Die halbe Datenbank bleibt als pgdata-verworfen-<zeit> liegen.
func (s Stack) verwirfHalbeMigration(ctx context.Context, cluster postgres.Cluster) error {
	slog.Warn("Eine unterbrochene Migration wird aus dem Backup wiederholt")
	if err := cluster.Stop(ctx); err != nil {
		return err
	}
	auftrag, err := sicherung.LiesAuftrag(s.Paths)
	if err != nil {
		return err
	}
	if auftrag != nil {
		return sicherung.Verwirf(ctx, s.Paths)
	}
	update, err := sicherung.LiesUpdate(s.Paths)
	if err != nil {
		return err
	}
	if update == nil || update.Nach != s.Version || update.Dump == "" {
		return fmt.Errorf("%w, und es gibt kein Backup dazu", errHalbeMigration)
	}
	return sicherung.SchreibeAuftrag(ctx, s.Paths, sicherung.Auftrag{Datei: update.Dump, Version: s.Version, Wiederholung: true})
}

// fuelle legt den Cluster neu an, spielt datei ein, prüft das Ergebnis und stoppt ihn wieder.
func (s Stack) fuelle(ctx context.Context, cfg config.Config, neu postgres.Cluster, datei string) (err error) {
	hoechste, err := sicherung.HoechsteMigration(s.Migrations)
	if err != nil {
		return err
	}
	// Reste eines abgebrochenen Laufs; echte Daten liegen nie in diesem Ordner.
	if err := os.RemoveAll(neu.Data); err != nil {
		return err
	}
	bootCtx := context.WithoutCancel(ctx)
	if err := neu.Init(bootCtx, cfg.Postgres.User, cfg.Postgres.Password); err != nil {
		return err
	}
	if err := neu.Start(bootCtx); err != nil {
		return err
	}
	defer func() { err = errors.Join(err, neu.Stop(bootCtx)) }()
	if err := schema.EnsureDatabase(ctx, ConnString(cfg, "postgres"), cfg.Postgres.DBName); err != nil {
		return err
	}
	if err := neu.Restore(ctx, Zugang(cfg), datei); err != nil {
		return err
	}
	db, err := dbpkg.Open(ctx, ConnString(cfg, cfg.Postgres.DBName))
	if err != nil {
		return err
	}
	defer db.Close() //nolint:errcheck // Postgres stoppt direkt danach
	return pruefeEingespielt(ctx, db, hoechste)
}

func pruefeEingespielt(ctx context.Context, db *sql.DB, hoechste int) error {
	var version int
	var dirty bool
	if err := db.QueryRowContext(ctx, "SELECT version, dirty FROM public.schema_migrations").Scan(&version, &dirty); err != nil {
		return fmt.Errorf("stand der Migrationen: %w", err)
	}
	if dirty {
		return errors.New("das Backup stammt aus einer abgebrochenen Migration")
	}
	if version > hoechste {
		return fmt.Errorf("das Backup stammt aus einer neueren Version (Schema %d, bekannt bis %d)", version, hoechste)
	}
	// Ohne Statistik plant Postgres die ersten Abfragen schlecht.
	_, err := db.ExecContext(ctx, "ANALYZE")
	return err
}

// bereiteDatenVor spielt einen offenen Auftrag ein, prüft, ob diese Version die Daten öffnen darf, und
// legt beim ersten Mal den Cluster an. hatDaten meldet, ob es vorher schon einen gab.
func (s Stack) bereiteDatenVor(ctx context.Context, cfg config.Config, cluster postgres.Cluster) (hatDaten bool, err error) {
	bootCtx := context.WithoutCancel(ctx)
	einspielen := cluster
	einspielen.Data = einspielOrdner(s.Paths)
	for _, c := range []postgres.Cluster{cluster, einspielen} {
		if err := c.StopOrphan(bootCtx); err != nil {
			return false, err
		}
	}
	if msg := host.CheckPorts(bootCtx, []string{LoopbackAddr(PostgresPort)}); msg != "" {
		return false, errors.New(msg)
	}
	if err := s.spieleEin(ctx, cfg, cluster); err != nil {
		return false, err
	}
	// Nach dem Einspielen, weil es auch aus einer neueren Version zurückführt.
	if lv := ReadLastVersion(s.Paths.LastVersion); core.IsDowngrade(s.Version, lv) {
		return false, fmt.Errorf("version %s ist aelter als die zuletzt gestartete %s", s.Version, lv)
	}
	if err := s.pruefeDatenbankDa(); err != nil {
		return false, err
	}
	if cluster.Initialized() {
		return true, nil
	}
	slog.Info("Datenbank wird angelegt")
	if err := cluster.Init(bootCtx, cfg.Postgres.User, cfg.Postgres.Password); err != nil {
		return false, fmt.Errorf("datenbank konnte nicht angelegt werden: %w", err)
	}
	return false, nil
}

func einspielOrdner(p layout.Paths) string { return p.PGData + "-einspielen" }

// raeumeAuf schließt ein Update oder Einspielen ab, sobald jotti gesund läuft.
func (s Stack) raeumeAuf(ctx context.Context) error {
	return errors.Join(
		sicherung.SchreibeLetzteVersion(ctx, s.Paths, s.Version),
		sicherung.LoescheAuftrag(s.Paths),
		sicherung.LoescheUpdate(s.Paths),
	)
}

// pruefeDatenbankDa verweigert den Start, wenn zu einer gelaufenen Installation pgdata fehlt:
// Eine frische, leere Datenbank sähe aus wie verlorene Buchungen.
func (s Stack) pruefeDatenbankDa() error {
	if ReadLastVersion(s.Paths.LastVersion) == "" {
		return nil
	}
	if _, err := os.Stat(s.Paths.PGData); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return fmt.Errorf("die Datenbank %s fehlt, obwohl jotti hier schon lief", s.Paths.PGData)
}
