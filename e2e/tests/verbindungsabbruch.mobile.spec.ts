import { expect, type Locator, type Page, test } from '@playwright/test'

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

// Der Server bucht, seine Antwort erreicht das Handy nie. `gebucht` endet, sobald
// die Buchung auf dem Server steht.
async function verschluckeEineBestellAntwort(
  page: Page,
): Promise<{ gebucht: Promise<void> }> {
  let melden: () => void
  const gebucht = new Promise<void>((resolve) => {
    melden = resolve
  })
  await page.route(
    '**/api/service/bestellung-aufnehmen',
    async (route) => {
      expect((await route.fetch()).ok()).toBe(true)
      melden()
    },
    { times: 1 },
  )
  return { gebucht }
}

async function erwarteEineBestellung(page: Page): Promise<void> {
  await expect(
    page.getByText('Bestellung wurde aufgenommen.').first(),
  ).toBeVisible()
  await expect(tischSaldo(page)).toHaveText('2,00 €')
  await page.getByRole('tab', { name: 'Historie' }).click()
  await expect(page.getByRole('button', { name: /^Bestellung/ })).toHaveCount(1)
}

async function flaeche(element: Locator) {
  const box = await element.boundingBox()
  if (box === null) throw new Error('Element hat keine Fläche')
  return box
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

  test('gescheiterte Aktualisierung: Korb und Reiter bleiben stehen', async ({
    page,
  }) => {
    await waehleVariante(page, 'Wasser', 'Still 0,5l')
    const korb = page.getByRole('button', { name: /Bestellung überprüfen/ })
    await expect(korb).toContainText('2,00')

    const tischdaten = /\/api\/service\/get-tisch-(state|historie)$/
    await page.route(tischdaten, (route) => route.abort())
    // TanStack Query lädt beim Aufwecken des Handys über dieses Ereignis nach.
    await page.evaluate(() => {
      window.dispatchEvent(new Event('visibilitychange'))
    })

    const banner = page.getByText(/^Keine Verbindung – Stand von \d{2}:\d{2}$/)
    await expect(banner).toBeVisible()
    await expect(korb).toContainText('2,00')
    await expect(page.getByRole('tab', { name: 'Kassieren' })).toBeEnabled()
    // Das Banner schiebt den Inhalt nach unten, statt ihn zu verdecken.
    const bannerFlaeche = await flaeche(banner)
    expect((await flaeche(tischSaldo(page))).y).toBeGreaterThanOrEqual(
      bannerFlaeche.y + bannerFlaeche.height,
    )

    await page.unroute(tischdaten)
    await page.getByRole('button', { name: 'Erneut versuchen' }).click()
    await expect(banner).toBeHidden()
    await expect(korb).toContainText('2,00')
  })

  test('Vorgang übersteht Neuladen: Der Korb kehrt zurück und bucht nicht doppelt', async ({
    page,
  }) => {
    const blatt = await pruefeWasser(page)
    await blatt.getByPlaceholder('Kommentar (optional)').fill('ohne Glas')

    const { gebucht } = await verschluckeEineBestellAntwort(page)
    await blatt.getByRole('button', { name: 'Bestellung aufnehmen' }).click()
    await gebucht
    await page.reload()

    const pruefen = page.getByRole('button', { name: /Bestellung überprüfen/ })
    await expect(pruefen).toContainText('2,00')
    await pruefen.click()
    await expect(blatt.getByPlaceholder('Kommentar (optional)')).toHaveValue(
      'ohne Glas',
    )
    await blatt.getByRole('button', { name: 'Bestellung aufnehmen' }).click()
    await erwarteEineBestellung(page)
    await page.reload()
    await expect(tischSaldo(page)).toHaveText('2,00 €')
    await expect(pruefen).toBeDisabled()
  })
})
