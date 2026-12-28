import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'
import {
  abmelden,
  bestellePosition,
  kassierePosition,
  oeffneTisch,
  settleAlleOffenenTische,
  tischSaldo,
} from '../support/servicekraft'

// Der Kassenabschluss verlangt ausgeglichene Tische (tische_saldo_offen). Das
// Demo-Drehbuch lässt am laufenden Tag mehrere offen, die Spec gleicht sie vorher aus.

const TISCH = 'Tisch 12'

test.describe('Kassenabschluss beendet die laufende Kassensitzung', () => {
  test('erzeugt einen Umsatz und zeigt nach dem Abschluss die Erfolgsmeldung', async ({
    page,
    request,
  }) => {
    // Das Ausgleichen der offenen Tische dauert spürbar länger als ein Kernflow.
    test.setTimeout(120_000)

    const zugangsdaten = await resetAndSeed(request)

    await anmelden(page, zugangsdaten.service)
    await oeffneTisch(page, TISCH)
    await bestellePosition(page, 'Kaffee', 'Tasse') // 2,00 €
    await kassierePosition(page, 'Kaffee Tasse')
    await expect(tischSaldo(page)).toHaveText('0,00 €')

    await settleAlleOffenenTische(page)

    await abmelden(page)

    await anmelden(page, zugangsdaten.admin)
    await page.goto('/admin/kasse')
    await expect(
      page.getByRole('heading', { name: /Kassentag Nr\. 3/ }),
    ).toBeVisible()
    await expect(page.getByText('Laufender Betrieb')).toBeVisible()

    await page.getByLabel('Gezählter Ist-Bestand').fill('342,00')
    await page
      .getByRole('button', { name: /Kasse endgültig abschließen/ })
      .click()

    await expect(
      page.getByRole('alertdialog', { name: 'Kasse abschließen?' }),
    ).toBeVisible()
    await page
      .getByRole('alertdialog')
      .getByRole('button', { name: 'Kasse abschließen' })
      .click()

    await expect(page.getByText(/Kasse abgeschlossen\./)).toBeVisible()

    await page.goto('/service/tische')
    await expect(
      page.getByRole('link', { name: 'Zum Kassentag' }),
    ).toHaveAttribute('href', '/admin/kasse')
    await abmelden(page)

    await anmelden(page, zugangsdaten.service)
    await expect(
      page.getByText(
        'Die Kasse ist noch geschlossen. Bitte beim Admin melden.',
      ),
    ).toBeVisible()
  })
})
