import {
  notifyManager,
  type Query,
  useQueryClient,
} from '@tanstack/react-query'
import { CloudOff } from 'lucide-react'
import { useCallback, useState, useSyncExternalStore } from 'react'

import { Button } from '@/components/ui/button'
import { VerbindungsFehler } from '@/lib/Backend'
import { formatUhrzeit } from '@/lib/utils'

function istServiceAbfrage(query: Query): boolean {
  return query.meta?.serviceAbfrage === true
}

// Aktive Service-Abfragen, deren letzte Aktualisierung scheiterte, deren Daten
// aber noch auf dem Bildschirm stehen.
function useVeralteteAbfragen(): {
  stand: number | null
  ohneVerbindung: boolean
} {
  const cache = useQueryClient().getQueryCache()
  const abonnieren = useCallback(
    (melden: () => void) => cache.subscribe(notifyManager.batchCalls(melden)),
    [cache],
  )
  const veraltet = () =>
    cache.findAll({
      type: 'active',
      predicate: (query) =>
        istServiceAbfrage(query) &&
        query.state.status === 'error' &&
        query.state.data !== undefined,
    })

  // Zwei primitive Snapshots: Ein Objekt wäre bei jedem Vergleich neu.
  const stand = useSyncExternalStore(abonnieren, () => {
    const zeiten = veraltet().map((query) => query.state.dataUpdatedAt)
    return zeiten.length === 0 ? null : Math.min(...zeiten)
  })
  const ohneVerbindung = useSyncExternalStore(abonnieren, () =>
    veraltet().some((query) => query.state.error instanceof VerbindungsFehler),
  )
  return { stand, ohneVerbindung }
}

export function VerbindungsBanner() {
  const queryClient = useQueryClient()
  const { stand, ohneVerbindung } = useVeralteteAbfragen()
  const [laedt, setLaedt] = useState(false)

  if (stand === null) {
    return null
  }

  const neuLaden = async () => {
    setLaedt(true)
    await queryClient.refetchQueries({
      type: 'active',
      predicate: istServiceAbfrage,
    })
    setLaedt(false)
  }

  return (
    <div
      role="status"
      className="flex items-center gap-3 border-b bg-warn px-4 py-2 text-sm font-medium text-warn-foreground"
    >
      <CloudOff className="size-4 shrink-0" />
      <span className="flex-1">
        {ohneVerbindung ? 'Keine Verbindung' : 'Aktualisieren fehlgeschlagen'} –
        Stand von {formatUhrzeit(stand)}
      </span>
      <Button
        variant="outline"
        className="h-11"
        disabled={laedt}
        onClick={() => {
          void neuLaden()
        }}
      >
        Erneut versuchen
      </Button>
    </div>
  )
}
