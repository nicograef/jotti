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
	"github.com/nicograef/jotti/windows/einzeldatei/internal/core"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/host"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/postgres"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/schema"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/sicherung"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/uebernahme"
)

// Zugang ist die Anmeldung an der Datenbank von jotti.
func Zugang(cfg config.Config) postgres.Zugang {
	return postgres.Zugang{User: cfg.Postgres.User, Password: cfg.Postgres.Password, DB: cfg.Postgres.DBName}
}

// sichereVorUpdate zieht nach einem Versionswechsel das Backup, bevor eine Migration läuft. Scheitert
// ein Start danach, gilt beim nächsten Versuch weiter dieses Backup: Ein neues enthielte schon die
// Migrationen der neuen Version.
func (s Stack) sichereVorUpdate(ctx context.Context, cfg config.Config, cluster postgres.Cluster, hatDaten bool) error {
	lv, err := sicherung.LetzteVersion(s.Paths)
	if err != nil {
		return err
	}
	if !core.ShouldBackup(lv, s.Version, hatDaten) {
		return nil
	}
	// Bei einer Übernahme liegt der Dump der Quelle schon da.
	if zettel, err := uebernahme.LiesZettel(s.Paths); err != nil || zettel != nil {
		return err
	}
	da, err := schema.DatabaseExists(ctx, ConnString(cfg, "postgres"), cfg.Postgres.DBName)
	if err != nil || !da {
		return err
	}
	update, err := s.offenesUpdate(lv)
	if err != nil {
		return err
	}
	if update.Dump != "" {
		if _, err := os.Stat(update.Dump); err == nil {
			return sicherung.SchreibeUpdate(ctx, s.Paths, update)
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
	if err := sicherung.SchreibeUpdate(ctx, s.Paths, update); err != nil {
		return err
	}
	slog.Info("Backup vor dem Update liegt bereit", "datei", ziel)
	if err := s.rotiere(ziel); err != nil {
		slog.Warn("Alte Backups lassen sich nicht aufraeumen", "error", err)
	}
	// Die Migration ist der einzige Schritt ohne Rückweg, wenn diese Datei fehlt.
	_, err = os.Stat(ziel)
	return err
}

// offenesUpdate ist der Merkzettel des Updates auf diese Version, neu mit lv als Ausgangsversion.
func (s Stack) offenesUpdate(lv string) (sicherung.Update, error) {
	update, err := sicherung.LiesUpdate(s.Paths)
	if err != nil {
		return sicherung.Update{}, err
	}
	if update == nil || update.Nach != s.Version {
		return sicherung.NeuesUpdate(update, lv, s.Version), nil
	}
	return *update, nil
}

// rotiere lässt neben backup auch die Datei eines offenen Auftrags stehen.
func (s Stack) rotiere(backup string) error {
	auftrag, err := sicherung.LiesAuftrag(s.Paths)
	if err != nil {
		return err
	}
	gebraucht := []string{backup}
	if auftrag != nil {
		gebraucht = append(gebraucht, auftrag.Datei)
	}
	return sicherung.Rotiere(s.Paths.Backups, gebraucht...)
}

// pruefeSchema verweigert eine Datenbank mit neueren Migrationen, als diese Version kennt, und
// meldet eine unterbrochene Migration.
func (s Stack) pruefeSchema(ctx context.Context, cfg config.Config) (halb bool, err error) {
	da, err := schema.DatabaseExists(ctx, ConnString(cfg, "postgres"), cfg.Postgres.DBName)
	if err != nil || !da {
		return false, err
	}
	hoechste, err := sicherung.HoechsteMigration(s.Migrations)
	if err != nil {
		return false, err
	}
	stand, halb, err := schema.Stand(ctx, ConnString(cfg, cfg.Postgres.DBName))
	if err != nil {
		return false, err
	}
	if stand > hoechste && !halb { // Eine halbe Migration führt ohnehin zurück auf das Backup.
		return false, fmt.Errorf("die Datenbank stammt aus einer neueren Version (Schema %d, bekannt bis %d)", stand, hoechste)
	}
	return halb, nil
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
		if err := s.fuelle(ctx, cfg, neu, auftrag.Datei, nil); err != nil {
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

// uebernimm spielt den Dump einer Docker-Installation ein. pgdata entsteht erst, wenn der Inhalt mit
// der Quelle übereinstimmt; bis zum ersten gesunden Start bleibt der Merkzettel liegen.
func (s Stack) uebernimm(ctx context.Context, cfg config.Config, cluster postgres.Cluster) error {
	zettel, err := uebernahme.LiesZettel(s.Paths)
	if err != nil || zettel == nil || cluster.Initialized() {
		return err
	}
	if zettel.Dump == "" {
		return errors.New("die Uebernahme aus Docker wurde unterbrochen, bevor die Kopie eurer Daten fertig war")
	}
	slog.Info("Daten aus der Docker-Installation werden eingespielt", "datei", zettel.Dump)
	neu := cluster
	neu.Data = einspielOrdner(s.Paths)
	err = s.fuelle(ctx, cfg, neu, zettel.Dump, func(ctx context.Context, db *sql.DB) error {
		ziel, err := uebernahme.LiesKennzahlen(ctx, db)
		if err != nil {
			return err
		}
		if a := uebernahme.Abgleich(zettel.Kennzahlen, ziel); len(a) > 0 {
			return uebernahme.AbweichungError(a)
		}
		slog.Info("Die Daten stimmen mit der Docker-Installation ueberein", "journal", ziel.Journal, "seriennummer", ziel.Seriennummer)
		return nil
	})
	if err != nil {
		return fmt.Errorf("uebernahme aus Docker: %w", err)
	}
	return sicherung.Umbenennen(context.WithoutCancel(ctx), neu.Data, s.Paths.PGData)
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
	zettel, err := uebernahme.LiesZettel(s.Paths)
	if err != nil {
		return err
	}
	if auftrag != nil || zettel != nil {
		return sicherung.Verwirf(ctx, s.Paths, s.Paths.PGData)
	}
	update, err := sicherung.LiesUpdate(s.Paths)
	if err != nil {
		return err
	}
	if update == nil || update.Dump == "" {
		return fmt.Errorf("%w, und es gibt kein Backup dazu", errHalbeMigration)
	}
	letzte, err := sicherung.LetzteVersion(s.Paths)
	if err != nil {
		return err
	}
	return sicherung.SchreibeAuftrag(ctx, s.Paths, sicherung.Auftrag{
		Datei: update.Dump, Version: s.Version, LetzteVersion: letzte, Wiederholung: true,
	})
}

// fuelle legt den Cluster neu an, spielt datei ein, prüft das Ergebnis, auch mit pruefe, und stoppt ihn
// wieder. Nach einem Fehler bleibt nichts davon liegen, außer abweichenden Daten einer Übernahme.
func (s Stack) fuelle(ctx context.Context, cfg config.Config, neu postgres.Cluster, datei string,
	pruefe func(ctx context.Context, db *sql.DB) error,
) (err error) {
	hoechste, err := sicherung.HoechsteMigration(s.Migrations)
	if err != nil {
		return err
	}
	// Reste eines abgebrochenen Laufs; echte Daten liegen nie in diesem Ordner.
	if err := os.RemoveAll(neu.Data); err != nil {
		return err
	}
	defer func() {
		if err == nil {
			return
		}
		var abweichung uebernahme.AbweichungError
		if errors.As(err, &abweichung) {
			err = errors.Join(err, sicherung.Verwirf(context.WithoutCancel(ctx), s.Paths, neu.Data))
			return
		}
		if rmErr := os.RemoveAll(neu.Data); rmErr != nil {
			slog.Warn("Die halb eingespielte Datenbank laesst sich nicht loeschen", "error", rmErr)
		}
	}()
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
	if err := pruefeEingespielt(ctx, db, hoechste); err != nil {
		return err
	}
	if pruefe != nil {
		if err := pruefe(ctx, db); err != nil {
			return err
		}
	}
	return sicherung.SchreibeDatenVersion(ctx, neu.Data, s.Version)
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
	if err := StopOrphans(bootCtx, cluster, s.Paths); err != nil {
		return false, err
	}
	if msg := host.CheckPorts(bootCtx, []string{LoopbackAddr(PostgresPort)}); msg != "" {
		return false, errors.New(msg)
	}
	if err := s.uebernimm(ctx, cfg, cluster); err != nil {
		return false, err
	}
	if err := s.spieleEin(ctx, cfg, cluster); err != nil {
		return false, err
	}
	// Nach dem Einspielen, weil es auch aus einer neueren Version zurückführt.
	datenVersion, err := sicherung.DatenVersion(s.Paths.PGData)
	if err != nil {
		return false, err
	}
	letzte, err := sicherung.LetzteVersion(s.Paths)
	if err != nil {
		return false, err
	}
	for _, v := range []string{letzte, datenVersion} {
		if core.IsDowngrade(s.Version, v) {
			return false, fmt.Errorf("version %s ist aelter als die zuletzt gestartete %s", s.Version, v)
		}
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

// StopOrphans stoppt, was ein abgestürzter Dienst an Postgres hinterließ: auf pgdata und auf dem Ordner
// daneben, in den ein Backup oder eine Übernahme läuft.
func StopOrphans(ctx context.Context, cluster postgres.Cluster, p layout.Paths) error {
	einspielen := cluster
	einspielen.Data = einspielOrdner(p)
	return errors.Join(cluster.StopOrphan(ctx), einspielen.StopOrphan(ctx))
}

func einspielOrdner(p layout.Paths) string { return p.PGData + "-einspielen" }

// raeumeAuf schließt ein Update oder Einspielen ab, sobald jotti gesund läuft. Die Merkzettel gehen
// erst, wenn last-version stimmt.
func (s Stack) raeumeAuf(ctx context.Context) error {
	if err := sicherung.SchreibeLetzteVersion(ctx, s.Paths, s.Version); err != nil {
		return err
	}
	if err := sicherung.LoescheAuftrag(s.Paths); err != nil {
		return err
	}
	if err := sicherung.LoescheUpdate(s.Paths); err != nil {
		return err
	}
	return uebernahme.Schliesse(ctx, s.Paths)
}

// pruefeDatenbankDa verweigert den Start, wenn zu einer gelaufenen Installation pgdata fehlt:
// Eine frische, leere Datenbank sähe aus wie verlorene Buchungen.
func (s Stack) pruefeDatenbankDa() error {
	if letzte, err := sicherung.LetzteVersion(s.Paths); err != nil || letzte == "" {
		return err
	}
	if _, err := os.Stat(s.Paths.PGData); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return fmt.Errorf("die Datenbank %s fehlt, obwohl jotti hier schon lief", s.Paths.PGData)
}
