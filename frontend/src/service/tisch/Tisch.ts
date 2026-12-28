import { z } from 'zod'

import { TischIdSchema } from '../schemas'
import { BestellungSchema, PositionSchema } from './Bestellung'
import { StornierungSchema } from './Stornierung'
import { UmbuchungSchema } from './Umbuchung'
import { ZahlungSchema } from './Zahlung'

export interface Tisch {
  id: number
  name: string
  saldoCents: number
}

// `eigene` bezieht sich auf die anfragende Servicekraft; das Backend entscheidet.
const UnbezahltePositionSchema = PositionSchema.extend({
  eigene: z.boolean(),
})
export type UnbezahltePosition = z.infer<typeof UnbezahltePositionSchema>

export const TischSessionSchema = z.object({
  tischId: TischIdSchema,
  tischName: z.string(),
  saldoCents: z.number().int(),
  unbezahltePositionen: z.array(UnbezahltePositionSchema),
})
export type TischSession = z.infer<typeof TischSessionSchema>

export const TischHistorieEintragSchema = z.discriminatedUnion('art', [
  BestellungSchema,
  ZahlungSchema,
  StornierungSchema,
  UmbuchungSchema,
])
export type TischHistorieEintrag = z.infer<typeof TischHistorieEintragSchema>

export const AktiverTischSchema = z.object({
  id: TischIdSchema,
  name: z.string(),
  saldoCents: z.number().int(),
  anzahlEigeneOffen: z.number().int(),
})
export type AktiverTisch = z.infer<typeof AktiverTischSchema>

// Rücknahmen zählen bei der Servicekraft, die kassiert hat, egal wer storniert.
// abzugebenCents = zahlungenCents − Rücknahmen − Pfand und darf negativ werden.
export const EigeneUebersichtSchema = z.object({
  anzahlBestellungen: z.number().int(),
  bestellungenCents: z.number().int(),
  anzahlZahlungen: z.number().int(),
  zahlungenCents: z.number().int(),
  anzahlRuecknahmen: z.number().int(),
  ruecknahmenCents: z.number().int(),
  pfandCents: z.number().int(),
  abzugebenCents: z.number().int(),
})
export type EigeneUebersicht = z.infer<typeof EigeneUebersichtSchema>
