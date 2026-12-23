import { EuroInput } from '@/components/common/EuroInput'
import { Label } from '@/components/ui/label'
import { formatCents, formatEuro, parseCents } from '@/lib/utils'

import { aufrundenVorschlaege } from '../drawerUtils'
import { Chip } from './Chip'

interface AufrundenChipsProps {
  gesamtCents: number
  // Aktueller Zielbetrag als Euro-String ('' = kein Trinkgeld, „genau").
  zielbetragEuro: string
  onZielbetragEuroChange: (euro: string) => void
  andererAktiv: boolean
  onAndererAktivChange: (aktiv: boolean) => void
}

// Der Zielbetrag-State liegt beim Aufrufer, damit dessen warLeer-Reset ihn
// miträumt.
export function AufrundenChips(props: AufrundenChipsProps) {
  const zielCents = parseCents(props.zielbetragEuro)
  const [ersterVorschlag, zweiterVorschlag] = aufrundenVorschlaege(
    props.gesamtCents,
  )

  const genauAktiv = !props.andererAktiv && zielCents === 0

  const waehleGenau = () => {
    props.onAndererAktivChange(false)
    props.onZielbetragEuroChange('')
  }

  const waehleVorschlag = (cents: number) => {
    props.onAndererAktivChange(false)
    if (!props.andererAktiv && zielCents === cents) {
      props.onZielbetragEuroChange('')
    } else {
      props.onZielbetragEuroChange(formatCents(cents))
    }
  }

  return (
    <div className="flex flex-col gap-2">
      <div role="group" aria-label="Aufrunden fürs Trinkgeld">
        <div className="grid grid-cols-2 gap-2">
          <Chip aktiv={genauAktiv} onClick={waehleGenau}>
            {formatEuro(props.gesamtCents)} genau
          </Chip>
          {[ersterVorschlag, zweiterVorschlag].map((cents) => (
            <Chip
              key={cents}
              aktiv={!props.andererAktiv && zielCents === cents}
              onClick={() => {
                waehleVorschlag(cents)
              }}
            >
              {formatEuro(cents)}
            </Chip>
          ))}
          <Chip
            aktiv={props.andererAktiv}
            onClick={() => {
              props.onAndererAktivChange(true)
            }}
          >
            Anderer …
          </Chip>
        </div>
      </div>
      {props.andererAktiv && (
        <div className="flex items-center justify-between gap-3">
          <Label htmlFor="zielbetrag">Zahlbetrag inkl. Trinkgeld</Label>
          <EuroInput
            id="zielbetrag"
            value={props.zielbetragEuro}
            onValueChange={props.onZielbetragEuroChange}
            className="h-11 w-28"
          />
        </div>
      )}
    </div>
  )
}
