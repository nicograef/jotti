import { act, cleanup, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { BackendError } from '@/lib/Backend'
import type { Produkt } from '@/lib/produktSchemas'
import { VorgangsRegisterSingleton } from '@/lib/VorgangsRegister'
import { signIn, signOut } from '@/test/auth'
import { FakeBackend } from '@/test/FakeBackend'
import {
  testPosition,
  testProdukt,
  testUnbezahltePosition,
  testVariante,
} from '@/test/fixtures'
import { renderWithBackend, setViewportWidth } from '@/test/render'

import { AKTIVE_TISCHE_KEY, tischBackend } from './hooks'
import { TablePage } from './TablePage'
import type { TischSession } from './Tisch'

vi.mock('react-router', () => ({
  useParams: () => ({ tischId: '1' }),
}))

const pfandProdukt: Produkt = {
  ...testProdukt,
  id: 9,
  name: 'Pfand',
  kategorie: 'sonstiges',
  steuersatz: 'regel',
  pfand: true,
  varianten: [{ ...testVariante, id: 19, name: 'Glas', preisCents: 200 }],
}

beforeEach(() => {
  VorgangsRegisterSingleton.zuruecksetzen()
  setViewportWidth(1024)
  signIn({ userId: 1, role: 'serviceleitung' })
})

afterEach(() => {
  cleanup()
  sessionStorage.clear()
  signOut()
})

describe('TablePage lädt nach einer Buchung die Tischübersicht nach', () => {
  type Benutzer = ReturnType<typeof userEvent.setup>

  const bestellung = {
    art: 'bestellung',
    id: '00000000-0000-4000-8000-000000000101',
    userId: 1,
    userName: 'Tester',
    tischId: 1,
    positionen: [{ ...testPosition(), kommentar: '' }],
    gesamtPreisCents: 350,
    kommentar: '',
    aufgenommenAm: '2026-06-18T12:00:00Z',
    stornierbarePositionen: [testPosition()],
    umbuchbarePositionen: [testPosition()],
  }

  async function oeffneTab(user: Benutzer, name: string) {
    await user.click(screen.getByRole('tab', { name }))
  }

  async function oeffneBestellung(user: Benutzer, aktion: RegExp) {
    await oeffneTab(user, 'Historie')
    await user.click(screen.getByRole('button', { name: /^Bestellung/ }))
    await user.click(screen.getByRole('button', { name: aktion }))
    await user.click(screen.getByRole('button', { name: /hinzufügen/ }))
  }

  it.each<{
    vorgang: string
    vorbereiten: (user: Benutzer) => Promise<void>
    knopf: string
    erfolg: string
  }>([
    {
      vorgang: 'Bestellung',
      vorbereiten: async (user) => {
        await user.click(
          screen.getByRole('button', { name: 'Variante hinzufügen' }),
        )
      },
      knopf: 'Bestellung aufnehmen',
      erfolg: 'Bestellung wurde aufgenommen.',
    },
    {
      vorgang: 'Zahlung',
      vorbereiten: async (user) => {
        await oeffneTab(user, 'Kassieren')
        await user.click(
          screen.getByRole('button', { name: 'Produkt hinzufügen' }),
        )
      },
      knopf: 'Kassieren',
      erfolg: 'Zahlung erfolgreich.',
    },
    {
      vorgang: 'Pfand',
      vorbereiten: async (user) => {
        await oeffneTab(user, 'Kassieren')
        await user.click(
          screen.getByRole('button', { name: 'Variante hinzufügen' }),
        )
      },
      knopf: 'Pfand auszahlen',
      erfolg: 'Pfand ausgezahlt.',
    },
    {
      vorgang: 'Stornierung',
      vorbereiten: async (user) => {
        await oeffneBestellung(user, /Stornieren…/)
        await user.type(
          screen.getByPlaceholderText('Kommentar (erforderlich)'),
          'Falsch gebucht',
        )
      },
      knopf: 'Stornierung erteilen',
      erfolg: 'Stornierung gebucht.',
    },
    {
      vorgang: 'Umbuchung',
      vorbereiten: async (user) => {
        await oeffneBestellung(user, /Umbuchen/)
        await user.selectOptions(screen.getByRole('combobox'), 'Nebentisch')
      },
      knopf: 'Umbuchung ausführen',
      erfolg: 'Auf Nebentisch umgebucht.',
    },
  ])('$vorgang', async ({ vorbereiten, knopf, erfolg }) => {
    const fake = new FakeBackend()
      .respond('service/get-tisch-state', {
        tischId: 1,
        tischName: 'Stammtisch',
        saldoCents: 350,
        unbezahltePositionen: [testUnbezahltePosition()],
        anzahlEigeneOffen: 1,
      })
      .respond('service/get-tisch-historie', { historie: [bestellung] })
      .respond('service/get-aktive-produkte', {
        produkte: [testProdukt],
        pfandProdukte: [pfandProdukt],
      })
      .respond('service/get-pfandrueckgabe-historie', { historie: [] })
      .respond('serviceleitung/stornierung-erteilen', {})
      .respond('service/get-aktive-tische', {
        tische: [
          { id: 2, name: 'Nebentisch', saldoCents: 0, anzahlEigeneOffen: 0 },
        ],
      })
      .respond('service/bestellung-aufnehmen', {})
      .respond('service/zahlung-kassieren', {})
      .respond('service/pfand-zurueckgeben', {})
      .respond('service/bestellung-umbuchen', {})
    const user = userEvent.setup()
    const { queryClient } = renderWithBackend(<TablePage />, fake)
    // Die Tischübersicht war schon offen; ihre Abfrage ruht jetzt im Cache.
    await act(() =>
      queryClient.query({
        queryKey: [AKTIVE_TISCHE_KEY],
        queryFn: () => tischBackend.getAktiveTische(),
      }),
    )
    await screen.findByRole('heading', { name: 'Stammtisch', level: 1 })
    await vorbereiten(user)
    const vorher = fake.bodies('service/get-aktive-tische').length

    await user.click(screen.getByRole('button', { name: knopf }))
    await screen.findByText(erfolg)

    expect(fake.bodies('service/get-aktive-tische')).toHaveLength(vorher + 1)
  })
})

describe('TablePage bietet am Handy nur den aktuellen Stand zum Kassieren an', () => {
  const eigene = testUnbezahltePosition()
  const offen: TischSession = {
    tischId: 1,
    tischName: 'Stammtisch',
    saldoCents: 350,
    unbezahltePositionen: [eigene],
    anzahlEigeneOffen: 1,
  }
  // Ein anderes Handy hat eine zweite Bratwurst bestellt.
  const mitZweiter: TischSession = {
    ...offen,
    saldoCents: 700,
    unbezahltePositionen: [
      eigene,
      { ...eigene, positionId: '00000000-0000-4000-8000-000000000002' },
    ],
  }
  const bezahlt: TischSession = {
    ...offen,
    saldoCents: 0,
    unbezahltePositionen: [],
    anzahlEigeneOffen: 0,
  }

  async function oeffneKassieren(pfandProdukte: Produkt[] = []) {
    setViewportWidth(375)
    const getTischState = vi.fn<() => TischSession>().mockReturnValue(offen)
    const fake = new FakeBackend()
      .respond('service/get-tisch-state', getTischState)
      .respond('service/get-tisch-historie', { historie: [] })
      .respond('service/get-aktive-produkte', {
        produkte: [testProdukt],
        pfandProdukte,
      })
      .respond('service/get-pfandrueckgabe-historie', { historie: [] })
      .respond('service/zahlung-kassieren', {})
      .respond('service/pfand-zurueckgeben', {})
    const user = userEvent.setup()
    const { queryClient, unmount } = renderWithBackend(<TablePage />, fake)
    await screen.findByRole('heading', { name: 'Stammtisch', level: 1 })
    return { user, fake, getTischState, queryClient, unmount }
  }

  it('nach einer Zahlung erst, wenn der neue Stand da ist', async () => {
    const { user, getTischState, queryClient } = await oeffneKassieren()
    await user.click(screen.getByRole('tab', { name: 'Kassieren' }))
    await user.click(
      screen.getByRole('button', { name: /^Alles kassieren · 3,50/ }),
    )
    getTischState.mockImplementation(() => {
      throw new BackendError(400, 'test_fehler')
    })
    await user.click(screen.getByRole('button', { name: 'Kassieren' }))
    await screen.findByText('Zahlung erfolgreich.')

    expect(
      await screen.findByRole('button', { name: 'Alles kassieren' }),
    ).toBeDisabled()
    expect(screen.getByText('Stand wird geladen …')).toBeInTheDocument()
    expect(screen.queryByText(/3,50/)).not.toBeInTheDocument()

    getTischState.mockReturnValue(bezahlt)
    await act(() => queryClient.refetchQueries())
    expect(
      await screen.findByText('Alles bezahlt. Hier ist nichts offen.'),
    ).toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: /^Alles kassieren/ }),
    ).not.toBeInTheDocument()
  })

  it('beim Öffnen von „Kassieren" samt fremder Bestellung', async () => {
    const { user, getTischState } = await oeffneKassieren()
    getTischState.mockReturnValue(mitZweiter)

    await user.click(screen.getByRole('tab', { name: 'Kassieren' }))

    expect(
      await screen.findByRole('button', { name: /^Alles kassieren · 7,00/ }),
    ).toBeEnabled()
  })

  it('nach einer abgewiesenen, schon bezahlten Auswahl', async () => {
    const { user, fake, getTischState } = await oeffneKassieren()
    fake.fail(
      'service/zahlung-kassieren',
      new BackendError(409, 'position_nicht_bezahlbar'),
    )
    await user.click(screen.getByRole('tab', { name: 'Kassieren' }))
    await user.click(
      screen.getByRole('button', { name: /^Alles kassieren · 3,50/ }),
    )
    getTischState.mockReturnValue(bezahlt)
    await user.click(screen.getByRole('button', { name: 'Kassieren' }))

    expect(
      await screen.findAllByText(
        'Diese Auswahl ist nicht mehr offen. Sieh in der Historie nach.',
      ),
    ).not.toHaveLength(0)
    await user.click(screen.getByRole('button', { name: 'Abbrechen' }))
    expect(
      screen.queryByRole('button', { name: /^Alles kassieren/ }),
    ).not.toBeInTheDocument()
  })
  // „Alles kassieren" mit einem Pfand; der Server kennt die Position nicht mehr als offen.
  async function lasseAbweisen() {
    const seite = await oeffneKassieren([pfandProdukt])
    const { user, fake, getTischState } = seite
    fake.fail(
      'service/zahlung-kassieren',
      new BackendError(409, 'position_nicht_bezahlbar'),
    )
    await user.click(screen.getByRole('tab', { name: 'Kassieren' }))
    await user.click(
      screen.getByRole('button', { name: /^Alles kassieren · 3,50/ }),
    )
    await user.click(screen.getByRole('button', { name: 'Pfand zurücknehmen' }))
    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )
    getTischState.mockReturnValue(bezahlt)
    await user.click(screen.getByRole('button', { name: 'Kassieren' }))
    await screen.findAllByText(
      'Diese Auswahl ist nicht mehr offen. Sieh in der Historie nach.',
    )
    return seite
  }

  it('macht aus einer abgewiesenen Zahlung keine Pfandauszahlung', async () => {
    await lasseAbweisen()

    expect(
      screen.queryByRole('button', { name: 'Pfand auszahlen' }),
    ).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Kassieren' })).toBeDisabled()
  })

  it('behält eine spätere Auswahl von Hand, auch wenn „Alles kassieren" vorausging', async () => {
    const { user, fake, getTischState, unmount } = await lasseAbweisen()
    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )
    getTischState.mockReturnValue(offen)
    await user.click(screen.getByRole('button', { name: 'Pfand auszahlen' }))
    await screen.findByText('Pfand ausgezahlt.')
    await user.click(
      await screen.findByRole('button', { name: 'Produkt hinzufügen' }),
    )
    unmount()

    renderWithBackend(<TablePage />, fake)
    await screen.findByRole('heading', { name: 'Stammtisch', level: 1 })
    await user.click(screen.getByRole('tab', { name: 'Kassieren' }))
    expect(
      await screen.findByText('1 von 1 ausgewählt · 3,50 €'),
    ).toBeInTheDocument()
  })
})
