package core

import (
	"fmt"
	"slices"
	"strings"
)

const typischePortVerursacher = "z. B. VMware Workstation, IIS (World Wide Web Publishing Service) oder Skype"

// portMerkmal steht in jeder PortBelegtDiagnose.
const portMerkmal = ", den jotti braucht. "

// PortOwner ist ein Prozess, der auf einem Port lauscht; ProcessName ist leer, wenn er unbekannt ist.
type PortOwner struct {
	LocalPort   int
	PID         int
	ProcessName string
}

func PortBelegtDiagnose(port int, owners []PortOwner) string {
	if len(owners) == 0 {
		return fmt.Sprintf(
			"Ein anderes Programm benutzt Port %d, den jotti braucht. Welches, laesst sich nicht feststellen (%s). "+
				"Bitte den Rechner neu starten und danach jotti erneut starten.",
			port, typischePortVerursacher)
	}

	// Prozess 4 ist Windows selbst: http.sys lauscht dort fuer Dienste, und beenden laesst er sich nicht.
	if slices.ContainsFunc(owners, func(o PortOwner) bool { return o.PID == 4 }) {
		return fmt.Sprintf("Ein Teil von Windows ('System', PID 4), meist IIS, benutzt Port %d, den jotti braucht. "+
			"Bitte in der Windows-Suche \"Dienste\" oeffnen, dort den \"WWW-Publishingdienst\" beenden und jotti erneut starten.", port)
	}

	beschreibungen := make([]string, 0, len(owners))
	for _, o := range owners {
		name := strings.TrimSpace(o.ProcessName)
		if name == "" {
			name = "unbekanntes Programm"
		}
		beschreibungen = append(beschreibungen, fmt.Sprintf("'%s', PID %d", name, o.PID))
	}
	return fmt.Sprintf(
		"Ein anderes Programm (%s) benutzt Port %d, den jotti braucht. Bitte dieses Programm beenden und jotti erneut starten.",
		strings.Join(beschreibungen, "; "), port)
}

// IstPortDiagnose erkennt einen Text aus PortBelegtDiagnose, auch aus dem Log des Dienstes. Er nennt
// den naechsten Schritt schon selbst.
func IstPortDiagnose(text string) bool { return strings.Contains(text, portMerkmal) }

// DiagnoseZustandsverzeichnisFremd verweigert ein vorgefundenes Zustandsverzeichnis,
// das weder jotti noch ein Administrator angelegt hat; befund nennt den Grund, programm die
// Datei, die der Benutzer danach startet. Zum Umbenennen raet es nur ohne datenbank: Mit ihr
// verschwaenden alle Buchungen, und der naechste Start richtete eine leere Kasse ein.
func DiagnoseZustandsverzeichnisFremd(dir, befund, programm string, datenbank bool) string {
	text := fmt.Sprintf("Start verweigert: Der Ordner \"%s\" %s. "+
		"Ein anderer Benutzer dieses PCs koennte ihn angelegt und darin Zugangsdaten hinterlegt haben.\n", dir, befund)
	if datenbank {
		return text + buchungenImOrdner
	}
	return text + fmt.Sprintf("  Bitte den Ordner im Explorer umbenennen (Administrator-Abfrage bestaetigen) und %s erneut starten. "+
		"Nicht loeschen: Er kann Backups enthalten.", programm)
}

// DiagnoseZustandsverzeichnisRechte meldet, dass die Zugriffsrechte des
// Zustandsverzeichnisses nicht geprueft oder gesetzt werden konnten.
func DiagnoseZustandsverzeichnisRechte(dir string, err error, programm string, datenbank bool) string {
	text := fmt.Sprintf("Start verweigert: Die Zugriffsrechte fuer \"%s\" konnten nicht eingerichtet werden (%v). "+
		"Ohne sie koennten andere Benutzer dieses PCs die Zugangsdaten und Backups lesen.\n", dir, err)
	if datenbank {
		return text + buchungenImOrdner
	}
	return text + fmt.Sprintf("  Bitte %[1]s erneut starten und die Administrator-Abfrage bestaetigen. "+
		"Bleibt der Fehler, den Ordner im Explorer umbenennen und %[1]s erneut starten. "+
		"Nicht loeschen: Er kann Backups enthalten.", programm)
}

const buchungenImOrdner = "  In diesem Ordner liegen eure Buchungen. Bitte nicht umbenennen, nicht verschieben und nicht loeschen."
