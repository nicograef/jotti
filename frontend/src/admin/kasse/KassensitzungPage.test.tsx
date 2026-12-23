import type { QueryClient } from '@tanstack/react-query'
import { cleanup, screen, waitFor, within } from '@testing-library/react'
import userEvent, { type UserEvent } from '@testing-library/user-event'
import type { ReactNode } from 'react'
import { toast } from 'sonner'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import type { AktiveKassensitzung } from '@/admin/components/kasse/KasseBackend'
import type { GeldtransitBuchung } from '@/admin/components/kasse/Kassensitzung'
import { LIVE_REPORTING_KEY } from '@/admin/components/reporting/hooks'
import type { OffenerTisch } from '@/admin/components/reporting/types'
import { TSE_KONFIGURATION_KEY } from '@/admin/components/tse/hooks'
import { BackendError } from '@/lib/Backend'
import { VorgangsRegisterSingleton } from '@/lib/VorgangsRegister'
import { FakeBackend } from '@/test/FakeBackend'
import { renderWithBackend } from '@/test/render'

import { KasseAbschliessenSection } from './KasseAbschliessenSection'
import { KassensitzungPage } from './KassensitzungPage'

vi.mock('react-router', () => ({
  NavLink: ({ children, to }: { children?: ReactNode; to: string }) => (
    <a href={to}>{children}</a>
  ),
}))

vi.mock('sonner', () => ({
  toast: {
    success: vi.fn<typeof toast.success>(),
    error: vi.fn<typeof toast.error>(),
    warning: vi.fn<typeof toast.warning>(),
    info: vi.fn<typeof toast.info>(),
  },
}))

const sommerfest: AktiveKassensitzung = {
  zNr: 12,
  datum: '2026-07-11',
  bezeichnung: 'Sommerfest Tag 2',
  status: 'offen',
  eroeffnetAm: '2026-07-11T08:02:00Z',
}

const zweiOffeneTische: OffenerTisch[] = [
  { tischId: 1, tischName: 'Tisch 1', saldoCents: 25000 },
  { tischId: 2, tischName: 'Tisch 2', saldoCents: 16200 },
]

function liveReporting(offeneTische: OffenerTisch[], offeneSaldiCents: number) {
  return {
    bezeichnung: 'Sommerfest Tag 2',
    datum: '2026-07-11',
    offeneTische,
    offeneSaldiCents,
    summary: {
      gesamtUmsatzCents: 12345,
      gesamtBestellungenCents: 12345,
      gesamtStornierungenCents: 300,
      geldtransitCents: 5000,
      anzahlBestellungen: 0,
      anzahlStornierungen: 0,
      anzahlDirektverkaeufe: 0,
      direktverkaufUmsatzCents: 0,
      anzahlPfandrueckgaben: 0,
      pfandrueckgabenCents: 0,
    },
    breakdowns: { servicekraefte: [] },
    stornierungen: [],
    produktStatistik: [],
  }
}

const bestand = {
  sollBestandCents: 34000,
  anfangsbestandCents: 15000,
  bareinnahmenCents: 17000,
  einlagenCents: 3000,
  entnahmenCents: 1000,
}

// Soll-Bestand 340,00 € with breakdown; every booking succeeds.
function backend({
  kassensitzung = null,
  buchungen = [],
  offeneTische = [],
  offeneSaldiCents = 0,
  tseKonfiguriert = false,
}: {
  kassensitzung?: AktiveKassensitzung | null
  buchungen?: GeldtransitBuchung[]
  offeneTische?: OffenerTisch[]
  offeneSaldiCents?: number
  tseKonfiguriert?: boolean
} = {}): FakeBackend {
  return new FakeBackend()
    .respond('admin/get-aktive-kassensitzung', kassensitzung)
    .respond('admin/get-kassenbestand', bestand)
    .respond('admin/get-geldtransit-liste', buchungen)
    .respond(
      'admin/get-live-reporting',
      liveReporting(offeneTische, offeneSaldiCents),
    )
    .respond('admin/get-tse-konfiguration', {
      apiKeyGesetzt: tseKonfiguriert,
      apiSecretGesetzt: tseKonfiguriert,
      tssId: '',
      clientId: '',
      istKonfiguriert: tseKonfiguriert,
    })
    .respond('admin/get-tse-status', {
      umgebung: 'LIVE',
      istKonfiguriert: tseKonfiguriert,
    })
    .respond('admin/kassensitzung-eroeffnen', { zNr: 1 })
    .respond('admin/kasse-abschliessen', {
      ausfallResteAnzahl: 0,
      fehlgeschlagenAnzahl: 0,
      ohneKonfigurationAnzahl: 0,
    })
}

// Waits for a query whose data leaves no visible trace in the UI.
async function geladen(queryClient: QueryClient, key: string) {
  await waitFor(() => {
    expect(queryClient.getQueryState([key])?.status).toBe('success')
  })
}

function renderPage(fake: FakeBackend = backend()) {
  return renderWithBackend(<KassensitzungPage />, fake)
}

function renderSection(fake: FakeBackend) {
  return renderWithBackend(
    <KasseAbschliessenSection
      kassensitzungNr={1}
      abschlussUnterbrochen={false}
      onSuccess={vi.fn<() => void>()}
    />,
    fake,
  )
}

// Returns once Soll-Bestand and the open tables have loaded.
async function renderAbschluss(fake: FakeBackend = backend()) {
  const { queryClient } = renderSection(fake)
  await screen.findByText('340,00 €')
  await geladen(queryClient, LIVE_REPORTING_KEY)
}

async function zaehle(user: UserEvent, betrag: string) {
  await user.type(await screen.findByLabelText('Gezählter Ist-Bestand'), betrag)
}

function abschliessenKnopf() {
  return screen.getByRole('button', { name: 'Kasse endgültig abschließen…' })
}

async function oeffneRueckfrage(user: UserEvent, betrag: string) {
  await zaehle(user, betrag)
  await waitFor(() => {
    expect(abschliessenKnopf()).toBeEnabled()
  })
  await user.click(abschliessenKnopf())
}

async function bestaetige(user: UserEvent) {
  await user.click(screen.getByRole('button', { name: 'Kasse abschließen' }))
}

async function schliesseAb(user: UserEvent, betrag: string) {
  await oeffneRueckfrage(user, betrag)
  await bestaetige(user)
}

beforeEach(() => {
  VorgangsRegisterSingleton.zuruecksetzen()
})

afterEach(() => {
  cleanup()
  vi.clearAllMocks()
})

describe('KassensitzungPage', () => {
  it('zeigt bei Query-Fehler einen Fehlerzustand statt des Steppers', async () => {
    renderPage(backend().fail('admin/get-aktive-kassensitzung'))

    expect(
      await screen.findByText('Kassendaten konnten nicht geladen werden'),
    ).toBeInTheDocument()
    expect(screen.queryByText('2 · Laufender Betrieb')).not.toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: 'Erneut versuchen' }),
    ).toBeInTheDocument()
  })

  it('zeigt im Leerzustand Schritt 1 als aktives Eröffnen-Formular, Schritte 2–3 ausgegraut', async () => {
    renderPage()

    expect(
      await screen.findByRole('button', { name: 'Kassensitzung eröffnen' }),
    ).toBeInTheDocument()
    expect(screen.getByText('2 · Laufender Betrieb')).toBeInTheDocument()
    expect(
      screen.getByText('3 · Am Ende des Tages: Kasse abschließen'),
    ).toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: 'Kasse abschließen' }),
    ).not.toBeInTheDocument()
  })

  it('zeigt bei offener Sitzung den Stepper mit Titel, Soll-Bestand-Aufschlüsselung und Bewegungsliste', async () => {
    const buchungen: GeldtransitBuchung[] = [
      {
        zeitpunkt: '2026-07-11T18:15:00Z',
        richtung: 'entnahme',
        betragCents: 150000,
        kommentar: 'Abschöpfung in den Tresor',
        gebuchtVon: 'nico',
      },
      {
        zeitpunkt: '2026-07-11T12:05:00Z',
        richtung: 'einlage',
        betragCents: 20000,
        kommentar: 'Wechselgeld Nachschub',
        gebuchtVon: 'sophie',
      },
    ]
    renderPage(backend({ kassensitzung: sommerfest, buchungen }))

    expect(
      await screen.findByText('Kassentag Nr. 12 — Sommerfest Tag 2'),
    ).toBeInTheDocument()
    // 340,00 € steht in Schritt 2 und in der Live-Rechnung von Schritt 3.
    expect(
      (await screen.findAllByText('340,00 €')).length,
    ).toBeGreaterThanOrEqual(1)
    expect(screen.getByText('Anfangsbestand')).toBeInTheDocument()
    expect(screen.getByText('+ Bareinnahmen')).toBeInTheDocument()
    expect(screen.getByText('+ Einlagen')).toBeInTheDocument()
    expect(screen.getByText('− Entnahmen')).toBeInTheDocument()
    expect(
      await screen.findByText(/Abschöpfung in den Tresor/),
    ).toBeInTheDocument()
    expect(screen.getByText(/Wechselgeld Nachschub/)).toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: 'Geld einlegen' }),
    ).toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: 'Geld entnehmen' }),
    ).toBeInTheDocument()
  })

  it('zeigt im Barrierestatus Schritt 3 mit dem Hinweis auf den unterbrochenen Abschluss', async () => {
    renderPage(
      backend({
        kassensitzung: { ...sommerfest, status: 'wird_abgeschlossen' },
      }),
    )

    expect(
      await screen.findByText('Abschluss unterbrochen — erneut abschließen'),
    ).toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: 'Kassensitzung eröffnen' }),
    ).not.toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: 'Kasse endgültig abschließen…' }),
    ).toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: 'Geld einlegen' }),
    ).not.toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: 'Geld entnehmen' }),
    ).not.toBeInTheDocument()
    expect(screen.getByText('Soll-Bestand')).toBeInTheDocument()
    expect(screen.getByText('Heutige Kassenbewegungen')).toBeInTheDocument()
  })

  // Retry nach verlorener Antwort: die Sitzung ist schon eröffnet; die Seite
  // lädt sie nach, statt beim Eröffnen-Formular stehen zu bleiben.
  it('lädt nach kasse_bereits_geoeffnet die offene Sitzung nach', async () => {
    const fake = backend({ tseKonfiguriert: true })
      .respond(
        'admin/get-aktive-kassensitzung',
        vi.fn().mockReturnValueOnce(null).mockReturnValue(sommerfest),
      )
      .fail(
        'admin/kassensitzung-eroeffnen',
        new BackendError(409, 'kasse_bereits_geoeffnet'),
      )
    const user = userEvent.setup()
    const { queryClient } = renderPage(fake)
    await geladen(queryClient, TSE_KONFIGURATION_KEY)

    await user.type(
      await screen.findByLabelText('Bezeichnung'),
      'Sommerfest Tag 2',
    )
    await user.click(
      screen.getByRole('button', { name: 'Kassensitzung eröffnen' }),
    )

    expect(
      await screen.findByText('Kassentag Nr. 12 — Sommerfest Tag 2'),
    ).toBeInTheDocument()
    expect(toast.error).not.toHaveBeenCalled()
  })

  // kasse_nicht_geoeffnet: der erste Versuch hat schon abgeschlossen.
  // 503: der Abschluss kann in wird_abgeschlossen stecken geblieben sein.
  it.each([
    [
      'kasse_nicht_geoeffnet',
      new BackendError(409, 'kasse_nicht_geoeffnet'),
      null,
      'Die Kasse für den Verkaufstag öffnen',
    ],
    [
      'einem Serverfehler',
      new BackendError(503, 'service_unavailable'),
      { ...sommerfest, status: 'wird_abgeschlossen' as const },
      'Abschluss unterbrochen — erneut abschließen',
    ],
  ])(
    'lädt nach %s beim Abschluss den Sitzungsstatus nach',
    async (_fall, fehler, danach, erwartet) => {
      const fake = backend()
        .respond(
          'admin/get-aktive-kassensitzung',
          vi.fn().mockReturnValueOnce(sommerfest).mockReturnValue(danach),
        )
        .fail('admin/kasse-abschliessen', fehler)
      const user = userEvent.setup()
      renderPage(fake)

      await schliesseAb(user, '342,50')

      expect(await screen.findByText(erwartet)).toBeInTheDocument()
    },
  )

  // Im Funkloch scheitert nach dem Abschluss auch der Status-Refetch; die
  // geladene Sitzung bleibt stehen, derselbe Button versucht es erneut.
  it('behält Rückfrage und Ist-Bestand, wenn nach dem Abschluss auch der Status-Refetch scheitert', async () => {
    const fake = backend()
      .respond(
        'admin/get-aktive-kassensitzung',
        vi
          .fn()
          .mockReturnValueOnce(sommerfest)
          .mockImplementation(() => {
            throw new BackendError(400, 'test_fehler')
          }),
      )
      .fail('admin/kasse-abschliessen', new TypeError('Failed to fetch'))
    const user = userEvent.setup()
    const { queryClient } = renderPage(fake)

    await schliesseAb(user, '342,50')

    await waitFor(() => {
      expect(queryClient.getQueryState(['aktive-kassensitzung'])?.status).toBe(
        'error',
      )
    })
    expect(
      screen.queryByText('Kassendaten konnten nicht geladen werden'),
    ).not.toBeInTheDocument()
    expect(screen.getByText('Kasse abschließen?')).toBeInTheDocument()
    expect(screen.getAllByText('342,50 €').length).toBeGreaterThanOrEqual(2)
  })
})

describe('KasseAbschliessenSection', () => {
  it('verlangt eine Zählung vor der Rückfrage', async () => {
    const user = userEvent.setup()
    await renderAbschluss()

    expect(screen.getByText('Gezählt').nextSibling).toHaveTextContent('—')
    expect(screen.getByText('Differenz').nextSibling).toHaveTextContent('—')

    await user.click(abschliessenKnopf())

    expect(
      await screen.findByText('Trag den gezählten Betrag ein.'),
    ).toBeInTheDocument()
    expect(screen.queryByText('Kasse abschließen?')).not.toBeInTheDocument()
  })

  it('schließt mit gezählten 0,00 € ab', async () => {
    const fake = backend()
    const user = userEvent.setup()
    await renderAbschluss(fake)

    await oeffneRueckfrage(user, '0')
    expect(screen.getByLabelText('Gezählter Ist-Bestand')).toHaveValue('0,00')
    await bestaetige(user)

    await waitFor(() => {
      expect(fake.bodies('admin/kasse-abschliessen')).toEqual([
        { istBestandCents: 0, sollBestandCents: 34000 },
      ])
    })
  })

  it('sperrt den Abschluss ohne Soll-Bestand', async () => {
    const { queryClient } = renderSection(
      backend().fail(
        'admin/get-kassenbestand',
        new BackendError(400, 'test_fehler'),
      ),
    )
    await geladen(queryClient, LIVE_REPORTING_KEY)

    expect(abschliessenKnopf()).toBeDisabled()
  })

  it('lässt den Abschluss zu, wenn die offenen Tische nicht laden', async () => {
    renderSection(
      backend().fail(
        'admin/get-live-reporting',
        new BackendError(400, 'test_fehler'),
      ),
    )

    await waitFor(() => {
      expect(abschliessenKnopf()).toBeEnabled()
    })
  })

  it.each([
    ['319,99', true],
    ['320,00', true],
    ['320,01', false],
    ['359,99', false],
    ['360,00', true],
  ])(
    'rät bei großer Differenz zum Nachzählen (gezählt %s → %s)',
    async (betrag, raet) => {
      const user = userEvent.setup()
      await renderAbschluss()

      await oeffneRueckfrage(user, betrag)

      expect(
        screen.queryAllByText(
          'Das ist viel. Zähl das Bargeld noch einmal, bevor du abschließt.',
        ),
      ).toHaveLength(raet ? 1 : 0)
    },
  )

  it('rechnet die Differenz live als Ist − Soll, nur den Fehlbetrag in Rot', async () => {
    const user = userEvent.setup()
    await renderAbschluss()

    await user.type(screen.getByLabelText('Gezählter Ist-Bestand'), '337,50')
    const fehlbetrag = screen.getByText('-2,50 €')
    expect(fehlbetrag).toBeInTheDocument()
    expect(fehlbetrag).toHaveClass('text-destructive')

    await user.clear(screen.getByLabelText('Gezählter Ist-Bestand'))
    await user.type(screen.getByLabelText('Gezählter Ist-Bestand'), '342,50')
    expect(screen.getByText('+2,50 €')).not.toHaveClass('text-destructive')
  })

  it('sperrt den Abschluss bei offenen Tischen und verlinkt jeden Tisch', async () => {
    await renderAbschluss(
      backend({ offeneTische: zweiOffeneTische, offeneSaldiCents: 41200 }),
    )

    expect(
      screen.getByText('2 Tische sind noch offen (412,00 €).'),
    ).toBeInTheDocument()
    expect(
      screen.getByRole('link', { name: /^Tisch 1: 250,00\s€$/ }),
    ).toHaveAttribute('href', '/service/tische/1')
    expect(
      screen.getByRole('link', { name: /^Tisch 2: 162,00\s€$/ }),
    ).toHaveAttribute('href', '/service/tische/2')
    expect(abschliessenKnopf()).toBeDisabled()
  })

  it('lässt einen unterbrochenen Abschluss trotz offener Tische wiederholen', async () => {
    const fake = backend({
      kassensitzung: { ...sommerfest, status: 'wird_abgeschlossen' },
      offeneTische: zweiOffeneTische,
      offeneSaldiCents: 41200,
    })
    const user = userEvent.setup()
    renderPage(fake)

    expect(
      await screen.findByText('2 Tische sind noch offen (412,00 €).'),
    ).toBeInTheDocument()
    await schliesseAb(user, '342,50')

    await waitFor(() => {
      expect(fake.bodies('admin/kasse-abschliessen')).toEqual([
        { istBestandCents: 34250, sollBestandCents: 34000 },
      ])
    })
  })

  it('zeigt ohne offene Tische keine Warnung', async () => {
    await renderAbschluss()

    expect(screen.queryByText(/noch offen/)).not.toBeInTheDocument()
  })

  it('stellt Soll, Ist und Differenz im Bestätigungsdialog gegenüber', async () => {
    const user = userEvent.setup()
    await renderAbschluss()

    await oeffneRueckfrage(user, '342,50')

    expect(screen.getByText('Kasse abschließen?')).toBeInTheDocument()
    // Der Ist-Bestand steht in der Live-Rechnung und im Dialog — zweimal.
    expect(screen.getAllByText('342,50 €').length).toBeGreaterThanOrEqual(2)
    expect(
      screen.getByRole('button', { name: 'Kasse abschließen' }),
    ).toBeInTheDocument()
  })

  it('übernimmt die Zählhilfe-Summe in das Ist-Bestand-Feld', async () => {
    const user = userEvent.setup()
    await renderAbschluss()

    await user.click(screen.getByRole('button', { name: /Zählhilfe öffnen/ }))
    // 3×100 € (30000) + 2×20 € (4000) = 34000 → 340,00 €.
    await user.type(screen.getByLabelText('100 €'), '3')
    await user.type(screen.getByLabelText('20 €'), '2')
    await user.click(screen.getByRole('button', { name: 'Übernehmen' }))

    expect(screen.getByLabelText('Gezählter Ist-Bestand')).toHaveValue('340,00')
  })

  it.each([
    [
      { ausfallResteAnzahl: 2, fehlgeschlagenAnzahl: 3 },
      'Kasse abgeschlossen. 2 Vorgänge werden nach Rückkehr der TSE nachsigniert. 3 Vorgänge hat die TSE abgelehnt. Sie bleiben ohne Signatur. 1 Vorgang ohne TSE-Signatur (keine TSE konfiguriert).',
    ],
    [
      { ausfallResteAnzahl: 0, fehlgeschlagenAnzahl: 1 },
      'Kasse abgeschlossen. 1 Vorgang hat die TSE abgelehnt. Er bleibt ohne Signatur. 1 Vorgang ohne TSE-Signatur (keine TSE konfiguriert).',
    ],
  ])(
    'nennt abgelehnte Vorgänge getrennt vom Nachsignieren (%o)',
    async (anzahlen, meldung) => {
      const user = userEvent.setup()
      await renderAbschluss(
        backend().respond('admin/kasse-abschliessen', {
          ...anzahlen,
          ohneKonfigurationAnzahl: 1,
        }),
      )

      await schliesseAb(user, '342,50')

      await waitFor(() => {
        expect(toast.success).toHaveBeenCalledWith(meldung)
      })
    },
  )

  it('verlangt nach einer Zwischenbuchung eine neue Zählung', async () => {
    const fake = backend()
      .respond(
        'admin/get-kassenbestand',
        vi
          .fn()
          .mockReturnValueOnce(bestand)
          .mockReturnValue({ ...bestand, sollBestandCents: -1000 }),
      )
      .fail(
        'admin/kasse-abschliessen',
        new BackendError(400, 'buchungen_nach_kassensturz'),
      )
    const user = userEvent.setup()
    await renderAbschluss(fake)

    await schliesseAb(user, '342,50')

    expect(await screen.findByText('-10,00 €')).toBeInTheDocument()
    expect(toast.error).toHaveBeenCalledWith(
      'Seit der Zählung wurde noch gebucht. Zähl das Bargeld neu und trag den Betrag ein.',
    )
    expect(screen.queryByText('Kasse abschließen?')).not.toBeInTheDocument()
    expect(screen.getByLabelText('Gezählter Ist-Bestand')).toHaveValue('')
    expect(screen.getByText('Gezählt').nextSibling).toHaveTextContent('—')

    // Die neue Zählung trägt den neuen, hier negativen Soll-Bestand.
    await schliesseAb(user, '0')
    await waitFor(() => {
      expect(fake.bodies('admin/kasse-abschliessen')).toEqual([
        { istBestandCents: 34250, sollBestandCents: 34000 },
        { istBestandCents: 0, sollBestandCents: -1000 },
      ])
    })
  })

  // Ein Verkauf löst die 409 aus und hebt den Soll-Bestand hinter der Rückfrage.
  it('hält den Soll-Bestand der Rückfrage gegen einen Verkauf fest', async () => {
    const fake = backend()
      .respond(
        'admin/get-kassenbestand',
        vi
          .fn()
          .mockReturnValueOnce(bestand)
          .mockReturnValue({ ...bestand, sollBestandCents: 35000 }),
      )
      .fail(
        'admin/kasse-abschliessen',
        new BackendError(409, 'signaturen_ausstehend', { anzahl: 1 }),
      )
    const user = userEvent.setup()
    await renderAbschluss(fake)

    await schliesseAb(user, '340,00')
    await screen.findByText('350,00 €')
    const rueckfrage = within(screen.getByRole('alertdialog'))
    expect(rueckfrage.getAllByText('340,00 €')).toHaveLength(2)
    expect(rueckfrage.queryByText('-10,00 €')).not.toBeInTheDocument()

    await bestaetige(user)
    await waitFor(() => {
      expect(fake.bodies('admin/kasse-abschliessen')).toEqual([
        { istBestandCents: 34000, sollBestandCents: 34000 },
        { istBestandCents: 34000, sollBestandCents: 34000 },
      ])
    })
  })

  it('zeigt bei ausstehenden Signaturen eine Meldung und lässt den Abschluss erneut anfordern', async () => {
    const user = userEvent.setup()
    await renderAbschluss(
      backend().fail(
        'admin/kasse-abschliessen',
        new BackendError(409, 'signaturen_ausstehend', {
          anzahl: 2,
        }),
      ),
    )

    await schliesseAb(user, '342,50')

    await waitFor(() => {
      expect(toast.warning).toHaveBeenCalledWith(
        expect.stringContaining('2 Vorgänge sind noch nicht signiert'),
      )
    })
    expect(screen.getByText('Kasse abschließen?')).toBeInTheDocument()
  })
})

describe('KasseAbschliessenSection im Vorgangs-Register', () => {
  it('meldet den eingetippten Ist-Bestand samt offener Rückfrage als einen Vorgang', async () => {
    const user = userEvent.setup()
    await renderAbschluss()

    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)

    await user.type(screen.getByLabelText('Gezählter Ist-Bestand'), '342,50')
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(1)

    await user.click(
      screen.getByRole('button', { name: 'Kasse endgültig abschließen…' }),
    )
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(1)

    // Abbrechen schließt nur die Rückfrage; der gezählte Betrag steht weiter da.
    await user.click(screen.getByRole('button', { name: 'Abbrechen' }))
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(1)
  })

  it('gibt den Vorgang frei, sobald der Abschluss gebucht ist', async () => {
    const user = userEvent.setup()
    await renderAbschluss()

    await schliesseAb(user, '342,50')

    await waitFor(() => {
      expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)
    })
  })
})
