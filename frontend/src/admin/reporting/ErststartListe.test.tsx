import { cleanup, screen, waitFor, within } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'

import { signIn, signOut } from '@/test/auth'
import { FakeBackend } from '@/test/FakeBackend'
import { renderWithBackend } from '@/test/render'

import { AdminDashboardPage } from './AdminDashboardPage'

const EIGENE_ID = 1

const admin = {
  id: EIGENE_ID,
  name: 'Administrator',
  username: 'admin',
  role: 'admin',
  status: 'active',
}

function bier(variantenStatus: 'active' | 'inactive') {
  return {
    id: 1,
    name: 'Bier',
    kategorie: 'getraenk',
    steuersatz: 'regel',
    pfand: false,
    status: 'active',
    varianten: [
      {
        id: 1,
        name: 'Normal',
        preisCents: 350,
        status: variantenStatus,
        pfandVarianteId: null,
      },
    ],
  }
}

// A fresh installation: only the admin exists, nothing is set up.
function frisch(): FakeBackend {
  return new FakeBackend()
    .respond('admin/get-live-reporting', null)
    .respond('admin/get-aktive-kassensitzung', null)
    .respond('admin/get-abgeschlossene-kassensitzungen', {
      kassensitzungen: [],
    })
    .respond('admin/get-fehlgeschlagene-druckauftraege', { druckauftraege: [] })
    .respond('admin/get-tse-signatur-queue', {
      offeneAuftraege: 0,
      fehlgeschlageneAuftraege: 0,
      letzterFehler: '',
      rueckstandSekunden: 0,
      rueckstandKritisch: false,
      signaturenProMinute: 0,
      signierdauerP95Sekunden: 0,
    })
    .respond('admin/get-betreiber', betreiber(false))
    .respond('admin/get-tse-status', { umgebung: '', istKonfiguriert: false })
    .respond('admin/get-all-produkte', { produkte: [bier('inactive')] })
    .respond('admin/get-all-tische', {
      tische: [{ id: 1, name: 'Tisch 1', status: 'inactive', saldoCents: 0 }],
    })
    .respond('admin/get-all-users', { users: [admin] })
    .respond('admin/get-druckstationen', {
      druckstationen: [station('')],
    })
    .respond('admin/get-zusatzdrucker', {
      zusatzdrucker: [],
      produktAuswahl: [],
    })
}

function betreiber(istVollstaendig: boolean) {
  return {
    vereinsname: '',
    strasse: '',
    plz: '',
    ort: '',
    steuernummer: null,
    ustId: null,
    elsterGemeldetAm: null,
    istVollstaendig,
  }
}

function station(druckerIp: string) {
  return {
    kategorie: 'essen',
    druckerIp,
    bonmodus: 'pro_position',
    bonmodusOptionen: ['pro_position'],
  }
}

function renderUebersicht(fake: FakeBackend) {
  return renderWithBackend(
    <MemoryRouter>
      <AdminDashboardPage />
    </MemoryRouter>,
    fake,
  )
}

async function zustaende(): Promise<Record<string, string>> {
  const liste = await screen.findByRole('list')
  return Object.fromEntries(
    within(liste)
      .getAllByRole('listitem')
      .map((zeile) => [
        zeile.querySelector('.font-medium')?.textContent ?? '',
        within(zeile).getByRole('img').getAttribute('aria-label') ?? '',
      ]),
  )
}

beforeEach(() => {
  signIn({ userId: EIGENE_ID, role: 'admin' })
})

afterEach(() => {
  cleanup()
  signOut()
})

describe('ErststartListe', () => {
  it('zeigt nach der Installation jede Zeile offen', async () => {
    renderUebersicht(frisch())

    expect(await zustaende()).toEqual({
      Vereinsdaten: 'offen',
      TSE: 'offen',
      Produkte: 'offen',
      Tische: 'offen',
      Helfer: 'offen',
      Drucker: 'offen',
      'Kasse öffnen': 'offen',
    })
    expect(screen.getByRole('link', { name: /Vereinsdaten/ })).toHaveAttribute(
      'href',
      '/admin/finanzamt',
    )
    expect(
      screen.getByText('nicht nötig für Direktverkauf'),
    ).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Zum Kassentag' })).toHaveAttribute(
      'href',
      '/admin/kasse',
    )
  })

  it('hakt jede eingerichtete Zeile ab', async () => {
    renderUebersicht(
      frisch()
        .respond('admin/get-betreiber', betreiber(true))
        .respond('admin/get-tse-status', {
          umgebung: 'LIVE',
          istKonfiguriert: true,
        })
        .respond('admin/get-all-produkte', { produkte: [bier('active')] })
        .respond('admin/get-all-tische', {
          tische: [{ id: 1, name: 'Tisch 1', status: 'active', saldoCents: 0 }],
        })
        .respond('admin/get-all-users', {
          users: [
            admin,
            {
              ...admin,
              id: 2,
              name: 'Petra Neumann',
              username: 'petra',
              role: 'service',
            },
          ],
        })
        .respond('admin/get-druckstationen', {
          druckstationen: [station('192.168.1.50')],
        }),
    )

    expect(await zustaende()).toEqual({
      Vereinsdaten: 'erledigt',
      TSE: 'erledigt',
      Produkte: 'erledigt',
      Tische: 'erledigt',
      Helfer: 'erledigt',
      Drucker: 'erledigt',
      'Kasse öffnen': 'offen',
    })
  })

  it('hakt eine TSE in der Test-Umgebung nicht ab', async () => {
    renderUebersicht(
      frisch().respond('admin/get-tse-status', {
        umgebung: 'TEST',
        istKonfiguriert: true,
      }),
    )

    expect(await zustaende()).toMatchObject({ TSE: 'offen' })
    expect(screen.getByText('nur zum Testen')).toBeInTheDocument()
  })

  it('nennt eine Zeile ohne Antwort unbekannt statt offen', async () => {
    renderUebersicht(
      frisch()
        .fail('admin/get-betreiber')
        .fail('admin/get-tse-status')
        .fail('admin/get-all-produkte')
        .fail('admin/get-all-tische')
        .fail('admin/get-all-users')
        .fail('admin/get-druckstationen'),
    )

    expect(await zustaende()).toEqual({
      Vereinsdaten: 'unbekannt',
      TSE: 'unbekannt',
      Produkte: 'unbekannt',
      Tische: 'unbekannt',
      Helfer: 'unbekannt',
      Drucker: 'unbekannt',
      'Kasse öffnen': 'offen',
    })
    expect(screen.getAllByText('gerade nicht abrufbar')).toHaveLength(6)
  })

  it('verschwindet nach dem ersten Abschluss', async () => {
    const { queryClient } = renderUebersicht(
      frisch().respond('admin/get-abgeschlossene-kassensitzungen', {
        kassensitzungen: [
          {
            zNr: 1,
            datum: '2026-06-18',
            bezeichnung: 'Sommerfest',
            umsatzGesamtCents: 0,
            abgeschlossenAm: '2026-06-18T22:00:00Z',
          },
        ],
      }),
    )

    expect(
      await screen.findByText('Kein Kassentag geöffnet'),
    ).toBeInTheDocument()
    await waitFor(() => {
      expect(queryClient.isFetching()).toBe(0)
    })
    expect(screen.queryByRole('list')).not.toBeInTheDocument()
  })
})
