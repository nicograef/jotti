import { expect, type Locator, type Page, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'
import {
  bestellePosition,
  oeffneHistorienDetail,
  oeffneTisch,
  tippeTisch,
  tischSaldo,
  waehleVariante,
} from '../support/servicekraft'

// Schlechtes WLAN am Tisch: Die Buchung kostet weder den Korb noch bucht sie
// doppelt. „Tisch 3" ist im Demo-Drehbuch des laufenden Tages unbenutzt.

const TISCH = 'Tisch 3'
const BESTELLEN = 'service/bestellung-aufnehmen'
const UNGEKLAERT = 'Letzter Versuch ohne Antwort. Erst nochmal tippen.'
// Eigene Datei: Der Browser lädt den Code der Tischseite getrennt vom Einstieg.
const TISCHSEITE_CODE = /\/assets\/TischPage-[^/]+\.js$/

// Wasser zu 2,00 € im offenen Prüf-Blatt, noch nicht abgeschickt.
async function pruefeWasser(page: Page) {
  await waehleVariante(page, 'Wasser', 'Still 0,5l')
  await page.getByRole('button', { name: /Bestellung überprüfen/ }).click()
  return page.getByRole('dialog')
}

// Der Server bucht, seine Antwort erreicht das Handy nie. `gebucht` endet, sobald
// die Buchung auf dem Server steht.
async function verschluckeEineAntwort(
  page: Page,
  endpunkt: string,
): Promise<{ gebucht: Promise<void> }> {
  let melden: () => void
  const gebucht = new Promise<void>((resolve) => {
    melden = resolve
  })
  await page.route(
    `**/api/${endpunkt}`,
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

async function storniereEinWasser(page: Page): Promise<Locator> {
  const detail = await oeffneHistorienDetail(page, /^Bestellung.*8,00/)
  await detail.getByRole('button', { name: /Stornieren…/ }).click()
  const blatt = page.getByRole('dialog')
  await blatt.getByRole('button', { name: /Wasser.*hinzufügen/ }).click()
  await blatt.getByPlaceholder('Kommentar (erforderlich)').fill('zu viel')
  await blatt.getByRole('button', { name: 'Stornierung erteilen' }).click()
  return blatt
}

// Playwright wartet bei `click` auf einen freien Knopf; click() im DOM tippt sofort.
async function tippeGesperrt(knopf: Locator): Promise<void> {
  await knopf.evaluate((element: HTMLElement) => {
    element.click()
  })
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

    await verschluckeEineAntwort(page, BESTELLEN)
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

    const { gebucht } = await verschluckeEineAntwort(page, BESTELLEN)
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

  test('Bestellung ohne Antwort: Der Korb bleibt gesperrt, bis der Versuch geklärt ist', async ({
    page,
  }) => {
    const blatt = await pruefeWasser(page)
    await verschluckeEineAntwort(page, BESTELLEN)
    await blatt.getByRole('button', { name: 'Bestellung aufnehmen' }).click()
    await expect(blatt.getByRole('alert')).toBeVisible()
    await blatt.getByRole('button', { name: 'Abbrechen' }).click()
    await expect(blatt).toBeHidden()
    await expect.soft(page.getByText(UNGEKLAERT)).toBeVisible()

    await tippeGesperrt(
      page.getByRole('button', { name: 'Variante hinzufügen' }).first(),
    )
    await page.getByRole('button', { name: /Bestellung überprüfen/ }).click()
    await blatt.getByRole('button', { name: 'Bestellung aufnehmen' }).click()
    await erwarteEineBestellung(page)
  })

  test('Zahlung ohne Antwort: Nach dem Neuladen bucht der zweite Tipp nichts dazu', async ({
    page,
  }) => {
    await bestellePosition(page, 'Wasser', 'Still 0,5l', 4)
    await expect(tischSaldo(page)).toHaveText('8,00 €')
    await page.getByRole('tab', { name: 'Kassieren' }).click()
    const mehr = page.getByRole('button', { name: 'Produkt hinzufügen' })
    await mehr.click()
    const kassieren = page.getByRole('button', { name: /Kassieren.*€/ })
    await kassieren.click()
    const blatt = page.getByRole('dialog')
    const { gebucht } = await verschluckeEineAntwort(
      page,
      'service/zahlung-kassieren',
    )
    await blatt.getByRole('button', { name: 'Kassieren' }).click()
    await gebucht
    await page.reload()

    await expect(tischSaldo(page)).toHaveText('6,00 €')
    await page.getByRole('tab', { name: 'Kassieren' }).click()
    await expect.soft(page.getByText(UNGEKLAERT)).toBeVisible()
    await tippeGesperrt(mehr)
    await kassieren.click()
    await blatt.getByRole('button', { name: 'Kassieren' }).click()
    await expect(page.getByText('Zahlung erfolgreich.')).toBeVisible()
    await page.reload()
    await expect(tischSaldo(page)).toHaveText('6,00 €')
  })

  test('Banner ab lg: Der Knopf der Abschluss-Spalte bleibt im Bild', async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1280, height: 800 })
    await page.route(/get-tisch-(state|historie)$/, (route) => route.abort())
    await page.evaluate(() => {
      window.dispatchEvent(new Event('visibilitychange'))
    })

    await expect(page.getByText(/^Keine Verbindung – Stand von/)).toBeVisible()
    await expect(
      page.getByRole('button', { name: 'Bestellung aufnehmen' }),
    ).toBeInViewport({ ratio: 1 })
  })

  test('Seitencode: Nach der Anmeldung öffnet sich ein Tisch auch im Funkloch', async ({
    page,
  }) => {
    const vorabGeladen = page.waitForResponse(TISCHSEITE_CODE)
    await page.goto('/service/tische')
    await vorabGeladen
    await page.route(TISCHSEITE_CODE, (route) => route.abort())

    await tippeTisch(page, TISCH)
    await expect(page.getByRole('tab', { name: 'Bestellen' })).toBeVisible()
  })

  test('Seitencode fehlt: „Erneut versuchen" führt mit Korb zurück an den Tisch', async ({
    page,
  }) => {
    await waehleVariante(page, 'Wasser', 'Still 0,5l')
    await page.route(TISCHSEITE_CODE, (route) => route.abort())
    await page.goto('/service/tische')
    await tippeTisch(page, TISCH)

    await expect(
      page.getByRole('heading', { name: 'Keine Verbindung zur Kasse' }),
    ).toBeVisible()
    await expect(
      page.getByText('Prüfe das WLAN und tippe nochmal.'),
    ).toBeVisible()
    const erneut = page.getByRole('button', { name: 'Erneut versuchen' })
    await page.unroute(TISCHSEITE_CODE)
    await erneut.click()
    await expect(
      page.getByRole('button', { name: /Bestellung überprüfen/ }),
    ).toContainText('2,00')
  })
})

test('Storno ohne Antwort: Ein zweiter Storno auf dem frischen Stand bucht', async ({
  page,
  request,
}) => {
  const zugangsdaten = await resetAndSeed(request)
  await anmelden(page, zugangsdaten.serviceleitung)
  await oeffneTisch(page, TISCH)
  await bestellePosition(page, 'Wasser', 'Still 0,5l', 4)
  await expect(tischSaldo(page)).toHaveText('8,00 €')
  await page.getByRole('tab', { name: 'Historie' }).click()

  const { gebucht } = await verschluckeEineAntwort(
    page,
    'serviceleitung/stornierung-erteilen',
  )
  const blatt = await storniereEinWasser(page)
  await gebucht
  await expect(blatt.getByRole('alert')).toBeVisible()
  await blatt.getByRole('button', { name: 'Abbrechen' }).click()
  await page.evaluate(() => {
    window.dispatchEvent(new Event('visibilitychange'))
  })
  await expect(tischSaldo(page)).toHaveText('6,00 €')
  await expect(page.getByRole('button', { name: /^Korrektur/ })).toHaveCount(1)

  await storniereEinWasser(page)
  await expect(page.getByText('Stornierung gebucht.')).toBeVisible()
  await expect(tischSaldo(page)).toHaveText('4,00 €')
})
