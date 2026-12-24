import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { toast } from 'sonner'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { VorgangsRegisterSingleton } from '@/lib/VorgangsRegister'
import { FakeBackend } from '@/test/FakeBackend'
import { testPosition } from '@/test/fixtures'
import { renderWithBackend } from '@/test/render'

import type { Bestellung } from './Bestellung'
import { HistorieStornierungDrawer } from './HistorieStornierungDrawer'
import type { Tisch } from './Tisch'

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

const tisch: Tisch = { id: 1, name: 'Stammtisch', saldoCents: 0 }

const position = testPosition({
  positionId: '00000000-0000-0000-0000-000000000001',
  menge: 2,
})

const quelle: Bestellung = {
  art: 'bestellung',
  id: '00000000-0000-0000-0000-000000000042',
  userId: 1,
  userName: 'Nico',
  tischId: 1,
  positionen: [{ ...position, kommentar: '' }],
  gesamtPreisCents: 700,
  kommentar: '',
  aufgenommenAm: '2026-06-18T12:00:00Z',
  stornierbarePositionen: [position],
  umbuchbarePositionen: [position],
}

describe('HistorieStornierungDrawer', () => {
  it('rendert Positionsliste im DrawerBody; Pflicht-Kommentar und Buttons im sichtbaren Footer', () => {
    render(
      <HistorieStornierungDrawer
        tisch={tisch}
        quelle={quelle}
        onClose={vi.fn<() => void>()}
        onStornierungErteilt={vi.fn<() => void>()}
      />,
    )

    const dialog = screen.getByRole('dialog')
    const body = dialog.querySelector('[data-slot="drawer-body"]')
    const footer = dialog.querySelector('[data-slot="drawer-footer"]')
    expect(body).not.toBeNull()
    expect(footer).not.toBeNull()
    expect(body).toContainElement(screen.getByText(/Bratwurst/))
    const kommentar = screen.getByPlaceholderText('Kommentar (erforderlich)')
    expect(footer).toContainElement(kommentar)
    expect(body).not.toContainElement(kommentar)
    expect(body).not.toContainElement(
      screen.getByRole('button', { name: 'Stornierung erteilen' }),
    )
    expect(body).not.toContainElement(
      screen.getByRole('button', { name: 'Abbrechen' }),
    )
  })

  it('titelt menschenlesbar mit Vorgangstyp und Name statt UUID-Fragment', () => {
    render(
      <HistorieStornierungDrawer
        tisch={tisch}
        quelle={quelle}
        onClose={vi.fn<() => void>()}
        onStornierungErteilt={vi.fn<() => void>()}
      />,
    )

    const title = screen.getByText(/^Bestellung ·/)
    expect(title).toBeInTheDocument()
    expect(title).toHaveTextContent('Nico')
    expect(screen.queryByText(/00000000/)).not.toBeInTheDocument()
  })

  it('nennt den Sperrgrund neben der Aktion und gibt frei, sobald er erfüllt ist', async () => {
    const user = userEvent.setup()
    render(
      <HistorieStornierungDrawer
        tisch={tisch}
        quelle={quelle}
        onClose={vi.fn<() => void>()}
        onStornierungErteilt={vi.fn<() => void>()}
      />,
    )

    const button = screen.getByRole('button', { name: 'Stornierung erteilen' })

    expect(button).toBeDisabled()
    expect(screen.getByText('Positionen auswählen')).toBeVisible()

    await user.click(screen.getByRole('button', { name: /hinzufügen/ }))
    expect(screen.queryByText('Positionen auswählen')).not.toBeInTheDocument()
    expect(screen.getByText(/Kommentar ist erforderlich/)).toBeVisible()
    expect(button).toBeDisabled()

    // Zwei Emojis sind vier UTF-16-Einheiten, für Schema und Backend aber zwei Zeichen.
    const kommentar = screen.getByPlaceholderText('Kommentar (erforderlich)')
    await user.click(kommentar)
    await user.paste('👍👍')
    expect(kommentar).toHaveValue('👍👍')
    expect(button).toBeDisabled()

    await user.paste('👍')
    expect(button).toBeEnabled()
  })
})

describe('HistorieStornierungDrawer beim Senden', () => {
  const gueltigePositionId = '00000000-0000-4000-8000-000000000001'

  it('sendet die Stornierung und behält den Idempotenz-Schlüssel nur für denselben Inhalt', async () => {
    const user = userEvent.setup()
    const fake = new FakeBackend().fail('serviceleitung/stornierung-erteilen')
    // Die Anfrage-Validierung verlangt eine UUID v4.
    const stornierbar = { ...position, positionId: gueltigePositionId }
    renderWithBackend(
      <HistorieStornierungDrawer
        tisch={tisch}
        quelle={{ ...quelle, stornierbarePositionen: [stornierbar] }}
        onClose={vi.fn<() => void>()}
        onStornierungErteilt={vi.fn<() => void>()}
      />,
      fake,
    )
    const senden = async (anzahl: number) => {
      await user.click(
        screen.getByRole('button', { name: 'Stornierung erteilen' }),
      )
      await waitFor(() => {
        expect(fake.bodies('serviceleitung/stornierung-erteilen')).toHaveLength(
          anzahl,
        )
      })
    }

    await user.click(screen.getByRole('button', { name: /hinzufügen/ }))
    await user.type(
      screen.getByPlaceholderText('Kommentar (erforderlich)'),
      'Falsch gebucht',
    )
    await senden(1)
    await senden(2)
    await user.click(screen.getByRole('button', { name: /hinzufügen/ }))
    await senden(3)

    // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- FakeBackend records request bodies untyped
    const bodies = fake.bodies('serviceleitung/stornierung-erteilen') as {
      stornoId: string
    }[]
    expect(bodies[0]).toEqual({
      stornoId: bodies[0]?.stornoId,
      tischId: 1,
      positionen: [{ positionId: gueltigePositionId, menge: 1 }],
      kommentar: 'Falsch gebucht',
    })
    expect(bodies[0]?.stornoId).toMatch(/^[0-9a-f-]{36}$/)
    expect(bodies[1]?.stornoId).toBe(bodies[0]?.stornoId)
    expect(bodies[2]).toMatchObject({
      positionen: [{ positionId: gueltigePositionId, menge: 2 }],
    })
    expect(bodies[2]?.stornoId).not.toBe(bodies[0]?.stornoId)
  })
})

describe('HistorieStornierungDrawer im Vorgangs-Register', () => {
  it('meldet den getippten Kommentar zusätzlich zur Positionsauswahl', async () => {
    const user = userEvent.setup()
    const { unmount } = render(
      <HistorieStornierungDrawer
        tisch={tisch}
        quelle={quelle}
        onClose={vi.fn<() => void>()}
        onStornierungErteilt={vi.fn<() => void>()}
      />,
    )

    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)

    await user.type(
      screen.getByPlaceholderText('Kommentar (erforderlich)'),
      'Falsch bestellt',
    )
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(1)

    // Die Positionsauswahl meldet über useMengen einen zweiten Vorgang.
    await user.click(screen.getByRole('button', { name: /hinzufügen/ }))
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(2)

    unmount()
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)
  })
})
