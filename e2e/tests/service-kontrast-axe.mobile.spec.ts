import { expect, type Page, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { erwarteKeineAxeVerstoesse, setzeTheme } from '../support/axe'
import { resetAndSeed } from '../support/seed'
import {
  abmelden,
  bestellePosition,
  kassierePosition,
  oeffneTisch,
  waehleVariante,
} from '../support/servicekraft'

// Kontrast nach WCAG AA und vollständige Listen auf den Bildschirmen, die im Zelt
// oder in der Sonne bedient werden.
const REGELN = ['color-contrast', 'aria-required-children']

async function pruefe(page: Page, screen: string): Promise<void> {
  await erwarteKeineAxeVerstoesse(page, screen, { regeln: REGELN })
}

for (const theme of ['light', 'dark'] as const) {
  test(`${theme}: Service und Passwortseite bestehen axe`, async ({
    page,
    request,
  }) => {
    // Halb eingeblendete Zeilen verfälschten den gemessenen Kontrast.
    await page.emulateMedia({ reducedMotion: 'reduce' })
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.serviceleitung)
    await setzeTheme(page, theme)
    await page.reload()
    await expect(page.locator('html')).toHaveClass(new RegExp(theme))

    await expect(page.getByRole('button', { name: /^Tisch 13/ })).toBeVisible()
    await pruefe(page, `${theme} Tische`)

    await oeffneTisch(page, 'Tisch 13')
    await waehleVariante(page, 'Wasser', 'Still 0,5l')
    await pruefe(page, `${theme} Bestellen`)
    await bestellePosition(page, 'Bratwurst', 'Normal', 2)

    await kassierePosition(page, 'Bratwurst Normal')
    await page.getByRole('tab', { name: 'Kassieren' }).click()
    await page
      .getByRole('button', { name: 'Produkt hinzufügen' })
      .first()
      .click()
    await expect(page.getByText(/^1 von 1 ausgewählt/)).toBeVisible()
    await pruefe(page, `${theme} Kassieren`)

    await page.getByRole('tab', { name: 'Historie' }).click()
    await expect(page.getByRole('button', { name: /^Zahlung/ })).toBeVisible()
    await expect(
      page.getByRole('button', { name: /^Bestellung/ }),
    ).toBeVisible()
    await pruefe(page, `${theme} Historie`)

    await page.goto('/service/direktverkauf')
    await page
      .getByRole('button', { name: 'Variante hinzufügen' })
      .first()
      .click()
    await pruefe(page, `${theme} Direktverkauf`)
    await page.getByRole('tab', { name: 'Historie' }).click()
    await expect(
      page.getByRole('button', { name: /^Verkauf/ }).first(),
    ).toBeVisible()
    await pruefe(page, `${theme} Direktverkauf-Historie`)

    await abmelden(page)
    await page.goto('/set-password')
    await expect(page.getByPlaceholder('Benutzername')).toBeVisible()
    await pruefe(page, `${theme} Passwort festlegen`)
  })
}
