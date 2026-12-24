import { useQuery } from '@tanstack/react-query'

import { BackendSingleton } from '@/lib/Backend'
import type { QueryResult } from '@/lib/queryClient'

import type { Tisch } from './Tisch'
import { TischBackend } from './TischBackend'

export const tischBackend = new TischBackend(BackendSingleton)

export const ALLE_TISCHE_KEY = 'alle-tische'

export function useAllTische(): QueryResult<Tisch[]> & { tische: Tisch[] } {
  const {
    data: tische = [] as Tisch[],
    isPending,
    isLoadingError,
    refetch,
  } = useQuery({
    queryKey: [ALLE_TISCHE_KEY],
    queryFn: () => tischBackend.getAllTische(),
  })
  return { tische, isPending, isLoadingError, refetch }
}
