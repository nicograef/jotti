package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nicograef/jotti/backend/bootstrap"
	dbpkg "github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/backend/repository/user_repo"
	"github.com/nicograef/jotti/windows/einzeldatei/assets"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/core"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/host"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/laufzeit"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/service"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/sicherung"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/uebernahme"
)

const (
	statusURL   = "http://localhost:8484"
	downloadURL = "https://github.com/nicograef/jotti/releases/latest/download/jotti.exe"
	// letztesZipURL führt zur letzten Version mit Docker-ZIP und jotti-start.exe.
	letztesZipURL = "https://github.com/nicograef/jotti/releases/tag/v0.20.0"
	firewallRule  = "jotti-einzeldatei"
	textZustand   = "Windows sagt nicht, ob jotti laeuft: %w"
	// startmarke beginnt im Log jeden Lauf des Dienstes.
	startmarke = "jotti startet"
	// startTimeout deckt initdb und Migrationen ab; danach hat der Dienst selbst aufgegeben.
	startTimeout = 6 * time.Minute
	// updateTimeout läuft ab dem fertigen Backup.
	updateTimeout = 2 * time.Minute
)

// konsole richtet jotti beim ersten Doppelklick ein, bietet mit einer neueren Datei das Update an
// und zeigt sonst Status und Menü.
func konsole(ctx context.Context, ein *eingabe) error {
	fmt.Printf("jotti %s\n\n", version)
	frei, err := sperreKonsole()
	if err != nil {
		return ratlos("jotti.exe kann nicht feststellen, ob schon ein anderes Fenster offen ist: %w", err)
	}
	if !frei {
		return ausweg("jotti ist schon in einem anderen Fenster offen. Bitte dort weitermachen")
	}
	paths, err := pfade(version)
	if err != nil {
		return err
	}
	zustand, exe, err := service.Status()
	if err != nil {
		return ratlos(textZustand, err)
	}
	zustand, exe, err = beendeUebernahme(ctx, paths, zustand, exe)
	if err != nil {
		return err
	}
	installiert := paths.VersionOf(exe)
	plan := layout.PlanUpdate(installiert, version)
	if plan != layout.Einrichten { // Dort ist last-version erst nach AdoptData glaubwürdig.
		if err := pruefeDowngrade(paths); err != nil {
			return err
		}
	}

	warneVorRelay(ctx)
	if err := meldeUnterbrochenes(paths, zustand); err != nil {
		return err
	}
	if err := bringeAufStand(ctx, ein, paths, zustand, installiert, plan); err != nil {
		return err
	}
	meldeUebernahme(paths)
	return menue(ctx, ein)
}

func bringeAufStand(ctx context.Context, ein *eingabe, paths layout.Paths, zustand service.Zustand, installiert string, plan layout.UpdateAction) error {
	switch plan {
	case layout.Ablehnen:
		return ausweg("Start verweigert: Installiert ist Version %s, diese Datei ist %s.\n"+
			"  Bitte die Datei der installierten oder einer neueren Version nutzen: %s", installiert, version, downloadURL)
	case layout.Einrichten:
		return einrichtenUndStarten(ctx, ein, paths, zustand)
	case layout.Update:
		return aktualisieren(ctx, ein, paths, installiert)
	case layout.Menue:
		return pruefeInstallation(ctx, ein, paths, zustand)
	}
	return nil
}

// pruefeInstallation wartet auf einen laufenden Dienst und repariert einen stehenden, dem Dateien fehlen.
func pruefeInstallation(ctx context.Context, ein *eingabe, paths layout.Paths, zustand service.Zustand) error {
	if zustand == service.Laeuft {
		if err := warteAufKasse(ctx, paths); err != nil {
			zeigeFehler(err) // Das Menü bleibt erreichbar: Beenden und Einspielen helfen hier weiter.
			return nil
		}
		oeffneStatusSeite(ctx)
		return nil
	}
	ganz, err := unversehrt(paths)
	if err != nil {
		return err
	}
	if ganz {
		return nil
	}
	fmt.Println("Der Installation fehlen Dateien. Sie wird repariert ...")
	return einrichtenUndStarten(ctx, ein, paths, zustand)
}

func einrichtenUndStarten(ctx context.Context, ein *eingabe, paths layout.Paths, zustand service.Zustand) error {
	if err := einrichten(ctx, ein, paths, zustand); err != nil {
		return err
	}
	return starten(ctx, paths)
}

// beendeUebernahme bringt eine unterbrochene Übernahme zu einem klaren Ende, bevor irgendetwas anderes
// geschieht: Die Docker-Installation kann inzwischen weitere Buchungen haben.
func beendeUebernahme(ctx context.Context, paths layout.Paths, zustand service.Zustand, exe string) (service.Zustand, string, error) {
	zettel, err := uebernahme.LiesZettel(paths)
	if err != nil || zettel == nil {
		return zustand, exe, err
	}
	if zustand == service.Laeuft {
		if err := warteAufKasse(ctx, paths); err != nil {
			return zustand, exe, brichUebernahmeAb(ctx, paths, err)
		}
		return zustand, exe, nil
	}
	fmt.Println("Eine Uebernahme aus Docker wurde unterbrochen. Sie wird zurueckgenommen ...")
	fertig, err := nimmUebernahmeZurueck(ctx, paths)
	if errors.Is(err, uebernahme.ErrContainerFehlt) {
		fmt.Printf("Hinweis: %v.\n", err)
		err = nil
	}
	if err != nil || fertig {
		return zustand, exe, err
	}
	return service.Status()
}

func unversehrt(paths layout.Paths) (bool, error) {
	files, err := fs.Sub(assets.FS, "files")
	if err != nil {
		return false, err
	}
	if !layout.Complete(files, paths.Program) {
		return false, nil
	}
	for _, path := range []string{paths.Exe, paths.Env, paths.Logs, paths.Caddy, paths.Backups, paths.Auftraege} {
		if da, err := vorhanden(path); err != nil || !da {
			return false, err
		}
	}
	return true, nil
}

// pruefeDowngrade verweigert eine ältere Datei auf neueren Daten. Ein offener Auftrag für diese
// Version hebt das auf: Er spielt gerade ihre eigenen Daten zurück.
func pruefeDowngrade(paths layout.Paths) error {
	lv, err := sicherung.LetzteVersion(paths)
	if err != nil {
		return err
	}
	if !core.IsDowngrade(version, lv) {
		return nil
	}
	if auftrag, err := sicherung.LiesAuftrag(paths); err == nil && auftrag != nil && auftrag.Version == version {
		return nil
	}
	return ausweg("Start verweigert: Diese Version (%s) ist aelter als die zuletzt gestartete (%s).\n"+
		"  Neuere Daten lassen sich nicht auf aeltere Versionen zurueckrollen.\n"+
		"  Neue Version herunterladen: %s", version, lv, downloadURL)
}

// einrichten legt Programmordner, Datenverzeichnis, Firewall-Regel und Dienst an. Jeder Schritt
// darf sich wiederholen: Nach einem Abbruch beginnt der nächste Doppelklick von vorn.
func einrichten(ctx context.Context, ein *eingabe, paths layout.Paths, zustand service.Zustand) error {
	docker, err := pruefeDocker(ctx, ein, paths)
	if err != nil {
		return err
	}
	if docker != nil {
		defer docker.Schliesse()
	}
	if zustand != service.NichtEingerichtet {
		fmt.Println("Die installierte Version wird beendet ...")
		if err := beendeDienst(ctx); err != nil {
			return ratlos("Die installierte Version laesst sich nicht beenden: %w", err)
		}
	}

	fmt.Println("jotti wird eingerichtet. Beim ersten Mal dauert das bis zu einer Minute.")
	if docker != nil {
		return uebernehmen(ctx, ein, paths, docker)
	}
	fremd, err := nichtUebernommen(paths, zustand)
	if err != nil {
		return err
	}
	if err := datenverzeichnis(ctx, paths, fremd); err != nil {
		return err
	}
	if err := pruefeDowngrade(paths); err != nil {
		return err
	}
	if err := programmordner(ctx, ein, paths); err != nil {
		return err
	}
	return aktiviereVersion(ctx, version)
}

// pruefeDocker sucht vor einer leeren Datenbank nach einer Docker-Installation mit Daten. Es liefert sie,
// wenn ihre Daten übernommen werden sollen.
func pruefeDocker(ctx context.Context, ein *eingabe, paths layout.Paths) (*uebernahme.Docker, error) {
	datenbank, err := vorhanden(paths.PGData)
	if err != nil || datenbank {
		return nil, err
	}
	spuren, err := uebernahme.Spuren(paths.Data)
	if err != nil {
		return nil, ratlos("Datenverzeichnis %s nicht lesbar: %w", paths.Data, err)
	}
	docker, err := findeDocker(ctx, paths)
	if err != nil {
		return nil, err
	}
	befund := docker.Erkenne(ctx)
	if uebernahme.Entscheide(befund, spuren) == uebernahme.Uebernehmen {
		fmt.Println("Auf diesem Rechner liegt eine jotti-Installation mit Docker. jotti.exe kopiert ihre Daten, laesst sie dort liegen und ersetzt sie.")
		if frage(ctx, ein, "Daten aus der Docker-Installation uebernehmen?") {
			return docker, nil
		}
		docker.Schliesse()
		return nil, ausweg("Nichts geaendert. Bitte weiter jotti-start.exe nutzen: %s", letztesZipURL)
	}
	docker.Schliesse()
	switch uebernahme.Entscheide(befund, spuren) {
	case uebernahme.Nachfragen:
		fmt.Println("Auf diesem Rechner gibt es Docker Desktop oder einen Rest davon, aber es antwortet nicht.")
		fmt.Println("Lief jotti hier schon einmal, dann liegen eure Buchungen dort. In diesem Fall Enter druecken: Das bricht ab, und nichts aendert sich.")
		fmt.Println("Lief jotti auf diesem Rechner noch nie oder ist Docker Desktop schon entfernt, \"nie\" eingeben: Das richtet eine leere Kasse ein.")
		if antwort, _ := ein.Zeile(ctx); !strings.EqualFold(antwort, "nie") {
			return nil, errDockerStarten
		}
	case uebernahme.DockerStarten:
		return nil, errDockerStarten
	case uebernahme.Bestaetigen:
		fmt.Printf("jotti lief auf diesem Rechner schon, aber seine Datenbank fehlt: weder in %s noch in Docker.\n", paths.Data)
		fmt.Println("Fuer eine leere Kasse \"neu\" eingeben; ein Backup laesst sich danach mit 3 zurueckspielen. Enter allein bricht ab.")
		if antwort, _ := ein.Zeile(ctx); !strings.EqualFold(antwort, "neu") {
			return nil, ausweg("Nichts geaendert. Bitte mit dem Windows-Benutzer anmelden, der jotti sonst startet, und jotti.exe dort noch einmal doppelklicken")
		}
	case uebernahme.Anlegen, uebernahme.Uebernehmen:
	}
	return nil, nil //nolint:nilnil // keine Übernahme ist kein Fehler
}

var errDockerStarten = ausweg("Start verweigert: Docker Desktop ist installiert, antwortet aber nicht. Ob dort jotti-Daten liegen, ist deshalb offen.\n" +
	"  Bitte Docker Desktop starten und jotti.exe noch einmal doppelklicken. Laeuft es schon, dort \"Switch to Linux containers\" waehlen")

// aktiviereVersion stellt Dienst und Firewall-Regel gemeinsam auf eine Version im Programmordner um.
func aktiviereVersion(ctx context.Context, v string) error {
	paths, err := pfade(v)
	if err != nil {
		return err
	}
	if !paths.Installed() {
		return ratlos("Version %s liegt nicht vollstaendig in %s", v, paths.Program)
	}
	if err := service.Install(paths.Exe, testUmgebung()); err != nil {
		return ratlos("jotti laesst sich in Windows nicht einrichten: %w", err)
	}
	if host.EnsureFirewallRule(ctx, host.FirewallRule{Name: firewallRule, Ports: []int{80, 443}, Program: paths.Exe}) {
		fmt.Println("Firewall-Freigabe fuers lokale Netzwerk ist eingerichtet.")
	}
	return nil
}

func programmordner(ctx context.Context, ein *eingabe, paths layout.Paths) error {
	fmt.Printf("Programmdateien: %s\n", paths.Program)
	if err := host.PrepareProgramDir(paths.Program, dienstSID()); err != nil {
		return ratlos("Programmordner nicht bereit: %w", err)
	}
	files, err := fs.Sub(assets.FS, "files")
	if err != nil {
		return err
	}
	if err := layout.Extract(files, paths.Program); err != nil {
		return ratlos("Programmdateien konnten nicht entpackt werden: %w", err)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if err := layout.CopyExe(ctx, exe, paths.Exe); err != nil {
		return ratlos("jotti.exe konnte nicht nach %s kopiert werden: %w", paths.Program, err)
	}
	if err := laufzeit.New(filepath.Dir(exe), paths.Laufzeit, os.Stdout, ein.Bestaetigen).Sicherstellen(ctx); errors.Is(err, laufzeit.ErrUnklar) {
		return err
	} else if err != nil {
		return ausweg("Es fehlt Visual C++, ein Paket von Microsoft, das die Datenbank von jotti braucht.\n%w", err)
	}
	return nil
}

// eigeneDateien gehören zu einer Datenbank des Dienstes; ohne sie stammen sie nicht von jotti.exe.
func eigeneDateien(paths layout.Paths) []string {
	return []string{paths.Zugang, paths.InstallState, paths.LastVersion, paths.Caddy, paths.Auftraege}
}

// nichtUebernommen nennt die Dateien, die ohne Datenbank nicht gelten. Neben einem eingerichteten Dienst
// ist das nur last-version: pruefeDocker hat die leere Kasse schon erfragt, und mit ihr verweigerte der Dienst sie.
func nichtUebernommen(paths layout.Paths, zustand service.Zustand) ([]string, error) {
	if zustand == service.NichtEingerichtet {
		return eigeneDateien(paths), nil
	}
	datenbank, err := vorhanden(paths.PGData)
	if err != nil || datenbank {
		return nil, err
	}
	return []string{paths.LastVersion}, nil
}

// uebernimmNurEigenes verlangt, dass der Dienst selbst pgdata angelegt hat. Ohne Datenbank legt es
// die Dateien in fremd beiseite.
func uebernimmNurEigenes(ctx context.Context, paths layout.Paths, fremd []string) error {
	namen := make([]string, len(fremd))
	for i, path := range fremd {
		namen[i] = filepath.Base(path)
	}
	beiseite, err := host.AdoptData(ctx, paths.Data, paths.PGData, dienstSID(), namen)
	if offen := new(host.NichtUmbenanntError); errors.As(err, &offen) {
		return ratlos("Start verweigert: %w", err)
	}
	if err != nil {
		return ausweg("Start verweigert: Die Datenbank wurde nicht von jotti auf diesem Rechner angelegt.\n"+
			"  Bitte den Ordner %s umbenennen, nicht loeschen. Dann jotti.exe neu starten und vor dem ersten Verkauf das neueste Backup zurueckspielen (3).\n  Ursache: %w", paths.PGData, err)
	}
	if len(beiseite) > 0 {
		fmt.Printf("In %s lagen schon Dateien ohne Datenbank. jotti nutzt sie nicht und hat sie umbenannt: %s\n", paths.Data, strings.Join(beiseite, ", "))
	}
	return nil
}

// datenverzeichnis sperrt den Datenordner und ergänzt, was fehlt. Ohne eingerichteten Dienst kann ein
// anderer Benutzer den Ordner vorbereitet haben; fremd nennt, was dann nicht gilt.
func datenverzeichnis(ctx context.Context, paths layout.Paths, fremd []string) error {
	if err := sperreDatenordner(paths); err != nil {
		return err
	}
	datenbank, err := vorhanden(paths.PGData)
	if err != nil {
		return err
	}
	if len(fremd) > 0 || datenbank {
		if err := uebernimmNurEigenes(ctx, paths, fremd); err != nil {
			return err
		}
	}
	// Eigene DACL ohne den angemeldeten Benutzer: pgdata und Caddys CA-Schlüssel ließen ihn sonst
	// Code als Dienst ausführen, zugang hält das Datenbankpasswort, Dumps enthalten Passwort-Hashes. pgdata legt der Dienst an.
	private := []string{paths.Zugang, paths.Logs, paths.Caddy, paths.Auftraege}
	if datenbank {
		private = append(private, paths.PGData)
	}
	for _, dir := range private {
		if err := host.PreparePrivateDir(dir, dienstSID()); err != nil {
			return ratlos("Start verweigert: %w", err)
		}
	}
	beiseite, err := host.PrepareBackupDir(ctx, paths.Backups, dienstSID())
	if beiseite != "" {
		fmt.Printf("Eure alten Backups liegen jetzt in %s.\n", beiseite)
	}
	if err != nil {
		return ratlos("Start verweigert: %w", err)
	}

	env, err := vorhanden(paths.Env)
	if err != nil {
		return err
	}
	if datenbank && !env {
		return ratlos("Start verweigert: In %s liegt eine Datenbank, aber die Zugangsdaten %s fehlen.\n"+
			"  In diesem Ordner liegen eure Buchungen. Bitte nichts umbenennen und nichts loeschen.",
			paths.PGData, paths.Env)
	}
	_, err = core.MaterializeEnv(paths.Env, vorhanden, layout.WriteFileSync)
	if err != nil {
		return ratlos("Zugangsdaten konnten nicht angelegt werden: %w", err)
	}
	return nil
}

// sperreDatenordner setzt die Rechte des Datenordners. Neben einer Datenbank nennt seine Meldung keinen
// Ausweg, sondern warnt nur; dort folgt die Schlusszeile.
func sperreDatenordner(paths layout.Paths) error {
	err := host.PrepareStateDir(paths.Data, "jotti.exe", dienstSID())
	if err == nil {
		return nil
	}
	if da, statErr := vorhanden(paths.PGData); da || statErr != nil {
		return err
	}
	return ausweg("%w", err)
}

// testUmgebung reicht gesetzte Testvariablen an den Dienst weiter, aber nur in einem Dev- oder CI-Build:
// In einem Release lenkte sie den Zertifikatsbezug auf einen fremden Server.
func testUmgebung() []string {
	if version != "dev" && !strings.HasSuffix(version, "-ci") {
		return nil
	}
	var env []string
	for _, name := range service.TestEnv {
		if v := os.Getenv(name); v != "" {
			env = append(env, name+"="+v)
		}
	}
	return env
}

// starten startet jotti und öffnet die Status-Seite. Kommt jotti nach einem Update oder beim
// Einspielen nicht hoch, stellt es den vorigen Stand wieder her und meldet trotzdem den Fehler.
func starten(ctx context.Context, paths layout.Paths) error {
	auftrag, err := sicherung.LiesAuftrag(paths)
	if err != nil {
		return err
	}
	if auftrag != nil && auftrag.Version != paths.Version {
		// Ein Absturz zwischen Auftrag und Umstellung.
		if err := aktiviereVersion(ctx, auftrag.Version); err != nil {
			return err
		}
		if paths, err = pfade(auftrag.Version); err != nil {
			return err
		}
	}
	if err := starteDienst(ctx, paths); err != nil {
		return rueckweg(ctx, paths, err)
	}
	fmt.Println("jotti laeuft, auch wenn dieses Fenster zu ist.")
	oeffneStatusSeite(ctx)
	fmt.Println("SICHERHEIT: jotti niemals ins Internet oeffnen (keine Port-Weiterleitung im Router).")
	host.NotifyIfUpdateAvailable(ctx, paths.Version, updateHinweis)
	return nil
}

func updateHinweis(current, latest string) string {
	if !core.IsNewerVersion(current, latest) {
		return ""
	}
	return fmt.Sprintf("Neue Version %s verfuegbar: %s\n  Zum Aktualisieren: neue jotti.exe herunterladen und doppelklicken.",
		latest, downloadURL)
}

// beendeDienst hält den Dienst an und danach jeden Postmaster, den ein abgestürzter Dienst hinterließ:
// Erst dann gibt Windows die Datenbank und die Programmdateien frei.
func beendeDienst(ctx context.Context) error {
	if err := halteDienstAn(ctx); err != nil {
		return err
	}
	return beendeVerwaiste(ctx)
}

func halteDienstAn(ctx context.Context) error {
	defer meldeWarten()()
	return service.Stop(ctx)
}

// meldeWarten sagt nach einigen Sekunden, dass das Fenster nicht hängt, sofern bis dahin niemand fertig aufruft.
func meldeWarten() (fertig func()) {
	hinweis := time.AfterFunc(5*time.Second, func() {
		fmt.Println("Das Beenden kann einige Minuten dauern. Bitte dieses Fenster offen lassen ...")
	})
	return func() { hinweis.Stop() }
}

// beendeVerwaiste braucht einen Dienst, der schon steht.
func beendeVerwaiste(ctx context.Context) error {
	defer meldeWarten()()
	_, exe, err := service.Status()
	if err != nil {
		return err
	}
	paths, err := pfade(version)
	if err != nil {
		return err
	}
	installiert := paths.VersionOf(exe)
	if installiert == "" {
		return nil // Ein fremdes Programm hat keinen Postmaster in unserem Datenordner.
	}
	if paths, err = pfade(installiert); err != nil {
		return err
	}
	return service.StopOrphans(context.WithoutCancel(ctx), werkzeuge(paths), paths)
}

func starteDienst(ctx context.Context, paths layout.Paths) error {
	// jotti-start.exe setzt die Rechte dieses Ordners auf den angemeldeten Benutzer; der Dienst läse dann nichts.
	if err := sperreDatenordner(paths); err != nil {
		return err
	}
	zustand, _, err := service.Status()
	if err != nil {
		return ratlos(textZustand, err)
	}
	if zustand == service.Laeuft { // Die belegten Ports sind die eigenen.
		return warteAufKasse(ctx, paths)
	}
	if msg := host.CheckPorts(ctx, service.Ports()); msg != "" {
		return ausweg("%s", msg)
	}
	fmt.Println("jotti startet ...")
	if err := service.Start(); err != nil {
		return ratlos("jotti laesst sich nicht starten: %w", err)
	}
	return warteAufKasse(ctx, paths)
}

// backupLiegt meldet, dass das Update auf diese Version sein Backup schon hat.
func backupLiegt(paths layout.Paths) bool {
	update, err := sicherung.LiesUpdate(paths)
	return err == nil && update != nil && update.Nach == paths.Version && update.Dump != ""
}

func warteAufKasse(ctx context.Context, paths layout.Paths) error {
	ctx, cancel := context.WithTimeout(ctx, startTimeout)
	defer cancel()
	gesund := make(chan struct{})
	go func() {
		for ctx.Err() == nil {
			if service.WaitReady(ctx, paths) == nil {
				close(gesund)
				return
			}
		}
	}()
	var updateFrist <-chan time.Time
	for {
		select {
		case <-gesund:
			return nil
		case <-ctx.Done():
			return ratlos("jotti antwortet nicht")
		case <-updateFrist:
			return ratlos("jotti %s antwortet nach %s noch nicht", paths.Version, updateTimeout)
		case <-time.After(500 * time.Millisecond):
		}
		if updateFrist == nil {
			if backupLiegt(paths) {
				updateFrist = time.After(updateTimeout)
			}
		}
		if zustand, _, err := service.Status(); err == nil && zustand == service.Gestoppt {
			return stehenGeblieben(paths)
		}
	}
}

func stehenGeblieben(paths layout.Paths) error {
	const text = "jotti ist beim Start stehen geblieben: %s"
	ursache := letzterLauf(paths).letzter
	switch {
	case ursache == "":
		return ratlos(text, "Ursache unbekannt")
	case core.IstPortDiagnose(ursache):
		return ausweg(text, ursache)
	}
	return ratlos(text, ursache)
}

func oeffneStatusSeite(ctx context.Context) {
	fmt.Println("Status & Zugangsadresse: " + statusURL)
	fmt.Println("  Dort stehen die Zugangsadresse fuers WLAN und ein QR-Code fuer die Helfer-Handys.")
	// Der Explorer reicht die Adresse an den Browser des Benutzers weiter, ohne Administratorrechte.
	_, _, windir, err := systemOrdner()
	if err != nil {
		return
	}
	explorer := filepath.Join(windir, "explorer.exe")
	_ = exec.CommandContext(context.WithoutCancel(ctx), explorer, statusURL).Start()
}

func warneVorRelay(ctx context.Context) {
	out, err := exec.CommandContext(ctx, "tasklist", "/FI", "IMAGENAME eq jotti-relay.exe", "/NH").Output()
	if err != nil || !strings.Contains(strings.ToLower(string(out)), "jotti-relay.exe") {
		return
	}
	fmt.Println("WARNUNG: Auf diesem Rechner laeuft noch jotti-relay.exe. jotti.exe druckt selbst;")
	fmt.Println("  mit beiden kommt jeder Bon doppelt. Bitte das Fenster von jotti-relay.exe schliessen.")
	fmt.Println()
}

// menue zeigt Zustand und Auswahl, bis Enter oder das Ende von stdin das Fenster schließt.
func menue(ctx context.Context, ein *eingabe) error {
	for {
		paths, laeuft, err := zeigeMenue(ctx)
		if err != nil {
			return err
		}
		auswahl, ok := ein.Zeile(ctx)
		if !ok || auswahl == "" {
			return nil
		}
		if auswahl == "4" {
			entfernt, err := entfernen(ctx, ein, paths)
			if err != nil {
				zeigeFehler(err)
			}
			if entfernt {
				fmt.Println("\nEnter allein schliesst dieses Fenster.")
				ein.Zeile(ctx)
				return nil
			}
			continue
		}
		if err := waehleAus(ctx, ein, paths, auswahl, laeuft); err != nil {
			zeigeFehler(err)
		}
	}
}

// zeigeMenue liefert die Pfade der installierten Version; Einspielen und Rückweg können sie wechseln.
func zeigeMenue(ctx context.Context) (paths layout.Paths, laeuft bool, err error) {
	zustand, exe, err := service.Status()
	if err != nil {
		return paths, false, ratlos(textZustand, err)
	}
	if zustand == service.Beendet {
		fmt.Println("jotti wird gerade beendet ...")
		if err := beendeDienst(ctx); err != nil {
			return paths, false, ratlos("jotti laesst sich nicht beenden: %w", err)
		}
	}
	if paths, err = pfade(version); err != nil {
		return paths, false, err
	}
	installiert := paths.VersionOf(exe)
	if installiert == "" {
		return paths, false, ausweg("jotti ist nicht eingerichtet. Bitte jotti.exe noch einmal doppelklicken")
	}
	if paths, err = pfade(installiert); err != nil {
		return paths, false, err
	}
	laeuft = zustand == service.Laeuft
	zustandText, eins := "gestoppt", "jotti starten"
	if laeuft {
		zustandText, eins = "laeuft", "jotti beenden"
	}
	fmt.Printf("\njotti %s: %s\n", installiert, zustandText)
	if ursache := letzterLauf(paths).gestoppt; !laeuft && ursache != "" {
		fmt.Printf("Zuletzt beendet mit einem Fehler: %s\n", ursache)
	}
	fmt.Printf("  1  %s\n", eins)
	fmt.Println("  2  Admin-Passwort zuruecksetzen")
	fmt.Println("  3  Backup zurueckspielen")
	fmt.Println("  4  jotti entfernen (eure Daten bleiben)")
	fmt.Println("  5  Daten sichern, etwa auf einen USB-Stick")
	fmt.Println("Zahl und Enter waehlt aus. Enter allein schliesst nur dieses Fenster.")
	return paths, laeuft, nil
}

func waehleAus(ctx context.Context, ein *eingabe, paths layout.Paths, auswahl string, laeuft bool) error {
	switch {
	case auswahl == "1" && laeuft:
		fmt.Println("jotti wird beendet ...")
		if err := beendeDienst(ctx); err != nil {
			return ratlos("jotti laesst sich nicht beenden: %w", err)
		}
		fmt.Println("jotti ist beendet.")
	case auswahl == "1":
		return starten(ctx, paths)
	case auswahl == "2" && laeuft:
		return passwortZuruecksetzen(ctx, ein, paths)
	case auswahl == "3":
		return zurueckspielen(ctx, ein, paths)
	case auswahl == "5" && laeuft:
		return datenSichern(ctx, ein, paths)
	case auswahl == "2" || auswahl == "5":
		fmt.Println("Bitte zuerst jotti starten (1).")
	default:
		fmt.Printf("%q steht nicht zur Auswahl.\n", auswahl)
	}
	return nil
}

func passwortZuruecksetzen(ctx context.Context, ein *eingabe, paths layout.Paths) error {
	cfg, err := service.LoadConfig(paths.Env)
	if err != nil {
		return err
	}
	db, err := dbpkg.Open(ctx, service.ConnString(cfg, cfg.Postgres.DBName))
	if err != nil {
		return ratlos("Datenbank nicht erreichbar: %w", err)
	}
	defer db.Close() //nolint:errcheck // nach der einen Änderung gibt es nichts zu retten
	repo := user_repo.NewRepository(db)

	admins, err := bootstrap.ActiveAdmins(ctx, repo)
	if err != nil {
		return err
	}
	username := ""
	if len(admins) > 1 {
		fmt.Println("Welcher Admin bekommt ein neues Passwort?")
		for i, name := range admins {
			fmt.Printf("  %d  %s\n", i+1, name)
		}
		fmt.Println("Zahl und Enter waehlt aus. Enter allein bricht ab.")
		auswahl, _ := ein.Zeile(ctx)
		var ok bool
		if username, ok = waehle(admins, auswahl); !ok {
			fmt.Println("Kein Passwort geaendert.")
			return nil
		}
	}
	name, code, err := bootstrap.ResetAdmin(ctx, repo, username)
	if err != nil {
		return err
	}
	fmt.Printf("Benutzername:   %s\n", name)
	fmt.Printf("Einmalpasswort: %s\n", code)
	fmt.Println("In der App \"Neues Passwort festlegen\" waehlen und beides eingeben.")
	fmt.Println("Diese Person ist auf allen Geraeten abgemeldet.")
	return nil
}

// waehle nimmt die Nummer aus der Liste oder den Benutzernamen.
func waehle(admins []string, auswahl string) (string, bool) {
	if slices.Contains(admins, auswahl) {
		return auswahl, true
	}
	n, err := strconv.Atoi(auswahl)
	if err != nil || n < 1 || n > len(admins) {
		return "", false
	}
	return admins[n-1], true
}

func vorhanden(path string) (bool, error) {
	_, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}
