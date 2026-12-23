import { useState } from 'react'

import { EuroInput } from '@/components/common/EuroInput'
import { Label } from '@/components/ui/label'
import { formatEuro, parseCents } from '@/lib/utils'

import { AufklappZeile } from '../AufklappZeile'
import { calculateZahlungsbetraege } from '../drawerUtils'
import { AufrundenChips } from './AufrundenChips'
import { ScheinChips } from './ScheinChips'

interface BarzahlungFelderProps {
  gesamtCents: number
  erhaltenEuro: string
  onErhaltenEuroChange: (wert: string) => void
  zielbetragEuro: string
  onZielbetragEuroChange: (wert: string) => void
  andererAktiv: boolean
  onAndererAktivChange: (aktiv: boolean) => void
}

// Geteilt von Tisch-Kassieren und Direktverkauf; der Zustand liegt beim
// jeweiligen Abschluss.
export function BarzahlungFelder({
  gesamtCents,
  erhaltenEuro,
  onErhaltenEuroChange,
  zielbetragEuro,
  onZielbetragEuroChange,
  andererAktiv,
  onAndererAktivChange,
}: BarzahlungFelderProps) {
  const [trinkgeldGeoeffnet, setTrinkgeldGeoeffnet] = useState(false)
  // Die Eingaben überstehen ein geschlossenes Blatt; ein gewähltes Trinkgeld bleibt danach sichtbar.
  const trinkgeldOffen =
    trinkgeldGeoeffnet || andererAktiv || zielbetragEuro !== ''
  const zielbetragCents = parseCents(zielbetragEuro)
  const { rueckgeldCents, trinkgeldCents } = calculateZahlungsbetraege(
    gesamtCents,
    parseCents(erhaltenEuro),
    zielbetragCents,
  )

  return (
    <div className="flex flex-col gap-3 px-4 pt-1">
      <ScheinChips
        zahlbetragCents={Math.max(gesamtCents, zielbetragCents)}
        erhaltenEuro={erhaltenEuro}
        onErhaltenEuroChange={onErhaltenEuroChange}
      />
      <div className="flex items-center justify-between gap-3">
        <Label htmlFor="erhalten">Erhalten</Label>
        <EuroInput
          id="erhalten"
          value={erhaltenEuro}
          onValueChange={onErhaltenEuroChange}
          className="w-28"
        />
      </div>
      {rueckgeldCents !== null && (
        <div className="flex items-baseline justify-between">
          <div className="text-[15px] font-semibold">Rückgeld</div>
          <div className="text-xl font-bold tabular-nums">
            {formatEuro(rueckgeldCents)}
          </div>
        </div>
      )}
      {trinkgeldOffen ? (
        <section aria-labelledby="trinkgeld" className="flex flex-col gap-2">
          <div className="flex items-baseline justify-between text-sm font-semibold">
            <h3 id="trinkgeld">Trinkgeld</h3>
            {trinkgeldCents !== null && (
              <div className="tabular-nums">{formatEuro(trinkgeldCents)}</div>
            )}
          </div>
          <AufrundenChips
            gesamtCents={gesamtCents}
            zielbetragEuro={zielbetragEuro}
            onZielbetragEuroChange={onZielbetragEuroChange}
            andererAktiv={andererAktiv}
            onAndererAktivChange={onAndererAktivChange}
          />
          {trinkgeldCents !== null && (
            <p className="text-xs text-muted-foreground">
              Trinkgeld wird nicht als Kasseneinnahme gebucht und gehört nicht
              in die Kassenlade.
            </p>
          )}
        </section>
      ) : (
        <AufklappZeile
          label="Trinkgeld"
          onOeffnen={() => {
            setTrinkgeldGeoeffnet(true)
          }}
        />
      )}
    </div>
  )
}
