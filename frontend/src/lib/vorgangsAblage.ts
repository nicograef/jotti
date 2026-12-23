import { z } from 'zod'

import { AuthSingleton } from './Auth'

// Kennung eines Vorgangs auf dem Gerät; im Direktverkauf gilt tischId 0.
export interface VorgangsSchluessel {
  art: 'bestellung' | 'zahlung' | 'pfand' | 'direktverkauf'
  tischId: number
}

const HALTBARKEIT_MS = 12 * 60 * 60 * 1000

const AbgelegterVorgangSchema = z.object({
  mengen: z
    .record(z.string(), z.number().int().min(0))
    .refine((mengen) => Object.values(mengen).some((menge) => menge > 0)),
  vorgangId: z.uuid(),
  letzterVersuch: z.string().nullable(),
  kommentar: z.string(),
  positionsKommentare: z.record(z.string(), z.string()),
})
export type AbgelegterVorgang = z.infer<typeof AbgelegterVorgangSchema>

const EintragSchema = AbgelegterVorgangSchema.extend({
  // Epoch-Millisekunden der letzten Änderung.
  zeitpunkt: z.number().int(),
})

// Die Benutzer-ID im Schlüssel trennt die Helfer auf einem geteilten Gerät. Der
// Aufrufer hält ihn fest: Nach einem Benutzerwechsel träfe ein neuer den Falschen.
export function speicherSchluessel({
  art,
  tischId,
}: VorgangsSchluessel): string | null {
  const { userId } = AuthSingleton
  return userId === null
    ? null
    : `JOTTI_VORGANG:${userId.toString()}:${art}:${tischId.toString()}`
}

// Ist der Speicher gesperrt oder voll, arbeitet die App ohne Ablage weiter.
function versuche<T>(zugriff: () => T): T | null {
  try {
    return zugriff()
  } catch (error: unknown) {
    console.error('Vorgangs-Ablage nicht verfügbar:', error)
    return null
  }
}

export function loescheVorgang(key: string | null): void {
  if (key === null) return
  versuche(() => {
    sessionStorage.removeItem(key)
  })
}

/** Liefert den abgelegten Vorgang; ungültige und über 12 Stunden alte Einträge löscht das Lesen. */
export function leseVorgang(key: string | null): AbgelegterVorgang | null {
  if (key === null) return null
  const text = versuche(() => sessionStorage.getItem(key))
  if (text === null) return null

  const eintrag = EintragSchema.safeParse(
    versuche<unknown>(() => JSON.parse(text)),
  )
  if (
    !eintrag.success ||
    Date.now() - eintrag.data.zeitpunkt > HALTBARKEIT_MS
  ) {
    loescheVorgang(key)
    return null
  }
  const { zeitpunkt: _, ...vorgang } = eintrag.data
  return vorgang
}

export function schreibeVorgang(
  key: string | null,
  vorgang: AbgelegterVorgang,
): void {
  if (key === null) return
  // Scheitert das Schreiben, bliebe sonst ein älterer Stand mit demselben Idempotenz-Schlüssel liegen.
  loescheVorgang(key)
  versuche(() => {
    sessionStorage.setItem(
      key,
      JSON.stringify({ ...vorgang, zeitpunkt: Date.now() }),
    )
  })
}
