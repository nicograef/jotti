// Package http maps the position-enrichment sentinels for every Kasse handler that enriches positions.
package http

import (
	"github.com/nicograef/jotti/backend/api/helper"
	"github.com/nicograef/jotti/backend/api/kasse/enrichment"
)

var Fehler = []helper.ErrorCode{
	{Err: enrichment.ErrKeinPfandProdukt, Code: "kein_pfand_produkt"},
	{Err: enrichment.ErrProduktNotFound, Code: "produkt_not_found"},
	{Err: enrichment.ErrVarianteNichtAktiv, Code: "variante_nicht_aktiv"},
}
