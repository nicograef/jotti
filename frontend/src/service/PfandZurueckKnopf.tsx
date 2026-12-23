import { Button } from '@/components/ui/button'
import { formatEuro } from '@/lib/utils'

/** Zweitknopf im Dock. Ein im Blatt stehen gelassenes Pfand nennt er: Der nächste Gast bekäme es sonst unbemerkt abgezogen. */
export function PfandZurueckKnopf({
  pfandCents,
  onOeffnen,
}: {
  pfandCents: number
  onOeffnen: () => void
}) {
  return (
    <Button
      variant="outline"
      size="touch"
      aria-haspopup="dialog"
      className="w-full"
      onClick={onOeffnen}
    >
      {pfandCents > 0
        ? `Pfand zurück · ${formatEuro(pfandCents)}`
        : 'Pfand zurück'}
    </Button>
  )
}
