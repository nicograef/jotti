import type { MengenSteuerung } from '@/hooks/use-mengen'
import type { Vorgang } from '@/hooks/use-vorgang'
import type { Produkt } from '@/lib/produktSchemas'

import { calculateGesamtPreis, toBestellungData } from '../drawerUtils'
import type { PositionInput } from '../schemas'

// Die vorgangId ist die rueckgabeId.
export type PfandVorgang = Vorgang<number>

export interface PfandAuswahl {
  steuerung: MengenSteuerung<number>
  rueckgabeId: string
  positionen: PositionInput[]
  summeCents: number
}

export function pfandAuswahl(
  pfandProdukte: Produkt[],
  vorgang: PfandVorgang,
): PfandAuswahl {
  const { belegPositionen, inputPositionen } = toBestellungData(
    pfandProdukte,
    vorgang.steuerung.mengen,
  )
  return {
    steuerung: vorgang.steuerung,
    rueckgabeId: vorgang.vorgangId,
    positionen: inputPositionen,
    summeCents: calculateGesamtPreis(belegPositionen),
  }
}
