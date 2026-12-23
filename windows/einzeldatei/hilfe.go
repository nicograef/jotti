package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/logfile"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/service"
)

const kontakt = "graef.nico@gmail.com"

// ratlosError ist ein Fehler, dessen Meldung selbst keinen nächsten Schritt nennt.
type ratlosError struct{ error }

func (e ratlosError) Unwrap() error { return e.error }

func ratlos(format string, args ...any) error {
	return ratlosError{fmt.Errorf(format, args...)}
}

// zeigeFehler druckt err und, wo die Meldung keinen Ausweg nennt, die gemeinsame Schlusszeile.
func zeigeFehler(err error) {
	fmt.Println(err)
	var ohneAusweg ratlosError
	if !errors.As(err, &ohneAusweg) {
		return
	}
	logs := "logs im Datenordner von jotti"
	if paths, err := pfade(version); err == nil {
		logs = paths.Logs
	}
	fmt.Printf("Bitte den Rechner neu starten und jotti.exe noch einmal doppelklicken. Hilft das nicht, den Ordner %s an %s schicken.\n", logs, kontakt)
}

// lauf ist, was das Log des Dienstes über den jüngsten Lauf sagt.
type lauf struct {
	letzter  string // letzter Fehler, leer ohne einen
	gestoppt string // Fehler, mit dem der Dienst sich beendet hat
}

func letzterLauf(paths layout.Paths) lauf {
	var l lauf
	file, err := os.Open(filepath.Join(paths.Logs, logfile.Name))
	if err != nil {
		return l
	}
	defer file.Close() //nolint:errcheck // nur gelesen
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
			l = lauf{}
		case zeile.Level == "ERROR" && zeile.Error != "":
			l.letzter = zeile.Error
			if zeile.Msg == service.LogEnde {
				l.gestoppt = zeile.Error
			}
		}
	}
	return l
}
