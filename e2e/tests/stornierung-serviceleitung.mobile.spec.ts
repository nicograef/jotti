import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'
import {
  bestellePosition,
  kassierePosition,
  oeffneHistorienDetail,
  oeffneTisch,
  tischSaldo,
  zeileMit,
} from '../support/servicekraft'

// „Tisch 15" ist im Demo-Drehbuch des laufenden Tages unbenutzt. Die Historie nennt nur
// Art und Betrag, deshalb haben die beiden Bestellungen verschiedene Preise.

const TISCH = 'Tisch 15'

test.describe('Serviceleitung storniert geldneutral und mit Warenrücknahme', () => {
  test('unbezahlte Position wird geldneutral korrigiert, bezahlte per Warenrücknahme storniert', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.serviceleitung)

    await oeffneTisch(page, TISCH)

    await bestellePosition(page, 'Pommes', 'Klein')
    await bestellePosition(page, 'Brezel', 'Normal')

    await kassierePosition(page, 'Brezel Normal')

    await expect(tischSaldo(page)).toHaveText('2,50 €')

    await page.getByRole('tab', { name: 'Historie' }).click()
    let detail = await oeffneHistorienDetail(page, /Bestellung.*\+2,50/)
    await detail.getByRole('button', { name: /Stornieren…/ }).click()

    let drawer = page.getByRole('dialog')
    await expect(
      drawer.getByRole('heading', { name: /^Bestellung ·/ }),
    ).toBeVisible()
    const pommesZeile = zeileMit(drawer, 'Pommes Klein', 'hinzufügen')
    await pommesZeile.getByRole('button', { name: /hinzufügen/ }).click()
    await drawer
      .getByPlaceholder('Kommentar (erforderlich)')
      .fill('Falsch bestellt, storniert')
    await drawer.getByRole('button', { name: 'Stornierung erteilen' }).click()

    await expect(page.getByText('Stornierung gebucht.')).toBeVisible()

    await expect(tischSaldo(page)).toHaveText('0,00 €')

    // Warenrücknahme: Sie storniert die Bestellposition, nicht die Zahlung.
    detail = await oeffneHistorienDetail(page, /Bestellung.*\+2,00/)
    await detail.getByRole('button', { name: /Stornieren…/ }).click()

    drawer = page.getByRole('dialog')
    const brezelZeile = zeileMit(drawer, 'Brezel Normal', 'hinzufügen')
    await brezelZeile.getByRole('button', { name: /hinzufügen/ }).click()
    await drawer
      .getByPlaceholder('Kommentar (erforderlich)')
      .fill('Brezel reklamiert, Warenrücknahme')
    await drawer.getByRole('button', { name: 'Stornierung erteilen' }).click()

    await expect(page.getByText('Stornierung gebucht.')).toBeVisible()

    // Der Saldo bleibt, weil die Position schon bezahlt war.
    await expect(tischSaldo(page)).toHaveText('0,00 €')
    const stornoEintrag = page.getByRole('button', { name: /Warenrücknahme/ })
    await expect(stornoEintrag).toBeVisible()
    await expect(stornoEintrag).toContainText('2,00')
  })
})
