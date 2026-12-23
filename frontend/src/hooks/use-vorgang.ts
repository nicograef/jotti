import { useEffect, useRef, useState } from 'react'

import { istAusgangUnklar, istVorDerPruefungAbgewiesen } from '@/lib/Backend'
import {
  type AbgelegterVorgang,
  leseVorgang,
  loescheVorgang,
  schreibeVorgang,
  speicherSchluessel,
  type VorgangsSchluessel,
} from '@/lib/vorgangsAblage'

import { type MengenSteuerung, useMengen } from './use-mengen'

/**
 * `laeuft`: ein Versuch ist unterwegs.
 * `ungeklaert`: der letzte blieb ohne verwertbare Antwort und kann gebucht sein.
 */
export type VorgangsZustand = 'frei' | 'laeuft' | 'ungeklaert'

// Eine Auswahl samt Kommentaren und Idempotenz-Schlüssel des logischen Vorgangs;
// zurückgesetzt wird je Vorgang, nie beim Schließen. Die Seite hält alles, damit es das Aus- und Einhängen der
// Tab-Inhalte übersteht. Die Ablage im sessionStorage trägt dasselbe über ein Neuladen und einen Tischwechsel.
export interface Vorgang<K extends string | number> {
  // Außer in `frei` ändern nur `reset` und der Ausgang des Versuchs die Auswahl.
  steuerung: MengenSteuerung<K>
  // Wie `setAll`, schreibt aber sofort in die Ablage: Beim Verlassen der Seite läuft kein Effekt mehr.
  stelleHer: (mengen: Record<K, number>) => void
  zustand: VorgangsZustand
  // Ruft `senden` mit Schlüssel und Inhalt. In `ungeklaert` sind es die des
  // letzten Versuchs, der übergebene Inhalt gilt dann nicht. Wirft den Fehler weiter.
  absenden: <T>(
    inhalt: T,
    senden: (vorgangId: string, inhalt: T) => Promise<void>,
  ) => Promise<void>
  // Neu mit jeder neuen Auswahl und nach jeder klaren Abweisung.
  vorgangId: string
  // Leer, sobald die Auswahl leer wird oder sich wieder füllt. Er gehört nicht zum
  // Inhalt des Versuchs und bleibt deshalb änderbar.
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
  const [speicher] = useState(() => speicherSchluessel({ art, tischId }))
  const [abgelegt] = useState(() => leseVorgang(speicher))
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
      loescheVorgang(speicher)
      return
    }
    lege(speicher, mengen, stand)
  }, [speicher, leer, mengen, stand])

  // Kommt die Antwort erst nach dem Verlassen der Seite, läuft kein Effekt mehr;
  // die gebuchte Auswahl läge sonst beim nächsten Öffnen wieder im Korb. Ein
  // inzwischen begonnener neuer Vorgang bleibt liegen.
  const reset = () => {
    const liegt = leseVorgang(speicher)?.vorgangId
    if (liegt === stand.vorgangId || liegt === abgelegt?.vorgangId) {
      loescheVorgang(speicher)
    }
    steuerung.reset()
  }

  const absenden = async <T>(
    inhalt: T,
    senden: (vorgangId: string, inhalt: T) => Promise<void>,
  ) => {
    const { vorgangId, letzterVersuch: offen } = stand
    const versuch = offen ?? JSON.stringify(inhalt)
    const setzeAusgang = (geklaert: boolean) => {
      setStand((vorher) => {
        if (vorher.vorgangId !== vorgangId) return vorher
        return geklaert
          ? {
              ...vorher,
              vorgangId: crypto.randomUUID(),
              letzterVersuch: null,
              laeuft: false,
            }
          : { ...vorher, laeuft: false }
      })
    }

    setStand((vorher) => ({ ...vorher, letzterVersuch: versuch, laeuft: true }))
    try {
      // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- an earlier call of the same Abschluss wrote it; the backend class validates the request
      await senden(vorgangId, JSON.parse(versuch) as T)
    } catch (error: unknown) {
      setzeAusgang(
        !istAusgangUnklar(error) &&
          !(offen !== null && istVorDerPruefungAbgewiesen(error)),
      )
      throw error
    }
    setzeAusgang(true)
  }

  const stelleHer = (vorher: Record<K, number>) => {
    if (stand.letzterVersuch !== null) return
    if (!Object.values<number>(vorher).some((menge) => menge > 0)) {
      reset()
      return
    }
    steuerung.setAll(vorher)
    lege(speicher, vorher, stand)
  }

  const setKommentar = (kommentar: string) => {
    setStand((vorher) => ({ ...vorher, kommentar }))
  }

  const gesperrt = stand.letzterVersuch !== null
  const setPositionsKommentar = (key: K, kommentar: string) => {
    if (gesperrt) return
    setStand((vorher) => ({
      ...vorher,
      positionsKommentare: { ...vorher.positionsKommentare, [key]: kommentar },
    }))
  }

  return {
    steuerung: gesperrt
      ? { mengen: steuerung.mengen, reset, ...GESPERRT }
      : { ...steuerung, reset },
    stelleHer,
    zustand: bestimmeZustand(gesperrt, stand.laeuft),
    absenden,
    vorgangId: stand.vorgangId,
    kommentar: stand.kommentar,
    setKommentar,
    positionsKommentare: stand.positionsKommentare,
    setPositionsKommentar,
  }
}

const GESPERRT = {
  add: () => undefined,
  remove: () => undefined,
  setAll: () => undefined,
}

function bestimmeZustand(gesperrt: boolean, laeuft: boolean): VorgangsZustand {
  if (!gesperrt) return 'frei'
  return laeuft ? 'laeuft' : 'ungeklaert'
}

interface VorgangsStand<K extends string | number> {
  leer: boolean
  vorgangId: string
  // Inhalt eines Versuchs als JSON, bis sein Ausgang feststeht.
  letzterVersuch: string | null
  laeuft: boolean
  kommentar: string
  positionsKommentare: Partial<Record<K, string>>
}

// Den abgelegten Schlüssel braucht nur ein ungeklärter Versuch. Ohne Versuch trüge
// ein duplizierter Tab denselben, und eine der beiden Buchungen ginge verloren.
function anfangsStand<K extends string | number>(
  leer: boolean,
  abgelegt: AbgelegterVorgang | null,
): VorgangsStand<K> {
  const letzterVersuch = abgelegt?.letzterVersuch ?? null
  return {
    leer,
    vorgangId:
      abgelegt === null || letzterVersuch === null
        ? crypto.randomUUID()
        : abgelegt.vorgangId,
    letzterVersuch,
    laeuft: false,
    kommentar: abgelegt?.kommentar ?? '',
    // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- the keys are the ids of the stored selection
    positionsKommentare: (abgelegt?.positionsKommentare ?? {}) as Partial<
      Record<K, string>
    >,
  }
}

function lege<K extends string | number>(
  speicher: string | null,
  mengen: Partial<Record<string | number, number>>,
  stand: VorgangsStand<K>,
): void {
  schreibeVorgang(speicher, {
    mengen: ohneLuecken(mengen),
    vorgangId: stand.vorgangId,
    letzterVersuch: stand.letzterVersuch,
    kommentar: stand.kommentar,
    positionsKommentare: ohneLuecken<string>(stand.positionsKommentare),
  })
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
