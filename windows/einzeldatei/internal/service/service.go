// Package service ist der Windows-Dienst jotti: seine Registrierung und Steuerung, der Handler
// des Dienstes und der Stack aus Postgres, Backend, Caddy, Status-Seite und Relay.
package service

const (
	// Name ist der Name des Dienstes und seines virtuellen Kontos NT SERVICE\jotti.
	Name = "jotti"
	// Argument startet jotti.exe als Dienst statt als Konsole.
	Argument = "dienst"
)

// Zustand ist der Zustand des Dienstes aus Sicht der Konsole.
type Zustand int

const (
	NichtEingerichtet Zustand = iota
	Gestoppt
	Laeuft
	Beendet // der Dienst fährt gerade herunter
)
