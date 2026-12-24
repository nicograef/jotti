import { useCallback, useState } from 'react'

// Erfolgsmeldung einer Buchungsseite.
export function useErfolgsPop(): {
  zeigeErfolg: (nachricht: string) => void
  pop: { open: boolean; text: string; onDismiss: () => void }
} {
  const [erfolg, setErfolg] = useState({ open: false, text: '' })
  const zeigeErfolg = useCallback((nachricht: string) => {
    setErfolg({ open: true, text: nachricht })
  }, [])
  // Stabil, sonst startet der Anzeige-Timer bei jedem Render neu.
  const onDismiss = useCallback(() => {
    setErfolg((prev) => ({ ...prev, open: false }))
  }, [])
  return { zeigeErfolg, pop: { ...erfolg, onDismiss } }
}
