import { useQuery } from '@tanstack/react-query'

import { BackendSingleton } from '@/lib/Backend'
import { SERVICE_ABFRAGE, type ServiceQueryResult } from '@/lib/queryClient'

import type {
  AktiverTischMitFavorit,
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

const DEFAULT_TISCH_STATE: TischSession = {
  tischId: 0,
  tischName: '',
  saldoCents: 0,
  unbezahltePositionen: [],
  anzahlEigeneOffen: 0,
}

export function useTischState(
  tischId: number,
): ServiceQueryResult<TischSession> & { state: TischSession } {
  const {
    data: state = DEFAULT_TISCH_STATE,
    isPending,
    isLoadingError,
    refetch,
  } = useQuery({
    queryKey: ['tisch-state', tischId],
    queryFn: () => tischBackend.getTischState(tischId),
    meta: SERVICE_ABFRAGE,
  })
  return { state, isPending, isLoadingError, refetch }
}

export const AKTIVE_TISCHE_MIT_FAVORITEN_KEY = 'aktive-tische-mit-favoriten'

// Numerisch, damit „Tisch 2" vor „Tisch 10" steht; modulweit für eine stabile select-Referenz.
function sortiereNachName(
  tische: AktiverTischMitFavorit[],
): AktiverTischMitFavorit[] {
  return [...tische].sort((a, b) =>
    a.name.localeCompare(b.name, 'de', { numeric: true }),
  )
}

export function useAktiveTischeMitFavoriten(): ServiceQueryResult<
  AktiverTischMitFavorit[]
> & { tische: AktiverTischMitFavorit[] } {
  const {
    data: tische = [],
    isPending,
    isLoadingError,
    refetch,
  } = useQuery({
    queryKey: [AKTIVE_TISCHE_MIT_FAVORITEN_KEY],
    queryFn: () => tischBackend.getAktiveTischeMitFavoriten(),
    meta: SERVICE_ABFRAGE,
    select: sortiereNachName,
  })
  return { tische, isPending, isLoadingError, refetch }
}

export const MEINE_TISCHE_STATE_KEY = 'meine-tische-state'
export function useMeineTischeState(): ServiceQueryResult<TischSession[]> & {
  tische: TischSession[]
} {
  const {
    data: tische = [],
    isPending,
    isLoadingError,
    refetch,
  } = useQuery({
    queryKey: [MEINE_TISCHE_STATE_KEY],
    queryFn: () => tischBackend.getMeineTischeState(),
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
