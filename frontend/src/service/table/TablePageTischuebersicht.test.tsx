import { act, cleanup, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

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
