import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { leseSollBestandCents } from '../support/kasse'
import { resetAndSeed } from '../support/seed'

test.describe('Admin führt die Kasse', () => {
  test('Geldtransit buchen und offene Tische sperren den Kassenabschluss', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.admin)

    const sollVorher = await leseSollBestandCents(page)
    await expect(
      page.getByRole('heading', { name: /Kassentag Nr\. 3/ }),
    ).toBeVisible()
    await expect(page.getByText('Laufender Betrieb')).toBeVisible()

    await page.getByRole('button', { name: 'Geld einlegen' }).click()
    const geldtransitDialog = page.getByRole('dialog')
    await geldtransitDialog.getByLabel('Betrag').fill('25,00')
    await geldtransitDialog
      .getByLabel('Kommentar')
      .fill('Zusätzliches Wechselgeld')
    await geldtransitDialog
      .getByRole('button', { name: 'Geld einlegen' })
      .click()
    await expect(page.getByText('Kassenbewegung gebucht.')).toBeVisible()

    expect((await leseSollBestandCents(page)) - sollVorher).toBe(2500)

    // Der Seed-Sonntag hat mehrere offene Tische.
    await page.getByLabel('Gezählter Ist-Bestand').fill('500,00')
    await expect(page.getByText(/Tische sind noch offen/)).toBeVisible()
    await expect(
      page.getByRole('button', { name: /Kasse endgültig abschließen/ }),
    ).toBeDisabled()

    const tischLink = page
      .getByRole('link', { name: /: [\d.]+,\d{2}\s*€$/ })
      .first()
    await expect(tischLink).toHaveAttribute('href', /^\/service\/tische\/\d+$/)
    await tischLink.click()
    await expect(page).toHaveURL(/\/service\/tische\/\d+$/)
  })
})
