import { useEffect, useRef, useState } from 'react'

import {
  type AbgelegterVorgang,
  leseVorgang,
  loescheVorgang,
  schreibeVorgang,
  type VorgangsSchluessel,
} from '@/lib/vorgangsAblage'

import { type MengenSteuerung, useMengen } from './use-mengen'

// Eine Auswahl samt Kommentaren und Idempotenz-Schlüssel des logischen Vorgangs;
// zurückgesetzt wird je Vorgang, nie beim Schließen. Die Seite hält alles, damit es das Aus- und Einhängen der
// Tab-Inhalte übersteht: ein Retry trägt so denselben Inhalt und Schlüssel. Die
// Ablage im sessionStorage trägt dasselbe über ein Neuladen und einen Tischwechsel.
export interface Vorgang<K extends string | number> {
  steuerung: MengenSteuerung<K>
  // Neu, sobald die Auswahl leer wird oder sich wieder füllt; ein Retry behält ihn.
  vorgangId: string
  // Schlüssel für einen Absendeversuch mit diesem Inhalt. Nach einem Fehlversuch
  // mit anderem Inhalt ist der alte verbraucht: das Backend verwürfe die geänderte
  // Buchung stillschweigend als Duplikat (Bestellung, Direktverkauf) oder wiese
  // sie mit vorgang_abweichend ab (Zahlung).
  schluesselFuer: (inhalt: unknown) => string
  // Ein Versuch lief, und sein Ausgang ist offen: Er kann gebucht sein.
  versuchOffen: boolean
  // Leer, sobald die Auswahl leer wird oder sich wieder füllt.
  kommentar: string
  setKommentar: (kommentar: string) => void
  // Je Schlüssel der Auswahl; fällt dessen Menge auf null, ist sein Kommentar weg.
  positionsKommentare: Partial<Record<K, string>>
  setPositionsKommentar: (key: K, kommentar: string) => void
}

export function useVorgang<K extends string | number>(
  // Fest je Einhängen: Eine Seite mit wechselndem Tisch setzt `key`.
  { art, tischId }: VorgangsSchluessel,
  max?: (key: K) => number,
): Vorgang<K> {
  const [abgelegt] = useState(() => leseVorgang({ art, tischId }))
  // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- JSON turns the numeric ids of a selection into strings, as every object key
  const start = abgelegt?.mengen as Record<K, number> | undefined
  const steuerung = useMengen<K>(max, start)
  const mengen: Partial<Record<string | number, number>> = steuerung.mengen
  const leer = !Object.values<number>(steuerung.mengen).some(
    (menge) => menge > 0,
  )
  const [stand, setStand] = useState(() => anfangsStand<K>(leer, abgelegt))
  const verwaist = Object.keys(stand.positionsKommentare).filter(
    (key) => !((mengen[key] ?? 0) > 0),
  )
  if (stand.leer !== leer) {
    setStand(anfangsStand<K>(leer, null))
  } else if (verwaist.length > 0) {
    setStand((vorher) => ({
      ...vorher,
      positionsKommentare: ohneSchluessel(vorher.positionsKommentare, verwaist),
    }))
  }

  // Nur Änderungen schreiben: Bloßes Öffnen verlängert die 12 Stunden nicht.
  const geladen = useRef({ mengen, stand })
  useEffect(() => {
    if (geladen.current.mengen === mengen && geladen.current.stand === stand) {
      return
    }
    if (leer) {
      loescheVorgang({ art, tischId })
      return
    }
    schreibeVorgang(
      { art, tischId },
      {
        mengen: ohneLuecken(mengen),
        vorgangId: stand.vorgangId,
        letzterVersuch: stand.letzterVersuch,
        kommentar: stand.kommentar,
        positionsKommentare: ohneLuecken<string>(stand.positionsKommentare),
      },
    )
  }, [art, tischId, leer, mengen, stand])

  // Kommt die Antwort erst nach dem Verlassen der Seite, läuft kein Effekt mehr;
  // die gebuchte Auswahl läge sonst beim nächsten Öffnen wieder im Korb.
  const reset = () => {
    loescheVorgang({ art, tischId })
    steuerung.reset()
  }

  const schluesselFuer = (inhalt: unknown): string => {
    const versuch = JSON.stringify(inhalt)
    const vorgangId =
      stand.letzterVersuch === null || stand.letzterVersuch === versuch
        ? stand.vorgangId
        : crypto.randomUUID()
    setStand((vorher) => ({ ...vorher, vorgangId, letzterVersuch: versuch }))
    return vorgangId
  }

  const setKommentar = (kommentar: string) => {
    setStand((vorher) => ({ ...vorher, kommentar }))
  }

  const setPositionsKommentar = (key: K, kommentar: string) => {
    setStand((vorher) => ({
      ...vorher,
      positionsKommentare: { ...vorher.positionsKommentare, [key]: kommentar },
    }))
  }

  return {
    steuerung: { ...steuerung, reset },
    vorgangId: stand.vorgangId,
    schluesselFuer,
    versuchOffen: stand.letzterVersuch !== null,
    kommentar: stand.kommentar,
    setKommentar,
    positionsKommentare: stand.positionsKommentare,
    setPositionsKommentar,
  }
}

interface VorgangsStand<K extends string | number> {
  leer: boolean
  vorgangId: string
  letzterVersuch: string | null
  kommentar: string
  positionsKommentare: Partial<Record<K, string>>
}

function anfangsStand<K extends string | number>(
  leer: boolean,
  abgelegt: AbgelegterVorgang | null,
): VorgangsStand<K> {
  return {
    leer,
    vorgangId: abgelegt?.vorgangId ?? crypto.randomUUID(),
    letzterVersuch: abgelegt?.letzterVersuch ?? null,
    kommentar: abgelegt?.kommentar ?? '',
    // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- the keys are the ids of the stored selection
    positionsKommentare: (abgelegt?.positionsKommentare ?? {}) as Partial<
      Record<K, string>
    >,
  }
}

function ohneLuecken<T>(
  werte: Partial<Record<string | number, T>>,
): Record<string, T> {
  return Object.fromEntries(
    Object.entries(werte).flatMap(([key, wert]) =>
      wert === undefined ? [] : [[key, wert] as const],
    ),
  )
}

function ohneSchluessel<T extends object>(objekt: T, keys: string[]): T {
  // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- Object.fromEntries loses the object type
  return Object.fromEntries(
    Object.entries(objekt).filter(([key]) => !keys.includes(key)),
  ) as T
}
