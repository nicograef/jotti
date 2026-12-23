import {
  DrawerDescription,
  DrawerHeader,
  DrawerTitle,
} from '@/components/ui/drawer'

import type { GebuchtePosition, PositionRef } from './schemas'
import { StornoDrawer } from './StornoDrawer'

interface VorgangStornoDrawerProps {
  // Der Titel lautet „<bezeichnung> stornieren“.
  bezeichnung: string
  offenePositionen: GebuchtePosition[]
  stornieren: (positionen: PositionRef[], kommentar: string) => Promise<void>
  onClose: () => void
  onStorniert: () => void
}

export function VorgangStornoDrawer({
  bezeichnung,
  offenePositionen,
  ...rest
}: VorgangStornoDrawerProps) {
  return (
    <StornoDrawer
      {...rest}
      positionen={offenePositionen}
      kopf={
        <DrawerHeader className="mx-auto w-full max-w-sm flach:py-2">
          <DrawerTitle>{bezeichnung} stornieren</DrawerTitle>
          <DrawerDescription className="flach:sr-only">
            Die zu stornierenden Positionen auswählen.
          </DrawerDescription>
        </DrawerHeader>
      }
    />
  )
}
