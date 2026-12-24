package kasse

import (
	"time"
)

type Stornierung struct {
	ID     string
	UserID int
	// UserName ist der eingefrorene Username des Akteurs aus dem Event-Umschlag.
	UserName               string
	TischID                int
	Positionen             []Position
	GesamtStornierungCents int
	Kommentar              string
	StorniertAm            time.Time
	// BarRueckgabe wird zur Lesezeit aus dem Event-Typ abgeleitet, nie im Event
	// gespeichert: true bei `stornierung-erteilt:v1` (kassenwirksame Warenrücknahme),
	// false bei `bestellung-korrigiert:v1` (geldneutrale Korrektur).
	BarRueckgabe bool
}
