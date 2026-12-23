import { cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { BrowserRouter } from 'react-router'
import { afterEach, beforeAll, describe, expect, it } from 'vitest'

import { AuthSingleton } from '@/lib/Auth'
import { signOut, testToken } from '@/test/auth'
import { FakeBackend } from '@/test/FakeBackend'
import { renderWithBackend } from '@/test/render'

import { PasswordForm } from './PasswordForm'

beforeAll(() => {
  // input-otp ruft nach Fokus/Eingabe in einem Timer document.elementFromPoint
  // auf; jsdom implementiert es nicht.
  document.elementFromPoint = () => null
})

afterEach(() => {
  cleanup()
  signOut()
})

function otpInput(container: HTMLElement): HTMLInputElement {
  const input = container.querySelector('[data-input-otp]')
  if (!(input instanceof HTMLInputElement)) {
    throw new Error('OTP-Eingabefeld nicht gefunden')
  }
  return input
}

function renderPassword(
  fake = new FakeBackend()
    .respond('auth/set-password', {})
    .respond('auth/login', { token: testToken() }),
  adresse = '/set-password',
) {
  window.history.replaceState(null, '', adresse)
  const result = renderWithBackend(
    <BrowserRouter>
      <PasswordForm />
    </BrowserRouter>,
    fake,
  )
  return { fake, ...result }
}

async function legePasswortFest(fake: FakeBackend) {
  const user = userEvent.setup()
  renderPassword(fake, '/set-password#benutzer=petra&code=123456')
  await user.type(screen.getByPlaceholderText('Neues Passwort'), 'geheim1')
  await user.click(screen.getByRole('button', { name: /Passwort festlegen/ }))
}

describe('PasswordForm', () => {
  it('zeigt bei leerem Formular die Feldfehler und löst keinen Aufruf aus', async () => {
    const user = userEvent.setup()
    const { fake } = renderPassword()

    await user.click(screen.getByRole('button', { name: /Passwort festlegen/ }))

    expect(
      await screen.findByText(
        'Benutzername muss mindestens 3 Zeichen lang sein.',
      ),
    ).toBeInTheDocument()
    expect(
      screen.getByText('Passwort muss mindestens 6 Zeichen lang sein.'),
    ).toBeInTheDocument()
    expect(fake.bodies('auth/set-password')).toHaveLength(0)
  })

  it('deaktiviert den Button während des Ladens (kein Doppel-Submit)', async () => {
    const user = userEvent.setup()
    // Die Anfrage hängt, damit der Ladezustand während der Assertion aktiv bleibt.
    const { fake, container } = renderPassword(
      new FakeBackend().respond(
        'auth/set-password',
        () =>
          new Promise<never>(() => {
            /* bleibt pending */
          }),
      ),
    )

    await user.type(screen.getByPlaceholderText('Benutzername'), 'anna')
    await user.type(screen.getByPlaceholderText('Neues Passwort'), 'geheim1')
    await user.type(otpInput(container), '123456')
    await user.click(screen.getByRole('button', { name: /Passwort festlegen/ }))

    await waitFor(() => {
      expect(
        screen.getByRole('button', { name: /Passwort festlegen/ }),
      ).toBeDisabled()
    })
    expect(fake.bodies('auth/set-password')).toHaveLength(1)
  })

  it('submittet gültige Eingaben und ruft den Backend-Aufruf auf', async () => {
    const user = userEvent.setup()
    const { fake, container } = renderPassword()

    await user.type(screen.getByPlaceholderText('Benutzername'), 'anna')
    await user.type(screen.getByPlaceholderText('Neues Passwort'), 'geheim1')
    await user.type(otpInput(container), '123456')
    await user.click(screen.getByRole('button', { name: /Passwort festlegen/ }))

    await waitFor(() => {
      expect(fake.bodies('auth/set-password')).toEqual([
        { username: 'anna', password: 'geheim1', onetimePassword: '123456' },
      ])
    })
  })

  it('übernimmt die Einladung und löscht sie aus der Adresse', async () => {
    const { container } = renderPassword(
      undefined,
      '/set-password#benutzer=petra&code=123456',
    )

    await waitFor(() => {
      expect(screen.getByPlaceholderText('Benutzername')).toHaveValue('petra')
    })
    expect(otpInput(container)).toHaveValue('123456')
    expect(
      screen.getByText('Leg zuerst dein eigenes Passwort fest.'),
    ).toBeInTheDocument()
    expect(window.location.href).toMatch(/\/set-password$/)
  })

  it('meldet nach dem Festlegen an und öffnet die Startseite der Rolle', async () => {
    const fake = new FakeBackend()
      .respond('auth/set-password', {})
      .respond('auth/login', { token: testToken({ role: 'admin' }) })

    await legePasswortFest(fake)

    await waitFor(() => {
      expect(window.location.pathname).toBe('/admin')
    })
    expect(fake.bodies('auth/login')).toEqual([
      { username: 'petra', password: 'geheim1' },
    ])
    expect(AuthSingleton.isAdmin).toBe(true)
  })

  it('führt zur Anmeldung, wenn nur das Anmelden scheitert', async () => {
    await legePasswortFest(
      new FakeBackend().respond('auth/set-password', {}).fail('auth/login'),
    )

    await waitFor(() => {
      expect(window.location.pathname).toBe('/login')
    })
  })
})
