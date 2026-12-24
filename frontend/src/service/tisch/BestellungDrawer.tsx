import { useState } from 'react'

import { Drawer, DrawerTrigger } from '@/components/ui/drawer'
import type { Vorgang } from '@/hooks/use-vorgang'

import type { BelegPosition } from '../BelegListe'
import { DockActionButton } from '../DockActionButton'
import type { KommentiertePositionInput } from '../schemas'
import { DockActionSlot } from '../ServiceDock'
import { VersuchsHinweis } from '../VersuchsHinweis'
import { versuchsHinweis } from '../versuchsSperre'
import { BestellungAbschluss } from './BestellungAbschluss'
import type { Tisch } from './Tisch'

interface BestellungDrawerProps {
  tisch: Tisch
  // Von BestellungTab einmal abgeleitet, wie für die Spalte.
  belegPositionen: BelegPosition[]
  positionen: KommentiertePositionInput[]
  gesamtCents: number
  anzahl: number
  vorgang: Vorgang<number>
  bestellungAufgenommen: () => void
}

// Handy-Container (unter lg); ab lg rendert Bestellung stattdessen die feste
// Abschluss-Spalte.
export function BestellungDrawer(props: BestellungDrawerProps) {
  const [open, setOpen] = useState(false)
  // Ein ungeklärter Versuch öffnet auch ohne Auswahl: Seine Artikel können inzwischen fehlen.
  const gesperrt =
    props.positionen.length === 0 && props.vorgang.zustand === 'frei'

  const onOpenChange = (isOpen: boolean) => {
    setOpen(gesperrt ? false : isOpen)
  }

  return (
    <Drawer open={open} onOpenChange={onOpenChange}>
      <DockActionSlot>
        <VersuchsHinweis text={versuchsHinweis(props.vorgang)} />
      </DockActionSlot>
      <DrawerTrigger asChild>
        <DockActionButton
          label="Bestellung überprüfen"
          anzahl={props.anzahl}
          summeCents={props.gesamtCents}
          disabled={gesperrt}
        />
      </DrawerTrigger>
      <BestellungAbschluss
        variant="sheet"
        tisch={props.tisch}
        belegPositionen={props.belegPositionen}
        positionen={props.positionen}
        gesamtCents={props.gesamtCents}
        vorgang={props.vorgang}
        bestellungAufgenommen={() => {
          setOpen(false)
          props.bestellungAufgenommen()
        }}
      />
    </Drawer>
  )
}
