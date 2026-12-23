// The app's only bottom sheet, on Radix Dialog without vaul: vaul's scrollTo(0, 0) breaks the installed iOS PWA. Below lg
// max-h-[85dvh], safe-area padding, DrawerBody as sole scroller, no swipe or handle; changing it needs proof on a real iOS PWA.
import * as React from 'react'
import { Dialog as DrawerPrimitive } from 'radix-ui'

import { cn } from '@/lib/utils'

function Drawer({
  ...props
}: React.ComponentProps<typeof DrawerPrimitive.Root>) {
  return <DrawerPrimitive.Root data-slot="drawer" {...props} />
}

function DrawerTrigger({
  ...props
}: React.ComponentProps<typeof DrawerPrimitive.Trigger>) {
  return <DrawerPrimitive.Trigger data-slot="drawer-trigger" {...props} />
}

function DrawerPortal({
  ...props
}: React.ComponentProps<typeof DrawerPrimitive.Portal>) {
  return <DrawerPrimitive.Portal data-slot="drawer-portal" {...props} />
}

function DrawerClose({
  ...props
}: React.ComponentProps<typeof DrawerPrimitive.Close>) {
  return <DrawerPrimitive.Close data-slot="drawer-close" {...props} />
}

function DrawerOverlay({
  className,
  ...props
}: React.ComponentProps<typeof DrawerPrimitive.Overlay>) {
  return (
    <DrawerPrimitive.Overlay
      data-slot="drawer-overlay"
      className={cn(
        'fixed inset-0 z-50 bg-black/10 duration-100 supports-backdrop-filter:backdrop-blur-xs data-open:animate-in data-open:fade-in-0 data-closed:animate-out data-closed:fade-out-0',
        className,
      )}
      {...props}
    />
  )
}

// Die Sperre des Fußes ist die Animation `tippsperre` (index.css). Ein Tipp, den sie
// schluckt, landet auf dem Blatt und startet sie neu, sonst buchte der dritte oder vierte.
function verlaengereTippsperre({
  currentTarget,
  clientX,
  clientY,
}: React.PointerEvent<HTMLElement>) {
  const fuss = currentTarget.querySelector('[data-slot="drawer-footer"]')
  if (fuss === null) return
  const { left, right, top, bottom } = fuss.getBoundingClientRect()
  if (clientX < left || clientX > right || clientY < top || clientY > bottom) {
    return
  }
  for (const animation of fuss.getAnimations?.() ?? []) {
    if (
      animation instanceof CSSAnimation &&
      animation.animationName === 'tippsperre'
    ) {
      animation.currentTime = 0
    }
  }
}

function DrawerContent({
  className,
  children,
  pending = false,
  onEscapeKeyDown,
  onInteractOutside,
  onOpenAutoFocus,
  onPointerDown,
  ...props
}: React.ComponentProps<typeof DrawerPrimitive.Content> & {
  // Laufender Submit: Escape und Backdrop-Tap schließen den Drawer nicht,
  // DrawerBody wird gedimmt und nimmt keine Eingaben an.
  pending?: boolean
}) {
  // Radix calls dismiss handlers with the closure of their registration, so a directly read `pending` is stale
  // in the Escape handler (pinned by ZahlungDrawer.test.tsx). The ref always hands over the current value.
  const pendingRef = React.useRef(pending)
  React.useEffect(() => {
    pendingRef.current = pending
  }, [pending])

  return (
    <DrawerPortal data-slot="drawer-portal">
      <DrawerOverlay />
      <DrawerPrimitive.Content
        data-slot="drawer-content"
        data-pending={pending || undefined}
        // Same autofocus suppression as DialogContent in dialog.tsx.
        onOpenAutoFocus={(event) => {
          event.preventDefault()
          if (event.currentTarget instanceof HTMLElement) {
            event.currentTarget.focus({ preventScroll: true })
          }
          onOpenAutoFocus?.(event)
        }}
        onPointerDown={(event) => {
          verlaengereTippsperre(event)
          onPointerDown?.(event)
        }}
        onEscapeKeyDown={(event) => {
          if (pendingRef.current) event.preventDefault()
          onEscapeKeyDown?.(event)
        }}
        onInteractOutside={(event) => {
          if (pendingRef.current) event.preventDefault()
          onInteractOutside?.(event)
        }}
        className={cn(
          // Die lg:-Overrides heben die Bodenverankerung auf, zentrieren und tauschen
          // die Einfahr-Animation gegen ein Zoom (wie dialog.tsx).
          'group/drawer-content fixed inset-x-0 bottom-0 z-50 flex max-h-[85dvh] flex-col rounded-t-xl border-t bg-popover pb-[env(safe-area-inset-bottom,0px)] text-sm text-popover-foreground duration-200 data-open:animate-in data-open:fade-in-0 data-open:slide-in-from-bottom-10 data-closed:animate-out data-closed:fade-out-0 data-closed:slide-out-to-bottom-10 lg:inset-x-auto lg:bottom-auto lg:top-1/2 lg:left-1/2 lg:w-full lg:max-w-md lg:-translate-x-1/2 lg:-translate-y-1/2 lg:rounded-xl lg:border-t-0 lg:pb-0 lg:ring-1 lg:ring-foreground/10 lg:duration-100 lg:data-open:slide-in-from-bottom-0 lg:data-open:zoom-in-95 lg:data-closed:slide-out-to-bottom-0 lg:data-closed:zoom-out-95',
          className,
        )}
        {...props}
      >
        {children}
      </DrawerPrimitive.Content>
    </DrawerPortal>
  )
}

function DrawerHeader({ className, ...props }: React.ComponentProps<'div'>) {
  return (
    <div
      data-slot="drawer-header"
      className={cn(
        'flex flex-col gap-0.5 p-4 text-center md:gap-1.5 md:text-left',
        className,
      )}
      {...props}
    />
  )
}

// DrawerBody ist der einzige Scrollbereich des Drawers. Header und Footer
// sind direkte Flex-Kinder von DrawerContent und bleiben dadurch immer
// sichtbar — auch bei beliebig langem Inhalt.
function DrawerBody({ className, ...props }: React.ComponentProps<'div'>) {
  return (
    <div
      data-slot="drawer-body"
      className={cn(
        'min-h-0 overflow-y-auto group-data-[pending]/drawer-content:pointer-events-none group-data-[pending]/drawer-content:opacity-50',
        className,
      )}
      {...props}
    />
  )
}

function DrawerFooter({ className, ...props }: React.ComponentProps<'div'>) {
  return (
    <div
      data-slot="drawer-footer"
      className={cn('mt-auto flex flex-col gap-2 p-4', className)}
      {...props}
    />
  )
}

function DrawerTitle({
  className,
  ...props
}: React.ComponentProps<typeof DrawerPrimitive.Title>) {
  return (
    <DrawerPrimitive.Title
      data-slot="drawer-title"
      className={cn('font-heading font-medium text-foreground', className)}
      {...props}
    />
  )
}

function DrawerDescription({
  className,
  ...props
}: React.ComponentProps<typeof DrawerPrimitive.Description>) {
  return (
    <DrawerPrimitive.Description
      data-slot="drawer-description"
      className={cn('text-sm text-muted-foreground', className)}
      {...props}
    />
  )
}

export {
  Drawer,
  DrawerPortal,
  DrawerOverlay,
  DrawerTrigger,
  DrawerClose,
  DrawerContent,
  DrawerHeader,
  DrawerBody,
  DrawerFooter,
  DrawerTitle,
  DrawerDescription,
}
