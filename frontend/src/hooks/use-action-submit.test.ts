import { act, renderHook } from '@testing-library/react'
import { toast } from 'sonner'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { BackendError } from '@/lib/Backend'
import { VorgangsRegisterSingleton } from '@/lib/VorgangsRegister'

import { useActionSubmit } from './use-action-submit'

vi.mock('sonner', () => ({
  toast: { error: vi.fn<typeof toast.error>() },
}))

// Buchung, die erst auf Kommando endet — nur so ist „läuft noch" prüfbar.
function steuerbareBuchung() {
  let abschliessen!: () => void
  let scheitern!: (fehler: Error) => void
  const lauf = new Promise<void>((resolve, reject) => {
    abschliessen = resolve
    scheitern = reject
  })
  return { lauf: () => lauf, abschliessen, scheitern }
}

beforeEach(() => {
  VorgangsRegisterSingleton.zuruecksetzen()
  // Die Fehlschlag-Pfade protokollieren; das gehört nicht in die Testausgabe.
  vi.spyOn(console, 'error').mockImplementation(() => undefined)
})

afterEach(() => {
  vi.clearAllMocks()
  vi.restoreAllMocks()
})

describe('useActionSubmit im Vorgangs-Register', () => {
  it('meldet die laufende Buchung und gibt sie nach Erfolg frei', async () => {
    const buchung = steuerbareBuchung()
    const { result } = renderHook(() =>
      useActionSubmit({ actionLabel: 'Bestellung aufnehmen' }),
    )

    let lauf!: Promise<boolean>
    act(() => {
      lauf = result.current.run(buchung.lauf)
    })
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(1)

    await act(async () => {
      buchung.abschliessen()
      await lauf
    })
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)
  })

  // Ein Fehlschlag meldet sich sichtbar und täuscht keinen Erfolg vor.
  it('meldet einen Fehlschlag, gibt die Buchung frei und ruft onSuccess nicht', async () => {
    const buchung = steuerbareBuchung()
    const onSuccess = vi.fn<() => void>()
    const { result } = renderHook(() =>
      useActionSubmit({ actionLabel: 'Zahlung kassieren', onSuccess }),
    )

    let lauf!: Promise<boolean>
    act(() => {
      lauf = result.current.run(buchung.lauf)
    })
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(1)

    await act(async () => {
      buchung.scheitern(new Error('Netzabbruch'))
      await lauf
    })
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)
    expect(toast.error).toHaveBeenCalledWith(
      'Zahlung kassieren fehlgeschlagen. Bitte erneut versuchen.',
    )
    expect(onSuccess).not.toHaveBeenCalled()
  })

  it('gibt eine noch laufende Buchung beim Aushängen frei', async () => {
    const buchung = steuerbareBuchung()
    const { result, unmount } = renderHook(() =>
      useActionSubmit({ actionLabel: 'Bestellung aufnehmen' }),
    )

    let lauf!: Promise<boolean>
    act(() => {
      lauf = result.current.run(buchung.lauf)
    })
    unmount()

    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)

    // Die Antwort trifft nach dem Aushängen ein und darf nichts nachtragen.
    await act(async () => {
      buchung.abschliessen()
      await lauf
    })
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)
  })
})

describe('useActionSubmit mit onCode', () => {
  it('übergibt einen abgefangenen Code an seinen Handler statt an Toast und onError', async () => {
    const handler = vi.fn<(error: BackendError) => void>()
    const onError = vi.fn<(error: unknown) => void>()
    const fehler = new BackendError(409, 'signaturen_ausstehend')
    const { result } = renderHook(() =>
      useActionSubmit({
        actionLabel: 'Kasse abschließen',
        onCode: { signaturen_ausstehend: handler },
        onError,
      }),
    )

    await act(async () => {
      await result.current.run(() => Promise.reject(fehler))
    })

    expect(handler).toHaveBeenCalledWith(fehler)
    expect(toast.error).not.toHaveBeenCalled()
    expect(onError).not.toHaveBeenCalled()
  })
})

describe('useActionSubmit mit fehlerImBlatt', () => {
  it('liefert den Text statt eines Toasts und leert ihn beim nächsten Versuch', async () => {
    const { result } = renderHook(() =>
      useActionSubmit({
        actionLabel: 'Zahlung kassieren',
        fehlerImBlatt: true,
      }),
    )

    await act(async () => {
      await result.current.run(() => Promise.reject(new Error('kaputt')))
    })
    expect(result.current.fehler).toBe(
      'Zahlung kassieren fehlgeschlagen. Bitte erneut versuchen.',
    )
    expect(toast.error).not.toHaveBeenCalled()

    await act(async () => {
      await result.current.run(() => Promise.resolve())
    })
    expect(result.current.fehler).toBeNull()
  })
})

describe('useActionSubmit meldet den Ausgang', () => {
  it('liefert true nach Erfolg und false nach einem Fehler', async () => {
    const { result } = renderHook(() =>
      useActionSubmit({ actionLabel: 'Drucker-IP speichern' }),
    )

    let erfolg: boolean | undefined
    let fehlschlag: boolean | undefined
    await act(async () => {
      erfolg = await result.current.run(() => Promise.resolve())
      fehlschlag = await result.current.run(() =>
        Promise.reject(new Error('kaputt')),
      )
    })

    expect(erfolg).toBe(true)
    expect(fehlschlag).toBe(false)
  })
})
