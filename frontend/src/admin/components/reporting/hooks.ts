import { useMutation, useQuery } from '@tanstack/react-query'
import { toast } from 'sonner'

import { useOffenerVorgang } from '@/hooks/use-offener-vorgang'
import { BackendSingleton } from '@/lib/Backend'
import { triggerBrowserDownload } from '@/lib/download'
import { getActionErrorMessage } from '@/lib/errorMessages'
import type { QueryResult } from '@/lib/queryClient'

import { ReportingBackend } from './ReportingBackend'
import type {
  AbgeschlosseneSitzung,
  LiveReportingData,
  ReportingData,
} from './types'

const reportingBackend = new ReportingBackend(BackendSingleton)

export const ABGESCHLOSSENE_KASSENSITZUNGEN_KEY =
  'abgeschlossene-kassensitzungen'
const REPORT_KEY = 'report'
export const LIVE_REPORTING_KEY = 'live-reporting'

export function useAbgeschlosseneKassensitzungen(): QueryResult<
  AbgeschlosseneSitzung[]
> & { kassensitzungen: AbgeschlosseneSitzung[] } {
  const {
    data: kassensitzungen = [] as AbgeschlosseneSitzung[],
    isPending,
    isLoadingError,
    refetch,
  } = useQuery({
    queryKey: [ABGESCHLOSSENE_KASSENSITZUNGEN_KEY],
    queryFn: () => reportingBackend.getAbgeschlosseneKassensitzungen(),
  })
  return { kassensitzungen, isPending, isLoadingError, refetch }
}

export function useReport(
  kassensitzungNr: number | null,
): QueryResult<ReportingData> & { result: ReportingData | null } {
  const {
    data: result = null as ReportingData | null,
    isPending,
    isLoadingError,
    refetch,
  } = useQuery({
    queryKey: [REPORT_KEY, kassensitzungNr],
    queryFn: () => reportingBackend.getReporting(kassensitzungNr ?? 0),
    enabled: kassensitzungNr !== null,
  })
  return { result, isPending, isLoadingError, refetch }
}

export function useLiveReporting(): QueryResult<LiveReportingData | null> & {
  liveData: LiveReportingData | null
  // Auch ein gescheitertes Nachladen: Alte offene Tische sperren den Abschluss nicht.
  isError: boolean
  dataUpdatedAt: number
} {
  const {
    data: liveData = null as LiveReportingData | null,
    isPending,
    isLoadingError,
    isError,
    dataUpdatedAt,
    refetch,
  } = useQuery({
    queryKey: [LIVE_REPORTING_KEY],
    queryFn: () => reportingBackend.getLiveReporting(),
    // 30 s Auto-Refresh ist vertretbar: lokaler Server, eine Admin-Session.
    refetchInterval: 30_000,
  })
  return {
    liveData,
    isPending,
    isLoadingError,
    isError,
    dataUpdatedAt,
    refetch,
  }
}

export function useDsfinvkExport(): {
  exportieren: (kassensitzungNr: number) => void
  isPending: boolean
} {
  const mutation = useMutation({
    mutationFn: (kassensitzungNr: number) =>
      reportingBackend.exportDsfinvk(kassensitzungNr),
    onSuccess: ({ blob, filename }) => {
      triggerBrowserDownload(blob, filename)
      toast.success('DSFinV-K-Archiv heruntergeladen.')
    },
    onError: (error) => {
      toast.error(
        getActionErrorMessage({
          actionLabel: 'DSFinV-K-Export',
          error,
          byCode: {
            leere_kassensitzung:
              'Dieser Kassentag enthält keine Vorgänge zum Exportieren.',
            kassensitzung_nicht_gefunden:
              'Der gewählte Kassentag wurde nicht gefunden. Bitte neu auswählen und erneut versuchen.',
          },
        }),
      )
    },
  })

  // Ein Reload mitten im Lauf bräche das Archiv ab, bevor der Browser es als
  // Download übernimmt.
  useOffenerVorgang(mutation.isPending)

  return { exportieren: mutation.mutate, isPending: mutation.isPending }
}
