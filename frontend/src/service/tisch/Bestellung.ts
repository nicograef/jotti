import { z } from 'zod'

import { DateStringSchema } from '@/lib/utils'

import {
  GebuchtePositionSchema,
  KommentarSchema,
  KommentiertePositionInputSchema,
  TischIdSchema,
} from '../schemas'

export const PositionSchema = GebuchtePositionSchema.extend({
  // Nur in der Tisch-Session gesetzt, in der Historie leer (0/'').
  bestellerUserId: z.number().int(),
  bestellerName: z.string(),
})
export type Position = z.infer<typeof PositionSchema>

export const BestellungAufnehmenSchema = z.object({
  bestellungId: z.uuid(),
  tischId: TischIdSchema,
  positionen: KommentiertePositionInputSchema.array().min(1),
  kommentar: KommentarSchema,
})
export type BestellungAufnehmen = z.infer<typeof BestellungAufnehmenSchema>

export const BestellungSchema = z.object({
  art: z.literal('bestellung'),
  id: z.uuid(),
  userId: z.number().int().min(1),
  userName: z.string().min(1),
  tischId: z.number().int().min(1),
  positionen: PositionSchema.extend({ kommentar: z.string() }).array().min(1),
  gesamtPreisCents: z.number().int().min(0),
  kommentar: KommentarSchema,
  aufgenommenAm: DateStringSchema,
  // Computed by the backend: ordered − cancelled − moved away, for umbuchbar also − paid.
  stornierbarePositionen: PositionSchema.array(),
  umbuchbarePositionen: PositionSchema.array(),
})
export type Bestellung = z.infer<typeof BestellungSchema>
