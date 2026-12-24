package kasse

import (
	"time"
)

type Zahlung struct {
	ID     string
	UserID int
	// UserName ist der eingefrorene Username des Akteurs aus dem Event-Umschlag.
	UserName           string
	TischID            int
	Positionen         []Position
	GesamtZahlungCents int
	Kommentar          string
	KassiertAm         time.Time
}
