import type { ReactNode } from 'react'

/** Sperrt die Auswahl, solange ein Versuch keinen klaren Ausgang hat. */
export function AuswahlSperre({
  gesperrt,
  children,
}: {
  gesperrt: boolean
  children: ReactNode
}) {
  return (
    <fieldset disabled={gesperrt} className="min-w-0 disabled:opacity-50">
      {children}
    </fieldset>
  )
}
