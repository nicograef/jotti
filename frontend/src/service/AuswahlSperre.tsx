import type { ReactNode } from 'react'

/** Das deaktivierte fieldset sperrt alle Knöpfe der Auswahl auf einmal, solange ein Versuch keinen klaren Ausgang hat. */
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
