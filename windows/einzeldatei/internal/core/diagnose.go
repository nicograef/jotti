package core

import (
	"fmt"
	"slices"
	"strings"
)

const typischePortVerursacher = "z. B. VMware Workstation, IIS (World Wide Web Publishing Service) oder Skype"

// PortOwner ist ein Prozess, der auf einem Port lauscht; ProcessName ist leer, wenn er unbekannt ist.
type PortOwner struct {
	LocalPort   int
	PID         int
	ProcessName string
}

func PortBelegtDiagnose(port int, owners []PortOwner) string {
	if len(owners) == 0 {
		return fmt.Sprintf(
			"Port %d ist bereits belegt, der Verursacher konnte nicht ermittelt werden (%s). "+
				"Bitte das betreffende Programm beenden und jotti erneut starten.",
			port, typischePortVerursacher)
	}

	// Prozess 4 ist Windows selbst: http.sys lauscht dort fuer Dienste, und beenden laesst er sich nicht.
	if slices.ContainsFunc(owners, func(o PortOwner) bool { return o.PID == 4 }) {
		return fmt.Sprintf("Port %d ist durch einen Windows-Dienst belegt ('System', PID 4), meist durch IIS. "+
			"Bitte in der Windows-Suche \"Dienste\" oeffnen, dort den \"WWW-Publishingdienst\" beenden und jotti erneut starten.", port)
	}

	beschreibungen := make([]string, 0, len(owners))
	for _, o := range owners {
		name := strings.TrimSpace(o.ProcessName)
		if name == "" {
			name = "unbekanntes Programm"
		}
		beschreibungen = append(beschreibungen, fmt.Sprintf("'%s' (PID %d)", name, o.PID))
	}
	return fmt.Sprintf(
		"Port %d ist durch %s belegt. Bitte dieses Programm beenden und jotti erneut starten.",
		port, strings.Join(beschreibungen, ", "))
}

// DiagnoseZustandsverzeichnisFremd verweigert ein vorgefundenes Zustandsverzeichnis,
// das weder jotti noch ein Administrator angelegt hat; befund nennt den Grund, programm die
// Datei, die der Benutzer danach startet. Geraten wird nie zum Loeschen: Der Ordner kann
// Backups und in der Einzeldatei die Datenbank halten.
func DiagnoseZustandsverzeichnisFremd(dir, befund, programm string) string {
	return fmt.Sprintf("Start verweigert: Der Ordner \"%s\" %s. "+
		"Ein anderer Benutzer dieses PCs koennte ihn angelegt und darin Zugangsdaten hinterlegt haben.\n"+
		"  Bitte den Ordner im Explorer umbenennen (Administrator-Abfrage bestaetigen) und %s erneut starten. "+
		"Nicht loeschen: Er kann Backups und Kassendaten enthalten.", dir, befund, programm)
}

// DiagnoseZustandsverzeichnisRechte meldet, dass die Zugriffsrechte des
// Zustandsverzeichnisses nicht geprueft oder gesetzt werden konnten.
func DiagnoseZustandsverzeichnisRechte(dir string, err error, programm string) string {
	return fmt.Sprintf("Start verweigert: Die Zugriffsrechte fuer \"%[1]s\" konnten nicht eingerichtet werden (%[2]v). "+
		"Ohne sie koennten andere Benutzer dieses PCs die Zugangsdaten und Backups lesen.\n"+
		"  Bitte %[3]s erneut starten und die Administrator-Abfrage bestaetigen. "+
		"Bleibt der Fehler, den Ordner im Explorer umbenennen und %[3]s erneut starten. "+
		"Nicht loeschen: Er kann Backups und Kassendaten enthalten.", dir, err, programm)
}
