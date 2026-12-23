import { useState } from 'react'

import { Drawer, DrawerTrigger } from '@/components/ui/drawer'
import type { Vorgang } from '@/hooks/use-vorgang'
import type { Produkt } from '@/lib/produktSchemas'

import { DockActionButton } from '../DockActionButton'
import type { PfandVorgang } from '../pfand/pfandAuswahl'
import { DockActionSlot } from '../ServiceDock'
import { VersuchsHinweis } from '../VersuchsHinweis'
import type { Position } from './Bestellung'
import { RestbetragZeile } from './RestbetragZeile'
import type { Tisch } from './Tisch'
import { ZahlungAbschluss } from './ZahlungAbschluss'

interface ZahlungDrawerProps {
  pfandProdukte: Produkt[]
  pfandVorgang: PfandVorgang
  tisch: Tisch
  // Von ZahlungTab einmal abgeleitet, wie für die Spalte.
  positionenToPay: Position[]
  totalCents: number
  anzahl: number
  restNachZahlungCents: number
  vorgang: Vorgang<string>
  zahlungKassiert: () => void
  pfandAusgezahlt: () => void
  hinweis: string | null
}

// Handy-Container (unter lg): Dock-Aktionsbutton, Restbetrag-Zeile im Dock-Slot,
// Bottom-Sheet-Drawer. Ab lg trägt die Abschluss-Spalte (siehe ZahlungTab) beides.
export function ZahlungDrawer(props: ZahlungDrawerProps) {
  const [open, setOpen] = useState(false)
  const noPositionenSelected = props.positionenToPay.length === 0
  // Ohne Auswahl öffnet der Drawer nur für die Pfandrückgabe.
  const nurPfand = noPositionenSelected && props.pfandProdukte.length > 0
  // Ein ungeklärter Versuch öffnet immer: Seine Positionen können inzwischen fehlen.
  const gesperrt =
    noPositionenSelected &&
    !nurPfand &&
    props.vorgang.zustand === 'frei' &&
    props.pfandVorgang.zustand === 'frei'

  const onOpenChange = (isOpen: boolean) => {
    setOpen(gesperrt ? false : isOpen)
  }

  return (
    <Drawer open={open} onOpenChange={onOpenChange}>
      <DockActionSlot>
        <VersuchsHinweis text={props.hinweis} />
        <RestbetragZeile cents={props.restNachZahlungCents} />
      </DockActionSlot>
      <DrawerTrigger asChild>
        <DockActionButton
          label={nurPfand ? 'Pfand zurück' : 'Kassieren'}
          anzahl={props.anzahl}
          summeCents={props.totalCents}
          disabled={gesperrt}
        />
      </DrawerTrigger>
      <ZahlungAbschluss
        variant="sheet"
        pfandProdukte={props.pfandProdukte}
        pfandVorgang={props.pfandVorgang}
        tisch={props.tisch}
        positionenToPay={props.positionenToPay}
        totalCents={props.totalCents}
        restNachZahlungCents={props.restNachZahlungCents}
        vorgang={props.vorgang}
        hinweis={props.hinweis}
        zahlungKassiert={() => {
          setOpen(false)
          props.zahlungKassiert()
        }}
        pfandAusgezahlt={() => {
          setOpen(false)
          props.pfandAusgezahlt()
        }}
      />
    </Drawer>
  )
}
