package service

import "time"

const (
	maxNeustarts     = 5
	neustartFenster  = 10 * time.Minute
	neustartAbstand  = 2 * time.Second
	logNeustart      = "Datenbank startet neu"
	logDatenbankEnde = "Datenbank ist unerwartet beendet"
)

// neustarts zählt die Neustarts von Postgres im gleitenden Fenster.
type neustarts struct {
	zeiten []time.Time
}

// erlaubt zählt einen Neustart um jetzt und meldet false, wenn das Fenster schon voll ist.
func (n *neustarts) erlaubt(jetzt time.Time) bool {
	var frisch []time.Time
	for _, t := range n.zeiten {
		if jetzt.Sub(t) < neustartFenster {
			frisch = append(frisch, t)
		}
	}
	n.zeiten = frisch
	if len(n.zeiten) >= maxNeustarts {
		return false
	}
	n.zeiten = append(n.zeiten, jetzt)
	return true
}
