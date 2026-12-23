import type { Browser, Page } from '@playwright/test'
import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import type { SeedZugangsdaten } from '../support/seed'
import { resetAndSeed } from '../support/seed'
import {
  bestellePosition,
  kassierePosition,
  oeffneTisch,
  tischSaldo,
  zeigeAlleAn,
  zeileMit,
} from '../support/servicekraft'

// Zwei Handys am selben Tisch: Keines erfährt von den Buchungen des anderen,
// bis es neu lädt. „Tisch 13" ist im Demo-Drehbuch des laufenden Tages unbenutzt.

const TISCH = 'Tisch 13'
const POSITION = 'Bratwurst Normal' // 3,50 €

// Ein eigener Kontext je Handy; er übernimmt Viewport und baseURL des Projekts.
async function oeffneZweiHandys(
  browser: Browser,
  zugangsdaten: SeedZugangsdaten,
): Promise<{ service: Page; serviceleitung: Page }> {
  const service = await (await browser.newContext()).newPage()
  const serviceleitung = await (await browser.newContext()).newPage()
  await anmelden(service, zugangsdaten.service)
  await anmelden(serviceleitung, zugangsdaten.serviceleitung)
  return { service, serviceleitung }
}

test.describe('Zwei Handys bedienen denselben Tisch', () => {
  test('nach zwei Bestellungen zeigen beide dieselbe Summe', async ({
    browser,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    const { service, serviceleitung } = await oeffneZweiHandys(
      browser,
      zugangsdaten,
    )
    await oeffneTisch(service, TISCH)
    await oeffneTisch(serviceleitung, TISCH)

    await bestellePosition(service, 'Bratwurst', 'Normal') // 3,50 €
    await bestellePosition(serviceleitung, 'Wasser', 'Still 0,5l') // 2,00 €

    await service.reload()
    await serviceleitung.reload()
    await expect(tischSaldo(service)).toHaveText('5,50 €')
    await expect(tischSaldo(serviceleitung)).toHaveText('5,50 €')
  })

  test('eine schon kassierte Position lässt sich nicht noch einmal kassieren', async ({
    browser,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    const { service, serviceleitung } = await oeffneZweiHandys(
      browser,
      zugangsdaten,
    )
    await oeffneTisch(service, TISCH)
    await bestellePosition(service, 'Bratwurst', 'Normal')

    // Das zweite Handy wählt die fremde Position und lässt den Drawer offen.
    await oeffneTisch(serviceleitung, TISCH)
    await serviceleitung.getByRole('tab', { name: 'Kassieren' }).click()
    await expect(
      serviceleitung.getByRole('button', { name: /^Von anderen ·/ }),
    ).toBeVisible()
    await zeigeAlleAn(serviceleitung)
    await zeileMit(serviceleitung, POSITION, 'Produkt hinzufügen')
      .getByRole('button', { name: 'Produkt hinzufügen' })
      .click()
    await serviceleitung.getByRole('button', { name: /Kassieren/ }).click()
    const drawer = serviceleitung.getByRole('dialog')
    await expect(drawer.getByText(POSITION)).toBeVisible()

    await kassierePosition(service, POSITION)

    await drawer.getByRole('button', { name: 'Kassieren' }).click()
    await expect(
      serviceleitung.getByText(
        'Mindestens eine Position ist nicht mehr bezahlbar',
      ),
    ).toBeVisible()

    await serviceleitung.reload()
    await expect(tischSaldo(serviceleitung)).toHaveText('0,00 €')
    await serviceleitung.getByRole('tab', { name: 'Historie' }).click()
    await expect(
      serviceleitung.getByRole('button', { name: /^Zahlung/ }),
    ).toHaveCount(1)
  })
})
