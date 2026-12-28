import { Check } from 'lucide-react'
import { useEffect } from 'react'

const ANZEIGE_DAUER_MS = 1400

interface ErfolgsPopProps {
  open: boolean
  text: string
  onDismiss: () => void
}

// Blockiert bewusst: Der Refetch soll greifen, bevor der nächste Tap ein veraltetes
// Bedienelement trifft.
const OVERLAY_CLASSES =
  'fixed inset-0 z-50 flex flex-col items-center justify-center gap-5 bg-[rgb(0_0_0/0.25)] supports-backdrop-filter:backdrop-blur-[6px]'

// Die Live-Region bleibt gemountet: Eine frisch befüllte verschlucken Screenreader oft.
export function ErfolgsPop({ open, text, onDismiss }: ErfolgsPopProps) {
  useEffect(() => {
    if (!open) return undefined
    const timer = setTimeout(onDismiss, ANZEIGE_DAUER_MS)
    return () => {
      clearTimeout(timer)
    }
  }, [open, onDismiss])

  return (
    <div
      role="status"
      className={open ? OVERLAY_CLASSES : 'sr-only'}
      onClick={open ? onDismiss : undefined}
      // iOS Safari 16.0–16.1 verwirft color-mix() und behält die Abdunklung der Klasse.
      style={
        open
          ? {
              backgroundColor:
                'color-mix(in oklab, var(--background) 55%, transparent)',
            }
          : undefined
      }
    >
      {open && (
        <>
          <div className="flex size-[76px] items-center justify-center rounded-full bg-primary text-white ring-8 ring-primary/15 animate-pop [animation-duration:450ms] [animation-timing-function:cubic-bezier(0.34,1.56,0.64,1)]">
            <Check className="size-[34px]" strokeWidth={3} aria-hidden />
          </div>
          <p className="animate-fade-up text-[17px] font-semibold [animation-delay:100ms] [animation-duration:350ms]">
            {text}
          </p>
        </>
      )}
    </div>
  )
}
