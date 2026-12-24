import { z } from 'zod'

import type { BackendClient } from '@/lib/Backend'

import {
  BetragCentsSchema,
  BezeichnungSchema,
  type GeldtransitBuchung,
  GeldtransitBuchungSchema,
  type GeldtransitRichtung,
  GeldtransitRichtungSchema,
  type Kassenbestand,
  KassenbestandSchema,
  KassensitzungSchema,
  KommentarSchema,
  MAX_BETRAG_CENTS,
  MAX_BETRAG_MELDUNG,
} from './Kassensitzung'

export const KassensitzungEroeffnenSchema = z.object({
  bezeichnung: BezeichnungSchema,
  betragCents: BetragCentsSchema,
})

// Nur die aktive Sitzung liefert den Eröffnungszeitpunkt (RFC-3339); die
// Sitzungsliste im Reporting gibt ihn nicht mit.
const AktiveKassensitzungSchema = KassensitzungSchema.extend({
  eroeffnetAm: z.string(),
})
export type AktiveKassensitzung = z.infer<typeof AktiveKassensitzungSchema>

export const GeldtransitBuchenSchema = z.object({
  geldtransitId: z.uuid(),
  richtung: GeldtransitRichtungSchema,
  betragCents: z
    .number()
    .int()
    .min(1, { error: 'Bitte einen Betrag größer als 0 eingeben.' })
    .max(MAX_BETRAG_CENTS, { error: MAX_BETRAG_MELDUNG }),
  kommentar: KommentarSchema,
})

// null steht für „noch nicht gezählt"; gezählte 0,00 € sind gültig.
export const KasseAbschliessenSchema = z.object({
  istBestandCents: BetragCentsSchema.nullable().transform((cents, ctx) => {
    if (cents !== null) return cents
    ctx.addIssue({
      code: 'custom',
      message: 'Trag den gezählten Betrag ein.',
    })
    return z.NEVER
  }),
  // Der Soll-Bestand aus der Rückfrage; nach hohen Entnahmen negativ.
  sollBestandCents: z.number().int(),
})

// ausfallResteAnzahl: Vorgänge, die die TSE noch nachsigniert.
// fehlgeschlagenAnzahl: von der TSE abgelehnte Vorgänge, sie bleiben ohne Signatur.
// ohneKonfigurationAnzahl: Vorgänge ohne Signatur mangels TSE-Konfiguration.
const KassenabschlussErgebnisSchema = z.object({
  ausfallResteAnzahl: z.number().int(),
  fehlgeschlagenAnzahl: z.number().int(),
  ohneKonfigurationAnzahl: z.number().int(),
})
export type KassenabschlussErgebnis = z.infer<
  typeof KassenabschlussErgebnisSchema
>

// 409-Details des Kassenabschluss-Gates: wie viele Signaturen noch ausstehen.
export const SignaturenAusstehendDetailsSchema = z.object({
  anzahl: z.number().int(),
})

export class KasseBackend {
  private readonly backend: BackendClient

  constructor(backend: BackendClient) {
    this.backend = backend
  }

  async kassensitzungEroeffnen(
    bezeichnung: string,
    betragCents: number,
  ): Promise<number> {
    const body = KassensitzungEroeffnenSchema.parse({
      bezeichnung,
      betragCents,
    })
    const { zNr } = await this.backend.post(
      'admin/kassensitzung-eroeffnen',
      body,
      z.object({ zNr: z.number().int() }),
    )
    return zNr
  }

  async geldtransitBuchen(
    geldtransitId: string,
    richtung: GeldtransitRichtung,
    betragCents: number,
    kommentar: string,
  ): Promise<void> {
    const body = GeldtransitBuchenSchema.parse({
      geldtransitId,
      richtung,
      betragCents,
      kommentar,
    })
    await this.backend.post('admin/geldtransit-buchen', body)
  }

  async kasseAbschliessen(
    istBestandCents: number,
    sollBestandCents: number,
  ): Promise<KassenabschlussErgebnis> {
    const body = KasseAbschliessenSchema.parse({
      istBestandCents,
      sollBestandCents,
    })
    return this.backend.post(
      'admin/kasse-abschliessen',
      body,
      KassenabschlussErgebnisSchema,
    )
  }

  async getAktiveKassensitzung(): Promise<AktiveKassensitzung | null> {
    return this.backend.post(
      'admin/get-aktive-kassensitzung',
      {},
      AktiveKassensitzungSchema.nullable(),
    )
  }

  async getKassenbestand(kassensitzungNr: number): Promise<Kassenbestand> {
    return this.backend.post(
      'admin/get-kassenbestand',
      { kassensitzungNr },
      KassenbestandSchema,
    )
  }

  async getGeldtransitListe(
    kassensitzungNr: number,
  ): Promise<GeldtransitBuchung[]> {
    return this.backend.post(
      'admin/get-geldtransit-liste',
      { kassensitzungNr },
      z.array(GeldtransitBuchungSchema),
    )
  }
}
