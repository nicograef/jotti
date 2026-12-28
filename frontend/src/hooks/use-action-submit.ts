import { useState } from 'react'
import { toast } from 'sonner'

import { BackendError } from '@/lib/Backend'
import { getActionErrorMessage } from '@/lib/errorMessages'

import { useOffenerVorgang } from './use-offener-vorgang'

export interface UseActionSubmitOptions {
  actionLabel: string
  byCode?: Record<string, string> | undefined
  // Fehlercodes mit eigener Anzeige statt Toast; onError läuft dann nicht.
  onCode?: Partial<Record<string, (error: BackendError) => void>>
  onSuccess?: () => void
  // Läuft nach der Fehlermeldung.
  onError?: (error: unknown) => void
  // Zeigt `fehler` im Blatt statt eines Toasts. Nur mit Idempotenz-Schlüssel: Der Text sagt
  // zu, dass nichts doppelt gebucht wird.
  fehlerImBlatt?: boolean
}

export function useActionSubmit({
  actionLabel,
  byCode,
  onCode,
  onSuccess,
  onError,
  fehlerImBlatt = false,
}: UseActionSubmitOptions): {
  loading: boolean
  // Gilt bis zum nächsten Versuch; ohne `fehlerImBlatt` null.
  fehler: string | null
  // Für eine neue Auswahl: Sie ist kein Versuch der alten.
  verwerfeFehler: () => void
  // Resolves true when fn succeeded, false after a handled error.
  run: (fn: () => Promise<void>) => Promise<boolean>
} {
  const [loading, setLoading] = useState(false)
  const [fehler, setFehler] = useState<string | null>(null)

  // Ein Reload mitten im Flug ließe die Servicekraft ohne Antwort zurück.
  useOffenerVorgang(loading)

  const run = async (fn: () => Promise<void>) => {
    setLoading(true)
    setFehler(null)

    try {
      await fn()
      onSuccess?.()
      return true
    } catch (error: unknown) {
      const eigeneAnzeige =
        error instanceof BackendError ? onCode?.[error.code] : undefined
      if (eigeneAnzeige && error instanceof BackendError) {
        eigeneAnzeige(error)
        return false
      }
      console.error(error)
      const meldung = getActionErrorMessage({
        actionLabel,
        error,
        byCode,
        doppeltGesichert: fehlerImBlatt,
      })
      if (fehlerImBlatt) {
        setFehler(meldung)
      } else {
        toast.error(meldung)
      }
      onError?.(error)
      return false
    } finally {
      setLoading(false)
    }
  }

  const verwerfeFehler = () => {
    setFehler(null)
  }

  return { loading, fehler, verwerfeFehler, run }
}
