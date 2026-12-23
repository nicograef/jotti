package main

import (
	"bufio"
	"context"
	"encoding/json"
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
	"github.com/nicograef/jotti/windows/einzeldatei/internal/laufzeit"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/logfile"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/service"
	"github.com/nicograef/jotti/windows/starter/core"
	"github.com/nicograef/jotti/windows/starter/host"
)

const (
	statusURL    = "http://localhost:8484"
	releasesURL  = "https://github.com/nicograef/jotti/releases/latest"
	firewallRule = "jotti-einzeldatei"
	// startmarke beginnt im Log jeden Lauf des Dienstes.
	startmarke = "jotti startet"
	// startTimeout deckt initdb und Migrationen ab; danach hat der Dienst selbst aufgegeben.
	startTimeout = 6 * time.Minute
)

// konsole richtet jotti beim ersten Doppelklick ein und zeigt sonst Status und Menü.
func konsole(ctx context.Context, ein *eingabe) error {
	fmt.Printf("jotti %s\n\n", version)
	paths, err := pfade()
	if err != nil {
		return err
	}
	zustand, exe, err := service.Status()
	if err != nil {
		return fmt.Errorf("Der Zustand von jotti ist nicht lesbar: %w", err) //nolint:staticcheck // Konsolentext
	}
	if lv := service.ReadLastVersion(paths.LastVersion); core.IsDowngrade(version, lv) {
		return fmt.Errorf("Start verweigert: Diese Version (%s) ist aelter als die zuletzt gestartete (%s).\n"+ //nolint:staticcheck // Konsolentext
			"  Neuere Daten lassen sich nicht auf aeltere Versionen zurueckrollen.\n"+
			"  Neue Version herunterladen: %s", version, lv, releasesURL)
	}

	warneVorRelay(ctx)
	switch {
	case zustand == service.NichtEingerichtet || !strings.EqualFold(exe, paths.Exe):
		if err := einrichten(ctx, ein, paths, zustand); err != nil {
			return err
		}
		if err := starten(ctx, paths); err != nil {
			return err
		}
	case zustand == service.Laeuft:
		oeffneStatusSeite(ctx)
	}
	return menue(ctx, ein, paths)
}

// einrichten legt Programmordner, Datenverzeichnis, Firewall-Regel und Dienst an. Jeder Schritt
// darf sich wiederholen: Nach einem Abbruch beginnt der nächste Doppelklick von vorn.
func einrichten(ctx context.Context, ein *eingabe, paths layout.Paths, zustand service.Zustand) error {
	docker, err := layout.DockerInstallation(paths.Data)
	if err != nil {
		return fmt.Errorf("Datenverzeichnis %s nicht lesbar: %w", paths.Data, err) //nolint:staticcheck // Konsolentext
	}
	if docker {
		return fmt.Errorf("Start verweigert: In %s liegt eine jotti-Installation mit Docker.\n"+ //nolint:staticcheck // Konsolentext
			"  Eure Daten liegen im Docker-Volume; diese Datei kann sie noch nicht uebernehmen.\n"+
			"  Bitte weiter jotti-start.exe aus dem ZIP nutzen: %s", paths.Data, releasesURL)
	}
	if zustand != service.NichtEingerichtet {
		fmt.Println("Die bisherige Version wird beendet ...")
		if err := service.Stop(ctx); err != nil {
			return fmt.Errorf("Die bisherige Version laesst sich nicht beenden: %w", err) //nolint:staticcheck // Konsolentext
		}
	}

	fmt.Println("jotti wird eingerichtet. Beim ersten Mal dauert das bis zu einer Minute.")
	if err := programmordner(ctx, ein, paths); err != nil {
		return err
	}
	if err := datenverzeichnis(paths); err != nil {
		return err
	}
	if host.EnsureFirewallRule(ctx, host.FirewallRule{Name: firewallRule, Ports: []int{80, 443}, Program: paths.Exe}) {
		fmt.Println("Firewall-Freigabe fuers lokale Netzwerk ist eingerichtet.")
	}
	if err := service.Install(paths.Exe, testUmgebung()); err != nil {
		return fmt.Errorf("Der Windows-Dienst jotti laesst sich nicht einrichten: %w", err) //nolint:staticcheck // Konsolentext
	}
	return nil
}

func programmordner(ctx context.Context, ein *eingabe, paths layout.Paths) error {
	fmt.Printf("Programmdateien: %s\n", paths.Program)
	if err := host.PrepareProgramDir(paths.Program, dienstSID()); err != nil {
		return fmt.Errorf("Programmordner nicht bereit: %w", err) //nolint:staticcheck // Konsolentext
	}
	files, err := fs.Sub(assets.FS, "files")
	if err != nil {
		return err
	}
	if err := layout.Extract(files, paths.Program); err != nil {
		return fmt.Errorf("Programmdateien konnten nicht entpackt werden: %w", err) //nolint:staticcheck // Konsolentext
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if err := layout.CopyExe(exe, paths.Exe); err != nil {
		return fmt.Errorf("jotti.exe konnte nicht nach %s kopiert werden: %w", paths.Program, err)
	}
	if err := laufzeit.New(filepath.Dir(exe), paths.Laufzeit, os.Stdout, ein.Bestaetigen).Sicherstellen(ctx); err != nil {
		return fmt.Errorf("Visual-C++-Laufzeit fehlt: %w", err)
	}
	return nil
}

func datenverzeichnis(paths layout.Paths) error {
	if err := host.PrepareStateDir(paths.Data, "jotti.exe", dienstSID()); err != nil {
		return err
	}
	// Eigene DACL ohne den angemeldeten Benutzer: pgdata und Caddys CA-Schlüssel ließen ihn sonst
	// Code als Dienst ausführen, Dumps enthalten Passwort-Hashes. pgdata legt der Dienst an.
	private := []string{paths.Logs, paths.Caddy, paths.Backups, paths.Auftraege}
	datenbank, err := vorhanden(paths.PGData)
	if err != nil {
		return err
	}
	if datenbank {
		private = append(private, paths.PGData)
	}
	for _, dir := range private {
		if err := host.PreparePrivateDir(dir, dienstSID()); err != nil {
			return fmt.Errorf("Start verweigert: %w", err) //nolint:staticcheck // Konsolentext
		}
	}

	env, err := vorhanden(paths.Env)
	if err != nil {
		return err
	}
	if datenbank && !env {
		return fmt.Errorf("Start verweigert: In %s liegt eine Datenbank, aber die Zugangsdaten %s fehlen.\n"+ //nolint:staticcheck // Konsolentext
			"  Neue Zugangsdaten wuerden eure Daten aussperren. Bitte die Datei aus einer Sicherung zurueckkopieren.",
			paths.PGData, paths.Env)
	}
	_, err = core.MaterializeEnv(paths.Env, vorhanden, func(path string, data []byte) error {
		return os.WriteFile(path, data, 0o600)
	})
	if err != nil {
		return fmt.Errorf("Konfiguration (.env) konnte nicht erstellt werden: %w", err) //nolint:staticcheck // Konsolentext
	}
	return nil
}

// testUmgebung reicht gesetzte Testvariablen an den Dienst weiter.
func testUmgebung() []string {
	var env []string
	for _, name := range service.TestEnv {
		if v := os.Getenv(name); v != "" {
			env = append(env, name+"="+v)
		}
	}
	return env
}

// starten startet den Dienst, wartet auf eine gesunde Kasse und öffnet die Status-Seite.
func starten(ctx context.Context, paths layout.Paths) error {
	msg := host.CheckPorts(ctx, []string{
		":80", ":443", service.LoopbackAddr(service.StatusPort), service.LoopbackAddr(service.BackendPort),
	})
	if msg != "" {
		return errors.New(msg)
	}
	fmt.Println("jotti startet ...")
	if err := service.Start(); err != nil {
		return fmt.Errorf("Der Windows-Dienst jotti startet nicht: %w", err) //nolint:staticcheck // Konsolentext
	}
	if err := warteAufKasse(ctx, paths); err != nil {
		return err
	}
	fmt.Println("jotti laeuft, auch wenn dieses Fenster zu ist.")
	oeffneStatusSeite(ctx)
	fmt.Println("SICHERHEIT: jotti niemals ins Internet oeffnen (keine Port-Weiterleitung im Router).")
	return nil
}

func warteAufKasse(ctx context.Context, paths layout.Paths) error {
	ctx, cancel := context.WithTimeout(ctx, startTimeout)
	defer cancel()
	gesund := make(chan struct{})
	go func() {
		for ctx.Err() == nil {
			if service.WaitHealthy(ctx, paths.Caddy) == nil {
				close(gesund)
				return
			}
		}
	}()
	for {
		select {
		case <-gesund:
			return nil
		case <-ctx.Done():
			return fmt.Errorf("jotti antwortet nicht. Einzelheiten stehen in %s", paths.Logs)
		case <-time.After(500 * time.Millisecond):
		}
		if zustand, _, err := service.Status(); err == nil && zustand == service.Gestoppt {
			return fmt.Errorf("jotti ist beim Start stehen geblieben: %s\n  Einzelheiten stehen in %s",
				letzterFehler(filepath.Join(paths.Logs, logfile.Name)), paths.Logs)
		}
	}
}

// letzterFehler liest den letzten Fehler des jüngsten Laufs aus dem Log des Dienstes.
func letzterFehler(path string) string {
	const unbekannt = "Ursache unbekannt."
	file, err := os.Open(path)
	if err != nil {
		return unbekannt
	}
	defer file.Close() //nolint:errcheck // nur gelesen
	fehler := unbekannt
	scanner := bufio.NewScanner(file)
	scanner.Buffer(nil, 1<<20)
	for scanner.Scan() {
		var zeile struct {
			Level string `json:"level"`
			Msg   string `json:"msg"`
			Error string `json:"error"`
		}
		if json.Unmarshal(scanner.Bytes(), &zeile) != nil {
			continue
		}
		switch {
		case zeile.Msg == startmarke:
			fehler = unbekannt
		case zeile.Level == "ERROR" && zeile.Error != "":
			fehler = zeile.Error
		}
	}
	return fehler
}

func oeffneStatusSeite(ctx context.Context) {
	fmt.Println("Status & Zugangsadresse: " + statusURL)
	fmt.Println("  Dort stehen die Zugangsadresse fuers WLAN und ein QR-Code fuer die Helfer-Handys.")
	// Der Explorer reicht die Adresse an den Browser des Benutzers weiter, ohne Administratorrechte.
	explorer := filepath.Join(os.Getenv("SystemRoot"), "explorer.exe")
	_ = exec.CommandContext(context.WithoutCancel(ctx), explorer, statusURL).Start() //nolint:gosec // fester Pfad, feste Adresse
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
func menue(ctx context.Context, ein *eingabe, paths layout.Paths) error {
	for {
		laeuft, err := zeigeMenue(ctx)
		if err != nil {
			return err
		}
		auswahl, ok := ein.Zeile(ctx)
		if !ok || auswahl == "" {
			return nil
		}
		if err := waehleAus(ctx, ein, paths, auswahl, laeuft); err != nil {
			fmt.Println(err)
		}
	}
}

func zeigeMenue(ctx context.Context) (laeuft bool, err error) {
	zustand, _, err := service.Status()
	if err != nil {
		return false, err
	}
	if zustand == service.Beendet {
		fmt.Println("jotti wird gerade beendet ...")
		if err := service.Stop(ctx); err != nil {
			return false, err
		}
	}
	laeuft = zustand == service.Laeuft
	zustandText, eins := "gestoppt", "jotti starten"
	if laeuft {
		zustandText, eins = "laeuft", "jotti beenden"
	}
	fmt.Printf("\njotti %s: %s\n", version, zustandText)
	fmt.Printf("  1  %s\n", eins)
	fmt.Println("  2  Admin-Passwort zuruecksetzen")
	fmt.Println("Zahl und Enter waehlt aus. Enter allein schliesst nur dieses Fenster.")
	return laeuft, nil
}

func waehleAus(ctx context.Context, ein *eingabe, paths layout.Paths, auswahl string, laeuft bool) error {
	switch {
	case auswahl == "1" && laeuft:
		fmt.Println("jotti wird beendet ...")
		if err := service.Stop(ctx); err != nil {
			return err
		}
		fmt.Println("jotti ist beendet.")
	case auswahl == "1":
		return starten(ctx, paths)
	case auswahl == "2" && laeuft:
		return passwortZuruecksetzen(ctx, ein, paths)
	case auswahl == "2":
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
		return fmt.Errorf("Datenbank nicht erreichbar: %w", err) //nolint:staticcheck // Konsolentext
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
	fmt.Println("Alle bisherigen Anmeldungen dieser Person sind beendet.")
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
