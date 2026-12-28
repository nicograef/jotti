import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'
import {
  bestellePosition,
  kassierePosition,
  oeffneTisch,
  tischSaldo,
} from '../support/servicekraft'

// „Tisch 13" ist im Demo-Drehbuch des laufenden Tages unbenutzt, damit die Beträge
// deterministisch bleiben.

const TISCH = 'Tisch 13'
const NORMAL = 'Bratwurst Normal' // 3,50 €
const XXL = 'Bratwurst XXL' // 5,00 €

test.describe('Servicekraft bestellt und kassiert', () => {
  test('Teilzahlung lässt Restsaldo offen, Vollzahlung gleicht den Tisch aus', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.service)

    await oeffneTisch(page, TISCH)

    await bestellePosition(page, 'Bratwurst', 'Normal')
    await bestellePosition(page, 'Bratwurst', 'XXL')

    await kassierePosition(page, NORMAL)

    await expect(tischSaldo(page)).toHaveText('5,00 €')

    await kassierePosition(page, XXL)

    await expect(tischSaldo(page)).toHaveText('0,00 €')
  })
})
