package application

import (
	"context"

	"github.com/nicograef/jotti/backend/domain/tse"
	"github.com/nicograef/jotti/backend/internal/logging"
)

// SignaturenAusstehendError blockiert den Kassenabschluss: mindestens ein Signaturauftrag ist offen
// und keine Störung erklärt den Ausfall. Die Operation wird unverändert erneut angefordert.
type SignaturenAusstehendError struct {
	Anzahl int
}

func (e *SignaturenAusstehendError) Error() string {
	return "signaturen ausstehend"
}

// KassenabschlussErgebnis meldet die verbliebenen Ausfall-Reste; sie blockieren den Abschluss nicht,
// werden aber in der Abschlussmeldung ausgewiesen.
type KassenabschlussErgebnis struct {
	// AusfallResteAnzahl: während eines Störungszeitraums offene Aufträge; der Worker signiert sie
	// nach Rückkehr der TSE nach.
	AusfallResteAnzahl int
	// FehlgeschlagenAnzahl: endgültig abgelehnte Aufträge; sie bleiben ohne Signatur.
	FehlgeschlagenAnzahl int
	// OhneKonfigurationAnzahl: Vorgänge ohne Signatur mangels TSE-Konfiguration
	// (tse_nicht_konfiguriert); werden nicht nachsigniert.
	OhneKonfigurationAnzahl int
}

type signaturGate struct {
	ausstehendAnzahl        int
	ausfallResteAnzahl      int
	fehlgeschlagenAnzahl    int
	ohneKonfigurationAnzahl int
}

// checkSignaturGate klassifiziert jeden offenen Signaturauftrag über dieselbe
// Signaturstatus-Funktion wie der Beleg-Abruf — kein zweiter Zurechnungspfad. Ausstehend blockiert,
// Ausfall lässt durch und wird in der Abschlussmeldung ausgewiesen.
func (c Command) checkSignaturGate(ctx context.Context, kassensitzungNr int) (signaturGate, error) {
	log := logging.FromContext(ctx)

	staende, err := c.TSERepo.GetOffeneSignaturauftragStaendeFuerKassensitzung(ctx, kassensitzungNr)
	if err != nil {
		log.Error("Failed to load Signaturauftrag-Staende for Kassenabschluss-Gate", "error", err, "z_nr", kassensitzungNr)
		return signaturGate{}, ErrDatabase
	}

	aktiveStoerung, err := c.TSERepo.GetAktiveTSEStoerung(ctx)
	if err != nil {
		log.Error("Failed to load aktive TSE-Stoerung for Kassenabschluss-Gate", "error", err, "z_nr", kassensitzungNr)
		return signaturGate{}, ErrDatabase
	}

	var gate signaturGate
	for _, stand := range staende {
		ergebnis := tse.DetermineSignaturstatus(stand, aktiveStoerung)
		switch ergebnis.Status {
		case tse.SignaturstatusAusstehend:
			gate.ausstehendAnzahl++
		case tse.SignaturstatusAusfall:
			switch {
			case ergebnis.OhneKonfiguration():
				gate.ohneKonfigurationAnzahl++
			case stand.Status == tse.StatusFehlgeschlagen:
				gate.fehlgeschlagenAnzahl++
			default:
				gate.ausfallResteAnzahl++
			}
		case tse.SignaturstatusVorhanden, tse.SignaturstatusNachsigniert:
		}
	}
	return gate, nil
}
