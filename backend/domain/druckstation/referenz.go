package druckstation

import (
	"fmt"
	"strings"
)

// ReferenzArt names the source of a print job. A Referenz is "<art>:<rest>": the event ID, or the
// Kategorie or Zusatzdrucker name for a Testbon. Stored druckauftraege keep these strings, so a value never changes.
type ReferenzArt string

const (
	ReferenzBestellung           ReferenzArt = "bestellung-aufgenommen"
	ReferenzZahlung              ReferenzArt = "zahlung-kassiert"
	ReferenzDirektverkauf        ReferenzArt = "direktverkauf-getaetigt"
	ReferenzDirektverkaufStorno  ReferenzArt = "direktverkauf-storniert"
	ReferenzStornierung          ReferenzArt = "stornierung-erteilt"
	ReferenzPfandrueckgabe       ReferenzArt = "pfand-zurueckgegeben"
	ReferenzPfandrueckgabeStorno ReferenzArt = "pfandrueckgabe-storniert"
	referenzTestdruck            ReferenzArt = "testdruck"
)

var referenzLabel = map[ReferenzArt]string{
	ReferenzBestellung:           "Bestellung",
	ReferenzZahlung:              "Zahlung",
	ReferenzDirektverkauf:        "Direktverkauf",
	ReferenzDirektverkaufStorno:  "Direktverkauf-Storno",
	ReferenzStornierung:          "Stornierung",
	ReferenzPfandrueckgabe:       "Pfandrückgabe",
	ReferenzPfandrueckgabeStorno: "Pfandrückgabe-Storno",
}

func EventReferenz(art ReferenzArt, eventID int) string {
	return fmt.Sprintf("%s:%d", art, eventID)
}

func TestdruckReferenz(kategorie Kategorie) string {
	return string(referenzTestdruck) + ":" + string(kategorie)
}

// ZusatzdruckerTestdruckReferenz carries the name, so ReferenzAnzeige shows "Testbon <Name>".
func ZusatzdruckerTestdruckReferenz(name string) string {
	return string(referenzTestdruck) + ":" + name
}

// ReferenzAnzeige names a Referenz for the admin; an unknown format stays as it is.
func ReferenzAnzeige(referenz string) string {
	art, rest, ok := strings.Cut(referenz, ":")
	if !ok || rest == "" {
		return referenz
	}
	if ReferenzArt(art) == referenzTestdruck {
		return "Testbon " + Kategorie(rest).Anzeigename()
	}
	label, ok := referenzLabel[ReferenzArt(art)]
	if !ok {
		return referenz
	}
	return label + " Nr. " + rest
}

const meldungAntwortetNicht = "Drucker antwortet nicht. Drucker getauscht? "

// druckfehlerMeldungen matches the error texts of the print relay (windows/relay), in priority order.
var druckfehlerMeldungen = []struct{ schluessel, meldung string }{
	{"papier", "Papier leer"},
	{"offline", "Drucker offline"},
	{"antwortet nicht", meldungAntwortetNicht},
	{"nicht erreichbar", "Drucker nicht erreichbar"},
	{"senden fehlgeschlagen", "Übertragung fehlgeschlagen"},
}

// DruckfehlerMeldung turns a raw relay error chain into a short message; an unknown text becomes "Druckfehler".
// Only a restarted relay forgets a swapped printer; relayImProzess says that it runs inside jotti.exe.
func DruckfehlerMeldung(fehler string, relayImProzess bool) string {
	text := strings.ToLower(fehler)
	for _, m := range druckfehlerMeldungen {
		if !strings.Contains(text, m.schluessel) {
			continue
		}
		if m.meldung != meldungAntwortetNicht {
			return m.meldung
		}
		if relayImProzess {
			return m.meldung + "jotti beenden und neu starten"
		}
		return m.meldung + "jotti-relay.exe neu starten"
	}
	return "Druckfehler"
}
