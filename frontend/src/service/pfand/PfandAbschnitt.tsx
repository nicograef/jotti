import { useState } from 'react'

import type { MengenSteuerung } from '@/hooks/use-mengen'
import type { Produkt } from '@/lib/produktSchemas'
import { formatEuro } from '@/lib/utils'

import { AufklappZeile } from '../AufklappZeile'
import { ProductList } from '../ProductList'

interface PfandAbschnittProps {
  pfandProdukte: Produkt[]
  steuerung: MengenSteuerung<number>
  summeCents: number
  disabled: boolean
  immerOffen: boolean
}

// Das deaktivierte fieldset sperrt alle Stepper-Buttons der Liste auf einmal.
export function PfandAbschnitt(props: PfandAbschnittProps) {
  const [geoeffnet, setGeoeffnet] = useState(false)

  if (!props.immerOffen && !geoeffnet && props.summeCents === 0) {
    return (
      <div className="px-4 pt-3">
        <AufklappZeile
          label="Pfand zurücknehmen"
          onOeffnen={() => {
            setGeoeffnet(true)
          }}
        />
      </div>
    )
  }

  return (
    <section aria-labelledby="pfand-zuruecknehmen" className="px-4 pt-3">
      <div className="flex items-baseline justify-between gap-3">
        <h3 id="pfand-zuruecknehmen" className="text-sm font-semibold">
          Pfand zurücknehmen
        </h3>
        {props.summeCents > 0 && (
          <span className="text-sm font-semibold tabular-nums">
            {formatEuro(-props.summeCents)}
          </span>
        )}
      </div>
      <fieldset disabled={props.disabled} className="mt-1 disabled:opacity-50">
        <ProductList
          products={props.pfandProdukte}
          variantMengen={props.steuerung.mengen}
          onAdd={props.steuerung.add}
          onRemove={(id) => {
            // Auch ein mit Auswahl wiederhergestellter Abschnitt bleibt nach dem letzten Minus offen.
            setGeoeffnet(true)
            props.steuerung.remove(id)
          }}
          ohneProduktnamen={props.pfandProdukte.length === 1}
        />
      </fieldset>
    </section>
  )
}
