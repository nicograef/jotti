import {
  type QueryClient,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'

import { BackendSingleton } from '@/lib/Backend'
import type { QueryResult } from '@/lib/queryClient'

import { type TSEAmpel, tseAmpel } from './tseAmpel'
import {
  TSEBackend,
  type TSEEinrichten,
  type TSEEinrichtenErgebnis,
  type TSEKonfiguration,
  type TSEKonfigurationSpeichern,
  type TSESetupBefund,
  type TSESetupZugangsdaten,
  type TSESignaturQueue,
  type TSEStatus,
  type TSEStoerung,
  type TSEUebernehmen,
  type TSEVerbindungStatus,
} from './TSEBackend'

const tseBackend = new TSEBackend(BackendSingleton)

function testTSEVerbindung(): Promise<TSEVerbindungStatus> {
  return tseBackend.testTSEVerbindung()
}

const TSE_KONFIGURATION_KEY = 'tse-konfiguration'
export const TSE_STATUS_KEY = 'tse-status'
const TSE_SIGNATUR_QUEUE_KEY = 'tse-signatur-queue'
const TSE_STOERUNGEN_KEY = 'tse-stoerungen'

// Eine geänderte Konfiguration ändert auch den Status.
function invalidiereTSE(queryClient: QueryClient): Promise<unknown> {
  return Promise.all([
    queryClient.invalidateQueries({ queryKey: [TSE_KONFIGURATION_KEY] }),
    queryClient.invalidateQueries({ queryKey: [TSE_STATUS_KEY] }),
  ])
}

interface TSEKonfigurationResult extends QueryResult<TSEKonfiguration> {
  tseKonfiguration: TSEKonfiguration | undefined
  saveTSEKonfiguration: (config: TSEKonfigurationSpeichern) => Promise<void>
  clearTSEKonfiguration: () => Promise<void>
  testTSEVerbindung: () => Promise<TSEVerbindungStatus>
}

export function useTSEKonfiguration(): TSEKonfigurationResult {
  const queryClient = useQueryClient()
  const { isPending, isLoadingError, data, refetch } = useQuery({
    queryKey: [TSE_KONFIGURATION_KEY],
    queryFn: () => tseBackend.getTSEKonfiguration(),
  })

  const saveTSEKonfiguration = async (config: TSEKonfigurationSpeichern) => {
    await tseBackend.saveTSEKonfiguration(config)
    await invalidiereTSE(queryClient)
  }

  const clearTSEKonfiguration = async () => {
    await tseBackend.clearTSEKonfiguration()
    await invalidiereTSE(queryClient)
  }

  return {
    tseKonfiguration: data,
    isPending,
    isLoadingError,
    refetch,
    saveTSEKonfiguration,
    clearTSEKonfiguration,
    testTSEVerbindung,
  }
}

export function checkTSESetup(
  zugangsdaten: TSESetupZugangsdaten,
): Promise<TSESetupBefund> {
  return tseBackend.checkTSESetup(zugangsdaten)
}

interface TSEEinrichtungResult {
  richteTSEEin: (eingabe: TSEEinrichten) => Promise<TSEEinrichtenErgebnis>
  uebernimmTSE: (eingabe: TSEUebernehmen) => Promise<TSEEinrichtenErgebnis>
}

export function useTSEEinrichtung(): TSEEinrichtungResult {
  const queryClient = useQueryClient()

  const richteTSEEin = async (
    eingabe: TSEEinrichten,
  ): Promise<TSEEinrichtenErgebnis> => {
    const ergebnis = await tseBackend.richteTSEEin(eingabe)
    await invalidiereTSE(queryClient)
    return ergebnis
  }

  const uebernimmTSE = async (
    eingabe: TSEUebernehmen,
  ): Promise<TSEEinrichtenErgebnis> => {
    const ergebnis = await tseBackend.uebernimmTSE(eingabe)
    await invalidiereTSE(queryClient)
    return ergebnis
  }

  return { richteTSEEin, uebernimmTSE }
}

function useTSESignaturQueue(): {
  queue: TSESignaturQueue | undefined
  isPending: boolean
} {
  const { data, isPending } = useQuery({
    queryKey: [TSE_SIGNATUR_QUEUE_KEY],
    queryFn: () => tseBackend.getTSESignaturQueue(),
  })
  return { queue: data, isPending }
}

export function useTSEStoerungen(): {
  stoerungen: TSEStoerung[] | undefined
  isPending: boolean
} {
  const { data, isPending } = useQuery({
    queryKey: [TSE_STOERUNGEN_KEY],
    queryFn: () => tseBackend.getTSEStoerungen(),
  })
  return { stoerungen: data, isPending }
}

export function useTSEStatus(): {
  tseStatus: TSEStatus | undefined
  isPending: boolean
} {
  const { data, isPending } = useQuery({
    queryKey: [TSE_STATUS_KEY],
    queryFn: () => tseBackend.getTSEStatus(),
  })
  return { tseStatus: data, isPending }
}

export function useTSEAmpel(): TSEAmpel & {
  queue: TSESignaturQueue | undefined
  queueLaedt: boolean
} {
  const { tseStatus, isPending: statusLaedt } = useTSEStatus()
  const { queue, isPending: queueLaedt } = useTSESignaturQueue()
  return {
    ...tseAmpel(tseStatus, queue, statusLaedt || queueLaedt),
    queue,
    queueLaedt,
  }
}
