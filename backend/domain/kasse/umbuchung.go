package kasse

import (
	"time"
)

// Umbuchung ist der Historien-Eintrag einer geldneutralen Umbuchung, wie er auf
// Quell- und Zieltisch erscheint.
type Umbuchung struct {
	ID     string
	UserID int
	// UserName ist der eingefrorene Username des Akteurs aus dem Event-Umschlag.
	UserName     string
	TischID      int
	QuellTischID int
	ZielTischID  int
	Positionen   []Position
	GesamtCents  int
	// Kommentar ist der Richtungs-Autotext, BenutzerKommentar der optionale freie Text.
	Kommentar         string
	BenutzerKommentar string
	UmgebuchtAm       time.Time
}

func (u Umbuchung) IstZugang() bool {
	return u.TischID == u.ZielTischID
}
