import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'

const PETRA_PASSWORT = 'petra-passwort-42'

test.describe('Admin verwaltet Helfer', () => {
  test('neuer Helfer setzt mit dem Einmalpasswort sein Passwort und meldet sich an', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.admin)

    await page.goto('/admin/benutzer')
    await expect(
      page.getByRole('heading', { name: 'Helfer & Zugänge' }),
    ).toBeVisible()

    await page.getByRole('button', { name: 'Neuer Helfer' }).click()
    const newDialog = page.getByRole('dialog')
    await newDialog.getByLabel('Name', { exact: true }).fill('Petra Neumann')
    await newDialog.getByLabel('Benutzername').fill('petra')
    await newDialog.getByRole('button', { name: 'Helfer anlegen' }).click()
    await expect(
      page.getByText('Neuer Helfer "Petra Neumann" wurde erstellt.'),
    ).toBeVisible()

    const createdDialog = page.getByRole('dialog').filter({
      hasText: 'Helfer wurde angelegt!',
    })
    await expect(createdDialog).toBeVisible()
    await expect(
      createdDialog.getByText('petra', { exact: true }),
    ).toBeVisible()
    const code = (
      (await createdDialog.getByTestId('onetime-password').textContent()) ?? ''
    ).trim()
    expect(code, 'Einmalpasswort muss sechsstelliger Zifferncode sein').toMatch(
      /^\d{6}$/,
    )
    await createdDialog.getByRole('button', { name: 'Okay' }).click()

    // Das Benutzermenü gibt es nur mobil.
    await page.getByRole('button', { name: 'Abmelden' }).click()
    await expect(page).toHaveURL(/\/login$/)

    await page.getByRole('link', { name: 'Neues Passwort festlegen' }).click()
    await expect(page).toHaveURL(/\/set-password$/)
    // Auch die Anmeldeseite hat ein Feld „Benutzername", und die URL wechselt vor dem
    // Seiteninhalt: Erst der Button belegt die neue Seite.
    await expect(
      page.getByRole('button', { name: 'Passwort festlegen' }),
    ).toBeVisible()
    await page.getByPlaceholder('Benutzername').fill('petra')
    await page.getByPlaceholder('Neues Passwort').fill(PETRA_PASSWORT)
    await page.getByLabel('Einmalpasswort (6 Ziffern)').fill(code)
    await page.getByRole('button', { name: 'Passwort festlegen' }).click()

    await expect(page).toHaveURL(/\/service\/tische$/)

    await page.goto('/admin/kasse')
    await expect(page).toHaveURL(/\/service\/tische$/)
  })

  test('Einladung auf einem Handy mit fremder Anmeldung nennt die offene Anmeldung', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.service)
    await expect(page).toHaveURL(/\/service\/tische$/)

    // Ein Link aus dem Messenger lädt die App neu, statt in ihr zu navigieren.
    await page.goto('about:blank')
    await page.goto('/set-password#benutzer=petra&code=123456')

    await expect(
      page.getByText('Hier ist noch jemand angemeldet. Melde dich zuerst ab.'),
    ).toBeVisible()
    await expect(page).toHaveURL(/\/service\/tische$/)
  })
})
