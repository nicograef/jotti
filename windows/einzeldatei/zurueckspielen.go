package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nicograef/jotti/windows/einzeldatei/assets"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/core"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/postgres"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/service"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/sicherung"
)

// werkzeuge sind pg_dump und pg_restore der installierten Version.
func werkzeuge(paths layout.Paths) postgres.Cluster {
	return postgres.Cluster{Bin: paths.PostgresBin, Data: paths.PGData, Logs: paths.Logs, Temp: paths.Auftraege, Port: service.PostgresPort}
}

// datenSichern zieht ein Backup der laufenden Kasse und legt es in einen Ordner nach Wahl.
func datenSichern(ctx context.Context, ein *eingabe, paths layout.Paths) error {
	fmt.Println(`In welchen Ordner? Zum Beispiel E:\ fuer einen USB-Stick. Enter allein bricht ab.`)
	ordner := pfadEingabe(ctx, ein)
	if ordner == "" {
		fmt.Println("Nichts gesichert.")
		return nil
	}
	if info, err := os.Stat(ordner); err != nil || !filepath.IsAbs(ordner) || !info.IsDir() {
		return ausweg("%s ist kein Ordner auf diesem Rechner. Bitte noch einmal 5 waehlen und den Buchstaben des Sticks aus dem Explorer eingeben", ordner)
	}
	cfg, err := service.LoadConfig(paths.Env)
	if err != nil {
		return err
	}
	fmt.Println("Die Daten werden gesichert ...")
	// Der Dump entsteht im Datenverzeichnis, weil pg_dump Umlaute in fremden Pfaden nicht sicher trifft.
	name := sicherung.Name(time.Now(), paths.Version)
	zwischen := filepath.Join(paths.Auftraege, name)
	if err := werkzeuge(paths).Dump(ctx, service.Zugang(cfg), zwischen); err != nil {
		return ratlos("Die Daten lassen sich nicht sichern: %w", err)
	}
	defer os.Remove(zwischen) //nolint:errcheck // nur die Zwischenablage
	ziel := filepath.Join(ordner, name)
	if err := sicherung.Kopiere(ctx, zwischen, ziel); err != nil {
		return ausweg("Die Sicherung laesst sich nicht nach %s kopieren. Bitte dort Platz schaffen oder einen anderen Stick nehmen.\n  Ursache: %w", ordner, err)
	}
	info, err := os.Stat(ziel)
	if err != nil {
		return err
	}
	fmt.Printf("Gesichert: %s (%d KB)\n", ziel, (info.Size()+1023)/1024)
	fmt.Println("Die Datei enthaelt alle Buchungen und Zugaenge. Bitte sicher aufbewahren.")
	return nil
}

// pfadEingabe liest einen Pfad; der Explorer kopiert ihn mit Anführungszeichen.
func pfadEingabe(ctx context.Context, ein *eingabe) string {
	zeile, _ := ein.Zeile(ctx)
	return strings.Trim(zeile, `"`)
}

// zurueckspielen ersetzt die Daten durch ein Backup. Die jetzige Datenbank bleibt daneben liegen.
func zurueckspielen(ctx context.Context, ein *eingabe, paths layout.Paths) error {
	quelle, err := waehleBackup(ctx, ein, paths)
	if err != nil || quelle == "" {
		return err
	}
	datei, err := bereitgelegt(ctx, paths, quelle)
	if err != nil {
		return err
	}
	uebergeben := false
	defer func() {
		if datei != quelle && !uebergeben {
			_ = os.Remove(datei)
		}
	}()

	if err := pruefeBackup(ctx, paths, datei); err != nil {
		if errors.Is(err, errNeuer) {
			return ausweg("%s laesst sich nicht einspielen: %w", quelle, err)
		}
		return ausweg("%s laesst sich nicht einspielen. Bitte ein anderes Backup waehlen.\n  Ursache: %w", quelle, err)
	}
	ziel, err := versionFuer(quelle, paths)
	if err != nil {
		return err
	}
	fmt.Printf("Eingespielt wird %s mit jotti %s.\n", quelle, ziel.Version)
	if bringtUpdate(paths, ziel) {
		fmt.Printf("Dabei wird jotti von %s auf %s aktualisiert.\n", paths.Version, version)
	}
	fmt.Println("Was nach diesem Backup gebucht wurde, fehlt danach in der Kasse. Die jetzige Datenbank bleibt im Datenordner liegen.")
	if !frage(ctx, ein, "Jetzt zurueckspielen?") {
		fmt.Println("Nichts geaendert.")
		return nil
	}
	if bringtUpdate(paths, ziel) {
		if err := programmordner(ctx, ein, ziel); err != nil {
			return err
		}
	}

	uebergeben, err = loeseAb(ctx, paths, ziel, datei)
	return err
}

// loeseAb hält jotti an und lässt den Dienst der Version ziel datei einspielen; paths ist die installierte.
// uebergeben heißt: Die Kopie der Datei gehört jetzt dem Auftrag.
func loeseAb(ctx context.Context, paths, ziel layout.Paths, datei string) (uebergeben bool, err error) {
	if err := sicherung.SchreibeBeginn(ctx, paths, datei); err != nil {
		return false, err
	}
	defer func() {
		if ctx.Err() == nil { // Sonst sagt erst das nächste Fenster, dass nichts eingespielt ist.
			_ = sicherung.LoescheBeginn(paths)
		}
	}()
	if err := beendeDienst(ctx); err != nil {
		return false, ratlos("jotti laesst sich nicht beenden: %w", err)
	}
	if bringtUpdate(paths, ziel) { // Wie beim Update: Diese Version kann Ordner brauchen, die der alten fehlen.
		if err := datenverzeichnis(ctx, ziel, nil); err != nil {
			return false, errors.Join(err, starteDienst(ctx, paths))
		}
	}
	vorher, err := loeseAuftragAb(ctx, paths)
	if err != nil {
		return false, ratlos("Ein angefangenes Zurueckspielen laesst sich nicht abbrechen: %w", err)
	}
	letzte, err := sicherung.LetzteVersion(paths)
	if err != nil {
		return false, err
	}
	return true, spieleEin(ctx, sicherung.Auftrag{
		Datei: datei, Version: ziel.Version, Vorher: vorher, LetzteVersion: letzte,
	}, paths, ziel)
}

// bereitgelegt kopiert eine Datei von außerhalb: Der Dienst darf fremde Ordner und USB-Sticks nicht lesen.
func bereitgelegt(ctx context.Context, paths layout.Paths, quelle string) (string, error) {
	if filepath.Dir(quelle) == paths.Backups {
		return quelle, nil
	}
	datei := filepath.Join(paths.Auftraege, "einspielen-"+time.Now().Format("20060102-150405")+strings.ToLower(filepath.Ext(quelle)))
	if err := sicherung.Kopiere(ctx, quelle, datei); err != nil {
		return "", ausweg("%s laesst sich nicht lesen. Bitte den Stick neu einstecken und noch einmal 3 waehlen.\n  Ursache: %w", quelle, err)
	}
	return datei, nil
}

// meldeUnterbrochenes sagt nach einem Abbruch, ob das Backup eingespielt wird oder alles beim Alten ist.
func meldeUnterbrochenes(paths layout.Paths, zustand service.Zustand) error {
	auftrag, err := sicherung.LiesAuftrag(paths)
	if err != nil {
		return err
	}
	begonnen, err := sicherung.BeendeBeginn(paths, auftrag)
	switch {
	case err != nil || zustand == service.Laeuft:
		return err
	case auftrag != nil:
		fmt.Printf("Ein angefangenes Einspielen von %s ist noch offen. \"jotti starten\" im Menue beendet es.\n", auftrag.Datei)
	case begonnen:
		fmt.Println("Das Zurueckspielen wurde unterbrochen, bevor es begann. Es ist nichts eingespielt, eure Daten sind wie vorher.")
		fmt.Println("Im Menue startet 1 jotti wieder, 3 spielt das Backup zurueck.")
	}
	return nil
}

// loeseAuftragAb nimmt ein offenes Einspielen zurück und liefert die Version, die läuft, wenn auch das
// neue scheitert; leer nach einem gescheiterten Update, dessen Datenbank keine ältere Version öffnet.
func loeseAuftragAb(ctx context.Context, paths layout.Paths) (vorher string, err error) {
	offen, err := sicherung.LiesAuftrag(paths)
	if err != nil {
		return "", err
	}
	if offen != nil {
		err := sicherung.Zurueckholen(ctx, paths, *offen)
		if errors.Is(err, sicherung.ErrOhneVorige) {
			err = sicherung.LoescheAuftrag(paths)
		}
		return offen.Vorher, err
	}
	update, err := sicherung.LiesUpdate(paths)
	if err != nil || update != nil {
		return "", err
	}
	return paths.Version, nil
}

// versionFuer ist die Version, die quelle einspielt.
func versionFuer(quelle string, installiert layout.Paths) (layout.Paths, error) {
	return pfade(zielVersion(filepath.Base(quelle), installiert.Version, version, func(v string) bool {
		paths, err := pfade(v)
		return err == nil && paths.Installed()
	}))
}

// bringtUpdate meldet, dass das Einspielen auf die Version dieser Datei umstellt.
func bringtUpdate(installiert, ziel layout.Paths) bool {
	return ziel.Version == version && installiert.Version != version
}

// zielVersion ist die Version aus dem Dateinamen, solange sie noch im Programmordner liegt, sonst die
// installierte. Kann das Backup neuer sein als sie, ist es eigene: Nur deren Migrationen hat pruefeBackup verglichen.
func zielVersion(name, installiert, eigene string, liegt func(v string) bool) string {
	if v := sicherung.VersionAus(name); v != "" && liegt(v) {
		return v
	} else if (v == "" || core.IsNewerVersion(installiert, v)) && core.IsNewerVersion(installiert, eigene) {
		return eigene
	}
	return installiert
}

// spieleEin übergibt den Auftrag an den Dienst der Version ziel; der von vorher steht schon.
func spieleEin(ctx context.Context, auftrag sicherung.Auftrag, vorher, ziel layout.Paths) error {
	if err := sicherung.SchreibeAuftrag(ctx, vorher, auftrag); err != nil {
		return errors.Join(err, starteDienst(ctx, vorher))
	}
	if err := sicherung.LoescheBeginn(vorher); err != nil {
		return zurueckVomEinspielen(ctx, auftrag, vorher, err)
	}
	if err := aktiviereVersion(ctx, ziel.Version); err != nil {
		return zurueckVomEinspielen(ctx, auftrag, vorher, err)
	}
	if err := starten(ctx, ziel); err != nil {
		return err
	}
	fmt.Println("Das Backup ist zurueckgespielt.")
	return nil
}

// zurueckVomEinspielen holt nach ursache die abgelöste Datenbank und ihre Version zurück. Ohne sie
// bleibt der Auftrag offen, und der nächste Start beginnt ihn von vorn.
func zurueckVomEinspielen(ctx context.Context, auftrag sicherung.Auftrag, paths layout.Paths, ursache error) error {
	if auftrag.Vorher == "" {
		return mitDump(ursache, auftrag.Datei)
	}
	fmt.Printf("%v\nDer vorige Stand wird wiederhergestellt ...\n", ursache)
	if err := beendeDienst(ctx); err != nil {
		return errors.Join(ursache, err)
	}
	// Erst nach dem Halt steht fest, wie weit der Dienst kam.
	stand, err := sicherung.LiesAuftrag(paths)
	if err != nil {
		return errors.Join(ursache, err)
	}
	if stand == nil {
		// Der Dienst wurde im letzten Moment doch gesund.
		ziel, err := pfade(auftrag.Version)
		if err != nil {
			return err
		}
		return starteDienst(ctx, ziel)
	}
	if err := sicherung.Zurueckholen(ctx, paths, *stand); err != nil {
		return errors.Join(ursache, err)
	}
	vorher, err := pfade(auftrag.Vorher)
	if err != nil {
		return errors.Join(ursache, err)
	}
	if err := aktiviereVersion(ctx, auftrag.Vorher); err != nil {
		return errors.Join(ursache, err)
	}
	if err := starteDienst(ctx, vorher); err != nil {
		return errors.Join(ursache, err)
	}
	return ausweg("Das Backup liess sich nicht einspielen. jotti %s laeuft wieder mit dem vorigen Stand.\n"+
		"  Bitte im Menue mit 3 ein anderes Backup waehlen", auftrag.Vorher)
}

// waehleBackup zeigt backups\, das jüngste zuerst, und nimmt eine Nummer oder den Pfad einer Datei.
func waehleBackup(ctx context.Context, ein *eingabe, paths layout.Paths) (string, error) {
	dateien, err := backups(paths.Backups)
	if err != nil {
		return "", err
	}
	fmt.Println("Welches Backup?")
	for i, name := range dateien {
		fmt.Printf("  %d  %s\n", i+1, name)
	}
	fmt.Println("Zahl oder Pfad einer eigenen Datei (.dump oder .sql), etwa vom USB-Stick. Enter allein bricht ab.")
	auswahl := pfadEingabe(ctx, ein)
	if auswahl == "" {
		fmt.Println("Nichts geaendert.")
		return "", nil
	}
	if n, err := strconv.Atoi(auswahl); err == nil {
		if n < 1 || n > len(dateien) {
			return "", ausweg("%d steht nicht zur Auswahl. Bitte noch einmal 3 waehlen", n)
		}
		return filepath.Join(paths.Backups, dateien[n-1]), nil
	}
	if !filepath.IsAbs(auswahl) || !istBackup(auswahl) {
		return "", ausweg("%s ist kein vollstaendiger Pfad einer .dump- oder .sql-Datei. Bitte noch einmal 3 waehlen und den Pfad aus dem Explorer kopieren", auswahl)
	}
	return filepath.Clean(auswahl), nil
}

var errNeuer = errors.New("Es stammt aus einer neueren Version. Bitte zuerst die neue Version herunterladen: " + downloadURL) //nolint:staticcheck // Konsolentext

func istBackup(name string) bool {
	return slices.Contains([]string{".dump", ".sql"}, strings.ToLower(filepath.Ext(name)))
}

func backups(dir string) ([]string, error) {
	eintraege, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var dateien []fs.FileInfo
	for _, e := range eintraege {
		if info, err := e.Info(); err == nil && info.Mode().IsRegular() && istBackup(e.Name()) {
			dateien = append(dateien, info)
		}
	}
	slices.SortFunc(dateien, func(a, b fs.FileInfo) int { return b.ModTime().Compare(a.ModTime()) })
	namen := make([]string, len(dateien))
	for i, info := range dateien {
		namen[i] = info.Name()
	}
	return namen, nil
}

// pruefeBackup entscheidet am Inhalt, ob diese Datei das Backup einspielen kann.
func pruefeBackup(ctx context.Context, paths layout.Paths, datei string) error {
	if strings.EqualFold(filepath.Ext(datei), ".sql") {
		vollstaendig, err := sicherung.Vollstaendig(datei)
		if err != nil {
			return err
		}
		if !vollstaendig {
			return errors.New("die Datei ist unvollstaendig")
		}
	} else if err := werkzeuge(paths).Lesbar(ctx, datei); err != nil {
		return err
	}
	schema, err := werkzeuge(paths).SchemaVersion(ctx, datei)
	if err != nil {
		return err
	}
	migrations, err := fs.Sub(assets.FS, "files/migrations")
	if err != nil {
		return err
	}
	hoechste, err := sicherung.HoechsteMigration(migrations)
	if err != nil {
		return err
	}
	if schema > hoechste {
		return errNeuer
	}
	return nil
}
