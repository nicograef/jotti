import { ChevronDown } from 'lucide-react'
import { type ReactNode, useEffect, useRef } from 'react'

import { Button } from '@/components/ui/button'

// Kopf eines selten gebrauchten Abschnitts: zu ein Knopf, offen seine Überschrift.
// Beide sind gleich hoch, damit ein Doppeltipp keinen Knopf darunter trifft.
export function AufklappZeile({
  label,
  offen = false,
  onOeffnen,
  id,
  wert,
}: {
  label: string
  offen?: boolean
  onOeffnen: () => void
  // Ziel für aria-labelledby des offenen Abschnitts.
  id?: string
  // Rechts neben der Überschrift.
  wert?: ReactNode
}) {
  const ueberschriftRef = useRef<HTMLHeadingElement>(null)
  const warOffenRef = useRef(offen)
  useEffect(() => {
    // Der getippte Knopf ist weg; ohne neues Ziel fiele der Fokus auf den Body.
    if (offen && !warOffenRef.current) {
      ueberschriftRef.current?.focus({ preventScroll: true })
    }
    warOffenRef.current = offen
  }, [offen])

  if (offen) {
    return (
      <div className="flex h-12 items-center justify-between gap-3 text-sm font-semibold">
        <h3
          ref={ueberschriftRef}
          id={id}
          tabIndex={-1}
          className="outline-none"
        >
          {label}
        </h3>
        <div className="tabular-nums">{wert}</div>
      </div>
    )
  }

  return (
    <Button
      variant="outline"
      size="touch"
      className="w-full justify-between px-3"
      onClick={onOeffnen}
    >
      {label}
      <ChevronDown aria-hidden="true" />
    </Button>
  )
}
