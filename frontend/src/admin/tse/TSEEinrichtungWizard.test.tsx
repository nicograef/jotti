import { cleanup, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { toast } from 'sonner'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import type {
  TSEEinrichtenErgebnis,
  TSESetupBefund,
  TSEVerbindungStatus,
} from '@/admin/components/tse/TSEBackend'
import { BackendError } from '@/lib/Backend'
import { VorgangsRegisterSingleton } from '@/lib/VorgangsRegister'
import { FakeBackend } from '@/test/FakeBackend'
import { renderWithBackend } from '@/test/render'

import { TSEEinrichtungWizard } from './TSEEinrichtungWizard'

vi.mock('sonner', () => ({
  toast: {
    success: vi.fn<typeof toast.success>(),
    error: vi.fn<typeof toast.error>(),
  },
}))

// UNINITIALIZED: übernehmbar, aber nur mit Admin-PIN bzw. Admin-PUK.
const uebernehmbarerBefund: TSESetupBefund = {
  umgebung: 'TEST',
  vorhandeneTss: [
    {
      id: 'tss-1',
      state: 'UNINITIALIZED',
      passenderClient: null,
      uebernehmbar: true,
      einsatzbereit: false,
      pinErforderlich: true,
    },
  ],
  neuanlageMoeglich: false,
}

// INITIALIZED plus REGISTERED Client: einsatzbereit ohne Admin-PIN.
const einsatzbereiterBefund: TSESetupBefund = {
  umgebung: 'TEST',
  vorhandeneTss: [
    {
      id: 'tss-1',
      state: 'INITIALIZED',
      passenderClient: {
        id: 'client-1',
        serialNumber: 'jotti-1',
        state: 'REGISTERED',
      },
      uebernehmbar: true,
      einsatzbereit: true,
      pinErforderlich: false,
    },
  ],
  neuanlageMoeglich: false,
}

const leererBefund: TSESetupBefund = {
  umgebung: 'TEST',
  vorhandeneTss: [],
  neuanlageMoeglich: true,
}

const neueTseErgebnis: TSEEinrichtenErgebnis = {
  tssId: 'tss-1',
  clientId: 'client-1',
  puk: 'PUK-123456',
  adminPin: '12345',
  umgebung: 'TEST',
}

const bestaetigteVerbindung: TSEVerbindungStatus = {
  umgebung: 'TEST',
  tssState: 'INITIALIZED',
  clientState: 'REGISTERED',
  clientSerialNumber: 'jotti-1',
  seriennummerKorrekt: true,
  signiertfaehig: true,
}

// useTSEKonfiguration in the result step queries the stored configuration.
function backend(befund: TSESetupBefund): FakeBackend {
  return new FakeBackend()
    .respond('admin/tse-setup-pruefen', befund)
    .respond('admin/get-tse-konfiguration', {
      apiKeyGesetzt: false,
      apiSecretGesetzt: false,
      tssId: '',
      clientId: '',
      istKonfiguriert: false,
    })
    .respond('admin/get-betreiber', {
      vereinsname: 'TSV Musterhausen e.V.',
      strasse: 'Hauptstraße 1',
      plz: '79100',
      ort: 'Musterhausen',
      steuernummer: null,
      ustId: null,
      elsterGemeldetAm: null,
      istVollstaendig: true,
    })
}

beforeEach(() => {
  VorgangsRegisterSingleton.zuruecksetzen()
})

afterEach(() => {
  cleanup()
  vi.useRealTimers()
})

async function bisZumBefund(
  user: ReturnType<typeof userEvent.setup>,
  fake: FakeBackend,
) {
  renderWithBackend(<TSEEinrichtungWizard />, fake)

  await user.type(screen.getByLabelText('API-Key'), 'key')
  await user.type(screen.getByLabelText('API-Secret'), 'secret')
  await user.click(screen.getByRole('button', { name: 'fiskaly-Konto prüfen' }))
  // Der Befund-Schritt ist erreicht, sobald sein Rückweg dasteht.
  await screen.findByRole('button', { name: 'Andere Zugangsdaten' })
}

describe('TSEEinrichtungWizard im Vorgangs-Register', () => {
  it('meldet getippte Zugangsdaten und gibt sie beim Leeren frei', async () => {
    const user = userEvent.setup()
    renderWithBackend(
      <TSEEinrichtungWizard />,
      backend({ umgebung: 'TEST', vorhandeneTss: [], neuanlageMoeglich: true }),
    )

    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)

    await user.type(screen.getByLabelText('API-Key'), 'key')
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(1)

    // Das zweite Feld ist derselbe Vorgang, kein zweiter.
    await user.type(screen.getByLabelText('API-Secret'), 'secret')
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(1)

    await user.clear(screen.getByLabelText('API-Key'))
    await user.clear(screen.getByLabelText('API-Secret'))
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)
  })

  it('meldet die abgetippte Admin-PIN zusätzlich', async () => {
    const user = userEvent.setup()
    await bisZumBefund(user, backend(uebernehmbarerBefund))

    const vorher = VorgangsRegisterSingleton.anzahlOffen()

    await user.type(screen.getByLabelText('Admin-PIN'), '12345')
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(vorher + 1)

    await user.clear(screen.getByLabelText('Admin-PIN'))
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(vorher)
  })

  it('meldet den abgetippten Admin-PUK, das bloße Aufklappen nicht', async () => {
    const user = userEvent.setup()
    await bisZumBefund(user, backend(uebernehmbarerBefund))

    const vorher = VorgangsRegisterSingleton.anzahlOffen()

    await user.click(
      screen.getByRole('button', { name: 'Ich habe den Admin-PUK' }),
    )
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(vorher)

    await user.type(screen.getByLabelText('Admin-PUK'), 'PUK-123456')
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(vorher + 1)
  })

  it('meldet die begonnene LIVE-Tippbestätigung', async () => {
    const user = userEvent.setup()
    await bisZumBefund(
      user,
      backend({ umgebung: 'LIVE', vorhandeneTss: [], neuanlageMoeglich: true }),
    )

    const vorher = VorgangsRegisterSingleton.anzahlOffen()

    await user.type(screen.getByLabelText(/Zur Bestätigung/), 'LIVE')
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(vorher + 1)
  })

  it('hält den Ergebnis-Schritt gemeldet, bis er verlassen wird — der Verwahr-Haken gibt nicht frei', async () => {
    const user = userEvent.setup()
    await bisZumBefund(
      user,
      backend({ umgebung: 'TEST', vorhandeneTss: [], neuanlageMoeglich: true })
        .respond('admin/tse-einrichten', neueTseErgebnis)
        .respond('admin/test-tse-verbindung', bestaetigteVerbindung),
    )

    const vorZurAnlage = VorgangsRegisterSingleton.anzahlOffen()

    await user.click(screen.getByRole('button', { name: 'TSE einrichten' }))
    await screen.findByText('PUK-123456')
    const mitGeheimnissen = VorgangsRegisterSingleton.anzahlOffen()
    expect(mitGeheimnissen).toBe(vorZurAnlage + 1)

    await user.click(screen.getByRole('checkbox'))
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(mitGeheimnissen)

    await user.click(
      screen.getByRole('button', { name: 'Verbindung testen & abschließen' }),
    )
    await screen.findByText('Verbindung bestätigt')
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(mitGeheimnissen)

    // Erst „Fertig" gibt Geheimnisse und Zugangsdaten frei.
    await user.click(screen.getByRole('button', { name: 'Fertig' }))
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)
  })
})

async function bisZuDenGeheimnissen(
  user: ReturnType<typeof userEvent.setup>,
  fake = backend(leererBefund),
) {
  await bisZumBefund(
    user,
    fake.respond('admin/tse-einrichten', neueTseErgebnis),
  )
  await user.click(screen.getByRole('button', { name: 'TSE einrichten' }))
  await screen.findByText('PUK-123456')
}

describe('TSEEinrichtungWizard — PUK und PIN ablegen', () => {
  it('kopiert PUK und PIN mit Beschriftung', async () => {
    const user = userEvent.setup()
    await bisZuDenGeheimnissen(user)

    await user.click(screen.getByRole('button', { name: 'Kopieren' }))

    expect(
      await screen.findByRole('button', { name: 'Kopiert' }),
    ).toBeInTheDocument()
    expect(await navigator.clipboard.readText()).toBe(
      'Admin-PUK: PUK-123456\nAdmin-PIN: 12345',
    )
  })

  it('rät zum Abschreiben, wenn der Browser das Kopieren ablehnt', async () => {
    const user = userEvent.setup()
    await bisZuDenGeheimnissen(user)
    const writeText = vi
      .spyOn(navigator.clipboard, 'writeText')
      .mockRejectedValue(new Error('abgelehnt'))

    await user.click(screen.getByRole('button', { name: 'Kopieren' }))

    expect(await screen.findByText(/Bitte abschreiben\./)).toBeInTheDocument()
    writeText.mockRestore()
  })

  it('druckt das Blatt mit Vereinsname, PUK und PIN', async () => {
    vi.useFakeTimers({ toFake: ['Date'], now: new Date(2026, 11, 23, 12) })
    let ausdruck: string | null = null
    const print = vi.spyOn(window, 'print').mockImplementation(() => {
      const seite = document.createElement('div')
      seite.innerHTML = document.body.innerHTML
      for (const element of seite.querySelectorAll('.print\\:hidden')) {
        element.remove()
      }
      ausdruck = seite.textContent
    })
    const user = userEvent.setup()
    await bisZuDenGeheimnissen(user)
    await screen.findByText('TSV Musterhausen e.V.')

    await user.click(screen.getByRole('button', { name: 'Blatt drucken' }))

    expect(ausdruck).toBe(
      'TSV Musterhausen e.V.TSS-IDtss-1Admin-PUKPUK-123456Admin-PIN12345Datum: 23.12.2026Getrennt von der Kasse aufbewahren.',
    )
    print.mockRestore()
  })

  it('lässt auf dem Blatt eine Zeile für den Vereinsnamen, wenn er fehlt', async () => {
    const user = userEvent.setup()
    await bisZuDenGeheimnissen(
      user,
      backend(leererBefund).respond('admin/get-betreiber', {
        vereinsname: '',
        strasse: '',
        plz: '',
        ort: '',
        steuernummer: null,
        ustId: null,
        elsterGemeldetAm: null,
        istVollstaendig: false,
      }),
    )

    expect(screen.getByText('Verein')).toBeInTheDocument()
  })
})

describe('TSEEinrichtungWizard — gescheiterte Einrichtung', () => {
  it('zeigt PUK und PIN einer unvollständigen Einrichtung und bietet nach erneuter Prüfung die Übernahme an', async () => {
    const user = userEvent.setup()
    const befunde = [leererBefund, uebernehmbarerBefund]
    await bisZumBefund(
      user,
      backend(leererBefund)
        .respond('admin/tse-setup-pruefen', () => befunde.shift())
        .fail(
          'admin/tse-einrichten',
          new BackendError(
            400,
            'tse_einrichtung_unvollstaendig',
            neueTseErgebnis,
          ),
        ),
    )

    await user.click(screen.getByRole('button', { name: 'TSE einrichten' }))

    expect(await screen.findByText('PUK-123456')).toBeInTheDocument()
    expect(screen.getByText('12345')).toBeInTheDocument()
    const erneutPruefen = screen.getByRole('button', {
      name: 'TSE erneut prüfen',
    })
    expect(erneutPruefen).toBeDisabled()

    await user.click(screen.getByRole('checkbox'))
    await user.click(erneutPruefen)

    expect(
      await screen.findByRole('button', { name: 'TSE übernehmen' }),
    ).toBeInTheDocument()
    expect(screen.queryByText('PUK-123456')).not.toBeInTheDocument()
  })

  it.each(['tse_bereits_eingerichtet', 'tse_einrichtung_fehlgeschlagen'])(
    'prüft nach %s erneut und bietet die angelegte TSE zur Übernahme an',
    async (code) => {
      const user = userEvent.setup()
      const befunde = [leererBefund, uebernehmbarerBefund]
      await bisZumBefund(
        user,
        backend(leererBefund)
          .respond('admin/tse-setup-pruefen', () => befunde.shift())
          .fail('admin/tse-einrichten', new BackendError(400, code)),
      )

      await user.click(screen.getByRole('button', { name: 'TSE einrichten' }))

      expect(
        await screen.findByRole('button', { name: 'TSE übernehmen' }),
      ).toBeInTheDocument()
    },
  )
})

describe('TSEEinrichtungWizard — Sperren der Einrichtung', () => {
  it('sperrt die LIVE-Anlage, bis „LIVE" abgetippt ist', async () => {
    const user = userEvent.setup()
    await bisZumBefund(
      user,
      backend({ umgebung: 'LIVE', vorhandeneTss: [], neuanlageMoeglich: true }),
    )

    const einrichten = screen.getByRole('button', { name: 'TSE einrichten' })
    expect(einrichten).toBeDisabled()

    // Ein anderes Wort gibt nicht frei.
    await user.type(screen.getByLabelText(/Zur Bestätigung/), 'TEST')
    expect(einrichten).toBeDisabled()

    await user.clear(screen.getByLabelText(/Zur Bestätigung/))
    await user.type(screen.getByLabelText(/Zur Bestätigung/), 'LIVE')
    expect(einrichten).toBeEnabled()
  })

  it('meldet eine abgelehnte Admin-PIN als bleibenden Hinweis', async () => {
    const user = userEvent.setup()
    await bisZumBefund(
      user,
      backend(uebernehmbarerBefund).fail(
        'admin/tse-uebernehmen',
        new BackendError(409, 'tse_setup_pin_unbekannt'),
      ),
    )

    await user.type(screen.getByLabelText('Admin-PIN'), '99999')
    await user.click(screen.getByRole('button', { name: 'TSE übernehmen' }))

    expect(
      await screen.findByText('Admin-PIN nicht akzeptiert'),
    ).toBeInTheDocument()
  })

  it('verlangt für eine einsatzbereite TSE keine Admin-PIN', async () => {
    const user = userEvent.setup()
    await bisZumBefund(user, backend(einsatzbereiterBefund))

    expect(screen.queryByLabelText('Admin-PIN')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'TSE übernehmen' })).toBeEnabled()
  })

  it('bietet bei ausschließlich deaktivierten TSE die Neuanlage an', async () => {
    const user = userEvent.setup()
    await bisZumBefund(
      user,
      backend({
        umgebung: 'TEST',
        vorhandeneTss: [
          {
            id: 'tss-alt',
            state: 'DISABLED',
            passenderClient: null,
            uebernehmbar: false,
            einsatzbereit: false,
            pinErforderlich: false,
          },
        ],
        neuanlageMoeglich: true,
      }),
    )

    expect(
      screen.getByRole('button', { name: 'TSE einrichten' }),
    ).toBeInTheDocument()
    expect(
      screen.queryByText('TSE in nicht übernehmbarem Zustand'),
    ).not.toBeInTheDocument()
  })
})
