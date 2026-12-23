import { Button } from '@/components/ui/button'
import { cn, formatEuro } from '@/lib/utils'

import { DockActionSlot } from './ServiceDock'

interface DockActionButtonProps extends React.ComponentProps<'button'> {
  label: string
  // Beide fehlen, wo es nichts zu zählen oder zu summieren gibt.
  anzahl?: number | undefined
  summeCents?: number | undefined
  disabled?: boolean
}

/**
 * `DrawerTrigger asChild` legt Ref und Click-Handler via `...props` auf diesen
 * Button; Radix-Context — und damit der Trigger — bleibt über das Portal in den
 * Dock-Slot hinweg erhalten.
 */
export function DockActionButton({
  label,
  anzahl,
  summeCents,
  disabled,
  ...props
}: DockActionButtonProps) {
  const summe = summeCents === undefined ? null : formatEuro(summeCents)
  return (
    <DockActionSlot>
      <Button
        disabled={disabled}
        className={cn(
          'flex h-auto min-h-14 w-full min-w-0 items-center gap-3 py-1 text-base leading-tight whitespace-normal shadow-lg',
          anzahl !== undefined && 'justify-between',
        )}
        {...props}
      >
        {anzahl === undefined ? (
          [label, summe].filter(Boolean).join(' · ')
        ) : (
          <>
            <span className="flex min-w-0 items-center gap-2 text-left">
              {/* Der key-Wechsel remountet den Span und startet die pop-Animation
              neu. */}
              <span
                key={anzahl}
                className="animate-pop rounded-full bg-primary-foreground/20 px-2 py-0.5 text-sm font-semibold tabular-nums [animation-duration:250ms]"
              >
                {anzahl}
              </span>
              <span className="min-w-0 break-words hyphens-auto">{label}</span>
            </span>
            <span className="shrink-0 font-bold whitespace-nowrap tabular-nums">
              {summe}
            </span>
          </>
        )}
      </Button>
    </DockActionSlot>
  )
}
