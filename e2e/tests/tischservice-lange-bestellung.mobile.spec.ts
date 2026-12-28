import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'
import {
  LANGE_BESTELLUNG_POSITIONEN,
  nimmLangeBestellungAuf,
  oeffneHistorienDetail,
  oeffneTisch,
  tischSaldo,
  waehleAlleVollAus,
  waehleVariante,
} from '../support/servicekraft'

// Bei langer Positionsliste müssen Summe, Pflichtfeld und Primäraktion ohne Scrollen
// sichtbar bleiben: Nur der DrawerBody scrollt.

test.describe('Drawer-Sticky-Footer bei langer Positionsliste', () => {
  // „Tisch 1" startet im Demo-Drehbuch ausgeglichen und ohne unbezahlte Positionen.
  test('Bestellung aufnehmen und mit Trinkgeld kassieren — Summe und Aktion sichtbar', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.service)
    await oeffneTisch(page, 'Tisch 1')

    await page.getByRole('tab', { name: 'Bestellen' }).click()
    for (const [produkt, variante] of LANGE_BESTELLUNG_POSITIONEN) {
      await waehleVariante(page, produkt, variante)
    }
    await page.getByRole('button', { name: /Bestellung überprüfen/ }).click()
    const bestellDrawer = page.getByRole('dialog')
    await expect(
      bestellDrawer.getByText('Flammkuchen Mediterran'),
    ).toBeVisible()
    await expect(bestellDrawer.getByText('Gesamt')).toBeInViewport()
    const aufnehmen = bestellDrawer.getByRole('button', {
      name: 'Bestellung aufnehmen',
    })
    await expect(aufnehmen).toBeInViewport()
    await expect(
      bestellDrawer.getByRole('button', { name: 'Abbrechen' }),
    ).toBeInViewport()
    await aufnehmen.click()
    await expect(
      page.getByText('Bestellung wurde aufgenommen.').first(),
    ).toBeVisible()

    await page.getByRole('tab', { name: 'Kassieren' }).click()
    await waehleAlleVollAus(page)
    await page.getByRole('button', { name: /Kassieren/ }).click()

    const zahlungsDrawer = page.getByRole('dialog')
    await zahlungsDrawer.getByRole('button', { name: 'Trinkgeld' }).click()
    await zahlungsDrawer.getByRole('button', { name: 'Anderer …' }).click()
    await zahlungsDrawer.getByLabel('Zahlbetrag inkl. Trinkgeld').fill('55,00')
    await zahlungsDrawer.getByLabel('Erhalten').fill('60,00')
    // exact: der Trinkgeld-Buchungshinweis enthält das Wort ebenfalls.
    await expect(
      zahlungsDrawer.getByText('Trinkgeld', { exact: true }),
    ).toBeVisible()
    await expect(
      zahlungsDrawer.getByText('Rückgeld', { exact: true }),
    ).toBeVisible()

    await zahlungsDrawer
      .getByRole('button', { name: 'Kommentar' })
      .scrollIntoViewIfNeeded()
    await expect(zahlungsDrawer.getByText('Zu kassieren')).toBeInViewport()
    await expect(
      zahlungsDrawer.getByText('52,00 €', { exact: true }),
    ).toBeInViewport()
    const kassieren = zahlungsDrawer.getByRole('button', { name: 'Kassieren' })
    await expect(kassieren).toBeInViewport()
    await kassieren.click()
    await expect(page.getByText('Zahlung erfolgreich.').first()).toBeVisible()

    await expect(tischSaldo(page)).toHaveText('0,00 €')
  })

  // „Tisch 15" ist im Demo-Drehbuch unbenutzt; Stornieren braucht die Serviceleitung.
  test('Stornierung: Summe, Pflicht-Kommentar und Aktion bleiben im Viewport', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.serviceleitung)
    await oeffneTisch(page, 'Tisch 15')
    await nimmLangeBestellungAuf(page)

    await page.getByRole('tab', { name: 'Historie' }).click()
    const detail = await oeffneHistorienDetail(page, /Bestellung/)
    await detail.getByRole('button', { name: /Stornieren…/ }).click()

    const drawer = page.getByRole('dialog')
    await expect(drawer.getByText('Bratwurst Normal')).toBeVisible()

    // Jede Menge ist 1, danach ist der Knopf gesperrt.
    const hinzufuegen = drawer.getByRole('button', { name: /hinzufügen$/ })
    const anzahl = await hinzufuegen.count()
    for (let i = 0; i < anzahl; i++) {
      await hinzufuegen.nth(i).click()
    }

    await drawer
      .getByPlaceholder('Kommentar (erforderlich)')
      .fill('Falsch bestellt, storniert')

    await expect(drawer.getByText('Stornierung gesamt')).toBeInViewport()
    await expect(
      drawer.getByPlaceholder('Kommentar (erforderlich)'),
    ).toBeInViewport()
    await expect(
      drawer.getByRole('button', { name: 'Stornierung erteilen' }),
    ).toBeInViewport()
  })

  // „Tisch 3" und „Tisch 10" sind im Demo-Drehbuch des laufenden Tages unbenutzt.
  test('Umbuchung: Summe, Ziel-Tisch und Aktion bleiben im Viewport', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.service)
    await oeffneTisch(page, 'Tisch 3')
    await nimmLangeBestellungAuf(page)

    await page.getByRole('tab', { name: 'Historie' }).click()
    const detail = await oeffneHistorienDetail(page, /Bestellung/)
    await detail.getByRole('button', { name: /Umbuchen/ }).click()

    const drawer = page.getByRole('dialog')
    await expect(drawer.getByText('Bratwurst Normal')).toBeVisible()

    await drawer
      .getByRole('button', { name: /Alle \d+ Positionen auswählen/ })
      .click()
    await drawer.getByRole('combobox').selectOption({ label: 'Tisch 10' })

    await expect(drawer.getByText('Umbuchung gesamt')).toBeInViewport()
    await expect(drawer.getByRole('combobox')).toBeInViewport()
    await expect(
      drawer.getByRole('button', { name: 'Umbuchung ausführen' }),
    ).toBeInViewport()
  })
})
