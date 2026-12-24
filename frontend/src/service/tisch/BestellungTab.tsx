import { useIsMobile } from '@/hooks/use-mobile'
import type { Vorgang } from '@/hooks/use-vorgang'
import type { Produkt } from '@/lib/produktSchemas'

import { AuswahlSperre } from '../AuswahlSperre'
import {
  calculateAnzahl,
  calculateTotalPrice,
  toBestellungData,
} from '../drawerUtils'
import { mitPfand, pfandVerknuepfungen } from '../pfandKopplung'
import { ProduktListe, ProduktListeSkeleton } from '../ProduktListe'
import { ServiceSplitLayout } from '../ServiceSplitLayout'
import { BestellungAbschluss } from './BestellungAbschluss'
import { BestellungDrawer } from './BestellungDrawer'
import type { Tisch } from './Tisch'

interface BestellungTabProps {
  tisch: Tisch
  produkte: Produkt[]
  produkteLoading: boolean
  // Bestell-Korb (Variante-ID → Menge) samt bestellungId, von TischPage gehoben.
  vorgang: Vorgang<number>
  onErfolg: (nachricht: string) => void
}

export function BestellungTab({
  tisch,
  produkte,
  produkteLoading,
  vorgang,
  onErfolg,
}: BestellungTabProps) {
  const isMobile = useIsMobile()
  const { mengen, setAll, reset } = vorgang.steuerung
  const verknuepfungen = pfandVerknuepfungen(produkte)
  const { receiptItems, inputItems } = toBestellungData(
    produkte,
    mengen,
    vorgang.positionsKommentare,
  )
  const totalCents = calculateTotalPrice(receiptItems)

  if (produkteLoading) {
    return <ProduktListeSkeleton />
  }

  const bestellungAufgenommen = () => {
    reset()
    onErfolg('Bestellung wurde aufgenommen.')
  }

  const produktListe = (
    <AuswahlSperre gesperrt={vorgang.zustand !== 'frei'}>
      <ProduktListe
        produkte={produkte}
        variantMengen={mengen}
        onAdd={(id) => {
          setAll((vorher) => mitPfand(vorher, id, 'plus', verknuepfungen))
        }}
        onRemove={(id) => {
          setAll((vorher) => mitPfand(vorher, id, 'minus', verknuepfungen))
        }}
      />
    </AuswahlSperre>
  )

  // Ab lg feste Abschluss-Spalte: der Abschluss-Inhalt mountet genau einmal.
  if (!isMobile) {
    return (
      <ServiceSplitLayout
        auswahl={produktListe}
        abschluss={
          <BestellungAbschluss
            variant="spalte"
            tisch={tisch}
            receiptItems={receiptItems}
            positionen={inputItems}
            totalCents={totalCents}
            vorgang={vorgang}
            bestellungAufgenommen={bestellungAufgenommen}
          />
        }
      />
    )
  }

  return (
    <>
      <BestellungDrawer
        tisch={tisch}
        receiptItems={receiptItems}
        positionen={inputItems}
        totalCents={totalCents}
        anzahl={calculateAnzahl(inputItems)}
        vorgang={vorgang}
        bestellungAufgenommen={bestellungAufgenommen}
      />
      {produktListe}
    </>
  )
}
