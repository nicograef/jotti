import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'

import {
  BackendError,
  ResponseBodyError,
  VerbindungsFehler,
} from '@/lib/Backend'
import type { VorgangsSchluessel } from '@/lib/vorgangsAblage'
import { signIn, signOut } from '@/test/auth'

import { useVorgang, type Vorgang } from './use-vorgang'

const SCHLUESSEL: VorgangsSchluessel = { art: 'bestellung', tischId: 7 }

afterEach(() => {
  sessionStorage.clear()
  signOut()
})

describe('useVorgang', () => {
  it('beginnt mit einer neu gefüllten Auswahl mit neuem Schlüssel und leerem Kommentar', () => {
    const { result } = renderHook(() => useVorgang<number>(SCHLUESSEL))
    act(() => {
      result.current.steuerung.add(1)
    })
    act(() => {
      result.current.setKommentar('Ohne Zwiebeln')
    })
    const ersterVorgang = result.current.vorgangId

    act(() => {
      result.current.steuerung.reset()
    })
    act(() => {
      result.current.steuerung.add(1)
    })

    expect(result.current.vorgangId).not.toBe(ersterVorgang)
    expect(result.current.kommentar).toBe('')
  })

  it('verwirft den Positionskommentar einer Variante, deren Menge auf null fällt', () => {
    const { result } = renderHook(() => useVorgang<number>(SCHLUESSEL))
    act(() => {
      result.current.steuerung.add(1)
      result.current.steuerung.add(2)
    })
    act(() => {
      result.current.setPositionsKommentar(1, 'ohne Kümmel')
    })
    act(() => {
      result.current.steuerung.remove(1)
    })
    act(() => {
      result.current.steuerung.add(1)
    })

    expect(result.current.positionsKommentare[1] ?? '').toBe('')
  })

  it('leert die Positionskommentare mit der Auswahl', () => {
    const { result } = renderHook(() => useVorgang<number>(SCHLUESSEL))
    act(() => {
      result.current.steuerung.add(1)
    })
    act(() => {
      result.current.setPositionsKommentar(1, 'ohne Kümmel')
    })
    expect(result.current.positionsKommentare).toEqual({ 1: 'ohne Kümmel' })

    act(() => {
      result.current.steuerung.reset()
    })
    act(() => {
      result.current.steuerung.add(1)
    })

    expect(result.current.positionsKommentare).toEqual({})
  })
})

type Ausgang = 'gelingt' | Error

// Schickt `inhalt` ab und liefert, was beim Server ankam.
async function sende(
  vorgang: { current: Vorgang<number> },
  inhalt: unknown,
  ausgang: Ausgang,
) {
  const angekommen = { vorgangId: '', inhalt: null as unknown }
  await act(async () => {
    await vorgang.current
      .absenden(inhalt, (vorgangId, gesendet) => {
        angekommen.vorgangId = vorgangId
        angekommen.inhalt = gesendet
        return ausgang === 'gelingt'
          ? Promise.resolve()
          : Promise.reject(ausgang)
      })
      .catch(() => undefined)
  })
  return angekommen
}

const VERLOREN = new VerbindungsFehler('keine-antwort')

function mitEinemStueck() {
  const { result, unmount } = renderHook(() => useVorgang<number>(SCHLUESSEL))
  act(() => {
    result.current.steuerung.add(1)
  })
  return { result, unmount }
}

describe('useVorgang nach einem Versuch', () => {
  it.each<[string, Error]>([
    ['keine Verbindung', new VerbindungsFehler('keine-verbindung')],
    ['keine Antwort', VERLOREN],
    ['5xx', new BackendError(502, 'unknown')],
    ['unlesbare Antwort', new ResponseBodyError('kaputt')],
  ])(
    'sperrt bei „%s" die Auswahl und wiederholt Schlüssel und Inhalt',
    async (_fall, fehler) => {
      const { result } = mitEinemStueck()
      const erster = await sende(result, { menge: 1 }, fehler)

      expect(result.current.zustand).toBe('ungeklaert')
      act(() => {
        result.current.steuerung.add(1)
        result.current.steuerung.setAll({ 1: 5 })
        result.current.setPositionsKommentar(1, 'scharf')
      })
      act(() => {
        result.current.steuerung.remove(1)
      })
      expect(result.current.steuerung.mengen).toEqual({ 1: 1 })
      expect(result.current.positionsKommentare).toEqual({})

      const zweiter = await sende(result, { menge: 9 }, 'gelingt')
      expect(zweiter).toEqual({
        vorgangId: erster.vorgangId,
        inhalt: { menge: 1 },
      })
      expect(result.current.zustand).toBe('frei')
    },
  )

  it('gibt die Auswahl nach einer klaren Abweisung mit neuem Schlüssel frei', async () => {
    const { result } = mitEinemStueck()
    const erster = await sende(result, { menge: 1 }, VERLOREN)
    await sende(result, { menge: 1 }, new BackendError(409, 'conflict'))

    expect(result.current.zustand).toBe('frei')
    act(() => {
      result.current.steuerung.add(1)
    })
    expect(result.current.steuerung.mengen).toEqual({ 1: 2 })
    const danach = await sende(result, { menge: 2 }, 'gelingt')
    expect(danach.inhalt).toEqual({ menge: 2 })
    expect(danach.vorgangId).not.toBe(erster.vorgangId)
  })

  // Diese Antworten fallen, bevor der Server den Schlüssel sucht.
  it.each([
    [401, 'unauthorized'],
    [429, 'rate_limited'],
    [409, 'kasse_nicht_geoeffnet'],
  ])(
    'lässt %i %s einen ungeklärten Versuch ungeklärt',
    async (status, code) => {
      const abweisung = new BackendError(status, code)
      const { result } = mitEinemStueck()
      await sende(result, { menge: 1 }, abweisung)
      expect(result.current.zustand).toBe('frei')

      await sende(result, { menge: 1 }, VERLOREN)
      await sende(result, { menge: 1 }, abweisung)
      expect(result.current.zustand).toBe('ungeklaert')
    },
  )
})

// Ein neues Einhängen steht für die neu geladene Seite: Es liest nur die Ablage.
function neuGeladen() {
  return renderHook(() => useVorgang<number>(SCHLUESSEL)).result
}

// Zwei Stück mit Kommentaren, abgeschickt, Antwort ausgeblieben.
async function abgeschickt() {
  signIn({ userId: 1 })
  const { result, unmount } = mitEinemStueck()
  act(() => {
    result.current.steuerung.add(1)
    result.current.setKommentar('ohne Eis')
    result.current.setPositionsKommentar(1, 'scharf')
  })
  const { vorgangId } = await sende(result, { menge: 2 }, VERLOREN)
  return { result, unmount, vorgangId }
}

describe('useVorgang nach dem Neuladen', () => {
  it('stellt Auswahl, Kommentar und Schlüssel nach dem Neuladen wieder her', async () => {
    const { unmount, vorgangId } = await abgeschickt()
    unmount()

    const result = neuGeladen()

    expect(result.current.steuerung.mengen).toEqual({ 1: 2 })
    expect(result.current.kommentar).toBe('ohne Eis')
    expect(result.current.positionsKommentare).toEqual({ 1: 'scharf' })
    expect(result.current.zustand).toBe('ungeklaert')
    expect(await sende(result, { menge: 1 }, 'gelingt')).toEqual({
      vorgangId,
      inhalt: { menge: 2 },
    })
  })

  // Ein duplizierter Tab liest dieselbe Ablage.
  it('gibt einem noch nicht gesendeten Vorgang je Tab einen eigenen Schlüssel', () => {
    signIn({ userId: 1 })
    mitEinemStueck()

    expect(neuGeladen().current.vorgangId).not.toBe(
      neuGeladen().current.vorgangId,
    )
  })

  it('beginnt leer, wenn die Auswahl vor dem Neuladen geleert wurde', () => {
    signIn({ userId: 1 })
    const { result, unmount } = mitEinemStueck()
    act(() => {
      result.current.steuerung.remove(1)
    })
    unmount()

    expect(neuGeladen().current.steuerung.mengen).toEqual({})
  })

  it('beginnt leer, wenn die Buchung erst nach dem Verlassen der Seite gelingt', async () => {
    const { result, unmount } = await abgeschickt()
    const { reset } = result.current.steuerung
    unmount()
    // Ein anderer Helfer hat sich inzwischen angemeldet.
    signIn({ userId: 2 })
    reset()

    signIn({ userId: 1 })
    expect(neuGeladen().current.steuerung.mengen).toEqual({})
  })

  it('leert auch eine wiederhergestellte, unveränderte Auswahl nach dem Verlassen', () => {
    signIn({ userId: 1 })
    mitEinemStueck().unmount()
    const { result, unmount } = renderHook(() => useVorgang<number>(SCHLUESSEL))
    const { reset } = result.current.steuerung
    unmount()
    reset()

    expect(neuGeladen().current.steuerung.mengen).toEqual({})
  })

  it('lässt einen neueren Vorgang liegen, wenn eine alte Buchung spät gelingt', async () => {
    const { result, unmount } = await abgeschickt()
    const { reset } = result.current.steuerung
    unmount()
    const neue = neuGeladen()
    await sende(neue, null, 'gelingt')
    act(() => {
      neue.current.steuerung.reset()
    })
    act(() => {
      neue.current.steuerung.add(2)
    })
    reset()

    expect(neuGeladen().current.steuerung.mengen).toEqual({ 2: 1 })
  })
})
