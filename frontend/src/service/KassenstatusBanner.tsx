import { Lock } from 'lucide-react'
import { Link } from 'react-router'

import { AuthSingleton } from '@/lib/Auth'

import { useKassenstatus } from './KassenBackend'

// Nur ein Hinweis: Buchungen weist weiter das Backend ab.
export function KassenstatusBanner() {
  const status = useKassenstatus()

  if (status === undefined || status === 'offen') {
    return null
  }

  const geschlossen = status === 'geschlossen'
  const { isAdmin } = AuthSingleton

  return (
    <div
      role="status"
      className="flex items-center gap-3 border-b bg-warn px-4 py-2 text-sm font-medium text-warn-foreground"
    >
      <Lock className="size-4 shrink-0" />
      <span className="flex-1">
        {geschlossen
          ? `Die Kasse ist noch geschlossen.${isAdmin ? '' : ' Bitte beim Admin melden.'}`
          : 'Die Kasse wird gerade abgeschlossen. Neue Buchungen sind nicht möglich.'}
      </span>
      {isAdmin && (
        <Link
          to="/admin/kasse"
          className="flex min-h-11 shrink-0 items-center underline underline-offset-4"
        >
          Zum Kassentag
        </Link>
      )}
    </div>
  )
}
