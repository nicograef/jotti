import { useQuery } from '@tanstack/react-query'

import { BackendSingleton } from '@/lib/Backend'
import { SERVICE_ABFRAGE, type ServiceQueryResult } from '@/lib/queryClient'

import type { PfandrueckgabeHistorieEintrag } from './Pfand'
import { PfandBackend } from './PfandBackend'

export const pfandBackend = new PfandBackend(BackendSingleton)

// Die Seiten invalidieren diesen Schlüssel nach jedem erfolgreichen Vorgang.
export const PFANDRUECKGABE_HISTORIE_KEY = 'pfandrueckgabe-historie'

export function usePfandrueckgabeHistorie(tischId: number): ServiceQueryResult<
  PfandrueckgabeHistorieEintrag[]
> & {
  historie: PfandrueckgabeHistorieEintrag[]
} {
  const {
    data: historie = [],
    isPending,
    isLoadingError,
    refetch,
  } = useQuery({
    queryKey: [PFANDRUECKGABE_HISTORIE_KEY, tischId],
    queryFn: () => pfandBackend.getPfandrueckgabeHistorie(tischId),
    meta: SERVICE_ABFRAGE,
  })
  return { historie, isPending, isLoadingError, refetch }
}
