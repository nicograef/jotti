import { formatCents, formatEuro, parseCents } from '@/lib/utils'

import { scheinVorschlaege } from '../drawerUtils'
import { Chip } from './Chip'

interface ScheinChipsProps {
  // Was der Gast zahlt: der zu kassierende Betrag, mit Trinkgeld der Zielbetrag.
  zahlbetragCents: number
  erhaltenEuro: string
  onErhaltenEuroChange: (euro: string) => void
}

export function ScheinChips(props: ScheinChipsProps) {
  const erhaltenCents = parseCents(props.erhaltenEuro)
  const setzeErhalten = (cents: number) => {
    props.onErhaltenEuroChange(formatCents(cents))
  }

  return (
    <div
      role="group"
      aria-label="Schein vom Gast"
      className="grid grid-cols-2 grid-rows-[repeat(2,minmax(2.75rem,auto))] gap-2"
    >
      <Chip
        className="px-1"
        aktiv={erhaltenCents === props.zahlbetragCents}
        onClick={() => {
          setzeErhalten(props.zahlbetragCents)
        }}
      >
        Passend
      </Chip>
      {scheinVorschlaege(props.zahlbetragCents).map((cents) => (
        <Chip
          key={cents}
          className="px-1"
          aktiv={erhaltenCents === cents}
          onClick={() => {
            setzeErhalten(cents)
          }}
        >
          {formatEuro(cents).replace(',00', '')} ·{' '}
          {`${formatEuro(cents - props.zahlbetragCents)}\u00A0zurück`}
        </Chip>
      ))}
    </div>
  )
}
