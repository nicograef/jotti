import { createMemoryRouter } from 'react-router'
import { toast } from 'sonner'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { signIn, signOut } from '@/test/auth'

import { getArbeitsmodus } from './lib/arbeitsmodus'
import type { UserRole } from './lib/identity'
import {
  AdminGuard,
  AuthRedirect,
  ServiceDirektverkaufLoader,
  ServiceGuard,
  ServiceIndexRedirect,
  ServiceTischauswahlLoader,
  ServiceTischGuard,
} from './routes'

vi.mock('sonner', () => ({
  toast: { info: vi.fn<typeof toast.info>() },
}))

function locationOf(result: unknown): string {
  expect(result).toBeInstanceOf(Response)
  if (!(result instanceof Response)) {
    throw new Error('Expected redirect response')
  }
  expect(result.status).toBe(302)
  return result.headers.get('Location') ?? ''
}

describe('ServiceTischGuard', () => {
  beforeEach(() => {
    localStorage.clear()
  })

  it('redirects to table selection for invalid tischId', () => {
    // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- the guard reads only params
    const result = ServiceTischGuard({
      params: { tischId: 'abc' },
    } as never)

    expect(locationOf(result)).toBe('/service/tische')
  })

  it('allows valid positive integer tischId and persists Tischservice', () => {
    ServiceDirektverkaufLoader()

    // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- the guard reads only params
    const result = ServiceTischGuard({
      params: { tischId: '12' },
    } as never)

    expect(result).toBeUndefined()
    expect(getArbeitsmodus()).toBe('tischservice')
  })
})

describe('ServiceIndexRedirect', () => {
  beforeEach(() => {
    localStorage.clear()
  })

  it('leitet ohne Präferenz auf die Tischauswahl', () => {
    expect(locationOf(ServiceIndexRedirect())).toBe('tische')
  })

  it('leitet bei gespeichertem Direktverkauf auf den Direktverkauf', () => {
    ServiceDirektverkaufLoader()

    expect(locationOf(ServiceIndexRedirect())).toBe('direktverkauf')
  })

  it('leitet bei gespeichertem Tischservice auf die Tischauswahl', () => {
    ServiceDirektverkaufLoader()
    ServiceTischauswahlLoader()

    expect(locationOf(ServiceIndexRedirect())).toBe('tische')
  })
})

function anmelden(role: UserRole | 'none') {
  if (role === 'none') signOut()
  else signIn({ role })
}

function zielVon(result: unknown): string | undefined {
  return result === undefined ? undefined : locationOf(result)
}

describe('Rollen-Guards', () => {
  beforeEach(() => {
    vi.mocked(toast.info).mockClear()
    window.history.replaceState(null, '', '/')
    localStorage.clear()
    signOut()
  })

  it.each([
    ['none', '/'],
    ['service', '/'],
    ['serviceleitung', '/'],
    ['admin', undefined],
  ] as const)('AdminGuard für %s leitet auf %s', (role, ziel) => {
    anmelden(role)

    expect(zielVon(AdminGuard())).toBe(ziel)
  })

  it.each([
    ['none', '/'],
    ['service', undefined],
  ] as const)('ServiceGuard für %s leitet auf %s', (role, ziel) => {
    anmelden(role)

    expect(zielVon(ServiceGuard())).toBe(ziel)
  })

  it.each([
    ['none', undefined],
    ['service', '/service'],
    ['serviceleitung', '/service'],
    ['admin', '/admin'],
  ] as const)('AuthRedirect für %s leitet auf %s', (role, ziel) => {
    anmelden(role)

    expect(zielVon(AuthRedirect())).toBe(ziel)
  })

  it('lässt den Einmalcode eines Angemeldeten nicht im Verlauf stehen', async () => {
    anmelden('admin')

    const router = createMemoryRouter(
      [{ path: '/set-password', loader: AuthRedirect }, { path: '/admin' }],
      { initialEntries: ['/set-password#benutzer=admin&code=123456'] },
    )

    await vi.waitFor(() => {
      expect(router.state.location.pathname).toBe('/admin')
    })
    expect(router.state.historyAction).toBe('REPLACE')
  })

  it.each([
    ['service', '/set-password#benutzer=petra&code=123456', 1],
    ['service', '/set-password', 0],
    ['service', '/login#benutzer=petra&code=123456', 0],
    ['none', '/set-password#benutzer=petra&code=123456', 0],
  ] as const)(
    'AuthRedirect für %s auf %s meldet die fremde Anmeldung %i-mal',
    (role, adresse, anzahl) => {
      anmelden(role)
      window.history.replaceState(null, '', adresse)

      AuthRedirect()

      expect(vi.mocked(toast.info).mock.calls).toEqual(
        Array.from({ length: anzahl }, () => [
          'Hier ist noch jemand angemeldet. Melde dich zuerst ab.',
        ]),
      )
    },
  )
})
