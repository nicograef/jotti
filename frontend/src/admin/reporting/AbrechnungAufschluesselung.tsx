import { formatEuro } from '@/lib/utils'

export function AbrechnungAufschluesselung({
  kassiertCents,
  ruecknahmenCents,
  pfandCents,
}: {
  kassiertCents: number
  ruecknahmenCents: number
  pfandCents: number
}) {
  return (
    <span className="text-xs text-muted-foreground">
      Kassiert {formatEuro(kassiertCents)} · Rücknahmen{' '}
      {formatEuro(ruecknahmenCents)}
      {pfandCents !== 0 && ` · Pfand ${formatEuro(pfandCents)}`}
    </span>
  )
}
