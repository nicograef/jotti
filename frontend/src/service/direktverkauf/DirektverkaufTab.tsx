import { useIsMobile } from '@/hooks/use-mobile'
import type { Vorgang } from '@/hooks/use-vorgang'
import type { Produkt } from '@/lib/produktSchemas'

import { AuswahlSperre } from '../AuswahlSperre'
import {
  calculateAnzahl,
  calculateGesamtPreis,
  toBestellungData,
} from '../drawerUtils'
import type { PfandVorgang } from '../pfand/pfandAuswahl'
import { mitPfand, pfandVerknuepfungen } from '../pfandKopplung'
import { ProduktListe, ProduktListeSkeleton } from '../ProduktListe'
import { ServiceSplitLayout } from '../ServiceSplitLayout'
import { DirektverkaufAbschluss } from './DirektverkaufAbschluss'
import { DirektverkaufDrawer } from './DirektverkaufDrawer'

interface DirektverkaufTabProps {
  produkte: Produkt[]
  pfandProdukte: Produkt[]
  // Von DirektverkaufPage gehoben, damit Korb, verkaufId, Pfand und rueckgabeId einen Blick in die Historie überstehen.
  vorgang: Vorgang<number>
  pfandVorgang: PfandVorgang
  produkteLoading: boolean
  onErfolg: (nachricht: string) => void
}

export function DirektverkaufTab({
  produkte,
  pfandProdukte,
  vorgang,
  pfandVorgang,
  produkteLoading,
  onErfolg,
}: DirektverkaufTabProps) {
  const isMobile = useIsMobile()
  const { mengen, setAll, reset } = vorgang.steuerung
  const verknuepfungen = pfandVerknuepfungen(produkte)

  const { belegPositionen, inputPositionen } = toBestellungData(
    produkte,
    mengen,
    vorgang.positionsKommentare,
  )
  const gesamtCents = calculateGesamtPreis(belegPositionen)
  const anzahl = calculateAnzahl(inputPositionen)

  if (produkteLoading) {
    return <ProduktListeSkeleton />
  }

  const verkaufAbgeschlossen = () => {
    reset()
    onErfolg('Verkauf abgeschlossen.')
  }

  const pfandAusgezahlt = () => {
    onErfolg('Pfand ausgezahlt.')
  }

  const produktListe = (
    <AuswahlSperre
      gesperrt={vorgang.zustand !== 'frei' || pfandVorgang.zustand !== 'frei'}
    >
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
          <DirektverkaufAbschluss
            variant="spalte"
            pfandProdukte={pfandProdukte}
            pfandVorgang={pfandVorgang}
            belegPositionen={belegPositionen}
            positionen={inputPositionen}
            gesamtCents={gesamtCents}
            vorgang={vorgang}
            verkaufAbgeschlossen={verkaufAbgeschlossen}
            verkaufVerworfen={reset}
            pfandAusgezahlt={pfandAusgezahlt}
          />
        }
      />
    )
  }

  return (
    <>
      <DirektverkaufDrawer
        pfandProdukte={pfandProdukte}
        pfandVorgang={pfandVorgang}
        belegPositionen={belegPositionen}
        positionen={inputPositionen}
        anzahl={anzahl}
        gesamtCents={gesamtCents}
        vorgang={vorgang}
        verkaufAbgeschlossen={verkaufAbgeschlossen}
        verkaufVerworfen={reset}
        pfandAusgezahlt={pfandAusgezahlt}
      />
      {produktListe}
    </>
  )
}
