package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/host"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/service"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/sicherung"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/uebernahme"
)

func findeDocker(ctx context.Context, paths layout.Paths) (*uebernahme.Docker, error) {
	if err := host.PrepareProgramDir(paths.Program, dienstSID()); err != nil {
		return nil, ratlos("Programmordner nicht bereit: %w", err)
	}
	return uebernahme.Finde(ctx, filepath.Dir(paths.ProgramRoot), paths.Program), nil
}

// uebernehmen richtet jotti mit den Daten der Docker-Installation ein. Bis jotti damit gesund läuft,
// führt jeder Fehler zu ihr zurück: Ihre Volumes bleiben unverändert, ihre Container laufen wieder.
func uebernehmen(ctx context.Context, ein *eingabe, paths layout.Paths, docker *uebernahme.Docker) error {
	container, err := docker.Laufende(ctx)
	if err != nil {
		return ausweg("Docker Desktop antwortet nicht. Bitte Docker Desktop neu starten und jotti.exe noch einmal doppelklicken.\n  Ursache: %w", err)
	}
	if slices.ContainsFunc(container, func(name string) bool { return strings.Contains(name, "migrate") }) {
		return ausweg("Die Docker-Installation startet gerade. Bitte warten, bis sie laeuft, und jotti.exe noch einmal doppelklicken")
	}
	if err := docker.PruefeOffeneSitzung(ctx, container); err != nil {
		if errors.Is(err, uebernahme.ErrOffeneSitzung) {
			return errOffeneSitzung
		}
		return ratlos("Die Daten der Docker-Installation lassen sich nicht lesen: %w", err)
	}
	// last-version gehört noch der Docker-Installation und nennt deren Version.
	fremd := slices.DeleteFunc(eigeneDateien(paths), func(path string) bool { return path == paths.LastVersion })
	if err := datenverzeichnis(ctx, paths, fremd); err != nil {
		gibZurueck(paths)
		return err
	}
	letzte, err := sicherung.LetzteVersion(paths)
	if err != nil {
		gibZurueck(paths)
		return err
	}
	zettel := uebernahme.Zettel{Container: container, LetzteVersion: letzte}
	if err := zettel.Schreibe(ctx, paths); err != nil {
		gibZurueck(paths)
		return err
	}
	if err := uebertrage(ctx, ein, paths, docker, zettel); err != nil {
		docker.Schliesse() // Der Rückweg sucht docker.exe selbst.
		return brichUebernahmeAb(ctx, paths, err)
	}
	return nil
}

var errOffeneSitzung = ausweg("In der Docker-Installation ist noch ein Kassentag offen. Bitte dort zuerst die Kasse abschliessen")

func uebertrage(ctx context.Context, ein *eingabe, paths layout.Paths, docker *uebernahme.Docker, zettel uebernahme.Zettel) error {
	if err := pruefeDowngrade(paths); err != nil {
		return err
	}
	// Was ohne Halt geht, zuerst: So steht die Kasse nur kurz.
	if err := programmordner(ctx, ein, paths); err != nil {
		return err
	}
	fmt.Println("Bitte dieses Fenster offen lassen, bis hier steht, dass eure Daten uebernommen sind.")
	fmt.Println("Die Docker-Installation wird angehalten, ihre Daten werden gelesen ...")
	if err := docker.Stoppe(ctx, zettel.Container); err != nil {
		return ratlos("Die Docker-Installation laesst sich nicht anhalten: %w", err)
	}
	dump := filepath.Join(paths.Backups, sicherung.UebernahmeName(time.Now(), zettel.LetzteVersion))
	if err := sicherung.RaeumeTeile(paths.Backups); err != nil {
		return err
	}
	teil := dump + sicherung.TeilEndung
	defer os.Remove(teil) //nolint:errcheck // liegt nur nach einem Fehler noch da
	kennzahlen, err := docker.Hole(ctx, uebernahme.Ablage{
		Dump: teil, Caddy: paths.Caddy, InstallState: paths.InstallState,
	})
	if errors.Is(err, uebernahme.ErrOffeneSitzung) {
		return errOffeneSitzung
	}
	if err != nil {
		return ratlos("Die Daten der Docker-Installation lassen sich nicht lesen: %w", err)
	}
	if err := werkzeuge(paths).Abschliessen(ctx, dump); err != nil {
		return ratlos("Die Kopie eurer Daten aus Docker ist nicht lesbar: %w", err)
	}
	zettel.Dump, zettel.Kennzahlen = dump, kennzahlen
	if err := zettel.Schreibe(ctx, paths); err != nil {
		return err
	}
	return aktiviereVersion(ctx, version)
}

// brichUebernahmeAb nimmt die Übernahme nach ursache zurück. Nur wenn der Dienst im letzten Moment doch
// gesund wurde, liefert es keinen Fehler.
func brichUebernahmeAb(ctx context.Context, paths layout.Paths, ursache error) error {
	fmt.Printf("%v\nDie Uebernahme wird zurueckgenommen ...\n", ursache)
	fertig, err := nimmUebernahmeZurueck(ctx, paths)
	switch {
	case err != nil:
		return err // ursache steht schon da
	case fertig:
		return starteDienst(ctx, paths)
	}
	return ausweg("Die Uebernahme ist gescheitert. Eure Daten liegen unveraendert in Docker, und dort laeuft alles wie vorher.\n" +
		"  Ein neuer Doppelklick auf jotti.exe bietet die Uebernahme wieder an")
}

// nimmUebernahmeZurueck stellt den Zustand vor der Übernahme her und löscht zuletzt den Merkzettel:
// Nach einem Abbruch beginnt der nächste Doppelklick hier von vorn. fertig heißt: Es gab nichts mehr
// zurückzunehmen, jotti läuft mit den übernommenen Daten.
func nimmUebernahmeZurueck(ctx context.Context, paths layout.Paths) (fertig bool, err error) {
	// Windows lässt einem geschlossenen Fenster einige Sekunden; so weit wie möglich nutzt der Rückweg sie.
	ctx = context.WithoutCancel(ctx)
	zustand, exe, err := service.Status()
	if err != nil {
		return false, ratlos(textZustand, err)
	}
	if zustand != service.NichtEingerichtet {
		if err := halteDienstAn(ctx); err != nil {
			return false, ratlos("jotti laesst sich nicht beenden: %w", err)
		}
	}
	// Erst nach dem Halt steht fest, wie weit der Dienst kam.
	zettel, err := uebernahme.LiesZettel(paths)
	if err != nil {
		return false, err
	}
	if zettel == nil {
		return true, nil
	}
	// Zuerst die Kasse in Docker: Kein Fehler beim Aufräumen darf sie angehalten lassen.
	dockerErr := starteContainer(ctx, paths, zettel.Container)
	if dockerErr != nil && !errors.Is(dockerErr, uebernahme.ErrContainerFehlt) {
		return false, ausweg("Die Docker-Installation startet nicht. Eure Daten liegen unveraendert in Docker.\n"+
			"  Bitte Docker Desktop starten und jotti.exe noch einmal doppelklicken.\n  Ursache: %w", dockerErr)
	}
	gibZurueck(paths) // vor dem Aufräumen: jotti-relay.exe braucht die .env, sobald die Kasse läuft
	if err := raeumeUebernahmeWeg(ctx, paths, *zettel, zustand, paths.VersionOf(exe)); err != nil {
		if dockerErr != nil {
			err = fmt.Errorf("%w\n  %v", err, dockerErr) //nolint:errorlint // ErrContainerFehlt allein ist nur ein Hinweis
		}
		return false, ausweg("Die angefangene Uebernahme laesst sich nicht aufraeumen. Die Kasse in Docker betrifft das nicht.\n"+
			"  Bitte jotti.exe nach der Veranstaltung noch einmal doppelklicken.\n  Ursache: %w", err)
	}
	if dockerErr != nil {
		return false, ausweg("%w", dockerErr) // ErrContainerFehlt nennt jotti-start.exe
	}
	return false, nil
}

func starteContainer(ctx context.Context, paths layout.Paths, container []string) error {
	docker, err := findeDocker(ctx, paths)
	if err != nil {
		return err
	}
	defer docker.Schliesse()
	return docker.Starte(ctx, container)
}

// raeumeUebernahmeWeg entfernt, was die Übernahme mit der Version eigene angelegt hat, zuletzt den Merkzettel.
func raeumeUebernahmeWeg(ctx context.Context, paths layout.Paths, zettel uebernahme.Zettel, zustand service.Zustand, eigene string) error {
	// Erst hier: Das kann dauern oder scheitern, und die Kasse in Docker läuft da schon wieder.
	if err := beendeVerwaiste(ctx); err != nil {
		return err
	}
	da, err := vorhanden(paths.PGData)
	if err != nil {
		return err
	}
	if da {
		if err := sicherung.Verwirf(ctx, paths, paths.PGData); err != nil {
			return err
		}
	}
	if err := sicherung.RaeumeTeile(paths.Backups); err != nil {
		return err
	}
	if zustand != service.NichtEingerichtet {
		// Ein Update der Docker-Installation seit dem Abbruch schreibt last-version selbst; das bleibt.
		letzte, err := sicherung.LetzteVersion(paths)
		if err != nil {
			return err
		}
		if letzte == eigene {
			if err := sicherung.SchreibeLetzteVersion(ctx, paths, zettel.LetzteVersion); err != nil {
				return err
			}
		}
		if err := service.Remove(); err != nil {
			return fmt.Errorf("der Windows-Dienst jotti laesst sich nicht entfernen: %w", err)
		}
		host.RemoveFirewallRule(ctx, firewallRule)
	}
	return uebernahme.LoescheZettel(paths)
}

// gibZurueck gibt dem angemeldeten Benutzer das Datenverzeichnis wieder: jotti-relay.exe liest dort
// ohne Administratorrechte die .env der Docker-Installation, und ihre Anleitung sichert nach backups.
func gibZurueck(paths layout.Paths) {
	if err := host.ReturnStateDir(paths.Data, "jotti.exe", paths.Backups); err != nil {
		fmt.Printf("Hinweis: %v\n", err)
	}
}

// meldeUebernahme sagt einmal, was nach einer Übernahme gilt.
func meldeUebernahme(paths layout.Paths) {
	if !uebernahme.Meldenswert(paths) {
		return
	}
	fmt.Println("\nEure Daten sind uebernommen. Die Adresse fuer die Handys ist dieselbe; alle melden sich dort einmal neu an.")
	fmt.Println("jotti-start.exe und jotti-relay.exe bitte nicht mehr starten: jotti.exe druckt selbst.")
	fmt.Println("Docker Desktop koennt ihr nach dem naechsten Fest entfernen.")
	fmt.Println("Ein Weg zurueck zu Docker verliert alle Verkaeufe, die ihr ab jetzt mit jotti.exe bucht.")
	if err := uebernahme.Gemeldet(paths); err != nil {
		fmt.Printf("Hinweis: Diese Meldung erscheint beim naechsten Mal noch einmal (%v).\n", err)
	}
}
