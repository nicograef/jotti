import type { Produkt } from '@/lib/produktSchemas'
import { formatPositionName } from '@/lib/utils'

import type { BelegPosition } from './BelegListe'
import type { AuswahlPosition } from './PositionAuswahlListe'
import type { KommentiertePositionInput, PositionRef } from './schemas'

// Minimale Positionsform, die toAuswahlPositionen benötigt (Position und
// GebuchtePosition erfüllen sie beide).
export interface AuswaehlbarePosition {
  positionId: string
  produktName: string
  varianteName: string
  einzelpreisCents: number
  menge: number
}

// Die vorhandene Menge wird zur auswählbaren Obergrenze (maxMenge).
export function toAuswahlPositionen(
  positionen: AuswaehlbarePosition[],
): AuswahlPosition[] {
  return positionen.map((position) => ({
    id: position.positionId,
    name: formatPositionName(position.produktName, position.varianteName),
    einzelpreisCents: position.einzelpreisCents,
    maxMenge: position.menge,
  }))
}

export function selectPositionen<
  T extends { positionId: string; menge: number },
>(positionen: T[], ausgewaehlteMengen: Record<string, number>): T[] {
  return positionen
    .map((position) => ({
      ...position,
      menge: ausgewaehlteMengen[position.positionId] ?? 0,
    }))
    .filter((position) => position.menge > 0)
}

// Volle Menge je Position, etwa als Obergrenze oder als „alle auswählen".
export function toMengen(
  positionen: { positionId: string; menge: number }[],
): Record<string, number> {
  return Object.fromEntries(positionen.map((p) => [p.positionId, p.menge]))
}

export function calculateAnzahl(positionen: { menge: number }[]): number {
  return positionen.reduce((anzahl, position) => anzahl + position.menge, 0)
}

export function calculateGesamtPreis(
  positionen: { einzelpreisCents: number; menge: number }[],
): number {
  return positionen.reduce(
    (summe, position) => summe + position.einzelpreisCents * position.menge,
    0,
  )
}

/**
 * Effective target: `zielbetragCents` when entered (> 0), else `gesamtCents`.
 * Both values are `null` (caller hides them) unless `erhaltenCents > 0` and
 * `gesamtCents <= effektiverZielbetrag <= erhaltenCents`; Trinkgeld stays
 * `null` without a Zielbetrag.
 */
export function calculateZahlungsbetraege(
  gesamtCents: number,
  erhaltenCents: number,
  zielbetragCents: number,
): { rueckgeldCents: number | null; trinkgeldCents: number | null } {
  const hasZielbetrag = zielbetragCents > 0
  const effektiverZielbetrag = hasZielbetrag ? zielbetragCents : gesamtCents

  const gueltig =
    erhaltenCents > 0 &&
    gesamtCents <= effektiverZielbetrag &&
    effektiverZielbetrag <= erhaltenCents

  if (!gueltig) {
    return { rueckgeldCents: null, trinkgeldCents: null }
  }

  return {
    rueckgeldCents: erhaltenCents - effektiverZielbetrag,
    trinkgeldCents: hasZielbetrag ? effektiverZielbetrag - gesamtCents : null,
  }
}

/**
 * Two round-up suggestions above `gesamtCents`: the next whole Euro and the
 * next 5 Euro; when both coincide the 5-Euro one advances so the chips differ.
 * Examples: 1230 → [1300, 1500]; 1300 → [1400, 1500]; 450 → [500, 1000].
 */
export function aufrundenVorschlaege(gesamtCents: number): [number, number] {
  const einEuro = Math.floor(gesamtCents / 100) * 100 + 100
  let fuenfEuro = Math.floor(gesamtCents / 500) * 500 + 500
  if (fuenfEuro === einEuro) fuenfEuro += 500
  return [einEuro, fuenfEuro]
}

/**
 * Up to three round amounts strictly above `betragCents`: the next multiples of 10, 20, 50 and 100 Euro,
 * smallest first. Examples: 800 → [1000, 2000, 5000]; 5350 → [6000, 10000].
 */
export function scheinVorschlaege(betragCents: number): number[] {
  const runde = [1000, 2000, 5000, 10000].map(
    (schein) => (Math.floor(betragCents / schein) + 1) * schein,
  )
  return [...new Set(runde)].sort((a, b) => a - b).slice(0, 3)
}

// Ein Positionskommentar landet getrimmt an Eingabe- und Belegzeile seiner
// Variante; ein leerer fehlt, damit der Request dem ohne Kommentar gleicht.
export function toBestellungData(
  produkte: Produkt[],
  ausgewaehlteMengen: Record<number, number>,
  positionsKommentare: Partial<Record<number, string>> = {},
): {
  belegPositionen: BelegPosition[]
  inputPositionen: KommentiertePositionInput[]
} {
  const positionen = produkte.flatMap((p) =>
    p.varianten.flatMap((v) => {
      const menge = ausgewaehlteMengen[v.id] ?? 0
      if (menge <= 0) return []
      const kommentar = positionsKommentare[v.id]?.trim() ?? ''
      return [
        {
          produktId: p.id,
          varianteId: v.id,
          name: formatPositionName(p.name, v.name),
          einzelpreisCents: v.preisCents,
          menge,
          ...(kommentar === '' ? {} : { kommentar }),
        },
      ]
    }),
  )

  return {
    belegPositionen: positionen.map((i) => ({
      id: String(i.varianteId),
      name: i.name,
      einzelpreisCents: i.einzelpreisCents,
      menge: i.menge,
      ...(i.kommentar === undefined ? {} : { kommentar: i.kommentar }),
    })),
    inputPositionen: positionen.map((i) => ({
      produktId: i.produktId,
      varianteId: i.varianteId,
      menge: i.menge,
      ...(i.kommentar === undefined ? {} : { kommentar: i.kommentar }),
    })),
  }
}

export function toBelegPositionen(
  positionen: {
    positionId: string
    produktName: string
    varianteName: string
    einzelpreisCents: number
    menge: number
    kommentar?: string
  }[],
): BelegPosition[] {
  return positionen.map((p) => ({
    id: p.positionId,
    name: formatPositionName(p.produktName, p.varianteName),
    einzelpreisCents: p.einzelpreisCents,
    menge: p.menge,
    ...(p.kommentar ? { kommentar: p.kommentar } : {}),
  }))
}

export function toPositionRefs(
  positionen: { positionId: string; menge: number }[],
): PositionRef[] {
  return positionen.map((p) => ({
    positionId: p.positionId,
    menge: p.menge,
  }))
}
