import { expect, type Page, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'
import {
  oeffneTisch,
  tischSaldo,
  waehleVariante,
} from '../support/servicekraft'

// Schlechtes WLAN am Tisch: Die Buchung kostet weder den Korb noch bucht sie
// doppelt. „Tisch 3" ist im Demo-Drehbuch des laufenden Tages unbenutzt.

const TISCH = 'Tisch 3'

// Wasser zu 2,00 € im offenen Prüf-Blatt, noch nicht abgeschickt.
async function pruefeWasser(page: Page) {
  await waehleVariante(page, 'Wasser', 'Still 0,5l')
  await page.getByRole('button', { name: /Bestellung überprüfen/ }).click()
  return page.getByRole('dialog')
}

// Der Server bucht, seine Antwort erreicht das Handy nie.
async function verschluckeEineBestellAntwort(page: Page): Promise<void> {
  await page.route(
    '**/api/service/bestellung-aufnehmen',
    async (route) => {
      expect((await route.fetch()).ok()).toBe(true)
    },
    { times: 1 },
  )
}

async function erwarteEineBestellung(page: Page): Promise<void> {
  await expect(
    page.getByText('Bestellung wurde aufgenommen.').first(),
  ).toBeVisible()
  await expect(tischSaldo(page)).toHaveText('2,00 €')
  await page.getByRole('tab', { name: 'Historie' }).click()
  await expect(page.getByRole('button', { name: /^Bestellung/ })).toHaveCount(1)
}

test.describe('Verbindungsabbruch am Tisch', () => {
  test.beforeEach(async ({ page, request }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.service)
    await oeffneTisch(page, TISCH)
  })

  test('ohne Netz: Meldung im Blatt, der zweite Tipp bucht', async ({
    page,
    context,
  }) => {
    const blatt = await pruefeWasser(page)
    const absenden = blatt.getByRole('button', { name: 'Bestellung aufnehmen' })

    await context.setOffline(true)
    await absenden.click()
    await expect(blatt.getByRole('alert')).toHaveText(
      'Keine Verbindung zur Kasse. Prüfe das WLAN und tippe nochmal.',
    )

    await context.setOffline(false)
    await absenden.click()
    await erwarteEineBestellung(page)
  })

  test('hängende Antwort: Der zweite Tipp bucht nicht doppelt', async ({
    page,
  }) => {
    const blatt = await pruefeWasser(page)
    const absenden = blatt.getByRole('button', { name: 'Bestellung aufnehmen' })

    await verschluckeEineBestellAntwort(page)
    await absenden.click()
    await expect(blatt.getByRole('alert')).toHaveText(
      'Keine Antwort von der Kasse. Tippe nochmal – es wird nicht doppelt gebucht.',
    )

    await absenden.click()
    await erwarteEineBestellung(page)
  })
})
