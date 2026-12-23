import { cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { toast } from 'sonner'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { BackendError } from '@/lib/Backend'
import { VorgangsRegisterSingleton } from '@/lib/VorgangsRegister'
import { erste } from '@/test/at'
import type { Handler } from '@/test/FakeBackend'
import { FakeBackend } from '@/test/FakeBackend'
import { testPosition } from '@/test/fixtures'
import { renderWithBackend } from '@/test/render'

import type { Bestellung, Position } from './Bestellung'
import { HistorieUmbuchungDrawer } from './HistorieUmbuchungDrawer'
import type { Tisch } from './Tisch'

vi.mock('sonner', () => ({
  toast: {
    success: vi.fn<typeof toast.success>(),
    error: vi.fn<typeof toast.error>(),
  },
}))

const aktiveTische = {
  tische: [
    { id: 1, name: 'Stammtisch', saldoCents: 0, anzahlEigeneOffen: 0 },
    { id: 2, name: 'Nebentisch', saldoCents: 0, anzahlEigeneOffen: 0 },
  ],
}

beforeEach(() => {
  VorgangsRegisterSingleton.zuruecksetzen()
})

afterEach(() => {
  cleanup()
  vi.clearAllMocks()
})

function backend(): FakeBackend {
  return new FakeBackend()
    .respond('service/get-aktive-tische', aktiveTische)
    .respond('service/bestellung-umbuchen', {})
}

// The drawer loads its target tables itself; the select only lists them once loaded.
async function zielTischeGeladen(): Promise<void> {
  await screen.findByRole('option', { name: 'Nebentisch' })
}

const tisch: Tisch = { id: 1, name: 'Stammtisch', saldoCents: 0 }

const position = testPosition({ menge: 2 })

const quelle: Bestellung = {
  art: 'bestellung',
  id: '00000000-0000-4000-8000-000000000042',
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

function renderDrawer(fake: FakeBackend = backend()): FakeBackend {
  renderWithBackend(
    <HistorieUmbuchungDrawer
      tisch={tisch}
      quelle={quelle}
      onClose={vi.fn<() => void>()}
      onBestellungUmgebucht={vi.fn<(zielName: string) => void>()}
    />,
    fake,
  )
  return fake
}

const zieltisch = (id: number, name: string, anzahlEigeneOffen: number) => ({
  id,
  name,
  saldoCents: anzahlEigeneOffen * 350,
  anzahlEigeneOffen,
})

describe('HistorieUmbuchungDrawer', () => {
  it('rendert Positionsliste im DrawerBody; Ziel-Tisch-Auswahl und Buttons im sichtbaren Footer', async () => {
    renderDrawer()
    await zielTischeGeladen()

    const dialog = screen.getByRole('dialog')
    const body = dialog.querySelector('[data-slot="drawer-body"]')
    const footer = dialog.querySelector('[data-slot="drawer-footer"]')
    expect(body).not.toBeNull()
    expect(footer).not.toBeNull()
    expect(body).toContainElement(screen.getByText(/Bratwurst/))
    const select = screen.getByRole('combobox')
    expect(footer).toContainElement(select)
    expect(body).not.toContainElement(select)
    expect(body).not.toContainElement(
      screen.getByRole('button', { name: 'Umbuchung ausführen' }),
    )
    expect(body).not.toContainElement(
      screen.getByRole('button', { name: 'Abbrechen' }),
    )
  })

  it('listet die Ziel-Tische nach Name mit natürlicher Zahlenfolge', async () => {
    renderDrawer(
      backend().respond('service/get-aktive-tische', {
        tische: [
          zieltisch(10, 'Tisch 10', 1),
          zieltisch(12, 'Tisch 12', 0),
          zieltisch(2, 'Tisch 2', 0),
        ],
      }),
    )
    await screen.findByRole('option', { name: 'Tisch 2' })

    expect(
      screen
        .getAllByRole('option', { name: /^Tisch/ })
        .map((option) => option.textContent),
    ).toEqual(['Tisch 2', 'Tisch 10', 'Tisch 12'])
  })

  it('startet mit leerer Auswahl und sperrt, bis Positionen und Ziel-Tisch gewählt sind', async () => {
    const user = userEvent.setup()
    const fake = renderDrawer()
    await zielTischeGeladen()

    const button = screen.getByRole('button', { name: 'Umbuchung ausführen' })

    const select = screen.getByRole('combobox')
    expect(select).toHaveValue('')
    expect(screen.getByText('Ziel-Tisch wählen…')).toBeInTheDocument()

    await user.selectOptions(select, 'Nebentisch')
    expect(button).toBeDisabled()

    await user.click(
      screen.getByRole('button', { name: /^1 Position auswählen/ }),
    )
    expect(button).toBeEnabled()

    await user.click(button)
    expect(fake.bodies('service/bestellung-umbuchen')).toEqual([
      expect.objectContaining({
        quellTischId: 1,
        zielTischId: 2,
        positionen: [{ positionId: position.positionId, menge: 2 }],
      }),
    ])
  })

  // Eine verlorene Antwort darf nicht doppelt umbuchen: die Wiederholung trägt
  // dieselbe umbuchungId, auch mit geändertem Kommentar.
  it('behält die umbuchungId für die Wiederholung derselben Umbuchung', async () => {
    const user = userEvent.setup()
    const fake = renderDrawer(
      backend().fail(
        'service/bestellung-umbuchen',
        new Error('Netzwerkfehler'),
      ),
    )
    await zielTischeGeladen()
    await user.selectOptions(screen.getByRole('combobox'), 'Nebentisch')
    await user.click(
      screen.getByRole('button', { name: /^1 Position auswählen/ }),
    )
    const umbuchen = async (aufrufe: number) => {
      await user.click(
        screen.getByRole('button', { name: 'Umbuchung ausführen' }),
      )
      await waitFor(() => {
        expect(fake.bodies('service/bestellung-umbuchen')).toHaveLength(aufrufe)
      })
    }

    await umbuchen(1)
    await user.type(screen.getByPlaceholderText(/Kommentar/), 'Gast zieht um')
    await umbuchen(2)

    const [erster, wiederholung] = erste(
      // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- FakeBackend records request bodies untyped
      fake.bodies('service/bestellung-umbuchen') as { umbuchungId: string }[],
      2,
    )
    expect(erster.umbuchungId).toMatch(/^[0-9a-f-]{36}$/)
    expect(wiederholung.umbuchungId).toBe(erster.umbuchungId)
  })

  it('leert die Auswahl beim zweiten Tap auf „Alle auswählen"', async () => {
    const user = userEvent.setup()
    renderDrawer()
    await zielTischeGeladen()

    const button = screen.getByRole('button', { name: 'Umbuchung ausführen' })
    await user.selectOptions(screen.getByRole('combobox'), 'Nebentisch')

    await user.click(
      screen.getByRole('button', { name: /^1 Position auswählen/ }),
    )
    expect(button).toBeEnabled()

    await user.click(screen.getByRole('button', { name: 'Auswahl aufheben' }))
    expect(button).toBeDisabled()
  })

  it('nennt den Sperrgrund neben der Aktion und gibt frei, sobald er erfüllt ist', async () => {
    const user = userEvent.setup()
    renderDrawer()
    await zielTischeGeladen()

    const button = screen.getByRole('button', { name: 'Umbuchung ausführen' })

    expect(button).toBeDisabled()
    expect(screen.getByText('Positionen auswählen')).toBeVisible()

    await user.click(
      screen.getByRole('button', { name: /^1 Position auswählen/ }),
    )
    expect(screen.queryByText('Positionen auswählen')).not.toBeInTheDocument()
    expect(screen.getByText('Ziel-Tisch wählen')).toBeVisible()
    expect(button).toBeDisabled()

    await user.selectOptions(screen.getByRole('combobox'), 'Nebentisch')
    expect(screen.queryByText('Ziel-Tisch wählen')).not.toBeInTheDocument()
    expect(button).toBeEnabled()
  })

  it('reicht ein optionales Kommentar an die Umbuchung durch', async () => {
    const user = userEvent.setup()
    const fake = renderDrawer()
    await zielTischeGeladen()

    await user.type(
      screen.getByPlaceholderText('Kommentar (optional)'),
      'Gast gewechselt',
    )
    await user.click(
      screen.getByRole('button', { name: /^1 Position auswählen/ }),
    )
    await user.selectOptions(screen.getByRole('combobox'), 'Nebentisch')
    await user.click(
      screen.getByRole('button', { name: 'Umbuchung ausführen' }),
    )

    expect(fake.bodies('service/bestellung-umbuchen')).toEqual([
      expect.objectContaining({
        quellTischId: 1,
        zielTischId: 2,
        benutzerKommentar: 'Gast gewechselt',
      }),
    ])
  })

  it('meldet den Ziel-Tischnamen an den Aufrufer und zeigt keinen Toast', async () => {
    const user = userEvent.setup()
    const onBestellungUmgebucht = vi.fn<(zielName: string) => void>()
    const fake = backend()
    renderWithBackend(
      <HistorieUmbuchungDrawer
        tisch={tisch}
        quelle={quelle}
        onClose={vi.fn<() => void>()}
        onBestellungUmgebucht={onBestellungUmgebucht}
      />,
      fake,
    )
    await zielTischeGeladen()

    await user.click(
      screen.getByRole('button', { name: /^1 Position auswählen/ }),
    )
    await user.selectOptions(screen.getByRole('combobox'), 'Nebentisch')
    await user.click(
      screen.getByRole('button', { name: 'Umbuchung ausführen' }),
    )

    await waitFor(() => {
      expect(onBestellungUmgebucht).toHaveBeenCalledWith('Nebentisch')
    })
    expect(toast.success).not.toHaveBeenCalledWith('Bestellung umgebucht.')
  })

  it('beschriftet den Sammel-Button bei mehreren Positionen im Plural', async () => {
    const zweite: Position = {
      ...position,
      positionId: '00000000-0000-4000-8000-000000000002',
      produktName: 'Pommes',
      einzelpreisCents: 250,
      menge: 1,
    }
    const fake = backend()
    renderWithBackend(
      <HistorieUmbuchungDrawer
        tisch={tisch}
        quelle={{ ...quelle, umbuchbarePositionen: [position, zweite] }}
        onClose={vi.fn<() => void>()}
        onBestellungUmgebucht={vi.fn<(zielName: string) => void>()}
      />,
      fake,
    )
    await zielTischeGeladen()

    expect(
      screen.getByRole('button', { name: /^Alle 2 Positionen auswählen/ }),
    ).toBeInTheDocument()
  })
})

describe('HistorieUmbuchungDrawer bei Ladefehler der Ziel-Tische', () => {
  it('zeigt den Hinweis statt einer leeren Auswahl', async () => {
    renderDrawer(backend().fail('service/get-aktive-tische'))

    expect(
      await screen.findByText('Ziel-Tische konnten nicht geladen werden'),
    ).toBeInTheDocument()
    // Keine Auswahl, die „kein aktiver Ziel-Tisch verfügbar" behaupten würde.
    expect(screen.queryByRole('combobox')).not.toBeInTheDocument()
  })

  it('lädt die Ziel-Tische über „Erneut versuchen" neu', async () => {
    const getAktiveTische = vi
      .fn<Handler>()
      .mockImplementationOnce(() => {
        throw new BackendError(400, 'test_fehler')
      })
      .mockReturnValue(aktiveTische)
    const user = userEvent.setup()
    renderDrawer(
      backend().respond('service/get-aktive-tische', getAktiveTische),
    )

    await user.click(
      await screen.findByRole('button', { name: 'Erneut versuchen' }),
    )

    await zielTischeGeladen()
    expect(
      screen.queryByText('Ziel-Tische konnten nicht geladen werden'),
    ).not.toBeInTheDocument()
  })
})

describe('HistorieUmbuchungDrawer im Vorgangs-Register', () => {
  it('meldet den getippten Kommentar und gibt ihn beim Aushängen frei', async () => {
    const user = userEvent.setup()
    renderDrawer()
    await zielTischeGeladen()

    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)

    await user.type(
      screen.getByPlaceholderText('Kommentar (optional)'),
      'Gast gewechselt',
    )
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(1)

    cleanup()
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)
  })
})
