import { afterEach, describe, expect, it, vi } from 'vitest'
import { z } from 'zod'

import { AuthSingleton } from './Auth'
import {
  Backend,
  BackendError,
  ResponseBodyError,
  VerbindungsFehler,
} from './Backend'

const dummyTokenGetter = {
  getToken(): string | null {
    return null
  },
}

function createClient() {
  return new Backend('/api', dummyTokenGetter)
}

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('Backend.post', () => {
  it('logs the user out on 401, e.g. for an expired token', async () => {
    // jsdom kann die Redirect-Navigation nicht ausführen und loggt einen Fehler.
    vi.spyOn(console, 'error').mockImplementation(() => undefined)
    const logoutSpy = vi.spyOn(AuthSingleton, 'logout')
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(JSON.stringify({ code: 'invalid_jwt' }), {
          status: 401,
          headers: { 'Content-Type': 'application/json' },
        }),
      ),
    )

    const backend = createClient()

    await expect(backend.post('service/foo', {})).rejects.toMatchObject({
      status: 401,
      code: 'unauthorized',
    })
    expect(logoutSpy).toHaveBeenCalled()
  })

  it('merkt sich bei 401 die Seite für die Rückkehr', async () => {
    const location = { pathname: '/service/tische/12', href: '' }
    vi.stubGlobal('location', location)
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(new Response(null, { status: 401 })),
    )

    await expect(createClient().post('service/foo', {})).rejects.toMatchObject({
      status: 401,
    })
    expect(location.href).toBe(
      '/login?abgelaufen=1&weiter=%2Fservice%2Ftische%2F12',
    )
  })

  it('throws BackendError with backend code/details from JSON error payload', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(
          JSON.stringify({ code: 'validation_failed', details: 'x' }),
          {
            status: 400,
            headers: { 'Content-Type': 'application/json' },
          },
        ),
      ),
    )

    const backend = createClient()

    await expect(
      backend.post('service/foo', {}, z.object({ ok: z.boolean() })),
    ).rejects.toMatchObject({
      status: 400,
      code: 'validation_failed',
      message: 'BackendError: validation_failed - x',
    })
  })

  it('throws unknown BackendError for non-JSON error payloads', async () => {
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockImplementation(
          () => new Response('<html>upstream error</html>', { status: 502 }),
        ),
    )

    const backend = createClient()
    const request = backend.post(
      'service/foo',
      {},
      z.object({ ok: z.boolean() }),
    )

    await expect(request).rejects.toBeInstanceOf(BackendError)
    await expect(request).rejects.toMatchObject({
      status: 502,
      code: 'unknown',
    })
    await expect(request).rejects.toThrow('upstream error')
  })

  it('exposes the X-Correlation-ID response header as referenz on BackendError', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(JSON.stringify({ code: 'internal_server_error' }), {
          status: 500,
          headers: {
            'Content-Type': 'application/json',
            'X-Correlation-ID': 'abc12345',
          },
        }),
      ),
    )

    const backend = createClient()

    await expect(backend.post('service/foo', {})).rejects.toMatchObject({
      status: 500,
      code: 'internal_server_error',
      referenz: 'abc12345',
    })
  })

  it('accepts non-string error details and exposes them on BackendError', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(
          JSON.stringify({
            code: 'validation_error',
            details: { name: ['Name ist erforderlich'] },
          }),
          {
            status: 400,
            headers: { 'Content-Type': 'application/json' },
          },
        ),
      ),
    )

    const backend = createClient()

    await expect(
      backend.post('service/foo', {}, z.object({ ok: z.boolean() })),
    ).rejects.toMatchObject({
      status: 400,
      code: 'validation_error',
      details: { name: ['Name ist erforderlich'] },
    })
  })

  it('includes endpoint and issue path for response schema mismatch without leaking values', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => undefined)
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(
          JSON.stringify({
            unbezahltePositionen: [
              { steuersatz: 'SECRET', secretToken: 'SECRET' },
            ],
          }),
          {
            status: 200,
            headers: { 'Content-Type': 'application/json' },
          },
        ),
      ),
    )

    const backend = createClient()
    const request = backend.post(
      'service/get-tisch-state',
      {},
      z.object({
        unbezahltePositionen: z.array(
          z.object({
            steuersatz: z.number().int(),
          }),
        ),
      }),
    )

    await expect(request).rejects.toBeInstanceOf(ResponseBodyError)
    await expect(request).rejects.toThrow(
      'Response of service/get-tisch-state is invalid: unbezahltePositionen[0].steuersatz (invalid_type)',
    )

    await expect(request).rejects.not.toThrow('SECRET')
  })
})

// Answers headers at once with `sofortKopf`, then hangs until the client aborts.
function haengenderFetch(sofortKopf: boolean) {
  return vi.fn<typeof fetch>((_url, init) => {
    const abbruch = new Promise<never>((_resolve, reject) => {
      init?.signal?.addEventListener('abort', () => {
        reject(new DOMException('aborted', 'AbortError'))
      })
    })
    if (!sofortKopf) return abbruch
    const response = new Response(null, { status: 200 })
    vi.spyOn(response, 'json').mockReturnValue(abbruch)
    return Promise.resolve(response)
  })
}

describe('Backend Zeitlimit', () => {
  it.each([
    ['ohne Antwort', false],
    ['bei hängendem Inhalt', true],
  ])(
    'bricht Service-Aufrufe, Anmeldung und Erreichbarkeitsprüfung nach 10 s ab, sonst nichts (%s)',
    async (_fall, sofortKopf) => {
      vi.useFakeTimers()
      vi.stubGlobal('fetch', haengenderFetch(sofortKopf))
      const ausgang = new Map<string, unknown>()
      for (const endpoint of [
        'service/a',
        'serviceleitung/b',
        'health',
        'auth/login',
        'auth/set-password',
        'admin/c',
      ]) {
        createClient()
          .post(endpoint, {}, z.object({}))
          .catch((error: unknown) => ausgang.set(endpoint, error))
      }

      await vi.advanceTimersByTimeAsync(9_999)
      expect(ausgang.size).toBe(0)

      await vi.advanceTimersByTimeAsync(1)
      expect([...ausgang.keys()]).toEqual([
        'service/a',
        'serviceleitung/b',
        'health',
        'auth/login',
      ])
      for (const fehler of ausgang.values()) {
        expect(fehler).toBeInstanceOf(VerbindungsFehler)
        expect(fehler).toMatchObject({ art: 'keine-antwort' })
      }

      await vi.advanceTimersByTimeAsync(600_000)
      expect(ausgang.has('auth/set-password')).toBe(false)
      expect(ausgang.has('admin/c')).toBe(false)
    },
  )

  it('meldet einen gescheiterten fetch als keine Verbindung', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockRejectedValue(new TypeError('Failed to fetch')),
    )

    await expect(createClient().post('admin/foo', {})).rejects.toMatchObject({
      art: 'keine-verbindung',
    })
  })
})
