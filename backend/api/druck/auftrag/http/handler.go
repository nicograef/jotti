package http

import (
	"context"
	"net/http"
	"time"

	z "github.com/Oudwins/zog"

	"github.com/nicograef/jotti/backend/api/helper"
	"github.com/nicograef/jotti/backend/domain/druckstation"
)

type druckauftragQuery interface {
	GetFehlgeschlageneDruckauftraege(ctx context.Context) ([]druckstation.FehlgeschlagenerDruckauftrag, error)
}

type QueryHandler struct {
	Query          druckauftragQuery
	RelayImProzess bool
}

// Referenz stays raw for the tooltip; ReferenzAnzeige and FehlerMeldung are the admin wording.
type fehlgeschlagenerDruckauftragDTO struct {
	ID              int       `json:"id"`
	BonArt          string    `json:"bonArt"`
	ZielIP          string    `json:"zielIp"`
	Referenz        string    `json:"referenz"`
	ReferenzAnzeige string    `json:"referenzAnzeige"`
	Versuche        int       `json:"versuche"`
	FehlerMeldung   string    `json:"fehlerMeldung"`
	ErstelltAm      time.Time `json:"erstelltAm"`
}

type getFehlgeschlageneResponse struct {
	Druckauftraege []fehlgeschlagenerDruckauftragDTO `json:"druckauftraege"`
}

func (h *QueryHandler) GetFehlgeschlageneDruckauftraegeHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auftraege, err := h.Query.GetFehlgeschlageneDruckauftraege(r.Context())
		if err != nil {
			helper.SendServerError(w)
			return
		}

		dtos := make([]fehlgeschlagenerDruckauftragDTO, 0, len(auftraege))
		for _, a := range auftraege {
			dtos = append(dtos, fehlgeschlagenerDruckauftragDTO{
				ID:              a.ID,
				BonArt:          string(a.BonArt),
				ZielIP:          a.ZielIP,
				Referenz:        a.Referenz,
				ReferenzAnzeige: druckstation.ReferenzAnzeige(a.Referenz),
				Versuche:        a.Versuche,
				FehlerMeldung:   druckstation.DruckfehlerMeldung(a.LetzterFehler, h.RelayImProzess),
				ErstelltAm:      a.ErstelltAm,
			})
		}

		helper.SendResponse(w, getFehlgeschlageneResponse{Druckauftraege: dtos})
	}
}

type druckauftragCommand interface {
	RetryDruckauftrag(ctx context.Context, id int) error
	DiscardDruckauftrag(ctx context.Context, id int) error
	DiscardAlleFehlgeschlagenen(ctx context.Context) (int64, error)
}

type CommandHandler struct {
	Command druckauftragCommand
}

type druckauftragRequest struct {
	ID int `json:"id"`
}

var druckauftragSchema = z.Struct(z.Shape{
	"ID": z.Int().GTE(1, z.Message("Ungültige Druckauftrag-ID")).Required(),
})

func (h *CommandHandler) RetryDruckauftragHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body druckauftragRequest
		if !helper.ReadAndValidateBody(w, r, &body, druckauftragSchema) {
			return
		}

		if err := h.Command.RetryDruckauftrag(r.Context(), body.ID); err != nil {
			helper.SendServerError(w)
			return
		}

		helper.SendEmptyResponse(w)
	}
}

func (h *CommandHandler) DiscardDruckauftragHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body druckauftragRequest
		if !helper.ReadAndValidateBody(w, r, &body, druckauftragSchema) {
			return
		}

		if err := h.Command.DiscardDruckauftrag(r.Context(), body.ID); err != nil {
			helper.SendServerError(w)
			return
		}

		helper.SendEmptyResponse(w)
	}
}

type discardAlleResponse struct {
	Verworfen int64 `json:"verworfen"`
}

func (h *CommandHandler) DiscardAlleFehlgeschlagenenHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		n, err := h.Command.DiscardAlleFehlgeschlagenen(r.Context())
		if err != nil {
			helper.SendServerError(w)
			return
		}
		helper.SendResponse(w, discardAlleResponse{Verworfen: n})
	}
}
