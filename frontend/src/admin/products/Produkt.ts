import { z } from 'zod'

import { createNameSchema } from '@/lib/nameSchema'
import { Kategorie, Steuersatz } from '@/lib/produktSchemas'

// Die Anzeigereihenfolge selbst liefert das Backend fertig sortiert; das
// Frontend kennt sie nicht als Wert.
export const Richtung = {
  HOCH: 'hoch',
  RUNTER: 'runter',
} as const
export type Richtung = (typeof Richtung)[keyof typeof Richtung]
export const RichtungSchema = z.enum([Richtung.HOCH, Richtung.RUNTER])

// Input rules mirror the backend's zog limits, so the form names the limit instead of awaiting an anonymous
// validation_error. Produkt and Variante names share the rule of NameSchema in domain/produkt.
export const NameEingabeSchema = createNameSchema(100)
export const PreisCentsEingabeSchema = z
  .number()
  .int()
  .min(1, { message: 'Preis muss mindestens 1 Cent betragen.' })
  .max(99999, { message: 'Preis darf maximal 999,99 € betragen.' })

export function defaultSteuersatzByKategorie(kategorie: Kategorie): Steuersatz {
  if (kategorie === Kategorie.ESSEN) {
    return Steuersatz.ERMAESSIGT
  }

  return Steuersatz.REGEL
}
