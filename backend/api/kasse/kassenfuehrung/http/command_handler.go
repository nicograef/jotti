package http

import (
	"context"
	"errors"
	"net/http"

	z "github.com/Oudwins/zog"
	"github.com/nicograef/jotti/backend/api/helper"
	kasseApp "github.com/nicograef/jotti/backend/api/kasse/kassenfuehrung/application"
	"github.com/nicograef/jotti/backend/api/middleware"
	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/internal/zeichen"
)

type command interface {
	KassensitzungEroeffnen(ctx context.Context, userID int, userName string, bezeichnung string, betragCents int) (int, error)
	GeldtransitBuchen(ctx context.Context, userID int, userName string, geldtransitID string, richtung string, betragCents int, kommentar string) error
	KasseAbschliessen(ctx context.Context, userID int, userName string, istBestandCents, angezeigterSollCents int) (kasseApp.KassenabschlussErgebnis, error)
}

type CommandHandler struct {
	Command command
}

// maxBetragCents caps each cash amount on input. The journal is append-only and its sums are int4, so one
// mistyped amount beyond int4 would block the Abschluss for good. Stored events stay uncapped.
const maxBetragCents = 99_999_999

var betragHoechstens = z.Message("Betrag darf höchstens 999.999,99 € sein")

type kassensitzungEroeffnenRequest struct {
	Bezeichnung string `json:"bezeichnung"`
	BetragCents *int   `json:"betragCents"`
}

var kassensitzungEroeffnenSchema = z.Struct(z.Shape{
	"Bezeichnung": z.String().TestFunc(zeichen.Min(1), z.Message("Bezeichnung ist erforderlich")).TestFunc(zeichen.Max(200), z.Message("Bezeichnung darf höchstens 200 Zeichen lang sein")).Required(),
	"BetragCents": z.Ptr(z.Int().GTE(0, z.Message("Anfangsbestand darf nicht negativ sein")).LTE(maxBetragCents, betragHoechstens)).NotNil(z.Message("Anfangsbestand ist erforderlich")),
})

type kassensitzungEroeffnenResponse struct {
	ZNr int `json:"zNr"`
}

type geldtransitBuchenRequest struct {
	GeldtransitID string `json:"geldtransitId"`
	Richtung      string `json:"richtung"`
	BetragCents   int    `json:"betragCents"`
	Kommentar     string `json:"kommentar"`
}

var geldtransitBuchenSchema = z.Struct(z.Shape{
	"GeldtransitID": z.String().UUID().Required(),
	"Richtung": z.String().OneOf(
		[]string{kasse.GeldtransitRichtungEinlage, kasse.GeldtransitRichtungEntnahme},
		z.Message("Ungültige Richtung"),
	).Required(),
	"BetragCents": z.Int().GTE(1, z.Message("Betrag muss mindestens 1 Cent sein")).LTE(maxBetragCents, betragHoechstens).Required(),
	"Kommentar":   z.String().TestFunc(zeichen.Min(3), z.Message("Kommentar muss mindestens 3 Zeichen lang sein")).TestFunc(zeichen.Max(200), z.Message("Kommentar darf höchstens 200 Zeichen lang sein")).Required(),
})

// SollBestandCents is the Soll-Bestand shown when the user confirmed; negative after Entnahmen
// beyond the Bestand.
type kasseAbschliessenRequest struct {
	IstBestandCents  *int `json:"istBestandCents"`
	SollBestandCents *int `json:"sollBestandCents"`
}

var kasseAbschliessenSchema = z.Struct(z.Shape{
	"IstBestandCents":  z.Ptr(z.Int().GTE(0, z.Message("Ist-Bestand darf nicht negativ sein")).LTE(maxBetragCents, betragHoechstens)).NotNil(z.Message("Ist-Bestand ist erforderlich")),
	"SollBestandCents": z.Ptr(z.Int()).NotNil(z.Message("Soll-Bestand ist erforderlich")),
})

// kasseAbschliessenResponse: Die TSE signiert nur die Ausfall-Reste nach.
type kasseAbschliessenResponse struct {
	AusfallResteAnzahl      int `json:"ausfallResteAnzahl"`
	FehlgeschlagenAnzahl    int `json:"fehlgeschlagenAnzahl"`
	OhneKonfigurationAnzahl int `json:"ohneKonfigurationAnzahl"`
}

type signaturenAusstehendDetails struct {
	Anzahl int `json:"anzahl"`
}

func (h *CommandHandler) KassensitzungEroeffnenHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body := kassensitzungEroeffnenRequest{}
		if !helper.ReadAndValidateBody(w, r, &body, kassensitzungEroeffnenSchema) {
			return
		}

		userID, userName, ok := middleware.UserFromContext(r.Context())
		if !ok {
			helper.SendServerError(w)
			return
		}

		zNr, err := h.Command.KassensitzungEroeffnen(r.Context(), userID, userName, body.Bezeichnung, *body.BetragCents)
		if err != nil {
			helper.MapError(w, err, []helper.ErrorCode{
				{Err: kasseApp.ErrKasseAlreadyOpen, Code: "kasse_bereits_geoeffnet"},
				{Err: kasseApp.ErrBetreiberNichtKonfiguriert, Code: "betreiber_nicht_konfiguriert"},
			})
			return
		}

		helper.SendResponse(w, kassensitzungEroeffnenResponse{ZNr: zNr})
	}
}

func (h *CommandHandler) GeldtransitBuchenHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body := geldtransitBuchenRequest{}
		if !helper.ReadAndValidateBody(w, r, &body, geldtransitBuchenSchema) {
			return
		}

		userID, userName, ok := middleware.UserFromContext(r.Context())
		if !ok {
			helper.SendServerError(w)
			return
		}

		err := h.Command.GeldtransitBuchen(r.Context(), userID, userName, body.GeldtransitID, body.Richtung, body.BetragCents, body.Kommentar)
		if err != nil {
			helper.MapError(w, err, []helper.ErrorCode{
				{Err: kasseApp.ErrConflict, Code: "conflict", Status: http.StatusConflict},
				{Err: kasseApp.ErrKasseWirdAbgeschlossen, Code: "kasse_wird_abgeschlossen", Status: http.StatusConflict},
				{Err: kasseApp.ErrKasseNichtGeoeffnet, Code: "kasse_nicht_geoeffnet", Status: http.StatusConflict},
			})
			return
		}

		helper.SendEmptyResponse(w)
	}
}

func (h *CommandHandler) KasseAbschliessenHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body := kasseAbschliessenRequest{}
		if !helper.ReadAndValidateBody(w, r, &body, kasseAbschliessenSchema) {
			return
		}

		userID, userName, ok := middleware.UserFromContext(r.Context())
		if !ok {
			helper.SendServerError(w)
			return
		}

		ergebnis, err := h.Command.KasseAbschliessen(r.Context(), userID, userName, *body.IstBestandCents, *body.SollBestandCents)
		if err != nil {
			if ausstehend, ok := errors.AsType[*kasseApp.SignaturenAusstehendError](err); ok {
				helper.SendConflictDetails(w, "signaturen_ausstehend", signaturenAusstehendDetails{
					Anzahl: ausstehend.Anzahl,
				})
				return
			}
			helper.MapError(w, err, []helper.ErrorCode{
				{Err: kasseApp.ErrConflict, Code: "conflict", Status: http.StatusConflict},
				{Err: kasseApp.ErrKasseNichtGeoeffnet, Code: "kasse_nicht_geoeffnet", Status: http.StatusConflict},
				{Err: kasseApp.ErrTischeSaldoOffen, Code: "tische_saldo_offen"},
				{Err: kasseApp.ErrBuchungenNachKassensturz, Code: "buchungen_nach_kassensturz"},
			})
			return
		}

		helper.SendResponse(w, kasseAbschliessenResponse{
			AusfallResteAnzahl:      ergebnis.AusfallResteAnzahl,
			FehlgeschlagenAnzahl:    ergebnis.FehlgeschlagenAnzahl,
			OhneKonfigurationAnzahl: ergebnis.OhneKonfigurationAnzahl,
		})
	}
}
