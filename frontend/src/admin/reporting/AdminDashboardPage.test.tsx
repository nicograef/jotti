import type { QueryClient } from '@tanstack/react-query'
import { cleanup, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, describe, expect, it } from 'vitest'

import type { AktiveKassensitzung } from '@/admin/components/kasse/KasseBackend'
import type { LiveReportingData } from '@/admin/components/reporting/types'
import { TSE_TEST_WARNUNG } from '@/admin/components/tse/tseAmpel'
import { BackendError } from '@/lib/Backend'
import { FakeBackend } from '@/test/FakeBackend'
import { refetchAll } from '@/test/refetch'
import { renderWithBackend } from '@/test/render'

import { AdminDashboardPage } from './AdminDashboardPage'

function makeLiveData(): LiveReportingData {
  return {
    bezeichnung: 'Sommerfest',
    datum: '2026-06-18',
    offeneTische: [],
    offeneSaldiCents: 0,
    summary: {
      gesamtUmsatzCents: 284750,
      gesamtBestellungenCents: 325950,
      gesamtStornierungenCents: 3650,
      geldtransitCents: 0,
      anzahlBestellungen: 42,
      anzahlStornierungen: 4,
      anzahlDirektverkaeufe: 63,
      direktverkaufUmsatzCents: 48650,
      anzahlPfandrueckgaben: 0,
      pfandrueckgabenCents: 0,
    },
    breakdowns: { servicekraefte: [] },
    stornierungen: [],
    produktStatistik: [],
  }
}

function kassensitzung(
  status: AktiveKassensitzung['status'] = 'offen',
): AktiveKassensitzung {
  return {
    zNr: 1,
    datum: '2026-06-18',
    bezeichnung: 'Sommerfest',
    status,
    eroeffnetAm: '2026-06-18T08:02:00Z',
  }
}

// Healthy defaults: open session, TSE configured with 3 queued jobs, printer idle.
function backend({
  liveData = makeLiveData(),
  sitzung = liveData === null ? null : kassensitzung(),
  tseKonfiguriert = true,
  tseUmgebung = 'LIVE',
  fehlgeschlageneDrucke = 0,
  druckerIp = '192.168.1.50',
}: {
  liveData?: LiveReportingData | null
  sitzung?: AktiveKassensitzung | null
  tseKonfiguriert?: boolean
  tseUmgebung?: 'TEST' | 'LIVE'
  fehlgeschlageneDrucke?: number
  druckerIp?: string
} = {}): FakeBackend {
  return new FakeBackend()
    .respond('admin/get-live-reporting', liveData)
    .respond('admin/get-aktive-kassensitzung', sitzung)
    .respond('admin/get-kassenbestand', {
      sollBestandCents: 123450,
      anfangsbestandCents: 0,
      bareinnahmenCents: 123450,
      einlagenCents: 0,
      entnahmenCents: 0,
    })
    .respond('admin/get-abgeschlossene-kassensitzungen', {
      kassensitzungen: [
        {
          zNr: 1,
          datum: '2025-06-18',
          bezeichnung: 'Vorjahr',
          umsatzGesamtCents: 0,
        },
      ],
    })
    .respond('admin/get-druckstationen', {
      druckstationen: [
        {
          kategorie: 'essen',
          druckerIp,
          bonmodus: 'pro_position',
          bonmodusOptionen: ['pro_position'],
        },
      ],
    })
    .respond('admin/get-zusatzdrucker', {
      zusatzdrucker: [],
      produktAuswahl: [],
    })
    .respond('admin/get-tse-status', {
      umgebung: tseUmgebung,
      istKonfiguriert: tseKonfiguriert,
    })
    .respond('admin/get-tse-signatur-queue', {
      offeneAuftraege: 3,
      fehlgeschlageneAuftraege: 0,
      letzterFehler: '',
      rueckstandSekunden: 0,
      rueckstandKritisch: false,
      signaturenProMinute: 0,
      signierdauerP95Sekunden: 0,
    })
    .respond('admin/get-fehlgeschlagene-druckauftraege', {
      druckauftraege: Array.from({ length: fehlgeschlageneDrucke }, (_, i) => ({
        id: i + 1,
        bonArt: 'arbeitsbon',
        zielIp: '192.168.1.50',
        referenz: '',
        referenzAnzeige: '',
        versuche: 3,
        fehlerMeldung: 'Papier leer',
        erstelltAm: '2026-06-18T12:00:00Z',
      })),
    })
}

// Absence checks only hold once every status query has answered.
async function alleGeladen(queryClient: QueryClient) {
  await waitFor(() => {
    expect(queryClient.isFetching()).toBe(0)
  })
}

function renderPage(fake: FakeBackend) {
  return renderWithBackend(
    <MemoryRouter>
      <AdminDashboardPage />
    </MemoryRouter>,
    fake,
  )
}

afterEach(() => {
  cleanup()
})

describe('AdminDashboardPage Status-Zeile', () => {
  it('zeigt ohne offene Kassensitzung den Leerzustand statt der Status-Zeile', async () => {
    const { queryClient } = renderPage(backend({ liveData: null }))

    expect(
      await screen.findByText('Kein Kassentag geöffnet'),
    ).toBeInTheDocument()
    await alleGeladen(queryClient)
    expect(screen.queryByText(/Soll-Bestand/)).not.toBeInTheDocument()
  })

  it('zeigt einen Ladefehler statt des Leerzustands, wenn das Nachladen scheitert', async () => {
    const fake = backend({ liveData: null })
    const { queryClient } = renderPage(fake)
    await screen.findByText('Kein Kassentag geöffnet')

    fake.fail('admin/get-live-reporting')
    await refetchAll(queryClient)

    expect(
      screen.getByText('Übersicht konnte nicht geladen werden'),
    ).toBeInTheDocument()
  })

  it('zeigt im Normalzustand Kasse/TSE/Drucker ohne Beheben-Button', async () => {
    const { queryClient } = renderPage(backend())

    expect(
      await screen.findByText(/seit \d{2}:\d{2} · Soll-Bestand 1\.234,50 €/),
    ).toBeInTheDocument()
    await alleGeladen(queryClient)
    expect(
      screen.getByText('3 Vorgänge in Warteschlange (normal)'),
    ).toBeInTheDocument()
    expect(screen.getByText('Drucker bereit')).toBeInTheDocument()
    expect(
      screen.queryByRole('link', { name: 'Beheben' }),
    ).not.toBeInTheDocument()
  })

  it('nennt einen fehlenden Drucker beim Namen', async () => {
    renderPage(backend({ druckerIp: '' }))

    expect(
      await screen.findByText('Kein Drucker eingerichtet'),
    ).toBeInTheDocument()
    expect(screen.queryByText('Drucker bereit')).not.toBeInTheDocument()
  })

  it.each([
    [
      'gescheiterter',
      () => {
        throw new BackendError(400, 'test_fehler')
      },
      'Druckerstatus unbekannt',
    ],
    [
      'laufender',
      () => new Promise<never>(() => undefined),
      'Drucker wird geprüft',
    ],
  ])(
    'meldet bei %s Druckerabfrage keinen bereiten Drucker',
    async (_fall, antwort, erwartet) => {
      renderPage(
        backend({ druckerIp: '' }).respond('admin/get-druckstationen', antwort),
      )

      expect(await screen.findByText(erwartet)).toBeInTheDocument()
      expect(screen.queryByText('Drucker bereit')).not.toBeInTheDocument()
    },
  )

  it('zeigt im Barrierestatus die Kassenzelle als unterbrochenen Abschluss mit Beheben-Link', async () => {
    const { queryClient } = renderPage(
      backend({ sitzung: kassensitzung('wird_abgeschlossen') }),
    )

    expect(
      await screen.findByText('Abschluss unterbrochen'),
    ).toBeInTheDocument()
    await alleGeladen(queryClient)
    expect(screen.queryByText('Kasse offen')).not.toBeInTheDocument()
    const beheben = screen.getByRole('link', { name: 'Beheben' })
    expect(beheben).toHaveAttribute('href', '/admin/kasse')
  })

  it.each([
    [
      'nicht konfigurierter TSE',
      { tseKonfiguriert: false },
      'Nicht konfiguriert',
    ],
    [
      'TSE in der Test-Umgebung',
      { tseUmgebung: 'TEST' as const },
      TSE_TEST_WARNUNG,
    ],
  ])(
    'zeigt bei %s die Fehlerzelle mit Beheben-Link zum Finanzamt',
    async (_fall, optionen, text) => {
      const { queryClient } = renderPage(backend(optionen))

      expect(
        await screen.findByText('TSE benötigt Aufmerksamkeit'),
      ).toBeInTheDocument()
      await alleGeladen(queryClient)
      expect(screen.getByText(text)).toBeInTheDocument()
      const beheben = screen.getByRole('link', { name: 'Beheben' })
      expect(beheben).toHaveAttribute('href', '/admin/finanzamt')
    },
  )

  it('nennt den TSE-Status unbekannt, wenn seine Abfrage scheitert', async () => {
    const { queryClient } = renderPage(backend().fail('admin/get-tse-status'))

    expect(await screen.findByText('TSE-Status unbekannt')).toBeInTheDocument()
    await alleGeladen(queryClient)
    expect(
      screen.queryByText(/TSE signiert|TSE benötigt|\(normal\)/),
    ).not.toBeInTheDocument()
  })

  it('sagt beim ersten Laden des TSE-Status, dass er geprüft wird', async () => {
    renderPage(
      backend().respond(
        'admin/get-tse-status',
        () => new Promise<never>(() => undefined),
      ),
    )

    expect(await screen.findByText('TSE wird geprüft')).toBeInTheDocument()
    expect(
      screen.queryByText(/TSE signiert|TSE benötigt|unbekannt|nicht abrufbar/),
    ).not.toBeInTheDocument()
  })

  it('zeigt bei fehlgeschlagenen Druckaufträgen die Drucker-Fehlerzelle mit Beheben-Link', async () => {
    const { queryClient } = renderPage(backend({ fehlgeschlageneDrucke: 1 }))

    expect(await screen.findByText('1 Bon nicht gedruckt')).toBeInTheDocument()
    await alleGeladen(queryClient)
    const beheben = screen.getByRole('link', { name: 'Beheben' })
    expect(beheben).toHaveAttribute('href', '/admin/druckstationen')
  })
})
