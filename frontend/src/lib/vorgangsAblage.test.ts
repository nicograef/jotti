import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { signIn, signOut } from '@/test/auth'

import {
  type AbgelegterVorgang,
  leseVorgang,
  loescheVorgang,
  schreibeVorgang,
  speicherSchluessel,
} from './vorgangsAblage'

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
    schreibeVorgang(KEY, vorgang)
    expect(sessionStorage.getItem(KEY)).not.toBeNull()

    vi.setSystemTime(new Date('2026-06-08T22:00:00Z'))
    expect(leseVorgang(KEY)).toEqual(vorgang)

    vi.setSystemTime(new Date('2026-06-08T22:00:01Z'))
    expect(leseVorgang(KEY)).toBeNull()
    expect(sessionStorage.getItem(KEY)).toBeNull()
  })

  it('trennt Benutzer, Tische und Arten', () => {
    expect(speicherSchluessel({ art: 'bestellung', tischId: 7 })).toBe(KEY)
    expect(speicherSchluessel({ art: 'bestellung', tischId: 8 })).toBe(
      'JOTTI_VORGANG:1:bestellung:8',
    )
    expect(speicherSchluessel({ art: 'zahlung', tischId: 7 })).toBe(
      'JOTTI_VORGANG:1:zahlung:7',
    )
    signIn({ userId: 2 })
    expect(speicherSchluessel({ art: 'bestellung', tischId: 7 })).toBe(
      'JOTTI_VORGANG:2:bestellung:7',
    )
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

    expect(leseVorgang(KEY)).toBeNull()
    expect(sessionStorage.getItem(KEY)).toBeNull()
  })

  it('legt ohne angemeldeten Benutzer nichts ab', () => {
    signOut()
    schreibeVorgang(
      speicherSchluessel({ art: 'bestellung', tischId: 7 }),
      vorgang,
    )

    expect(sessionStorage).toHaveLength(0)
  })

  it('arbeitet bei gesperrtem Speicher ohne Ablage weiter', () => {
    vi.spyOn(console, 'error').mockImplementation(() => undefined)
    vi.stubGlobal('sessionStorage', undefined)
    try {
      schreibeVorgang(KEY, vorgang)
      loescheVorgang(KEY)
      expect(leseVorgang(KEY)).toBeNull()
    } finally {
      vi.unstubAllGlobals()
    }
  })
})
