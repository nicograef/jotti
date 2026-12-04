import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { toast } from 'sonner'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { VorgangsRegisterSingleton } from '@/lib/VorgangsRegister'

import type { PositionRef } from './schemas'
import { VorgangStornoDrawer } from './VorgangStornoDrawer'

vi.mock('sonner', () => ({
  toast: {
    success: vi.fn<typeof toast.success>(),
    error: vi.fn<typeof toast.error>(),
  },
}))

beforeEach(() => {
  VorgangsRegisterSingleton.zuruecksetzen()
})

afterEach(() => {
  cleanup()
})

const position = {
  positionId: '22222222-2222-2222-2222-222222222222',
  varianteId: 1,
  produktName: 'Cola',
  varianteName: '0,5l',
  kategorie: 'getraenk' as const,
  steuersatz: 'regel' as const,
  einzelpreisCents: 500,
  menge: 2,
}

describe('VorgangStornoDrawer im Vorgangs-Register', () => {
  it('meldet den getippten Kommentar zusätzlich zur Positionsauswahl', async () => {
    const user = userEvent.setup()
    const { unmount } = render(
      <VorgangStornoDrawer
        bezeichnung="Verkauf"
        offenePositionen={[position]}
        stornieren={vi
          .fn<(positionen: PositionRef[], kommentar: string) => Promise<void>>()
          .mockResolvedValue(undefined)}
        onClose={vi.fn<() => void>()}
        onStorniert={vi.fn<() => void>()}
      />,
    )

    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)

    await user.type(
      screen.getByPlaceholderText('Kommentar (erforderlich)'),
      'Falsch kassiert',
    )
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(1)

    // Die Positionsauswahl meldet über useMengen einen zweiten Vorgang.
    await user.click(screen.getByRole('button', { name: /hinzufügen/ }))
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(2)

    unmount()
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)
  })
})
