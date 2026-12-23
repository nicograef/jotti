import { cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, useLocation } from 'react-router'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'

import { BackendError } from '@/lib/Backend'
import { VorgangsRegisterSingleton } from '@/lib/VorgangsRegister'
import { signOut, testToken } from '@/test/auth'
import { FakeBackend } from '@/test/FakeBackend'
import { renderWithBackend } from '@/test/render'

import { LoginForm } from './LoginForm'

// A login that never answers keeps the loading state active during the assertion.
function haengenderLogin(): FakeBackend {
  return new FakeBackend().respond(
    'auth/login',
    () =>
      new Promise<never>(() => {
        /* bleibt pending */
      }),
  )
}

beforeEach(() => {
  VorgangsRegisterSingleton.zuruecksetzen()
})

afterEach(() => {
  cleanup()
  signOut()
})

function Standort() {
  const { pathname, hash } = useLocation()
  return <output data-testid="standort">{pathname + hash}</output>
}

function renderLogin(
  fake = new FakeBackend().respond('auth/login', { token: testToken() }),
  adresse = '/login',
) {
  const { queryClient } = renderWithBackend(
    <MemoryRouter initialEntries={[adresse]}>
      <LoginForm />
      <Standort />
    </MemoryRouter>,
    fake,
  )
  return { fake, queryClient }
}

describe('LoginForm', () => {
  it('zeigt bei leerem Formular die Feldfehler und löst keinen Login aus', async () => {
    const user = userEvent.setup()
    const { fake } = renderLogin()

    await user.click(screen.getByRole('button', { name: /Anmelden/ }))

    expect(
      await screen.findByText(
        'Benutzername muss mindestens 3 Zeichen lang sein.',
      ),
    ).toBeInTheDocument()
    expect(screen.getByText('Passwort ist erforderlich.')).toBeInTheDocument()
    expect(fake.bodies('auth/login')).toHaveLength(0)
  })

  it('deaktiviert den Button während des Ladens (kein Doppel-Submit)', async () => {
    const user = userEvent.setup()
    const { fake } = renderLogin(haengenderLogin())

    await user.type(screen.getByPlaceholderText('Benutzername'), 'anna')
    await user.type(screen.getByPlaceholderText('Passwort'), 'geheim1')
    await user.click(screen.getByRole('button', { name: /Anmelden/ }))

    await waitFor(() => {
      expect(screen.getByRole('button', { name: /Anmelden/ })).toBeDisabled()
    })
    expect(fake.bodies('auth/login')).toHaveLength(1)
  })

  it('submittet gültige Eingaben und ruft den Login-Backend-Aufruf auf', async () => {
    const user = userEvent.setup()
    const { fake } = renderLogin()

    await user.type(screen.getByPlaceholderText('Benutzername'), 'anna')
    await user.type(screen.getByPlaceholderText('Passwort'), 'geheim1')
    await user.click(screen.getByRole('button', { name: /Anmelden/ }))

    await waitFor(() => {
      expect(fake.bodies('auth/login')).toEqual([
        { username: 'anna', password: 'geheim1' },
      ])
    })
  })

  it('kehrt nach abgelaufener Sitzung auf die vorige Seite zurück', async () => {
    const user = userEvent.setup()
    renderLogin(
      undefined,
      '/login?abgelaufen=1&weiter=%2Fservice%2Ftische%2F12',
    )

    expect(
      screen.getByText(
        'Sitzung abgelaufen. Melde dich neu an, dann geht es hier weiter.',
      ),
    ).toBeInTheDocument()
    await user.type(screen.getByPlaceholderText('Benutzername'), 'anna')
    await user.type(screen.getByPlaceholderText('Passwort'), 'geheim1')
    await user.click(screen.getByRole('button', { name: /Anmelden/ }))

    await waitFor(() => {
      expect(screen.getByTestId('standort')).toHaveTextContent(
        /^\/service\/tische\/12$/,
      )
    })
  })

  it('führt ohne abgelaufene Sitzung ohne Hinweis zum üblichen Ziel', async () => {
    const user = userEvent.setup()
    renderLogin(undefined, '/login?weiter=%2F%2Fboese.example')

    expect(screen.queryByText(/Sitzung abgelaufen/)).not.toBeInTheDocument()
    await user.type(screen.getByPlaceholderText('Benutzername'), 'anna')
    await user.type(screen.getByPlaceholderText('Passwort'), 'geheim1')
    await user.click(screen.getByRole('button', { name: /Anmelden/ }))

    await waitFor(() => {
      expect(screen.getByTestId('standort')).toHaveTextContent(/^\/$/)
    })
  })

  it('führt ohne Passwort zum Festlegen', async () => {
    const user = userEvent.setup()
    renderLogin(
      new FakeBackend().fail(
        'auth/login',
        new BackendError(400, 'no_password_set'),
      ),
    )

    await user.type(screen.getByPlaceholderText('Benutzername'), 'petra')
    await user.type(screen.getByPlaceholderText('Passwort'), 'geheim1')
    await user.click(screen.getByRole('button', { name: /Anmelden/ }))

    await waitFor(() => {
      expect(screen.getByTestId('standort')).toHaveTextContent(
        /^\/set-password#benutzer=petra$/,
      )
    })
  })

  // Auf einem geteilten Gerät sähe die neue Servicekraft sonst die Daten der vorigen.
  it('verwirft beim Anmelden den Query-Cache der vorigen Sitzung', async () => {
    const user = userEvent.setup()
    const { queryClient } = renderLogin()
    queryClient.setQueryData(['service', 'eigene-uebersicht'], { offen: 1200 })

    await user.type(screen.getByPlaceholderText('Benutzername'), 'anna')
    await user.type(screen.getByPlaceholderText('Passwort'), 'geheim1')
    await user.click(screen.getByRole('button', { name: /Anmelden/ }))

    await waitFor(() => {
      expect(queryClient.getQueryCache().getAll()).toHaveLength(0)
    })
  })
})

describe('LoginForm im Vorgangs-Register', () => {
  // Bewusst gepinnt: Meldete sich das Anmeldeformular, wartete der erzwungene
  // Reload bis nach der Anmeldung und feuerte genau dort, wo er am meisten
  // stört; ohne Meldung greift er beim Aufschlagen der Anmeldeseite.
  it('meldet weder getippte Zugangsdaten noch den laufenden Login', async () => {
    const user = userEvent.setup()
    renderLogin(haengenderLogin())

    await user.type(screen.getByPlaceholderText('Benutzername'), 'anna')
    await user.type(screen.getByPlaceholderText('Passwort'), 'geheim1')
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)

    await user.click(screen.getByRole('button', { name: /Anmelden/ }))

    await waitFor(() => {
      expect(screen.getByRole('button', { name: /Anmelden/ })).toBeDisabled()
    })
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)
  })
})
