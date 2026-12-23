import { onlineManager } from '@tanstack/react-query'
import { toast } from 'sonner'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { BackendError, ResponseBodyError, VerbindungsFehler } from './Backend'
import { createQueryClient, SERVICE_ABFRAGE } from './queryClient'

vi.mock('sonner', () => ({
  toast: { error: vi.fn<typeof toast.error>() },
}))

beforeEach(() => {
  vi.spyOn(console, 'error').mockImplementation(() => undefined)
})

afterEach(() => {
  onlineManager.setOnline(true)
  vi.clearAllMocks()
  vi.restoreAllMocks()
})

// Führt eine Lese-Query mit den echten Client-Defaults aus und zählt die
// Aufrufe. `retryDelay: 0` kürzt nur die Wartezeit, nicht die Politik.
async function zaehleVersuche(fehler: Error): Promise<number> {
  let versuche = 0

  await expect(
    createQueryClient().query({
      queryKey: ['versuche'],
      queryFn: () => {
        versuche += 1
        return Promise.reject(fehler)
      },
      retryDelay: 0,
    }),
  ).rejects.toBe(fehler)

  return versuche
}

describe('createQueryClient Wiederholungen', () => {
  // Steht schon beim ersten Versuch fest — die Meldung soll sofort kommen.
  it('wiederholt einen 4xx-Fehler nicht', async () => {
    expect(await zaehleVersuche(new BackendError(409, 'conflict'))).toBe(1)
  })

  it('wiederholt einen ResponseBodyError nicht', async () => {
    expect(await zaehleVersuche(new ResponseBodyError('Schema verletzt'))).toBe(
      1,
    )
  })

  it('wiederholt einen Netzfehler zweimal', async () => {
    expect(
      await zaehleVersuche(new VerbindungsFehler('keine-verbindung')),
    ).toBe(3)
  })

  it('wiederholt nach dem Zeitlimit nicht', async () => {
    expect(await zaehleVersuche(new VerbindungsFehler('keine-antwort'))).toBe(1)
  })

  it('wiederholt einen Serverfehler ab Status 500 zweimal', async () => {
    expect(
      await zaehleVersuche(new BackendError(500, 'internal_server_error')),
    ).toBe(3)
  })
})

describe('createQueryClient offline', () => {
  it('meldet offline einen Fehler statt zu warten', async () => {
    onlineManager.setOnline(false)

    expect(
      await zaehleVersuche(new VerbindungsFehler('keine-verbindung')),
    ).toBe(3)
  })
})

describe('createQueryClient Fehler-Toast', () => {
  it('schweigt bei einer Service-Abfrage, die das Banner meldet', async () => {
    await expect(
      createQueryClient().query({
        queryKey: ['service'],
        queryFn: () => Promise.reject(new Error('Netzabbruch')),
        meta: SERVICE_ABFRAGE,
        retry: false,
      }),
    ).rejects.toThrow('Netzabbruch')

    expect(toast.error).not.toHaveBeenCalled()
  })

  it('zeigt bei einem Query-Fehler einen globalen Fehler-Toast', async () => {
    const queryClient = createQueryClient()

    await expect(
      queryClient.query({
        queryKey: ['test-query'],
        queryFn: () => Promise.reject(new Error('Netzabbruch')),
        retry: false,
      }),
    ).rejects.toThrow('Netzabbruch')

    expect(toast.error).toHaveBeenCalledWith(
      'Daten konnten nicht geladen werden. Bitte Verbindung prüfen und erneut versuchen.',
      { id: 'query-fehler' },
    )
  })

  it('zeigt die Korrelations-ID, wenn die Antwort eine liefert', async () => {
    const queryClient = createQueryClient()

    await expect(
      queryClient.query({
        queryKey: ['test-query-referenz'],
        queryFn: () =>
          Promise.reject(
            new BackendError(500, 'internal_server_error', undefined, 'a1b2c3'),
          ),
        retry: false,
      }),
    ).rejects.toBeInstanceOf(BackendError)

    expect(toast.error).toHaveBeenCalledWith(
      'Daten konnten nicht geladen werden. Bitte Verbindung prüfen und erneut versuchen. Referenz: a1b2c3',
      { id: 'query-fehler' },
    )
  })

  it('bleibt ohne Korrelations-ID unverändert lesbar', async () => {
    const queryClient = createQueryClient()

    await expect(
      queryClient.query({
        queryKey: ['test-query-ohne-referenz'],
        queryFn: () =>
          Promise.reject(new BackendError(500, 'internal_server_error')),
        retry: false,
      }),
    ).rejects.toBeInstanceOf(BackendError)

    expect(toast.error).toHaveBeenCalledWith(
      'Daten konnten nicht geladen werden. Bitte Verbindung prüfen und erneut versuchen.',
      { id: 'query-fehler' },
    )
  })
})
