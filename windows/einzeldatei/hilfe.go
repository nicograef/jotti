package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/logfile"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/service"
)

const kontakt = "graef.nico@gmail.com"

// auswegError ist ein Fehler, dessen Meldung selbst den nächsten Schritt nennt.
type auswegError struct{ error }

func (e auswegError) Unwrap() error { return e.error }

func ausweg(format string, args ...any) error {
	return auswegError{fmt.Errorf(format, args...)}
}

// ratlos ist ein Konsolentext ohne eigenen nächsten Schritt; zeigeFehler ergänzt ihn.
func ratlos(format string, args ...any) error {
	return fmt.Errorf(format, args...)
}

// nenntAusweg verlangt von verbundenen Fehlern, dass jeder seinen nächsten Schritt nennt.
func nenntAusweg(err error) bool {
	if _, ok := err.(auswegError); ok { //nolint:errorlint // die Kette läuft hier Glied für Glied
		return true
	}
	switch e := err.(type) { //nolint:errorlint // ebenso
	case interface{ Unwrap() []error }:
		return !slices.ContainsFunc(e.Unwrap(), func(err error) bool { return !nenntAusweg(err) })
	case interface{ Unwrap() error }:
		return nenntAusweg(e.Unwrap())
	}
	return false
}

// zeigeFehler druckt err und, wo die Meldung keinen Ausweg nennt, die gemeinsame Schlusszeile.
func zeigeFehler(err error) {
	fmt.Println(err)
	if nenntAusweg(err) {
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
