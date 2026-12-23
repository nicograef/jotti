import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'

import type { VorgangsSchluessel } from '@/lib/vorgangsAblage'
import { signIn, signOut } from '@/test/auth'

import { useVorgang } from './use-vorgang'

const SCHLUESSEL: VorgangsSchluessel = { art: 'bestellung', tischId: 7 }

afterEach(() => {
  sessionStorage.clear()
  signOut()
})

describe('useVorgang', () => {
  it('behält den Schlüssel über einen Retry mit gleichem Inhalt', () => {
    const { result } = renderHook(() => useVorgang<number>(SCHLUESSEL))
    act(() => {
      result.current.steuerung.add(1)
    })

    let erster = ''
    let zweiter = ''
    act(() => {
      erster = result.current.schluesselFuer({ positionen: [1] })
    })
    act(() => {
      zweiter = result.current.schluesselFuer({ positionen: [1] })
    })

    expect(zweiter).toBe(erster)
  })

  it('erneuert den Schlüssel, wenn sich der Inhalt nach einem Versuch ändert', () => {
    const { result } = renderHook(() => useVorgang<number>(SCHLUESSEL))
    act(() => {
      result.current.steuerung.add(1)
    })

    let erster = ''
    let geaendert = ''
    act(() => {
      erster = result.current.schluesselFuer({ kommentar: '' })
    })
    act(() => {
      geaendert = result.current.schluesselFuer({ kommentar: 'Ohne Zwiebeln' })
    })

    expect(geaendert).not.toBe(erster)
    expect(result.current.vorgangId).toBe(geaendert)
  })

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

// Ein neues Einhängen steht für die neu geladene Seite: Es liest nur die Ablage.
function neuGeladen() {
  return renderHook(() => useVorgang<number>(SCHLUESSEL)).result
}

describe('useVorgang nach dem Neuladen', () => {
  const inhalt = { positionen: [{ varianteId: 1, menge: 2 }] }

  // Zwei Stück mit Kommentaren, abgeschickt, Antwort ausgeblieben.
  function abgeschickt() {
    const { result, unmount } = renderHook(() => useVorgang<number>(SCHLUESSEL))
    act(() => {
      result.current.steuerung.add(1)
      result.current.steuerung.add(1)
    })
    act(() => {
      result.current.setKommentar('ohne Eis')
      result.current.setPositionsKommentar(1, 'scharf')
    })
    let vorgangId = ''
    act(() => {
      vorgangId = result.current.schluesselFuer(inhalt)
    })
    return { result, unmount, vorgangId }
  }

  it('stellt Auswahl, Kommentar und Schlüssel nach dem Neuladen wieder her', () => {
    signIn({ userId: 1 })
    const { unmount, vorgangId } = abgeschickt()
    unmount()

    const result = neuGeladen()

    expect(result.current.steuerung.mengen).toEqual({ 1: 2 })
    expect(result.current.kommentar).toBe('ohne Eis')
    expect(result.current.positionsKommentare).toEqual({ 1: 'scharf' })
    expect(result.current.versuchOffen).toBe(true)

    let wiederholt = ''
    let geaendert = ''
    act(() => {
      wiederholt = result.current.schluesselFuer(inhalt)
    })
    act(() => {
      geaendert = result.current.schluesselFuer({ positionen: [] })
    })
    expect(wiederholt).toBe(vorgangId)
    expect(geaendert).not.toBe(vorgangId)
  })

  it('beginnt leer, wenn die Auswahl vor dem Neuladen geleert wurde', () => {
    signIn({ userId: 1 })
    const { result, unmount } = abgeschickt()
    act(() => {
      result.current.steuerung.remove(1)
    })
    act(() => {
      result.current.steuerung.remove(1)
    })
    unmount()

    expect(neuGeladen().current.steuerung.mengen).toEqual({})
  })

  it('beginnt leer, wenn die Buchung erst nach dem Verlassen der Seite gelingt', () => {
    signIn({ userId: 1 })
    const { result, unmount } = abgeschickt()
    const { reset } = result.current.steuerung
    unmount()
    reset()

    expect(neuGeladen().current.steuerung.mengen).toEqual({})
  })
})
