import { useState } from 'react'

import type { MengenSteuerung } from '@/hooks/use-mengen'
import type { Produkt } from '@/lib/produktSchemas'
import { formatEuro } from '@/lib/utils'

import { AufklappZeile } from '../AufklappZeile'
import { ProduktListe } from '../ProduktListe'
import { PfandVerrechnung } from './PfandVerrechnung'

interface PfandAbschnittProps {
  pfandProdukte: Produkt[]
  steuerung: MengenSteuerung<number>
  summeCents: number
  // `null` ohne Kauf: Dann ist das Pfand allein der Vorgang und der Abschnitt immer offen.
  kaufsummeCents: number | null
  disabled: boolean
}

// Das deaktivierte fieldset sperrt alle Stepper-Buttons der Liste auf einmal.
export function PfandAbschnitt(props: PfandAbschnittProps) {
  const [geoeffnet, setGeoeffnet] = useState(false)
  const offen =
    props.kaufsummeCents === null || geoeffnet || props.summeCents > 0

  return (
    <section
      aria-labelledby={offen ? 'pfand-zuruecknehmen' : undefined}
      className="px-4 pt-3"
    >
      <AufklappZeile
        id="pfand-zuruecknehmen"
        label="Pfand zurücknehmen"
        offen={offen}
        onOeffnen={() => {
          setGeoeffnet(true)
        }}
        wert={props.summeCents > 0 && formatEuro(-props.summeCents)}
      />
      {offen && (
        <fieldset disabled={props.disabled} className="disabled:opacity-50">
          <ProduktListe
            produkte={props.pfandProdukte}
            varianteMengen={props.steuerung.mengen}
            onAdd={props.steuerung.add}
            onRemove={(id) => {
              // Auch ein mit Auswahl wiederhergestellter Abschnitt bleibt nach dem letzten Minus offen.
              setGeoeffnet(true)
              props.steuerung.remove(id)
            }}
            ohneProduktnamen={props.pfandProdukte.length === 1}
          />
        </fieldset>
      )}
      {/* Steht auch bei 0: Fiele sie mit dem letzten Minus weg, rutschte ein bis unten gescrollter Inhalt. */}
      {offen && props.kaufsummeCents !== null && (
        <PfandVerrechnung
          kaufsummeCents={props.kaufsummeCents}
          pfandCents={props.summeCents}
        />
      )}
    </section>
  )
}
