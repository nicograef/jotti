import { useQuery, useQueryClient } from '@tanstack/react-query'

import { BackendSingleton } from '@/lib/Backend'
import { SERVICE_ABFRAGE, type ServiceQueryResult } from '@/lib/queryClient'

import type {
  AktiverTisch,
  EigeneUebersicht,
  TischHistorieEintrag,
  TischSession,
} from './Tisch'
import { TischBackend } from './TischBackend'

export const tischBackend = new TischBackend(BackendSingleton)

export function useTischHistorie(tischId: number): ServiceQueryResult<
  TischHistorieEintrag[]
> & {
  historie: TischHistorieEintrag[]
} {
  const {
    data: historie = [],
    isPending,
    isLoadingError,
    refetch,
  } = useQuery({
    queryKey: ['tisch-historie', tischId],
    queryFn: () => tischBackend.getTischHistorie(tischId),
    meta: SERVICE_ABFRAGE,
  })
  return { historie, isPending, isLoadingError, refetch }
}

const DEFAULT_TISCH_STATE: TischSession & { ueberholt?: true } = {
  tischId: 0,
  tischName: '',
  saldoCents: 0,
  unbezahltePositionen: [],
  anzahlEigeneOffen: 0,
}

export function useTischState(
  tischId: number,
): ServiceQueryResult<TischSession> & {
  state: TischSession
  // Der gezeigte Stand kann eine Buchung noch nicht enthalten.
  ueberholt: boolean
  // Lädt nach einer Buchung neu; bis zur Antwort gilt der Stand als überholt.
  ladeNachBuchung: () => void
} {
  const queryClient = useQueryClient()
  const queryKey = ['tisch-state', tischId]
  const {
    data: state = DEFAULT_TISCH_STATE,
    isPending,
    isLoadingError,
    refetch,
  } = useQuery<TischSession & { ueberholt?: true }>({
    queryKey,
    queryFn: () => tischBackend.getTischState(tischId),
    meta: SERVICE_ABFRAGE,
  })

  const ladeNachBuchung = () => {
    // Das Kennzeichen liegt im Stand selbst: Es übersteht einen Tischwechsel, und erst
    // ein neuer Stand löscht es. `updatedAt` bleibt, sonst nennt das Banner eine falsche Zeit.
    queryClient.setQueryData<TischSession & { ueberholt?: true }>(
      queryKey,
      (alt) => alt && { ...alt, ueberholt: true },
      { updatedAt: queryClient.getQueryState(queryKey)?.dataUpdatedAt ?? 0 },
    )
    // Bricht eine laufende Abfrage ab: Sie kann vor der Buchung gelesen haben.
    void refetch()
  }

  return {
    state,
    isPending,
    isLoadingError,
    refetch,
    ueberholt: state.ueberholt === true,
    ladeNachBuchung,
  }
}

export const AKTIVE_TISCHE_KEY = 'aktive-tische'
export function useAktiveTische(): ServiceQueryResult<AktiverTisch[]> & {
  tische: AktiverTisch[]
} {
  const {
    data: tische = [],
    isPending,
    isLoadingError,
    refetch,
  } = useQuery({
    queryKey: [AKTIVE_TISCHE_KEY],
    queryFn: () => tischBackend.getAktiveTische(),
    meta: SERVICE_ABFRAGE,
  })
  return { tische, isPending, isLoadingError, refetch }
}

const DEFAULT_EIGENE_UEBERSICHT: EigeneUebersicht = {
  anzahlBestellungen: 0,
  bestellungenCents: 0,
  anzahlZahlungen: 0,
  zahlungenCents: 0,
  anzahlRuecknahmen: 0,
  ruecknahmenCents: 0,
  pfandCents: 0,
  abzugebenCents: 0,
}

export function useEigeneUebersicht(): ServiceQueryResult<EigeneUebersicht> & {
  uebersicht: EigeneUebersicht
} {
  const {
    data: uebersicht = DEFAULT_EIGENE_UEBERSICHT,
    isPending,
    isLoadingError,
    refetch,
  } = useQuery({
    queryKey: ['eigene-uebersicht'],
    queryFn: () => tischBackend.getEigeneUebersicht(),
    meta: SERVICE_ABFRAGE,
  })
  return { uebersicht, isPending, isLoadingError, refetch }
}
