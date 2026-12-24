import { beforeEach, describe, expect, it, vi } from 'vitest'

import { VorgangsRegisterSingleton } from './VorgangsRegister'

beforeEach(() => {
  VorgangsRegisterSingleton.zuruecksetzen()
})

describe('VorgangsRegister', () => {
  it('beendet das Abo über den Rückgabewert', () => {
    const interessent = vi.fn<() => void>()
    const abbestellen = VorgangsRegisterSingleton.abonnieren(interessent)

    abbestellen()
    VorgangsRegisterSingleton.anmelden()

    expect(interessent).not.toHaveBeenCalled()
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(1)
  })
})
