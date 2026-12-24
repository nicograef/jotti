import { useState } from 'react'

import { Drawer, DrawerTrigger } from '@/components/ui/drawer'
import type { Vorgang } from '@/hooks/use-vorgang'
import type { Produkt } from '@/lib/produktSchemas'

import type { BelegPosition } from '../BelegListe'
import { DockActionButton } from '../DockActionButton'
import { pfandAuswahl, type PfandVorgang } from '../pfand/pfandAuswahl'
import { PfandZurueckKnopf } from '../PfandZurueckKnopf'
import type { KommentiertePositionInput } from '../schemas'
import { DockActionSlot } from '../ServiceDock'
import { VersuchsHinweis } from '../VersuchsHinweis'
import { dockKnoepfe, versuchsHinweis } from '../versuchsSperre'
import { DirektverkaufAbschluss } from './DirektverkaufAbschluss'

interface DirektverkaufDrawerProps {
  pfandProdukte: Produkt[]
  pfandVorgang: PfandVorgang
  belegPositionen: BelegPosition[]
  positionen: KommentiertePositionInput[]
  anzahl: number
  gesamtCents: number
  vorgang: Vorgang<number>
  verkaufAbgeschlossen: () => void
  verkaufVerworfen: () => void
  pfandAusgezahlt: () => void
}

// Handy-Container (unter lg); ab lg rendert Direktverkauf stattdessen die feste
// Abschluss-Spalte.
export function DirektverkaufDrawer(props: DirektverkaufDrawerProps) {
  const [open, setOpen] = useState(false)
  const noPositionenSelected = props.positionen.length === 0
  const pfandCents = pfandAuswahl(
    props.pfandProdukte,
    props.pfandVorgang,
  ).summeCents
  const knoepfe = dockKnoepfe({
    leer: noPositionenSelected,
    pfandAngebot: props.pfandProdukte.length > 0,
    pfandCents,
    zustand: props.vorgang.zustand,
    pfandZustand: props.pfandVorgang.zustand,
  })

  return (
    <Drawer open={open} onOpenChange={setOpen}>
      <DockActionSlot>
        <VersuchsHinweis
          text={versuchsHinweis(props.vorgang, props.pfandVorgang)}
        />
        {knoepfe.pfandZurueck && (
          <PfandZurueckKnopf
            pfandCents={pfandCents}
            onOeffnen={() => {
              setOpen(true)
            }}
          />
        )}
      </DockActionSlot>
      <DrawerTrigger asChild>
        <DockActionButton
          label="Kassieren"
          anzahl={knoepfe.kassieren ? props.anzahl : undefined}
          summeCents={knoepfe.kassieren ? props.gesamtCents : undefined}
          disabled={!knoepfe.kassieren}
        />
      </DrawerTrigger>
      <DirektverkaufAbschluss
        variant="sheet"
        pfandProdukte={props.pfandProdukte}
        pfandVorgang={props.pfandVorgang}
        belegPositionen={props.belegPositionen}
        positionen={props.positionen}
        gesamtCents={props.gesamtCents}
        vorgang={props.vorgang}
        verkaufAbgeschlossen={() => {
          setOpen(false)
          props.verkaufAbgeschlossen()
        }}
        verkaufVerworfen={() => {
          setOpen(false)
          props.verkaufVerworfen()
        }}
        pfandAusgezahlt={() => {
          setOpen(false)
          props.pfandAusgezahlt()
        }}
      />
    </Drawer>
  )
}
