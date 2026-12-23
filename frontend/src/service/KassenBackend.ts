import { useQuery } from '@tanstack/react-query'
import { z } from 'zod'

import { type BackendClient, BackendSingleton } from '@/lib/Backend'
import { SERVICE_ABFRAGE } from '@/lib/queryClient'

const KassenstatusSchema = z.enum([
  'offen',
  'wird_abgeschlossen',
  'geschlossen',
])
type Kassenstatus = z.infer<typeof KassenstatusSchema>

class KassenBackend {
  private readonly backend: BackendClient

  constructor(backend: BackendClient) {
    this.backend = backend
  }

  public async getKassenstatus(): Promise<Kassenstatus> {
    const { status } = await this.backend.post(
      'service/get-kassenstatus',
      {},
      z.object({ status: KassenstatusSchema }),
    )
    return status
  }
}

const kassenBackend = new KassenBackend(BackendSingleton)

const KASSENSTATUS_INTERVALL_MS = 30_000

/** Undefined until the first answer; without `staleTime` react-query also refetches when the phone wakes up. */
export function useKassenstatus(): Kassenstatus | undefined {
  const { data } = useQuery({
    queryKey: ['kassenstatus'],
    queryFn: () => kassenBackend.getKassenstatus(),
    refetchInterval: KASSENSTATUS_INTERVALL_MS,
    meta: SERVICE_ABFRAGE,
  })
  return data
}
