import { useQuery } from '@tanstack/react-query'

import { BackendSingleton } from '@/lib/Backend'
import { HealthBackend } from '@/lib/HealthBackend'
import { OHNE_FEHLER_TOAST } from '@/lib/queryClient'

const healthBackend = new HealthBackend(BackendSingleton)

// /health pings the DB and is the most-called endpoint with thirty phones; 30 s is trivial for Postgres.
export const VERSIONSABFRAGE_INTERVALL_MS = 30_000

/**
 * Running backend version, undefined until the first response. Without `staleTime` react-query
 * refetches on return to the foreground.
 */
export function useVersion(): string | undefined {
  const { data } = useQuery({
    queryKey: ['version'],
    queryFn: () => healthBackend.getVersion(),
    refetchInterval: VERSIONSABFRAGE_INTERVALL_MS,
    meta: OHNE_FEHLER_TOAST,
  })
  return data
}
