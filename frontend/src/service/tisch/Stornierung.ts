import { z } from 'zod'

import { DateStringSchema } from '@/lib/utils'

import {
  KommentarSchema,
  PflichtKommentarSchema,
  PositionRefSchema,
  TischIdSchema,
} from '../schemas'
import { PositionSchema } from './Bestellung'

export const StornierungSchema = z.object({
  art: z.literal('stornierung'),
  id: z.uuid(),
  userId: z.number().int().min(1),
  userName: z.string().min(1),
  tischId: z.number().int().min(1),
  positionen: PositionSchema.array().min(1),
  gesamtStornierungCents: z.number().int().min(0),
  // Ohne min: bestellung-korrigiert:v1 lässt einen leeren Kommentar zu.
  kommentar: KommentarSchema,
  // true = kassenwirksame Warenrücknahme, false = geldneutrale Korrektur.
  barRueckgabe: z.boolean(),
  storniertAm: DateStringSchema,
})
export type Stornierung = z.infer<typeof StornierungSchema>

// Aus der stornoId leitet das Backend jede Event-ID der Stornierung ab.
export const StornierungErteilenSchema = z.object({
  stornoId: z.uuid(),
  tischId: TischIdSchema,
  positionen: PositionRefSchema.array().min(1),
  kommentar: PflichtKommentarSchema,
})
export type StornierungErteilen = z.infer<typeof StornierungErteilenSchema>
