import { Button } from '@/components/ui/button'
import { useVersionsGuard } from '@/hooks/use-versions-guard'
import { Seite } from '@/lib/reload'

/**
 * Versions-Handshake notice (docs/handbuch.md §6.8). Non-modal, since Radix' `AlertDialog` would trap
 * focus while it waits for the running Vorgang; in the flow, since a fixed bar would cover controls.
 */
export function VersionsHinweis() {
  const versionsZustand = useVersionsGuard()

  if (versionsZustand === 'aus' || versionsZustand === 'laedt') return null

  return (
    <div
      role="alert"
      // Lifts the notice above an open Radix modal (z-50 overlay, `body { pointer-events: none }`), else
      // „Jetzt neu laden", the only way out of `gebremst`, cannot be hit. `z-index` needs `relative`.
      className="relative z-[60] pointer-events-auto flex flex-col items-center justify-center gap-2 bg-primary px-4 py-2 text-center text-sm text-primary-foreground print:hidden sm:flex-row"
    >
      {versionsZustand === 'wartet' ? (
        <p>
          Der Server läuft mit einer anderen Version als diese Seite. Bitte den
          laufenden Vorgang abschließen oder verwerfen — danach lädt sich die
          Seite von selbst neu.
        </p>
      ) : (
        <>
          <p>
            Der Server läuft mit einer anderen Version als diese Seite. Das
            automatische Neuladen hat nicht geklappt — bitte von Hand neu laden.
          </p>
          <Button variant="secondary" size="sm" onClick={Seite.neuLaden}>
            Jetzt neu laden
          </Button>
        </>
      )}
    </div>
  )
}
