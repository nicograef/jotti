import { useQuery } from '@tanstack/react-query'

import { BackendSingleton } from '@/lib/Backend'
import type { Produkt } from '@/lib/produktSchemas'
import { SERVICE_ABFRAGE, type ServiceQueryResult } from '@/lib/queryClient'

import { type AktiveProdukte, ProduktBackend } from './ProduktBackend'

const produktBackend = new ProduktBackend(BackendSingleton)

interface AktiveProdukteResult extends ServiceQueryResult<AktiveProdukte> {
  produkte: Produkt[]
  pfandProdukte: Produkt[]
}

const leer: AktiveProdukte = { produkte: [], pfandProdukte: [] }

export function useAktiveProdukte(): AktiveProdukteResult {
  const {
    data = leer,
    isPending,
    isLoadingError,
    refetch,
  } = useQuery({
    queryKey: ['aktive-produkte'],
    queryFn: () => produktBackend.getAktiveProdukte(),
    meta: SERVICE_ABFRAGE,
  })
  return {
    produkte: data.produkte,
    pfandProdukte: data.pfandProdukte,
    isPending,
    isLoadingError,
    refetch,
  }
}
