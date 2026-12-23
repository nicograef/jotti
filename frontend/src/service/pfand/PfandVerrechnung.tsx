import { formatEuro } from '@/lib/utils'

interface PfandVerrechnungProps {
  kaufsummeCents: number
  pfandCents: number
}

// Erklärt den großen Betrag oben im Blatt, der das Pfand schon abzieht.
export function PfandVerrechnung(props: PfandVerrechnungProps) {
  return (
    <dl
      aria-label="Verrechnung"
      className="flex flex-col gap-1 px-4 pt-3 text-sm tabular-nums"
    >
      <div className="flex items-baseline justify-between gap-3">
        <dt>Kaufsumme</dt>
        <dd>{formatEuro(props.kaufsummeCents)}</dd>
      </div>
      <div className="flex items-baseline justify-between gap-3">
        <dt>Pfand zurück</dt>
        <dd>{formatEuro(-props.pfandCents)}</dd>
      </div>
    </dl>
  )
}
