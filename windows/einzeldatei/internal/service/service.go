// Package service ist der Windows-Dienst jotti: seine Registrierung und Steuerung, der Handler
// des Dienstes und der Stack aus Postgres, Backend, Caddy, Status-Seite und Relay.
package service

import "errors"

// ErrOhneLog heißt: Der Dienst kann sein Log nicht schreiben. Nur der Exit-Code 2 sagt es weiter.
var ErrOhneLog = errors.New("das Log ist nicht schreibbar")

const (
	// Name ist der Name des Dienstes und seines virtuellen Kontos NT SERVICE\jotti.
	Name = "jotti"
	// Argument startet jotti.exe als Dienst statt als Konsole.
	Argument = "dienst"
	// LogEnde schließt im Log jeden Lauf des Dienstes, auf Stufe ERROR nach einem Fehler.
	LogEnde = "jotti ist beendet"
)

// Zustand ist der Zustand des Dienstes aus Sicht der Konsole.
type Zustand int

const (
	NichtEingerichtet Zustand = iota
	Gestoppt
	Laeuft
	Beendet // der Dienst fährt gerade herunter
)
