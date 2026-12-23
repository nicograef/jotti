import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { signIn, signOut } from '@/test/auth'

import {
  type AbgelegterVorgang,
  leseVorgang,
  loescheVorgang,
  schreibeVorgang,
  type VorgangsSchluessel,
} from './vorgangsAblage'

const schluessel: VorgangsSchluessel = { art: 'bestellung', tischId: 7 }
const KEY = 'JOTTI_VORGANG:1:bestellung:7'

const vorgang: AbgelegterVorgang = {
  mengen: { 11: 2 },
  vorgangId: '00000000-0000-4000-8000-000000000001',
  letzterVersuch: '{"positionen":[]}',
  kommentar: 'ohne Eis',
  positionsKommentare: { 11: 'scharf' },
}

beforeEach(() => {
  signIn({ userId: 1 })
  vi.useFakeTimers({ now: new Date('2026-06-08T10:00:00Z') })
})

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
  sessionStorage.clear()
  signOut()
})

describe('vorgangsAblage', () => {
  it('liefert einen abgelegten Vorgang bis 12 Stunden nach der letzten Änderung', () => {
    schreibeVorgang(schluessel, vorgang)
    expect(sessionStorage.getItem(KEY)).not.toBeNull()

    vi.setSystemTime(new Date('2026-06-08T22:00:00Z'))
    expect(leseVorgang(schluessel)).toEqual(vorgang)

    vi.setSystemTime(new Date('2026-06-08T22:00:01Z'))
    expect(leseVorgang(schluessel)).toBeNull()
    expect(sessionStorage.getItem(KEY)).toBeNull()
  })

  it('trennt Benutzer, Tische und Arten', () => {
    schreibeVorgang(schluessel, vorgang)

    expect(leseVorgang({ art: 'bestellung', tischId: 8 })).toBeNull()
    expect(leseVorgang({ art: 'zahlung', tischId: 7 })).toBeNull()
    signIn({ userId: 2 })
    expect(leseVorgang(schluessel)).toBeNull()

    signIn({ userId: 1 })
    expect(leseVorgang(schluessel)).toEqual(vorgang)
  })

  it.each([
    ['kein JSON', '{kaputt'],
    ['ein fehlendes Feld', JSON.stringify({ mengen: { 11: 1 } })],
    [
      'eine leere Auswahl',
      JSON.stringify({ ...vorgang, mengen: { 11: 0 }, zeitpunkt: 1 }),
    ],
    [
      'eine negative Menge',
      JSON.stringify({ ...vorgang, mengen: { 11: -1 }, zeitpunkt: 1 }),
    ],
  ])('verwirft und löscht %s', (_fall, text) => {
    vi.setSystemTime(1)
    vi.spyOn(console, 'error').mockImplementation(() => undefined)
    sessionStorage.setItem(KEY, text)

    expect(leseVorgang(schluessel)).toBeNull()
    expect(sessionStorage.getItem(KEY)).toBeNull()
  })

  it('legt ohne angemeldeten Benutzer nichts ab', () => {
    signOut()
    schreibeVorgang(schluessel, vorgang)

    expect(sessionStorage).toHaveLength(0)
  })

  it('arbeitet bei gesperrtem Speicher ohne Ablage weiter', () => {
    vi.spyOn(console, 'error').mockImplementation(() => undefined)
    vi.stubGlobal('sessionStorage', undefined)
    try {
      schreibeVorgang(schluessel, vorgang)
      loescheVorgang(schluessel)
      expect(leseVorgang(schluessel)).toBeNull()
    } finally {
      vi.unstubAllGlobals()
    }
  })
})
