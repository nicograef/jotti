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

	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/service"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/sicherung"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/uebernahme"
	"github.com/nicograef/jotti/windows/starter/host"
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
		return ratlos("Docker Desktop antwortet nicht: %w", err)
	}
	if slices.ContainsFunc(container, func(name string) bool { return strings.Contains(name, "migrate") }) {
		return errors.New("Die Docker-Installation startet gerade. Bitte warten, bis sie laeuft, und jotti.exe noch einmal doppelklicken") //nolint:staticcheck // Konsolentext
	}
	// last-version gehört noch der Docker-Installation und nennt deren Version.
	fremd := slices.DeleteFunc(eigeneDateien(paths), func(path string) bool { return path == paths.LastVersion })
	if err := datenverzeichnis(paths, fremd); err != nil {
		gibZurueck(paths)
		return err
	}
	zettel := uebernahme.Zettel{Container: container, LetzteVersion: service.ReadLastVersion(paths.LastVersion)}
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

func uebertrage(ctx context.Context, ein *eingabe, paths layout.Paths, docker *uebernahme.Docker, zettel uebernahme.Zettel) error {
	if err := pruefeDowngrade(paths); err != nil {
		return err
	}
	// Was ohne Halt geht, zuerst: So steht die Kasse nur kurz.
	if err := programmordner(ctx, ein, paths); err != nil {
		return err
	}
	fmt.Println("Die Docker-Installation wird angehalten, ihre Daten werden gelesen ...")
	if err := docker.Stoppe(ctx, zettel.Container); err != nil {
		return fmt.Errorf("Die Docker-Installation laesst sich nicht anhalten: %w", err) //nolint:staticcheck // Konsolentext
	}
	dump := filepath.Join(paths.Backups, sicherung.UebernahmeName(time.Now(), zettel.LetzteVersion))
	teil := dump + sicherung.TeilEndung
	defer os.Remove(teil) //nolint:errcheck // liegt nur nach einem Fehler noch da
	kennzahlen, err := docker.Hole(ctx, uebernahme.Ablage{
		Dump: teil, Caddy: paths.Caddy, InstallState: paths.InstallState,
	})
	if errors.Is(err, uebernahme.ErrOffeneSitzung) {
		return errors.New("In der Docker-Installation ist noch eine Kassensitzung offen. Bitte dort zuerst die Kasse abschliessen") //nolint:staticcheck // Konsolentext
	}
	if err != nil {
		return fmt.Errorf("Die Daten der Docker-Installation lassen sich nicht lesen: %w", err) //nolint:staticcheck // Konsolentext
	}
	if err := werkzeuge(paths).Abschliessen(ctx, dump); err != nil {
		return fmt.Errorf("Der Dump der Docker-Installation ist nicht lesbar: %w", err) //nolint:staticcheck // Konsolentext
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
		return errors.Join(ursache, err)
	case fertig:
		return starteDienst(ctx, paths)
	}
	return errors.New("Die Uebernahme ist gescheitert. Eure Daten liegen unveraendert in Docker, und dort laeuft alles wie vorher.\n" + //nolint:staticcheck // Konsolentext
		"  Ein neuer Doppelklick auf jotti.exe bietet die Uebernahme wieder an")
}

// nimmUebernahmeZurueck stellt den Zustand vor der Übernahme her und löscht zuletzt den Merkzettel:
// Nach einem Abbruch beginnt der nächste Doppelklick hier von vorn. fertig heißt: Es gab nichts mehr
// zurückzunehmen, jotti läuft mit den übernommenen Daten.
func nimmUebernahmeZurueck(ctx context.Context, paths layout.Paths) (fertig bool, err error) {
	// Ein geschlossenes Fenster darf die Container nicht angehalten zurücklassen.
	ctx = context.WithoutCancel(ctx)
	zustand, _, err := service.Status()
	if err != nil {
		return false, ratlos("Der Zustand von jotti ist nicht lesbar: %w", err)
	}
	if zustand != service.NichtEingerichtet {
		if err := service.Stop(ctx); err != nil {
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
	if da, err := vorhanden(paths.PGData); err != nil {
		return false, err
	} else if da {
		if err := sicherung.Verwirf(ctx, paths, paths.PGData); err != nil {
			return false, err
		}
	}
	if zustand != service.NichtEingerichtet {
		if err := service.Remove(); err != nil {
			return false, ratlos("Der Windows-Dienst jotti laesst sich nicht entfernen: %w", err)
		}
		host.RemoveFirewallRule(ctx, firewallRule)
	}
	if err := sicherung.SchreibeLetzteVersion(ctx, paths, zettel.LetzteVersion); err != nil {
		return false, err
	}
	docker, err := findeDocker(ctx, paths)
	if err != nil {
		return false, err
	}
	defer docker.Schliesse()
	if err := docker.Starte(ctx, zettel.Container); err != nil {
		return false, fmt.Errorf("Die Docker-Installation startet nicht: %w\n"+ //nolint:staticcheck // Konsolentext
			"  Eure Daten liegen unveraendert in Docker. Bitte Docker Desktop starten und jotti.exe noch einmal doppelklicken", err)
	}
	if err := uebernahme.LoescheZettel(paths); err != nil {
		return false, err
	}
	gibZurueck(paths)
	return false, nil
}

// gibZurueck gibt dem angemeldeten Benutzer das Datenverzeichnis wieder: jotti-relay.exe liest dort
// ohne Administratorrechte die .env der Docker-Installation.
func gibZurueck(paths layout.Paths) {
	if err := host.PrepareStateDir(paths.Data, "jotti.exe", ""); err != nil {
		fmt.Printf("Hinweis: %v\n", err)
	}
}

func meldeUebernahme() {
	fmt.Println("\nEure Daten sind uebernommen. Die Adresse fuer die Handys ist dieselbe; alle melden sich dort einmal neu an.")
	fmt.Println("jotti-start.exe und jotti-relay.exe bitte nicht mehr starten: jotti.exe druckt selbst.")
	fmt.Println("Docker Desktop koennt ihr nach dem naechsten Fest entfernen.")
}
