import { cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router'
import type { toast } from 'sonner'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type {
  Betreiber,
  Kassenidentitaet,
} from '@/admin/components/betreiber/BetreiberBackend'
import { TSE_TEST_WARNUNG } from '@/admin/components/tse/tseAmpel'
import type {
  TSESignaturQueue,
  TSEStatus,
  TSEStoerung,
} from '@/admin/components/tse/TSEBackend'
import { BackendError } from '@/lib/Backend'
import type { Handler } from '@/test/FakeBackend'
import { FakeBackend } from '@/test/FakeBackend'
import { renderWithBackend } from '@/test/render'

import { FinanzamtPage } from './FinanzamtPage'

vi.mock('sonner', () => ({
  toast: {
    success: vi.fn<typeof toast.success>(),
    error: vi.fn<typeof toast.error>(),
    warning: vi.fn<typeof toast.warning>(),
  },
}))

function makeBetreiber(overrides: Partial<Betreiber> = {}): Betreiber {
  return {
    vereinsname: 'Musterverein e.V.',
    strasse: 'Musterstraße 1',
    plz: '12345',
    ort: 'Musterstadt',
    steuernummer: null,
    ustId: null,
    elsterGemeldetAm: null,
    istVollstaendig: true,
    ...overrides,
  }
}

const kassenidentitaet: Kassenidentitaet = {
  seriennummer: 'a3f8c2e1-7b94-4d06-9e2a-51c8f0b7d3a9',
  angelegtAm: '2026-07-01T10:00:00Z',
}

const liveTse: TSEStatus = { umgebung: 'LIVE', istKonfiguriert: true }

function normaleQueue(): TSESignaturQueue {
  return {
    offeneAuftraege: 3,
    fehlgeschlageneAuftraege: 0,
    letzterFehler: '',
    rueckstandSekunden: 12,
    rueckstandKritisch: false,
    signaturenProMinute: 20,
    signierdauerP95Sekunden: 1.2,
  }
}

function backend({
  betreiber = makeBetreiber(),
  tseStatus = liveTse,
  queue = normaleQueue(),
  stoerungen = [],
}: {
  betreiber?: Betreiber
  tseStatus?: TSEStatus
  queue?: TSESignaturQueue
  stoerungen?: TSEStoerung[]
} = {}): FakeBackend {
  return new FakeBackend()
    .respond('admin/get-betreiber', betreiber)
    .respond('admin/get-kassenidentitaet', kassenidentitaet)
    .respond('admin/get-tse-status', tseStatus)
    .respond('admin/get-tse-signatur-queue', queue)
    .respond('admin/get-tse-stoerungen', { stoerungen })
}

const haengt = () => new Promise<never>(() => undefined)

function zeigePage(fake: FakeBackend) {
  return renderWithBackend(
    <MemoryRouter>
      <FinanzamtPage />
    </MemoryRouter>,
    fake,
  )
}

// While the TSE status loads, page and checklist say it is being checked;
// assertions wait until every query has settled.
async function renderPage(fake: FakeBackend = backend()) {
  const { queryClient } = zeigePage(fake)
  await waitFor(() => {
    expect(queryClient.isFetching()).toBe(0)
  })
}

afterEach(() => {
  cleanup()
  vi.clearAllMocks()
})

describe('FinanzamtPage — Einrichtungs-Checkliste', () => {
  it('zeigt „0 von 3" ohne Vereinsdaten, TSE und Meldung', async () => {
    await renderPage(
      backend({
        betreiber: makeBetreiber({
          vereinsname: '',
          strasse: '',
          plz: '',
          ort: '',
          istVollstaendig: false,
        }),
        tseStatus: { umgebung: '', istKonfiguriert: false },
      }),
    )

    expect(
      screen.getByText('Einrichtung — 0 von 3 Schritten erledigt'),
    ).toBeInTheDocument()
    expect(
      screen.getByRole('link', { name: 'TSE einrichten' }),
    ).toHaveAttribute('href', '/admin/tse-einrichtung')
  })

  it('bietet den Wizard-Link auch bei aktiver TSE an', async () => {
    await renderPage(backend())

    expect(screen.getByText(/Cloud-TSE verbunden/)).toBeInTheDocument()
    expect(
      screen.getByRole('link', { name: 'TSE einrichten' }),
    ).toHaveAttribute('href', '/admin/tse-einrichtung')
  })

  it('wertet eine TSE in der Test-Umgebung nicht als erledigt', async () => {
    await renderPage(
      backend({ tseStatus: { umgebung: 'TEST', istKonfiguriert: true } }),
    )

    expect(screen.getByText(TSE_TEST_WARNUNG)).toBeInTheDocument()
    expect(screen.queryByText(/Cloud-TSE verbunden/)).not.toBeInTheDocument()
    expect(
      screen.getByRole('link', { name: 'TSE einrichten' }),
    ).toHaveAttribute('href', '/admin/tse-einrichtung')
  })

  it('sagt beim ersten Laden des TSE-Status, dass er geprüft wird', async () => {
    zeigePage(
      backend()
        .respond('admin/get-tse-status', haengt)
        .respond('admin/get-tse-signatur-queue', haengt)
        .respond('admin/get-tse-stoerungen', haengt),
    )

    expect(await screen.findByText('2 · TSE wird geprüft')).toBeInTheDocument()
    expect(screen.getByText('TSE wird geprüft')).toHaveClass(
      'text-muted-foreground',
    )
    expect(screen.getAllByText('Wird geprüft.')).toHaveLength(2)
    expect(
      screen.queryByText(/unbekannt|nicht abrufbar|signiert normal/),
    ).not.toBeInTheDocument()
  })

  it('nennt den TSE-Status unbekannt, wenn seine Abfragen scheitern', async () => {
    await renderPage(
      backend()
        .fail('admin/get-tse-status')
        .fail('admin/get-tse-signatur-queue')
        .fail('admin/get-tse-stoerungen'),
    )

    expect(screen.getByText('2 · TSE-Status unbekannt')).toBeInTheDocument()
    expect(screen.getByText('TSE-Status unbekannt')).toHaveClass(
      'text-muted-foreground',
    )
    expect(
      screen.queryByText(
        /darf nicht kassiert werden|signiert normal|nicht eingerichtet|Kein Vorgang fehlgeschlagen|ohne Ausfall/,
      ),
    ).not.toBeInTheDocument()
  })

  it('zeigt einen Ladefehler statt der leeren Checkliste, wenn die Betreiber-Query fehlschlägt', async () => {
    const getBetreiber = vi
      .fn<Handler>()
      .mockImplementationOnce(() => {
        throw new BackendError(400, 'netzfehler')
      })
      .mockReturnValue(makeBetreiber())
    await renderPage(backend().respond('admin/get-betreiber', getBetreiber))

    expect(
      screen.getByText('Vereinsdaten konnten nicht geladen werden'),
    ).toBeInTheDocument()
    expect(
      screen.queryByText(/von 3 Schritten erledigt/),
    ).not.toBeInTheDocument()

    await userEvent.click(
      screen.getByRole('button', { name: 'Erneut versuchen' }),
    )
    expect(
      await screen.findByText(/von 3 Schritten erledigt/),
    ).toBeInTheDocument()
    expect(getBetreiber).toHaveBeenCalledTimes(2)
  })

  it('zeigt „2 von 3" mit Vereinsdaten und TSE, aber offener Meldung', async () => {
    await renderPage()

    expect(
      screen.getByText('Einrichtung — 2 von 3 Schritten erledigt'),
    ).toBeInTheDocument()
    expect(screen.getByText(/§ 146a Abs\. 4 AO/)).toBeInTheDocument()
    expect(
      screen.getByText('Seriennummer des elektronischen Aufzeichnungssystems'),
    ).toBeInTheDocument()
    expect(screen.getByText(kassenidentitaet.seriennummer)).toBeInTheDocument()
    expect(
      screen.getByText('Inbetriebnahme (für ELSTER): 01.07.2026'),
    ).toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: 'Als erledigt markieren' }),
    ).toBeInTheDocument()
  })

  it('rät zum Abschreiben, wenn der Browser das Kopieren der Seriennummer ablehnt', async () => {
    const user = userEvent.setup()
    await renderPage()
    const writeText = vi
      .spyOn(navigator.clipboard, 'writeText')
      .mockRejectedValue(new Error('abgelehnt'))

    await user.click(
      screen.getByRole('button', { name: 'Seriennummer kopieren' }),
    )

    expect(
      await screen.findByText('Kopieren ist nicht möglich. Bitte abschreiben.'),
    ).toBeInTheDocument()
    writeText.mockRestore()
  })

  it('zeigt „3 von 3" und „Gemeldet am {Datum}" nach erfolgter Meldung', async () => {
    await renderPage(
      backend({ betreiber: makeBetreiber({ elsterGemeldetAm: '2026-07-12' }) }),
    )

    expect(
      screen.getByText('Einrichtung — 3 von 3 Schritten erledigt'),
    ).toBeInTheDocument()
    expect(screen.getByText(/Gemeldet am/)).toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: 'Zurücknehmen' }),
    ).toBeInTheDocument()
    expect(screen.queryByText(/Noch offen — Frist/)).not.toBeInTheDocument()
  })

  it('ruft setElsterMeldung beim Abhaken der Kassenmeldung', async () => {
    let elsterGemeldetAm: string | null = null
    const fake = backend()
      .respond('admin/get-betreiber', () => makeBetreiber({ elsterGemeldetAm }))
      .respond('admin/elster-meldung-setzen', () => {
        elsterGemeldetAm = '2026-07-12'
        return {}
      })
    await renderPage(fake)

    await userEvent.click(
      screen.getByRole('button', { name: 'Als erledigt markieren' }),
    )

    expect(
      await screen.findByText('Einrichtung — 3 von 3 Schritten erledigt'),
    ).toBeInTheDocument()
    expect(fake.bodies('admin/elster-meldung-setzen')).toHaveLength(1)
  })
})

describe('FinanzamtPage — Betreiber-Stammdaten', () => {
  it('zeigt die Schema-Meldung am Feld und speichert nicht', async () => {
    const fake = backend()
    await renderPage(fake)

    await userEvent.click(screen.getByRole('button', { name: 'Bearbeiten' }))
    await userEvent.clear(screen.getByLabelText('Vereinsname *'))
    await userEvent.click(screen.getByRole('button', { name: 'Speichern' }))

    expect(
      await screen.findByText('Vereinsname ist erforderlich.'),
    ).toBeInTheDocument()
    expect(fake.bodies('admin/update-betreiber')).toHaveLength(0)
  })

  it('sendet ein geleertes optionales Feld als null', async () => {
    const fake = backend({
      betreiber: makeBetreiber({ steuernummer: '12/345/67890' }),
    }).respond('admin/update-betreiber', {})
    await renderPage(fake)

    await userEvent.click(screen.getByRole('button', { name: 'Bearbeiten' }))
    await userEvent.clear(screen.getByLabelText('Steuernummer (optional)'))
    await userEvent.click(screen.getByRole('button', { name: 'Speichern' }))

    await waitFor(() => {
      expect(fake.bodies('admin/update-betreiber')).toEqual([
        {
          vereinsname: 'Musterverein e.V.',
          strasse: 'Musterstraße 1',
          plz: '12345',
          ort: 'Musterstadt',
          steuernummer: null,
          ustId: null,
        },
      ])
    })
  })
})

describe('FinanzamtPage — Läuft-alles-Ampel', () => {
  it('zeigt den grünen Normalzustand als Klartext', async () => {
    await renderPage()

    expect(screen.getByText('Ja — TSE signiert normal')).toBeInTheDocument()
  })
})

describe('FinanzamtPage — Signatur-Warteschlange', () => {
  it('meldet fehlgeschlagene Signaturen zuerst, auch ohne offene Aufträge', async () => {
    await renderPage(
      backend({
        queue: {
          ...normaleQueue(),
          offeneAuftraege: 0,
          rueckstandSekunden: 0,
          rueckstandKritisch: false,
          fehlgeschlageneAuftraege: 2,
          letzterFehler: 'TSE nicht erreichbar',
        },
      }),
    )

    expect(
      screen.getByText(
        '2 Vorgänge sind fehlgeschlagen. Keine Vorgänge in der Warteschlange.',
      ),
    ).toBeInTheDocument()
  })

  it('beruhigt nicht, wenn neben einem kleinen Rückstand ein Vorgang fehlgeschlagen ist', async () => {
    await renderPage(
      backend({ queue: { ...normaleQueue(), fehlgeschlageneAuftraege: 2 } }),
    )

    expect(
      screen.getByText(
        '2 Vorgänge sind fehlgeschlagen. 3 Vorgänge warten (ältester 12 s).',
      ),
    ).toBeInTheDocument()
    expect(
      screen.queryByText(/normal bei vollem Betrieb/),
    ).not.toBeInTheDocument()
  })

  it('beruhigt nicht mehr, wenn der Rückstand die Warnschwelle erreicht', async () => {
    await renderPage(
      backend({
        queue: {
          ...normaleQueue(),
          rueckstandSekunden: 90,
          rueckstandKritisch: true,
        },
      }),
    )

    expect(screen.getByText(/der Rückstand ist zu groß/)).toBeInTheDocument()
    expect(
      screen.queryByText(/normal bei vollem Betrieb/),
    ).not.toBeInTheDocument()
  })

  it('führt Fehler-Zähler und letzten Fehlertext in den Roh-Metriken', async () => {
    await renderPage(
      backend({
        queue: {
          ...normaleQueue(),
          fehlgeschlageneAuftraege: 2,
          letzterFehler: 'TSE nicht erreichbar',
        },
      }),
    )

    await userEvent.click(
      screen.getByRole('button', { name: /Technische Details/ }),
    )

    expect(screen.getByText('Fehlgeschlagen')).toBeInTheDocument()
    expect(screen.getByText('Letzter Fehler')).toBeInTheDocument()
    expect(screen.getByText('TSE nicht erreichbar')).toBeInTheDocument()
  })
})

describe('FinanzamtPage — Collapsibles', () => {
  it('blendet die Roh-Metriken erst nach Klick auf „Technische Details" ein', async () => {
    await renderPage()

    expect(screen.queryByText('Signaturen/Minute')).not.toBeInTheDocument()

    await userEvent.click(
      screen.getByRole('button', { name: /Technische Details/ }),
    )

    expect(screen.getByText('Signaturen/Minute')).toBeInTheDocument()
  })

  it('bietet das Störungsprotokoll aufklappbar an, wenn Störungen vorliegen', async () => {
    await renderPage(
      backend({
        stoerungen: [
          {
            id: 1,
            beginn: '2026-07-05T14:00:00Z',
            ende: '2026-07-05T14:04:00Z',
            grundArt: 'rueckstand',
            fehlertext: 'Nachsigniert nach kurzem Rückstand',
          },
        ],
      }),
    )

    expect(screen.getByText(/1 dokumentierte Störung/)).toBeInTheDocument()
    expect(
      screen.queryByText('Nachsigniert nach kurzem Rückstand'),
    ).not.toBeInTheDocument()

    await userEvent.click(
      screen.getByRole('button', { name: /Protokoll ansehen/ }),
    )
    expect(
      screen.getByText('Nachsigniert nach kurzem Rückstand'),
    ).toBeInTheDocument()
  })
})
