import { useIsMobile } from '@/hooks/use-mobile'
import type { Vorgang } from '@/hooks/use-vorgang'
import type { Produkt } from '@/lib/produktSchemas'

import { AuswahlSperre } from '../AuswahlSperre'
import {
  calculateAnzahl,
  calculateGesamtPreis,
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
  const { belegPositionen, inputPositionen } = toBestellungData(
    produkte,
    mengen,
    vorgang.positionsKommentare,
  )
  const gesamtCents = calculateGesamtPreis(belegPositionen)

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
        varianteMengen={mengen}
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
            belegPositionen={belegPositionen}
            positionen={inputPositionen}
            gesamtCents={gesamtCents}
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
        belegPositionen={belegPositionen}
        positionen={inputPositionen}
        gesamtCents={gesamtCents}
        anzahl={calculateAnzahl(inputPositionen)}
        vorgang={vorgang}
        bestellungAufgenommen={bestellungAufgenommen}
      />
      {produktListe}
    </>
  )
}
