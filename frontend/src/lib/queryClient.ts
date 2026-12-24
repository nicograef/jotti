import {
  QueryCache,
  QueryClient,
  type UseQueryResult,
} from '@tanstack/react-query'
import { toast } from 'sonner'

import { BackendError, ResponseBodyError, VerbindungsFehler } from './Backend'
import { appendReferenz } from './errorMessages'

// Lade- und Fehlerzustand, den ein Query-Hook neben seinen Daten zurückgibt.
// isLoadingError heißt: noch nie Daten. Ein gescheitertes Nachladen lässt die
// Seite samt Getipptem stehen.
export interface QueryResult<T> {
  isPending: boolean
  isLoadingError: boolean
  refetch: UseQueryResult<T>['refetch']
}

// Service-Hooks melden nur, dass noch nie Daten da waren. Eine gescheiterte
// Aktualisierung lässt das Bild stehen und zeigt das VerbindungsBanner.
export interface ServiceQueryResult<T> {
  isPending: boolean
  isLoadingError: boolean
  refetch: UseQueryResult<T>['refetch']
}

// Danach ist die Störung dauerhaft genug, um sie der Helferin zu melden.
const MAX_WIEDERHOLUNGEN = 2

const queryFehlerMeldung =
  'Daten konnten nicht geladen werden. Bitte Verbindung prüfen und erneut versuchen.'

// Als `meta` einer Query gesetzt, unterdrückt dieses Flag den globalen
// Fehler-Toast: Eine dauerhaft weiterlaufende Hintergrundabfrage würde im
// Funkloch sonst alle 30 Sekunden melden, ohne dass jemand reagieren kann.
export const OHNE_FEHLER_TOAST = { ohneFehlerToast: true }

// `meta` der Service-Abfragen: Statt des Toasts zeigt sie das VerbindungsBanner.
export const SERVICE_ABFRAGE = { ...OHNE_FEHLER_TOAST, serviceAbfrage: true }

// Wiederholt nur, was beim nächsten Versuch anders ausgehen kann: Netzfehler
// und Serverfehler ab 500. Ein 4xx (Validierung, Berechtigung, Konflikt) und
// ein ResponseBodyError stehen schon beim ersten Versuch fest. Nach dem
// Zeitlimit hat die Helferin schon 10 s gewartet, zwei weitere wären zu viel.
function sollWiederholen(
  bisherigeWiederholungen: number,
  error: unknown,
): boolean {
  if (bisherigeWiederholungen >= MAX_WIEDERHOLUNGEN) {
    return false
  }

  if (error instanceof BackendError) {
    return error.status >= 500
  }

  if (error instanceof ResponseBodyError) {
    return false
  }

  if (error instanceof VerbindungsFehler) {
    return error.art === 'keine-verbindung'
  }

  return true
}

// Ohne diesen Fehler-Handler verschwinden Query-Fehler stumm und die Seiten
// zeigen Leer-Defaults (z. B. Saldo 0,00 €). Die feste Toast-ID bündelt
// mehrere gleichzeitig fehlschlagende Queries zu einem Toast.
export function createQueryClient(): QueryClient {
  return new QueryClient({
    // Nur für Lese-Queries: Ein wiederholter Schreibvorgang würde doppelt
    // buchen. Buchungen laufen über useActionSubmit an react-query vorbei;
    // einzige Mutation ist der DSFinV-K-Export.
    defaultOptions: {
      queries: {
        retry: sollWiederholen,
        // Sonst hält TanStack Query Abfragen offline an, und die Seite lädt endlos.
        networkMode: 'always',
        // `always` schaltet das Nachladen nach einem Funkloch sonst ab.
        refetchOnReconnect: true,
      },
    },
    queryCache: new QueryCache({
      onError: (error, query) => {
        console.error(error)

        if (query.meta?.ohneFehlerToast === true) return

        const referenz =
          error instanceof BackendError ? error.referenz : undefined
        toast.error(appendReferenz(queryFehlerMeldung, referenz), {
          id: 'query-fehler',
        })
      },
    }),
  })
}
