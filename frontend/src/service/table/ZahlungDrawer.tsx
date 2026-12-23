import { useEffect, useEffectEvent, useState } from 'react'

import { Drawer, DrawerTrigger } from '@/components/ui/drawer'
import type { Vorgang } from '@/hooks/use-vorgang'
import type { Produkt } from '@/lib/produktSchemas'

import { DockActionButton } from '../DockActionButton'
import { calculateTotalPrice, toMengen } from '../drawerUtils'
import { pfandAuswahl, type PfandVorgang } from '../pfand/pfandAuswahl'
import { PfandZurueckKnopf } from '../PfandZurueckKnopf'
import { DockActionSlot } from '../ServiceDock'
import { VersuchsHinweis } from '../VersuchsHinweis'
import { dockKnoepfe } from '../versuchsSperre'
import type { Position } from './Bestellung'
import { RestbetragZeile } from './RestbetragZeile'
import type { Tisch } from './Tisch'
import { ZahlungAbschluss } from './ZahlungAbschluss'

interface ZahlungDrawerProps {
  pfandProdukte: Produkt[]
  pfandVorgang: PfandVorgang
  tisch: Tisch
  // Alle offenen Positionen; ohne Auswahl kassiert der große Knopf genau diese.
  positionen: Position[]
  // Der Stand kann eine Buchung noch nicht enthalten; „Alles kassieren" wartet.
  ueberholt: boolean
  // Von ZahlungTab einmal abgeleitet, wie für die Spalte.
  positionenToPay: Position[]
  totalCents: number
  anzahl: number
  restNachZahlungCents: number
  vorgang: Vorgang<string>
  zahlungKassiert: () => void
  onAbgewiesen: () => void
  pfandAusgezahlt: () => void
  hinweis: string | null
}

// Handy-Container (unter lg): Dock-Aktionsbutton, Restbetrag-Zeile im Dock-Slot,
// Bottom-Sheet-Drawer. Ab lg trägt die Abschluss-Spalte (siehe ZahlungTab) beides.
export function ZahlungDrawer(props: ZahlungDrawerProps) {
  const [open, setOpen] = useState(false)
  const noPositionenSelected = props.positionenToPay.length === 0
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
  const allesKassieren = !knoepfe.kassieren && props.positionen.length > 0

  // „Alles kassieren" ist eine Handlung samt Blatt: Solange kein Versuch offen ist, macht
  // Schließen sie rückgängig. Gemerkt ist das Pfand davor; `null` heißt von Hand gewählt.
  const [pfandVorAllem, setPfandVorAllem] = useState<Record<
    number,
    number
  > | null>(null)
  const frei =
    props.vorgang.zustand === 'frei' && props.pfandVorgang.zustand === 'frei'
  const nimmAllesZurueck = () => {
    if (pfandVorAllem === null || !frei) return
    props.vorgang.steuerung.reset()
    if (Object.values(pfandVorAllem).some((menge) => menge > 0)) {
      props.pfandVorgang.steuerung.setAll(pfandVorAllem)
    } else {
      props.pfandVorgang.steuerung.reset()
    }
    setPfandVorAllem(null)
  }

  // Die Zurück-Taste hängt die Seite mit offenem Blatt aus, ohne es zu schließen.
  const beimAushaengen = useEffectEvent(nimmAllesZurueck)
  useEffect(
    () => () => {
      beimAushaengen()
    },
    [],
  )

  const onOpenChange = (isOpen: boolean) => {
    if (!isOpen) {
      nimmAllesZurueck()
    } else if (allesKassieren) {
      setPfandVorAllem(props.pfandVorgang.steuerung.mengen)
      props.vorgang.steuerung.setAll(toMengen(props.positionen))
    } else if (frei) {
      setPfandVorAllem(null)
    }
    setOpen(isOpen)
  }

  return (
    <Drawer open={open} onOpenChange={onOpenChange}>
      <DockActionSlot>
        <VersuchsHinweis text={props.hinweis} />
        {!noPositionenSelected && (
          <RestbetragZeile cents={props.restNachZahlungCents} />
        )}
        {knoepfe.pfandZurueck && (
          <PfandZurueckKnopf
            pfandCents={pfandCents}
            onOeffnen={() => {
              setOpen(true)
            }}
          />
        )}
      </DockActionSlot>
      {(knoepfe.kassieren || allesKassieren) && (
        <DrawerTrigger asChild>
          <DockActionButton
            label={allesKassieren ? 'Alles kassieren' : 'Kassieren'}
            anzahl={allesKassieren ? undefined : props.anzahl}
            summeCents={
              !allesKassieren
                ? props.totalCents
                : props.ueberholt
                  ? undefined
                  : calculateTotalPrice(props.positionen)
            }
            // Ein ungeklärtes Pfand geht vor; „Pfand zurück" führt zu ihm.
            disabled={
              allesKassieren &&
              (props.ueberholt || props.pfandVorgang.zustand !== 'frei')
            }
          />
        </DrawerTrigger>
      )}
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
          setPfandVorAllem(null)
          setOpen(false)
          props.zahlungKassiert()
        }}
        onAbgewiesen={props.onAbgewiesen}
        pfandAusgezahlt={() => {
          setOpen(false)
          props.pfandAusgezahlt()
        }}
      />
    </Drawer>
  )
}
