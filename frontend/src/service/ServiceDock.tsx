import { createContext, use, useState } from 'react'
import { createPortal } from 'react-dom'

// The action content stays in the drawer components (quantity state, Radix DrawerTrigger context)
// and portals into the dock slot via DockActionSlot; React context survives the portal.
// The context wraps page content and dock so the portal works from inside the tab content.

const DockSlotContext = createContext<HTMLElement | null>(null)

export function DockActionSlot({ children }: { children: React.ReactNode }) {
  const slot = use(DockSlotContext)
  if (slot === null) return null
  // Der eigene Rahmen hält die Reihenfolge: React hängt spätere Portal-Kinder sonst hinten an.
  return createPortal(
    <div className="flex flex-col gap-2 empty:hidden flach:grow">
      {children}
    </div>,
    slot,
  )
}

// Unterer Freiraum der Tab-Inhalte in Dock-Höhe, damit die letzte Zeile über dem
// fixierten Dock endet und antippbar bleibt, auch mit Zweitknopf. Nur unter lg relevant.
export const dockFreiraum =
  'pb-[calc(15.75rem+env(safe-area-inset-bottom,0px))] flach:pb-[calc(11rem+env(safe-area-inset-bottom,0px))]'

interface ServiceDockProps {
  // Seiteninhalt oberhalb des Docks (Tab-Inhalte). Er muss innerhalb des
  // Kontexts liegen, damit DockActionSlot aus ihm heraus portalen kann.
  children: React.ReactNode
  leiste: React.ReactNode
}

export function ServiceDock({ children, leiste }: ServiceDockProps) {
  const [slot, setSlot] = useState<HTMLElement | null>(null)

  return (
    <DockSlotContext value={slot}>
      {children}
      <div className="fixed inset-x-0 bottom-0 z-40 border-t bg-background px-4 pt-3 pb-[calc(1rem+env(safe-area-inset-bottom,0px))] flach:pt-2 flach:pb-[calc(0.5rem+env(safe-area-inset-bottom,0px))]">
        <div className="mx-auto flex w-full max-w-md flex-col gap-2 flach:max-w-3xl flach:flex-row flach:items-end">
          {/* Im Querformat stehen Knöpfe und Reiter nebeneinander, sonst bliebe über dem Dock keine Produktzeile. */}
          <div
            ref={setSlot}
            className="flex flex-col gap-2 flach:min-w-0 flach:flex-1 flach:flex-row flach:flex-wrap flach:items-end"
          />
          <div className="flex flex-col gap-2 flach:min-w-0 flach:flex-1">
            {leiste}
          </div>
        </div>
      </div>
    </DockSlotContext>
  )
}
