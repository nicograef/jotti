import { useQuery } from '@tanstack/react-query'

import { BackendSingleton } from '@/lib/Backend'
import type { Produkt } from '@/lib/produktSchemas'
import type { QueryResult } from '@/lib/queryClient'

import { ProduktBackend } from './ProduktBackend'

export const produktBackend = new ProduktBackend(BackendSingleton)

export const ALLE_PRODUKTE_KEY = 'alle-produkte'

export function useAllProdukte(): QueryResult<Produkt[]> & {
  produkte: Produkt[]
} {
  const {
    data: produkte = [] as Produkt[],
    isPending,
    isLoadingError,
    refetch,
  } = useQuery({
    queryKey: [ALLE_PRODUKTE_KEY],
    queryFn: () => produktBackend.getAllProdukte(),
  })
  return { produkte, isPending, isLoadingError, refetch }
}
