import type { Vorgang, VorgangsZustand } from '@/hooks/use-vorgang'

type Zustandstraeger = Pick<Vorgang<never>, 'zustand'>

/** `null` = kein ungeklärter Versuch; mehrere Vorgänge gehören zu demselben Abschluss. */
export function versuchsHinweis(
  ...vorgaenge: Zustandstraeger[]
): string | null {
  return vorgaenge.some(({ zustand }) => zustand === 'ungeklaert')
    ? 'Letzter Versuch ohne Antwort. Erst nochmal tippen.'
    : null
}

/** Ein Versuch ohne klaren Ausgang bestimmt, was der Knopf wiederholt, auch wenn seine Artikel inzwischen fehlen. */
export function kassierSperre({
  leer,
  mitPfand,
  zustand,
  pfandZustand,
}: {
  leer: boolean
  mitPfand: boolean
  zustand: VorgangsZustand
  pfandZustand: VorgangsZustand
}) {
  const frei = zustand === 'frei' && pfandZustand === 'frei'
  const nurPfand = pfandZustand !== 'frei' || (leer && mitPfand && frei)
  return { gesperrt: !frei, nurPfand, nichtsZuTun: leer && frei && !nurPfand }
}

/** Welcher Dock-Knopf das Blatt öffnet: Ein ungeklärter Versuch bleibt immer erreichbar, auch wenn seine Artikel inzwischen fehlen. */
export function dockKnoepfe({
  leer,
  pfandAngebot,
  pfandCents,
  zustand,
  pfandZustand,
}: {
  leer: boolean
  pfandAngebot: boolean
  // Schon gewähltes Pfand; es bleibt auch neben einer Auswahl sichtbar.
  pfandCents: number
  zustand: VorgangsZustand
  pfandZustand: VorgangsZustand
}) {
  const kassieren = !leer || zustand !== 'frei'
  return {
    kassieren,
    pfandZurueck:
      zustand === 'frei' &&
      (pfandCents > 0 || (leer && (pfandAngebot || pfandZustand !== 'frei'))),
  }
}
