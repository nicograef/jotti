import type { ReactNode } from 'react'

import {
  DrawerDescription,
  DrawerHeader,
  DrawerTitle,
} from '@/components/ui/drawer'
import { formatRelativeTime } from '@/lib/utils'

import type { Bestellung } from './Bestellung'
import type { Umbuchung } from './Umbuchung'

// Der `kommentar` eines Umbuchungs-Zugangs ist der Autotext „Umbuchung von Tisch X".
function quelleTitel(quelle: Bestellung | Umbuchung): string {
  return quelle.art === 'bestellung' ? 'Bestellung' : quelle.kommentar
}

function quelleZeitpunkt(quelle: Bestellung | Umbuchung): string {
  return quelle.art === 'bestellung' ? quelle.aufgenommenAm : quelle.umgebuchtAm
}

export function QuelleDrawerHeader({
  quelle,
  children,
}: {
  quelle: Bestellung | Umbuchung
  children: ReactNode
}) {
  return (
    <DrawerHeader className="mx-auto w-full max-w-sm flach:py-2">
      <DrawerTitle>
        {quelleTitel(quelle)} · {formatRelativeTime(quelleZeitpunkt(quelle))} ·{' '}
        {quelle.userName}
      </DrawerTitle>
      <DrawerDescription className="flach:sr-only">
        {children}
      </DrawerDescription>
    </DrawerHeader>
  )
}
