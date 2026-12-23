import { act, cleanup, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { NavigateFunction } from 'react-router'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { BackendError } from '@/lib/Backend'
import { VorgangsRegisterSingleton } from '@/lib/VorgangsRegister'
import { signIn, signOut } from '@/test/auth'
import type { Handler } from '@/test/FakeBackend'
import { FakeBackend } from '@/test/FakeBackend'
import { renderWithBackend } from '@/test/render'

import { TableSelectionPage } from './TableSelectionPage'
import type { AktiverTisch } from './Tisch'

const navigate = vi.fn<NavigateFunction>()
vi.mock('react-router', () => ({
  useNavigate: () => navigate,
  Link: ({ to, children }: { to: string; children: string }) => (
    <a href={to}>{children}</a>
  ),
}))

function tisch(id: number, felder: Partial<AktiverTisch> = {}): AktiverTisch {
  return {
    id,
    name: `Tisch ${id.toString()}`,
    saldoCents: 0,
    anzahlEigeneOffen: 0,
    ...felder,
  }
}

function tische(anzahl: number): AktiverTisch[] {
  return Array.from({ length: anzahl }, (_, index) => tisch(index + 1))
}

const leereUebersicht = {
  anzahlBestellungen: 0,
  bestellungenCents: 0,
  anzahlZahlungen: 0,
  zahlungenCents: 0,
  anzahlRuecknahmen: 0,
  ruecknahmenCents: 0,
  pfandCents: 0,
  abzugebenCents: 0,
}

function backend(aktive: AktiverTisch[] | Handler = []): FakeBackend {
  return new FakeBackend()
    .respond(
      'service/get-aktive-tische',
      typeof aktive === 'function' ? aktive : { tische: aktive },
    )
    .respond('service/get-eigene-uebersicht', leereUebersicht)
}

function kachelNamen(): (string | null)[] {
  return screen
    .getAllByRole('button', { name: /^Tisch \d+/ })
    .map((kachel) => kachel.getAttribute('aria-label'))
}

function renderPage(fake: FakeBackend) {
  return renderWithBackend(<TableSelectionPage />, fake)
}

function einmalFehler(danach: unknown) {
  return vi
    .fn<Handler>()
    .mockImplementationOnce(() => {
      throw new BackendError(400, 'test_fehler')
    })
    .mockReturnValue(danach)
}

beforeEach(() => {
  VorgangsRegisterSingleton.zuruecksetzen()
  signIn({ userId: 1 })
})

afterEach(() => {
  cleanup()
  vi.clearAllMocks()
  signOut()
})

describe('TableSelectionPage', () => {
  it('zeigt alle Tische in der gelieferten Reihenfolge, eigene offene als eigene Gruppe', async () => {
    const user = userEvent.setup()
    renderPage(
      backend([
        tisch(5, { saldoCents: 500, anzahlEigeneOffen: 1 }),
        tisch(2),
        tisch(10, { saldoCents: 300 }),
      ]),
    )

    const eigene = await screen.findByRole('heading', {
      name: 'Deine offenen Tische',
    })
    expect(
      screen.getByRole('heading', { name: 'Weitere Tische' }),
    ).toBeInTheDocument()
    expect(kachelNamen().map((name) => name?.split(',')[0])).toEqual([
      'Tisch 5',
      'Tisch 2',
      'Tisch 10',
    ])
    const gruppe = eigene.closest('section')
    if (gruppe === null) throw new Error('Gruppe nicht gefunden')
    expect(within(gruppe).getAllByRole('button')).toHaveLength(1)

    await user.click(screen.getByRole('button', { name: 'Tisch 2' }))
    expect(navigate).toHaveBeenCalledWith('/service/tische/2')
  })

  it('lässt die Überschriften ohne eigene offene Tische weg', async () => {
    renderPage(backend([tisch(1), tisch(2, { saldoCents: 300 })]))

    await screen.findByRole('button', { name: 'Tisch 1' })
    expect(screen.queryByRole('heading')).not.toBeInTheDocument()
  })

  it('zeigt die Suche erst ab 21 Tischen', async () => {
    const user = userEvent.setup()
    let anzahl = 20
    const { queryClient } = renderPage(
      backend(() => ({ tische: tische(anzahl) })),
    )

    await screen.findByRole('button', { name: 'Tisch 20' })
    expect(
      screen.queryByPlaceholderText(/Tisch suchen/),
    ).not.toBeInTheDocument()

    anzahl = 21
    await act(() => queryClient.refetchQueries())
    const suche = await screen.findByPlaceholderText(/Tisch suchen/)
    await user.type(suche, 'tisch 2')
    expect(kachelNamen()).toEqual(['Tisch 2', 'Tisch 20', 'Tisch 21'])

    await user.clear(suche)
    await user.type(suche, 'Zelt')
    expect(screen.getByText(/Kein aktiver Tisch passt zu/)).toBeInTheDocument()

    // Ein Suchtext ohne sichtbares Feld darf keine Tische verstecken.
    anzahl = 20
    await act(() => queryClient.refetchQueries())
    expect(
      await screen.findByRole('button', { name: 'Tisch 20' }),
    ).toBeVisible()
  })

  it('verweist ohne aktive Tische an den Admin', async () => {
    renderPage(backend())

    expect(
      await screen.findByText('Es gibt noch keine Tische.'),
    ).toBeInTheDocument()
    expect(screen.getByText('Bitte beim Admin melden.')).toBeInTheDocument()
    expect(screen.queryByRole('link')).not.toBeInTheDocument()
  })

  it('führt den Admin ohne aktive Tische zur Tischverwaltung', async () => {
    signIn({ userId: 1, role: 'admin' })
    renderPage(backend())

    expect(
      await screen.findByRole('link', { name: 'Tische anlegen' }),
    ).toHaveAttribute('href', '/admin/tische')
  })
})

describe('TableSelectionPage bei Ladefehler', () => {
  it('zeigt einen Fehlerzustand statt der Leer-Defaults', async () => {
    renderPage(
      backend()
        .fail('service/get-aktive-tische')
        .fail('service/get-eigene-uebersicht'),
    )

    expect(
      await screen.findByText('Tische konnten nicht geladen werden'),
    ).toBeInTheDocument()
    // Übersicht 0,00 € sähe aus wie ein abgerechneter Dienst.
    expect(screen.queryByText(/0,00 €/)).not.toBeInTheDocument()
    expect(screen.queryByText(/noch keine Tische/)).not.toBeInTheDocument()
  })

  it('lädt über „Erneut versuchen" Tische und Übersicht neu', async () => {
    const user = userEvent.setup()
    renderPage(
      backend(einmalFehler({ tische: [tisch(1)] })).respond(
        'service/get-eigene-uebersicht',
        einmalFehler(leereUebersicht),
      ),
    )

    await user.click(
      await screen.findByRole('button', { name: 'Erneut versuchen' }),
    )

    expect(
      await screen.findByRole('button', { name: 'Tisch 1' }),
    ).toBeInTheDocument()
    expect(await screen.findByText('Kassiert')).toBeInTheDocument()
    expect(screen.queryByText(/nicht geladen werden/)).not.toBeInTheDocument()
  })

  it('behält die Tische, wenn nur die Übersicht scheitert', async () => {
    renderPage(backend([tisch(1)]).fail('service/get-eigene-uebersicht'))

    expect(
      await screen.findByText('Deine Übersicht konnte nicht geladen werden'),
    ).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Tisch 1' })).toBeInTheDocument()
  })

  it('behält die Tische, wenn eine Aktualisierung scheitert', async () => {
    const fake = backend([tisch(1)])
    const { queryClient } = renderPage(fake)
    await screen.findByRole('button', { name: 'Tisch 1' })

    fake.fail('service/get-aktive-tische').fail('service/get-eigene-uebersicht')
    await act(() => queryClient.refetchQueries())
    expect(fake.bodies('service/get-aktive-tische')).toHaveLength(2)

    expect(screen.getByRole('button', { name: 'Tisch 1' })).toBeInTheDocument()
    expect(screen.queryByText(/nicht geladen werden/)).not.toBeInTheDocument()
  })
})

describe('TableSelectionPage im Vorgangs-Register', () => {
  it('meldet die Tischsuche als reine Anzeige nicht', async () => {
    const user = userEvent.setup()
    renderPage(backend(tische(21)))

    await user.type(await screen.findByPlaceholderText(/Tisch suchen/), '2')

    // Ein Suchbegriff filtert nur die Anzeige — es geht nichts verloren.
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)
  })
})
