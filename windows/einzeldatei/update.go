package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/host"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/service"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/sicherung"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/uebernahme"
)

// frage liest j oder n; alles andere, auch ein geschlossenes stdin, zählt als nein.
func frage(ctx context.Context, ein *eingabe, text string) bool {
	fmt.Println(text + " (j/n)")
	antwort, _ := ein.Zeile(ctx)
	return strings.EqualFold(antwort, "j") || strings.EqualFold(antwort, "ja")
}

// aktualisieren ersetzt die Version alt durch die dieser Datei. Bis das Backup liegt, ändert sich an
// den Daten nichts; ab dem Halt des Dienstes führt jeder Fehler zur alten Version zurück.
func aktualisieren(ctx context.Context, ein *eingabe, neu layout.Paths, alt string) error {
	altePfade, err := pfade(alt)
	if err != nil {
		return err
	}
	if !frage(ctx, ein, fmt.Sprintf("Installiert ist jotti %s. Jetzt auf %s aktualisieren? Die Kasse ist dabei kurz nicht erreichbar.", alt, version)) {
		fmt.Println("Nichts geaendert.")
		return nil
	}
	auftrag, err := sicherung.LiesAuftrag(neu)
	if err != nil {
		return err
	}
	if auftrag != nil {
		fmt.Println("Ein angefangenes Einspielen wird zuerst beendet ...")
		if err := starten(ctx, altePfade); err != nil {
			return ausweg("%w\n  Bitte jotti.exe noch einmal doppelklicken und auf die Frage nach dem Update mit n antworten:\n"+
				"  Das fuehrt ins Menue, und dort spielt 3 ein anderes Backup ein", err)
		}
		return ausweg("Das Einspielen ist beendet. Fuer das Update bitte jotti.exe noch einmal doppelklicken")
	}
	// Was ohne Halt geht, zuerst: Ein voller Datenträger lässt so die alte Version laufen.
	if err := programmordner(ctx, ein, neu); err != nil {
		return err
	}
	fmt.Printf("jotti %s wird beendet ...\n", alt)
	if err := beendeDienst(ctx); err != nil {
		return ratlos("jotti %s laesst sich nicht beenden: %w", alt, err)
	}
	if err := datenverzeichnis(ctx, neu, nil); err != nil {
		return errors.Join(err, starteDienst(ctx, altePfade))
	}
	offen, err := sicherung.LiesUpdate(neu)
	if err != nil {
		return errors.Join(err, starteDienst(ctx, altePfade))
	}
	update := sicherung.NeuesUpdate(offen, alt, version)
	if err := sicherung.SchreibeUpdate(ctx, neu, update); err != nil {
		return errors.Join(err, starteDienst(ctx, altePfade))
	}
	if err := aktiviereVersion(ctx, version); err != nil {
		return rueckweg(ctx, neu, err)
	}
	fmt.Println("Vor dem Umstellen der Daten wird ein Backup gezogen.")
	if err := starten(ctx, neu); err != nil {
		return err
	}
	if err := layout.RemoveOldVersions(neu.ProgramRoot, update.Von, version); err != nil {
		fmt.Printf("Hinweis: Aeltere Programmdateien liessen sich nicht loeschen (%v).\n", err)
	}
	fmt.Printf("jotti ist jetzt auf Version %s.\n", version)
	return nil
}

// rueckweg stellt nach ursache den Stand vor dem Update oder vor dem Einspielen wieder her und
// liefert immer einen Fehler. Ohne offenes Update oder Einspielen bleibt es bei ursache.
func rueckweg(ctx context.Context, paths layout.Paths, ursache error) error {
	// Wer das Fenster schließt, bricht nichts ab: Der Dienst macht allein weiter.
	if ctx.Err() != nil {
		return ursache
	}
	zettel, err := uebernahme.LiesZettel(paths)
	if err != nil {
		return errors.Join(ursache, err)
	}
	if zettel != nil {
		return brichUebernahmeAb(ctx, paths, ursache)
	}
	auftrag, err := sicherung.LiesAuftrag(paths)
	if err != nil {
		return errors.Join(ursache, err)
	}
	if auftrag != nil && !auftrag.Wiederholung {
		return zurueckVomEinspielen(ctx, *auftrag, paths, ursache)
	}
	update, err := sicherung.LiesUpdate(paths)
	if err != nil {
		return errors.Join(ursache, err)
	}
	if update == nil || update.Nach != paths.Version {
		return ursache
	}
	return zurueckVomUpdate(ctx, *update, paths, ursache)
}

// zurueckVomUpdate aktiviert die vorige Version. Liegt ein Backup, kann eine Migration gelaufen sein:
// Dann spielt der Dienst der vorigen Version es zuerst ein.
func zurueckVomUpdate(ctx context.Context, update sicherung.Update, neu layout.Paths, ursache error) error {
	alt, err := pfade(update.Von)
	if err != nil {
		return errors.Join(ursache, err)
	}
	if update.Von == "" || !alt.Installed() {
		return mitDump(ursache, update.Dump)
	}
	fmt.Printf("%v\nDas Update ist gescheitert. jotti %s wird wiederhergestellt ...\n", ursache, update.Von)
	if err := beendeDienst(ctx); err != nil {
		return errors.Join(ursache, err)
	}
	// Erst nach dem Halt steht fest, wie weit der Dienst kam.
	stand, err := sicherung.LiesUpdate(neu)
	if err != nil {
		return errors.Join(ursache, err)
	}
	if stand == nil {
		// Der Dienst wurde im letzten Moment doch gesund.
		return starteDienst(ctx, neu)
	}
	if stand.Dump != "" {
		letzte, err := sicherung.LetzteVersion(neu)
		if err != nil {
			return errors.Join(ursache, err)
		}
		if err := sicherung.SchreibeAuftrag(ctx, neu, sicherung.Auftrag{
			Datei: stand.Dump, Version: update.Von, LetzteVersion: letzte,
		}); err != nil {
			return errors.Join(ursache, err)
		}
	}
	if err := aktiviereVersion(ctx, update.Von); err != nil {
		return mitDump(errors.Join(ursache, err), stand.Dump)
	}
	if err := starteDienst(ctx, alt); err != nil {
		return mitDump(ratlos("Das Update ist gescheitert, und jotti %s startet nicht: %w", update.Von, err), stand.Dump)
	}
	return ausweg("Das Update auf %s ist gescheitert. jotti %s laeuft wieder mit allen Daten.\n"+
		"  Bitte weiter damit verkaufen und das Update nach dem Fest noch einmal versuchen", neu.Version, update.Von)
}

func mitDump(err error, dump string) error {
	if dump == "" {
		return err
	}
	return fmt.Errorf("%w\n  Eure Daten vor dem Update liegen in %s", err, dump)
}

// entfernen löscht Dienst, Firewall-Regel und Programme und lässt das Datenverzeichnis stehen.
func entfernen(ctx context.Context, ein *eingabe, paths layout.Paths) (bool, error) {
	eigene, err := os.Executable()
	if err != nil {
		return false, err
	}
	if strings.HasPrefix(strings.ToLower(eigene), strings.ToLower(paths.ProgramRoot)+`\`) {
		return false, ausweg("Bitte die heruntergeladene jotti.exe starten; diese hier liegt in dem Ordner, der geloescht wird")
	}
	fmt.Printf("Entfernt werden das Programm, der Dienst und die Firewall-Freigabe.\nEure Daten bleiben in %s.\n", paths.Data)
	if !frage(ctx, ein, "jotti von diesem Rechner entfernen?") {
		fmt.Println("Nichts geaendert.")
		return false, nil
	}
	if err := beendeDienst(ctx); err != nil {
		return false, ratlos("jotti laesst sich nicht beenden: %w", err)
	}
	if err := service.Remove(); err != nil {
		return false, ratlos("jotti laesst sich nicht aus Windows entfernen: %w", err)
	}
	if !host.RemoveFirewallRule(ctx, firewallRule) {
		fmt.Printf("Hinweis: Die Firewall-Regel %s liess sich nicht loeschen.\n", firewallRule)
	}
	if err := layout.RemoveOldVersions(paths.ProgramRoot); err != nil {
		fmt.Printf("Hinweis: Einige Programmdateien liessen sich nicht loeschen (%v).\n", err)
	}
	fmt.Printf("jotti ist entfernt. Eure Daten liegen weiter in %s.\n", paths.Data)
	fmt.Println("Diesen Ordner bitte nicht loeschen: Die Buchungen muesst ihr aufbewahren.")
	return true, nil
}
