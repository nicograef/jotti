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
          'flex h-14 w-full items-center gap-3 text-base shadow-lg',
          anzahl !== undefined && 'justify-between',
        )}
        {...props}
      >
        {anzahl === undefined ? (
          [label, summe].filter(Boolean).join(' · ')
        ) : (
          <>
            <span className="flex items-center gap-2">
              {/* Der key-Wechsel remountet den Span und startet die pop-Animation
              neu. */}
              <span
                key={anzahl}
                className="animate-pop rounded-full bg-primary-foreground/20 px-2 py-0.5 text-sm font-semibold tabular-nums [animation-duration:250ms]"
              >
                {anzahl}
              </span>
              {label}
            </span>
            <span className="font-bold tabular-nums">{summe}</span>
          </>
        )}
      </Button>
    </DockActionSlot>
  )
}
