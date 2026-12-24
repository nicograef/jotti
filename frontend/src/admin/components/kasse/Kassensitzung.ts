import { z } from 'zod'

import { maxZeichen, minZeichen } from '@/lib/zeichen'

export const GeldtransitRichtung = {
  EINLAGE: 'einlage',
  ENTNAHME: 'entnahme',
} as const
export type GeldtransitRichtung =
  (typeof GeldtransitRichtung)[keyof typeof GeldtransitRichtung]

export const GeldtransitRichtungSchema = z.enum([
  GeldtransitRichtung.EINLAGE,
  GeldtransitRichtung.ENTNAHME,
])

export const KassensitzungStatus = {
  OFFEN: 'offen',
  // Transienter Barrierestatus während des Abschlusses (Saldo-Prüfung,
  // Reporting, TSE-Signierung) — nicht dasselbe wie abgeschlossen.
  WIRD_ABGESCHLOSSEN: 'wird_abgeschlossen',
  ABGESCHLOSSEN: 'abgeschlossen',
} as const
export type KassensitzungStatus =
  (typeof KassensitzungStatus)[keyof typeof KassensitzungStatus]

// Das Backend zählt beide Grenzen in Zeichen.
export const BezeichnungSchema = maxZeichen(
  z.string().min(1, { error: 'Bezeichnung ist erforderlich.' }),
  200,
  'Bezeichnung darf maximal 200 Zeichen lang sein.',
)

// Die Obergrenze einer Betragseingabe, dieselbe wie im Backend.
export const MAX_BETRAG_CENTS = 99_999_999
export const MAX_BETRAG_MELDUNG = 'Der Betrag darf höchstens 999.999,99 € sein.'

export const BetragCentsSchema = z
  .number()
  .int()
  .gte(0, { error: 'Betrag muss mindestens 0 Cent sein.' })
  .lte(MAX_BETRAG_CENTS, { error: MAX_BETRAG_MELDUNG })

export const KommentarSchema = maxZeichen(
  minZeichen(z.string(), 3, 'Kommentar muss mindestens 3 Zeichen lang sein.'),
  200,
  'Kommentar darf maximal 200 Zeichen lang sein.',
)

// KasseBackend erweitert diesen Datensatz zu AktiveKassensitzung.
export const KassensitzungSchema = z.object({
  zNr: z.number().int(),
  datum: z.string(),
  bezeichnung: z.string(),
  status: z.enum(KassensitzungStatus),
})

// Der Kassenbestand (Soll) samt Aufschlüsselung. Es gilt (vor dem Kassensturz):
// anfangsbestand + bareinnahmen + einlagen − entnahmen = sollBestand.
export const KassenbestandSchema = z.object({
  sollBestandCents: z.number().int(),
  anfangsbestandCents: z.number().int(),
  bareinnahmenCents: z.number().int(),
  einlagenCents: z.number().int(),
  entnahmenCents: z.number().int(),
})
export type Kassenbestand = z.infer<typeof KassenbestandSchema>

// gebuchtVon ist der eingefrorene Anzeigename aus dem Kassenjournal.
export const GeldtransitBuchungSchema = z.object({
  zeitpunkt: z.string(),
  richtung: GeldtransitRichtungSchema,
  betragCents: z.number().int(),
  kommentar: z.string(),
  gebuchtVon: z.string(),
})
export type GeldtransitBuchung = z.infer<typeof GeldtransitBuchungSchema>
