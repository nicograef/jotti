import { useQuery } from '@tanstack/react-query'

import { BackendSingleton } from '@/lib/Backend'
import { type QueryResult, SERVICE_ABFRAGE } from '@/lib/queryClient'

import type { DirektverkaufHistorieEintrag } from './Direktverkauf'
import { DirektverkaufBackend } from './DirektverkaufBackend'

export const direktverkaufBackend = new DirektverkaufBackend(BackendSingleton)

export function useDirektverkaufHistorie(): QueryResult<
  DirektverkaufHistorieEintrag[]
> & { historie: DirektverkaufHistorieEintrag[] } {
  const {
    data: historie = [],
    isPending,
    isLoadingError,
    refetch,
  } = useQuery({
    queryKey: ['direktverkauf-historie'],
    queryFn: () => direktverkaufBackend.getDirektverkaufHistorie(),
    meta: SERVICE_ABFRAGE,
  })
  return { historie, isPending, isLoadingError, refetch }
}
