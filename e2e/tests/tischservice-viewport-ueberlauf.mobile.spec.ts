import type { Page } from '@playwright/test'
import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'
import {
  nimmLangeBestellungAuf,
  oeffneHistorienDetail,
  oeffneTisch,
  waehleVariante,
} from '../support/servicekraft'
import {
  erwarteKeinenHorizontalenUeberlauf,
  erwarteTouchGroessen,
} from '../support/viewport'

// Viewport-Regression der Servicekraft-Listen. Ihre Grids setzen Spalten erst am
// Breakpoint (lg/2xl). Ohne Basis-Track `grid-cols-1` sizen die impliziten Tracks
// am Handy auf max-content, und lange, nicht umbrechende Inhalte sprengen die
// Seitenbreite. `grid-cols-1` (= `minmax(0,1fr)`) deckelt den Track auf die
// Containerbreite. Der Test misst je Screen den horizontalen Überlauf bei 390 px und
// dabei auch die Größe jedes Bedienelements.

// Schmaler Hochkant-Viewport (390 px), enger als der Pixel-7-Default.
test.use({ viewport: { width: 390, height: 844 } })

async function pruefeBlatt(page: Page, screen: string): Promise<void> {
  await expect(page.getByRole('dialog')).toBeVisible()
  await erwarteKeinenHorizontalenUeberlauf(page, screen)
  await erwarteTouchGroessen(page, screen)
}

async function schliesseBlatt(page: Page): Promise<void> {
  const blatt = page.getByRole('dialog')
  await blatt.getByRole('button', { name: 'Abbrechen' }).click()
  await expect(blatt).toHaveCount(0)
}

test.describe('Servicekraft-Screens bei 390px: kein Überlauf, fingergroße Bedienung', () => {
  test('Tischauswahl, Kassieren und Historie bleiben in der Viewport-Breite', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.serviceleitung)

    // Auf einem Tisch eine lange, gemischte Bestellung aufnehmen — füllt die
    // Kassieren- und Historien-Listen dieses Tisches mit genug nicht-umbrechendem
    // Text (teils lange Varianten-Namen), dass ein fehlender Basis-Track überliefe.
    await oeffneTisch(page, 'Tisch 3')

    // Bestellen-Tab: die Varianten-Liste (VarianteRow) mit teils langen Namen.
    // Dieser Check ist die 390px-Überlauf-Regression für den Bestellen-Screen
    // (Akzeptanzkriterium: kein horizontaler Überlauf). Die Zeile kürzt nicht —
    // der Name bricht um, der Preis steht darunter, der Stepper sitzt in einem
    // Slot fester Breite; dass beide Namen dabei lesbar bleiben, deckt
    // variantenname-umbruch.mobile.spec.ts ab. Hier zählt allein die
    // Seitenbreite.
    await expect(page.getByText('Fr: Schnitzel mit Pommes')).toBeVisible()
    await erwarteKeinenHorizontalenUeberlauf(page, 'Bestellen')
    await erwarteTouchGroessen(page, 'Bestellen')

    await nimmLangeBestellungAuf(page)

    // Kassieren-Tab: Positionsliste (Zahlung-Grid) gefüllt.
    await page.getByRole('tab', { name: 'Kassieren' }).click()
    await expect(page.getByText('Bratwurst Normal').first()).toBeVisible()
    await erwarteKeinenHorizontalenUeberlauf(page, 'Kassieren')
    await erwarteTouchGroessen(page, 'Kassieren')

    // Historie-Tab: Historien-Liste (TischHistorie-Grid) gefüllt.
    await page.getByRole('tab', { name: 'Historie' }).click()
    await expect(page.getByRole('button', { name: /Bestellung/ })).toBeVisible()
    await erwarteKeinenHorizontalenUeberlauf(page, 'Historie')
    await erwarteTouchGroessen(page, 'Historie')

    // Tischauswahl: das Kachelraster am schmalen Viewport. Der zuvor bestellte
    // Tisch steht vorn.
    await page.goto('/service/tische')
    await expect(
      page.getByRole('button', { name: /^Tisch 3, .*von dir$/ }),
    ).toBeVisible()
    await erwarteKeinenHorizontalenUeberlauf(page, 'Tischauswahl')
    await erwarteTouchGroessen(page, 'Tischauswahl')
  })

  test('Direktverkauf-Historie bleibt in der Viewport-Breite', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.serviceleitung)

    // Einen Direktverkauf mit mehreren Positionen tätigen — die
    // Positions-Zusammenfassung der Historien-Zeile wird dadurch lang.
    await page.goto('/service/direktverkauf')
    await expect(page.getByRole('tab', { name: 'Verkaufen' })).toBeVisible()
    await erwarteTouchGroessen(page, 'Direktverkauf')
    await waehleVariante(page, 'Festbändchen', 'Erwachsene')
    await waehleVariante(page, 'Festbändchen', 'Kinder')
    await page.getByRole('button', { name: /Kassieren.*8,00/ }).click()
    const kassierenDrawer = page.getByRole('dialog')
    await expect(kassierenDrawer).toBeVisible()
    await kassierenDrawer
      .getByRole('button', { name: 'Verkauf abschließen' })
      .click()
    await expect(page.getByText('Verkauf abgeschlossen.')).toBeVisible()

    // Direktverkauf-Historie: die Verkaufs-Liste (VorgangHistorie-Grid).
    await page.getByRole('tab', { name: 'Historie' }).click()
    await expect(
      page.getByRole('button', { name: /Verkauf.*8,00/ }),
    ).toBeVisible()
    await erwarteKeinenHorizontalenUeberlauf(page, 'Direktverkauf-Historie')
    await erwarteTouchGroessen(page, 'Direktverkauf-Historie')
  })

  test('Menü und Blätter am Tisch halten Fingergröße', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.serviceleitung)
    const blatt = page.getByRole('dialog')
    await oeffneTisch(page, 'Tisch 3')
    await page.getByRole('button', { name: 'Benutzermenü' }).click()
    const wechsel = page.getByRole('menuitem', {
      name: 'Zu Direktverkauf wechseln',
    })
    await expect(wechsel).toBeVisible()
    await erwarteTouchGroessen(page, 'Benutzermenü')
    expect(
      await wechsel.evaluate((el) => el.scrollWidth - el.clientWidth),
    ).toBe(0)
    await page.keyboard.press('Escape')

    await waehleVariante(page, 'Bratwurst', 'Normal')
    await page.getByRole('button', { name: /Bestellung überprüfen/ }).click()
    await blatt.getByRole('button', { name: 'Kommentar', exact: true }).click()
    await pruefeBlatt(page, 'Bestellblatt')
    await blatt.getByRole('button', { name: 'Bestellung aufnehmen' }).click()
    await expect(blatt).toHaveCount(0)

    await page.getByRole('tab', { name: 'Kassieren' }).click()
    await page.getByRole('button', { name: 'Pfand zurück' }).click()
    await pruefeBlatt(page, 'Pfandblatt')
    await schliesseBlatt(page)
    await page.getByRole('button', { name: /^Alles kassieren/ }).click()
    await blatt.getByRole('button', { name: 'Trinkgeld' }).click()
    await blatt.getByRole('button', { name: 'Anderer …' }).click()
    await blatt.getByRole('button', { name: 'Pfand zurücknehmen' }).click()
    await pruefeBlatt(page, 'Zahlungsblatt')
    await schliesseBlatt(page)

    await page.getByRole('tab', { name: 'Historie' }).click()
    await oeffneHistorienDetail(page, /Bestellung/)
    await pruefeBlatt(page, 'Historien-Detail')
    await blatt.getByRole('button', { name: /Umbuchen/ }).click()
    await expect(blatt.getByRole('combobox')).toBeVisible()
    await pruefeBlatt(page, 'Umbuchungsblatt')
    await schliesseBlatt(page)
    await oeffneHistorienDetail(page, /Bestellung/)
    await blatt.getByRole('button', { name: /Stornieren…/ }).click()
    await expect(
      blatt.getByRole('button', { name: 'Stornierung erteilen' }),
    ).toBeVisible()
    await pruefeBlatt(page, 'Stornoblatt')
    await schliesseBlatt(page)
  })

  test('Blätter im Direktverkauf halten Fingergröße', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.serviceleitung)
    const blatt = page.getByRole('dialog')

    await page.goto('/service/direktverkauf')
    await waehleVariante(page, 'Festbändchen', 'Erwachsene')
    await waehleVariante(page, 'Festbändchen', 'Kinder')
    await erwarteTouchGroessen(page, 'Direktverkauf mit Korb')
    await page.getByRole('button', { name: /Kassieren/ }).click()
    await blatt
      .getByRole('button', { name: 'Kommentar', exact: true })
      .first()
      .click()
    await pruefeBlatt(page, 'Verkaufsblatt')
    await blatt.getByRole('button', { name: 'Verkauf abschließen' }).click()
    await expect(page.getByText('Verkauf abgeschlossen.')).toBeVisible()
    await page.getByRole('tab', { name: 'Historie' }).click()
    await oeffneHistorienDetail(page, /Verkauf.*8,00/)
    await blatt.getByRole('button', { name: /Stornieren…/ }).click()
    await blatt
      .getByRole('button', { name: /hinzufügen$/ })
      .first()
      .click()
    await blatt.getByPlaceholder('Kommentar (erforderlich)').fill('Rückgabe')
    await blatt.getByRole('button', { name: 'Stornierung erteilen' }).click()
    await expect(blatt).toHaveCount(0)
    await oeffneHistorienDetail(page, /Verkauf.*8,00/)
    await expect(
      blatt.getByRole('button', { name: 'Stornobeleg drucken' }),
    ).toBeVisible()
    await pruefeBlatt(page, 'Verkaufs-Detail')
  })
})

test('Querformat zeigt ohne Scrollen eine Produktzeile über dem Dock', async ({
  page,
  request,
}) => {
  const zugangsdaten = await resetAndSeed(request)
  await anmelden(page, zugangsdaten.service)
  await page.setViewportSize({ width: 640, height: 360 })
  await oeffneTisch(page, 'Tisch 3')

  const plus = page.getByRole('button', { name: 'Variante hinzufügen' }).first()
  await expect(plus).toBeVisible()
  const verdeckt = await plus.evaluate((knopf) => {
    const { x, y, width, height } = knopf.getBoundingClientRect()
    return [y + 1, y + height - 1].some(
      (kante) =>
        !knopf.contains(document.elementFromPoint(x + width / 2, kante)),
    )
  })
  expect(verdeckt).toBe(false)
})

test('Große Systemschrift: Dock und Reiter bleiben in ihrem Rahmen', async ({
  page,
  request,
}) => {
  const zugangsdaten = await resetAndSeed(request)
  await anmelden(page, zugangsdaten.service)
  await page.setViewportSize({ width: 360, height: 640 })
  await oeffneTisch(page, 'Tisch 3')
  await page.addStyleTag({ content: 'html { font-size: 24px !important }' })

  for (const element of [
    page.getByRole('button', { name: /Bestellung überprüfen/ }),
    page.getByRole('tablist'),
  ]) {
    const ragtHeraus = await element.evaluate((el) => {
      const rahmen = el.getBoundingClientRect()
      return [...el.querySelectorAll('*')]
        .filter((teil) => {
          const { left, right } = teil.getBoundingClientRect()
          return left < rahmen.left || right > rahmen.right
        })
        .map((teil) => teil.textContent)
    })
    expect(ragtHeraus).toEqual([])
  }
  await page.getByRole('button', { name: 'Sonstiges' }).click()
  await erwarteKeinenHorizontalenUeberlauf(page, 'Große Schrift')
})
