import { z } from 'zod'

import { KategorieSchema, SteuersatzSchema } from '@/lib/produktSchemas'
import { DateStringSchema } from '@/lib/utils'

// Die eingefrorenen Event-Schemas begrenzen den Kommentar auf 100 Zeichen.
export const KOMMENTAR_MAX_ZEICHEN = 100

export const KommentarSchema = z.string().max(KOMMENTAR_MAX_ZEICHEN)
export const PflichtKommentarSchema = z
  .string()
  .min(3)
  .max(KOMMENTAR_MAX_ZEICHEN)

export const TischIdSchema = z.number().int().min(1)

export const PositionRefSchema = z.object({
  positionId: z.uuid(),
  menge: z.number().int().min(1),
})
export type PositionRef = z.infer<typeof PositionRefSchema>

// max(999) spiegelt kasse.PositionEingabeSchema und hält die Preissumme vom Überlauf fern.
// GebuchtePositionSchema bleibt offen, damit größere Bestellungen im Bestand lesbar sind.
export const PositionInputSchema = z.object({
  produktId: z.number().int().min(1),
  varianteId: z.number().int().min(1),
  menge: z.number().int().min(1).max(999),
})
export type PositionInput = z.infer<typeof PositionInputSchema>

// Fehlt der Kommentar, bleibt der Request gleich dem ohne Kommentar.
export const KommentiertePositionInputSchema = PositionInputSchema.extend({
  kommentar: KommentarSchema.optional(),
})
export type KommentiertePositionInput = z.infer<
  typeof KommentiertePositionInputSchema
>

export const PfandVerrechnungSchema = z.object({
  rueckgabeId: z.uuid(),
  positionen: PositionInputSchema.array().min(1),
})
export type PfandVerrechnung = z.infer<typeof PfandVerrechnungSchema>

export const GebuchtePositionSchema = z.object({
  positionId: z.uuid(),
  varianteId: z.number().int().min(1),
  produktName: z.string().min(1).max(100),
  varianteName: z.string().min(1).max(100),
  kategorie: KategorieSchema,
  steuersatz: SteuersatzSchema,
  einzelpreisCents: z.number().int().min(1),
  menge: z.number().int().min(1),
})
export type GebuchtePosition = z.infer<typeof GebuchtePositionSchema>

const VorgangStornierungSchema = z.object({
  stornierungId: z.uuid(),
  storniertAm: DateStringSchema,
  gesamtStornierungCents: z.number().int().min(0),
})

export const VorgangHistorieBasisSchema = z.object({
  userName: z.string(),
  getaetigtAm: DateStringSchema,
  positionen: GebuchtePositionSchema.extend({ kommentar: z.string() }).array(),
  gesamtbetragCents: z.number().int().min(0),
  kommentar: z.string(),
  offenePositionen: GebuchtePositionSchema.array(),
  gesamtStorniertCents: z.number().int().min(0),
  stornierungen: VorgangStornierungSchema.array(),
})
export type VorgangHistorieBasis = z.infer<typeof VorgangHistorieBasisSchema>
