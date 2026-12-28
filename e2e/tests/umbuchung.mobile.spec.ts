import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'
import {
  bestellePosition,
  oeffneHistorienDetail,
  oeffneTisch,
  tischSaldo,
  zeileMit,
} from '../support/servicekraft'

// „Tisch 3" und „Tisch 10" sind im Demo-Drehbuch des laufenden Tages unbenutzt.

const QUELL_TISCH = 'Tisch 3'
const ZIEL_TISCH = 'Tisch 10'

test.describe('Servicekraft bucht eine Bestellung auf einen anderen Tisch um', () => {
  test('Quelltisch wird ausgeglichen, Zieltisch übernimmt den Saldo', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.service)

    await oeffneTisch(page, QUELL_TISCH)
    await bestellePosition(page, 'Wasser', 'Still 0,5l') // 2,00 €

    // „2,00 €" steht auch als Preis in der Produktliste, deshalb der Header-Saldo.
    await expect(tischSaldo(page)).toHaveText('2,00 €')

    await page.getByRole('tab', { name: 'Historie' }).click()
    const detail = await oeffneHistorienDetail(page, /Bestellung/)
    await detail.getByRole('button', { name: /Umbuchen/ }).click()

    const drawer = page.getByRole('dialog')
    await expect(
      drawer.getByRole('heading', { name: /^Bestellung ·/ }),
    ).toBeVisible()

    const wasserZeile = zeileMit(drawer, 'Wasser Still 0,5l', 'hinzufügen')
    await expect(wasserZeile).toBeVisible()

    const ausfuehren = drawer.getByRole('button', {
      name: 'Umbuchung ausführen',
    })
    await expect(ausfuehren).toBeDisabled()

    await drawer
      .getByRole('button', { name: /Position(?:en)? auswählen/ })
      .click()

    await drawer
      .getByPlaceholder('Kommentar (optional)')
      .fill('Gast gewechselt')

    await expect(ausfuehren).toBeDisabled()
    await drawer.getByRole('combobox').selectOption({ label: ZIEL_TISCH })
    await expect(ausfuehren).toBeEnabled()
    await ausfuehren.click()
    await expect(page.getByText(`Auf ${ZIEL_TISCH} umgebucht.`)).toBeVisible()

    await expect(tischSaldo(page)).toHaveText('0,00 €')

    await oeffneTisch(page, ZIEL_TISCH)
    await expect(tischSaldo(page)).toHaveText('2,00 €')

    // Der Autotext bleibt Titel und doppelt das Wort „Tisch" nicht.
    await page.getByRole('tab', { name: 'Historie' }).click()
    const zugangDetail = await oeffneHistorienDetail(
      page,
      new RegExp(`Umbuchung von ${QUELL_TISCH}`),
    )
    await expect(zugangDetail.getByRole('textbox')).toHaveValue(
      'Gast gewechselt',
    )
  })
})
