import type { Locator, Page } from '@playwright/test'
import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'
import {
  abmelden,
  bestellePosition,
  oeffneTisch,
  waehleAlleVollAus,
  zeileMit,
} from '../support/servicekraft'

// Schnelle Tipps auf dieselbe Stelle müssen dasselbe Ziel treffen. Deshalb klicken
// die Tests auf feste Koordinaten: Playwrights click() liefe dem Knopf hinterher.

const GROESSEN = [
  { name: '360x640', width: 360, height: 640 },
  { name: '412x915', width: 412, height: 915 },
  { name: 'Desktop', width: 1280, height: 800 },
]

async function legePfandVarianteAn(
  page: Page,
  name: string,
  preis: string,
): Promise<void> {
  await page
    .locator('div')
    .filter({ has: page.getByRole('button', { name: 'Produkt bearbeiten' }) })
    .filter({ hasText: 'Glas' })
    .last()
    .getByRole('button', { name: 'Variante', exact: true })
    .click()
  const dialog = page.getByRole('dialog')
  await dialog.getByLabel('Name').fill(name)
  await dialog.getByLabel('Preis').fill(preis)
  await dialog.getByRole('button', { name: 'Variante anlegen' }).click()
  await expect(
    page.getByText(`Variante "${name}" wurde angelegt.`),
  ).toBeVisible()
}

function istSpalte(page: Page): boolean {
  const groesse = page.viewportSize()
  if (groesse === null) throw new Error('Kein fester Viewport')
  return groesse.width >= 1024
}

// Das Blatt am Handy, die Abschluss-Spalte ab 1024 px.
async function oeffneZahlung(page: Page): Promise<Locator> {
  if (istSpalte(page)) {
    return page.getByRole('complementary')
  }
  await page.getByRole('button', { name: /Kassieren|Pfand zurück/ }).click()
  const blatt = page.getByRole('dialog')
  // Die Einfahr-Animation verschöbe den gemessenen Punkt.
  await blatt.evaluate((el) =>
    Promise.all(el.getAnimations().map((animation) => animation.finished)),
  )
  return blatt
}

async function schliesseZahlung(page: Page, blatt: Locator): Promise<void> {
  if (istSpalte(page)) return
  await blatt.getByRole('button', { name: 'Abbrechen' }).click()
  await expect(blatt).toHaveCount(0)
}

// Der große Betrag im Kopf steht neben seiner Beschriftung.
function betrag(blatt: Locator, beschriftung: string): Locator {
  return blatt
    .getByText(beschriftung, { exact: true })
    .locator('xpath=following-sibling::*')
}

function plus(blatt: Locator, variante: string): Locator {
  return zeileMit(blatt, variante, 'Variante hinzufügen').getByRole('button', {
    name: 'Variante hinzufügen',
  })
}

async function tippeAufFestenPunkt(
  page: Page,
  ziel: Locator,
  anzahl: number,
): Promise<void> {
  await ziel.scrollIntoViewIfNeeded()
  const box = await ziel.boundingBox()
  if (box === null) throw new Error('Ziel nicht im Bild')
  for (let i = 0; i < anzahl; i++) {
    await page.mouse.click(box.x + box.width / 2, box.y + box.height / 2)
  }
}

for (const { name, ...groesse } of GROESSEN) {
  test(`Tipps auf eine Stelle treffen dasselbe Ziel (${name})`, async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.admin)
    await page.goto('/admin/produkte')
    await legePfandVarianteAn(page, 'Krug', '3,00')
    await legePfandVarianteAn(page, 'Teller', '1,00')
    await abmelden(page)

    await anmelden(page, zugangsdaten.service)
    await oeffneTisch(page, 'Tisch 13')
    await bestellePosition(page, 'Bratwurst', 'Normal', 2)
    await page.setViewportSize(groesse)
    await page.getByRole('tab', { name: 'Kassieren' }).click()

    // Nur Pfand: Der erste Tipp macht aus der leeren Ansicht eine Auszahlung.
    let blatt = await oeffneZahlung(page)
    await tippeAufFestenPunkt(page, plus(blatt, 'Krug'), 3)
    await expect(betrag(blatt, 'Auszahlen')).toHaveText('9,00 €')
    await tippeAufFestenPunkt(
      page,
      blatt.getByRole('button', { name: 'Variante entfernen' }),
      3,
    )
    await expect(
      blatt.getByRole('button', { name: 'Variante entfernen' }),
    ).toHaveCount(0)
    await schliesseZahlung(page, blatt)

    await waehleAlleVollAus(page)
    blatt = await oeffneZahlung(page)
    const erhalten = blatt.getByLabel('Erhalten')

    await tippeAufFestenPunkt(
      page,
      blatt.getByRole('button', { name: 'Passend' }),
      2,
    )
    await expect(erhalten).toHaveValue('7,00')

    await blatt.getByRole('button', { name: /^10/ }).click()
    await tippeAufFestenPunkt(
      page,
      blatt.getByRole('button', { name: 'Trinkgeld' }),
      2,
    )
    await expect(blatt.getByRole('button', { name: /genau/ })).toHaveAttribute(
      'aria-pressed',
      'true',
    )
    await expect(erhalten).toHaveValue('10,00')

    // Kaufsumme 7,00 €: Der erste Krug verwirft das Trinkgeld, der dritte dreht
    // die Zahlung in eine Auszahlung.
    await blatt.getByRole('button', { name: /^8,00/ }).click()
    await blatt.getByRole('button', { name: 'Pfand zurücknehmen' }).click()
    await tippeAufFestenPunkt(page, plus(blatt, 'Krug'), 3)
    await expect(betrag(blatt, 'Auszahlen')).toHaveText('2,00 €')
    await expect(blatt.getByText('-9,00 €').first()).toBeVisible()
    await expect(
      blatt.getByRole('button', { name: 'Variante entfernen' }),
    ).toHaveCount(1)

    await tippeAufFestenPunkt(
      page,
      blatt.getByRole('button', { name: 'Variante entfernen' }),
      3,
    )
    await expect(
      blatt.getByRole('button', { name: 'Variante entfernen' }),
    ).toHaveCount(0)
    await expect(betrag(blatt, 'Zu kassieren')).toHaveText('7,00 €')
  })
}

// Die Höhen lassen neben einer offenen Tastatur so viel Platz wie ein echtes Gerät.
for (const { name, voll, mitTastatur } of [
  {
    name: '320x568',
    voll: { width: 320, height: 568 },
    mitTastatur: { width: 320, height: 308 },
  },
  {
    name: '360x640',
    voll: { width: 360, height: 640 },
    mitTastatur: { width: 360, height: 350 },
  },
]) {
  test(`„Erhalten" bleibt beim Tippen im Bild, auch mit Fehlertext (${name})`, async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.service)
    await oeffneTisch(page, 'Tisch 13')
    await bestellePosition(page, 'Bratwurst', 'Normal', 2)
    await page.setViewportSize(voll)
    await page.getByRole('tab', { name: 'Kassieren' }).click()
    await waehleAlleVollAus(page)
    const blatt = await oeffneZahlung(page)

    // Eine klare Abweisung lässt die Felder offen; ohne Antwort wären sie gesperrt.
    await page.route('**/api/service/zahlung-kassieren', (route) =>
      route.fulfill({
        status: 409,
        json: { code: 'position_nicht_bezahlbar' },
      }),
    )
    const kassieren = blatt.getByRole('button', { name: 'Kassieren' })
    await kassieren.click()
    await expect(blatt.getByRole('alert')).toBeVisible()

    const erhalten = blatt.getByLabel('Erhalten')
    await erhalten.click()
    await page.keyboard.type('20')
    await page.setViewportSize(mitTastatur)
    await expect(erhalten).toHaveValue('20')
    await expect(erhalten).toBeInViewport({ ratio: 1 })
    await expect(betrag(blatt, 'Zu kassieren')).toBeInViewport({ ratio: 1 })
    await expect(kassieren).toBeInViewport({ ratio: 1 })
    await expect(blatt.getByRole('alert')).toBeInViewport({ ratio: 1 })
  })
}

test('Zahlung ohne Antwort: Nichts verrutscht, der zweite Tipp sendet dasselbe', async ({
  page,
  request,
}) => {
  const zugangsdaten = await resetAndSeed(request)
  await anmelden(page, zugangsdaten.service)
  await oeffneTisch(page, 'Tisch 13')
  await bestellePosition(page, 'Bratwurst', 'Normal', 2)
  await page.setViewportSize({ width: 360, height: 640 })
  await page.getByRole('tab', { name: 'Kassieren' }).click()
  await waehleAlleVollAus(page)
  const blatt = await oeffneZahlung(page)

  const zwanzig = blatt.getByRole('button', { name: /^20/ })
  await zwanzig.click()
  const kassieren = blatt.getByRole('button', { name: 'Kassieren' })
  const vorher = [await zwanzig.boundingBox(), await kassieren.boundingBox()]

  const gesendet: (string | null)[] = []
  await page.route('**/api/service/zahlung-kassieren', async (route) => {
    gesendet.push(route.request().postData())
    await (gesendet.length === 1 ? route.abort() : route.continue())
  })
  await kassieren.click()
  await expect(blatt.getByRole('alert')).toBeVisible()
  await expect(zwanzig).toBeDisabled()
  expect([await zwanzig.boundingBox(), await kassieren.boundingBox()]).toEqual(
    vorher,
  )

  await kassieren.click()
  await expect(page.getByText('Zahlung erfolgreich.').first()).toBeVisible()
  expect(gesendet).toHaveLength(2)
  expect(gesendet[1]).toBe(gesendet[0])
})

for (const reducedMotion of ['no-preference', 'reduce'] as const) {
  test(`Ein Doppeltipp auf „Alles kassieren" trifft keinen Knopf im Blatt (${reducedMotion})`, async ({
    page,
    request,
  }) => {
    await page.emulateMedia({ reducedMotion })
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.service)
    await oeffneTisch(page, 'Tisch 13')
    await bestellePosition(page, 'Bratwurst', 'Normal', 2)
    await page.setViewportSize({ width: 360, height: 640 })
    await page.getByRole('tab', { name: 'Kassieren' }).click()

    // Im Browser gemessen: Der Weg über Playwright dauerte länger als ein Doppeltipp.
    const getroffen = await page
      .getByRole('button', { name: /^Alles kassieren/ })
      .evaluate(async (knopf: HTMLElement) => {
        const { x, y, width, height } = knopf.getBoundingClientRect()
        knopf.click()
        await new Promise((resolve) => setTimeout(resolve, 250))
        const ziel = document.elementFromPoint(x + width / 2, y + height / 2)
        return {
          imBlatt: ziel?.closest('[role="dialog"]') != null,
          knopf: ziel?.closest('button')?.textContent ?? null,
        }
      })
    expect(getroffen).toEqual({ imBlatt: true, knopf: null })

    await page
      .getByRole('dialog')
      .getByRole('button', { name: 'Kassieren' })
      .click()
    await expect(page.getByText('Zahlung erfolgreich.').first()).toBeVisible()
  })
}

test('Die Sperre im Zahlblatt endet nach 900 ms', async ({ page, request }) => {
  const zugangsdaten = await resetAndSeed(request)
  await anmelden(page, zugangsdaten.service)
  await oeffneTisch(page, 'Tisch 13')
  await bestellePosition(page, 'Bratwurst', 'Normal', 2)
  await page.getByRole('tab', { name: 'Kassieren' }).click()
  await page.getByRole('button', { name: /^Alles kassieren/ }).click()

  // Die angehaltene Animation macht die Probe unabhängig von der Rechnerlast.
  const getroffen = await page
    .getByRole('dialog')
    .getByRole('button', { name: 'Kassieren' })
    .evaluate((knopf: HTMLElement) => {
      const sperre = knopf
        .closest('[data-slot="drawer-footer"]')
        ?.getAnimations()
        .at(0)
      sperre?.pause()
      return [890, 910].map((ms) => {
        if (sperre) sperre.currentTime = ms
        return getComputedStyle(knopf).pointerEvents
      })
    })
  expect(getroffen).toEqual(['none', 'auto'])
})

test('Wechselt der Knopf zur Auszahlung, sperrt er neu', async ({
  page,
  request,
}) => {
  const zugangsdaten = await resetAndSeed(request)
  await anmelden(page, zugangsdaten.service)
  await oeffneTisch(page, 'Tisch 13')
  await page.getByRole('tab', { name: 'Kassieren' }).click()
  await page.getByRole('button', { name: 'Pfand zurück' }).click()
  const blatt = page.getByRole('dialog')
  const fuss = blatt.locator('[data-slot="drawer-footer"]')
  await expect(fuss).toHaveCSS('pointer-events', 'auto')

  // Im selben Bild gemessen, bevor die neue Sperre abläuft.
  const gesperrt = await blatt
    .getByRole('button', { name: 'Variante hinzufügen' })
    .first()
    .evaluate(async (hinzufuegen: HTMLElement) => {
      hinzufuegen.click()
      await new Promise(requestAnimationFrame)
      const neuerFuss = document.querySelector('[data-slot="drawer-footer"]')
      return neuerFuss && getComputedStyle(neuerFuss).pointerEvents
    })
  expect(gesperrt).toBe('none')
  await expect(
    blatt.getByRole('button', { name: 'Pfand auszahlen' }),
  ).toBeVisible()
})

test('Neuladen mit offenem Blatt nimmt „Alles kassieren" zurück', async ({
  page,
  request,
}) => {
  const zugangsdaten = await resetAndSeed(request)
  await anmelden(page, zugangsdaten.service)
  await oeffneTisch(page, 'Tisch 13')
  await bestellePosition(page, 'Bratwurst', 'Normal', 2)
  await page.getByRole('tab', { name: 'Kassieren' }).click()
  await page.getByRole('button', { name: /^Alles kassieren/ }).click()
  await expect(page.getByRole('dialog')).toBeVisible()

  page.on('dialog', (rueckfrage) => void rueckfrage.accept())
  await page.reload()
  await page.getByRole('tab', { name: 'Kassieren' }).click()
  await expect(
    page.getByRole('button', { name: /^Alles kassieren/ }),
  ).toBeEnabled()
})

for (const { fall, stueck, oeffner } of [
  { fall: '„Alles kassieren"', stueck: 0, oeffner: /^Alles kassieren/ },
  { fall: 'einer Teilzahlung', stueck: 1, oeffner: /Kassieren.*3,50/ },
]) {
  test(`Fünf schnelle Tipps bei ${fall} buchen nichts`, async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.service)
    await oeffneTisch(page, 'Tisch 13')
    await bestellePosition(page, 'Bratwurst', 'Normal', 2)
    await page.setViewportSize({ width: 360, height: 640 })
    await page.getByRole('tab', { name: 'Kassieren' }).click()
    await tippeAufFestenPunkt(
      page,
      page.getByRole('button', { name: 'Produkt hinzufügen' }),
      stueck,
    )
    let buchungen = 0
    page.on('request', (anfrage) => {
      if (anfrage.url().endsWith('/zahlung-kassieren')) buchungen++
    })

    const box = await page.getByRole('button', { name: oeffner }).boundingBox()
    expect(box).not.toBeNull()
    const { x, y, width, height } = box ?? { x: 0, y: 0, width: 0, height: 0 }
    for (let tipp = 0; tipp < 5; tipp++) {
      await page.mouse.click(x + width / 2, y + height / 2, { delay: 50 })
      await page.evaluate(
        () =>
          new Promise((resolve) => {
            setTimeout(resolve, 250)
          }),
      )
    }
    expect(buchungen).toBe(0)

    await page
      .getByRole('dialog')
      .getByRole('button', { name: 'Kassieren' })
      .click()
    await expect(page.getByText('Zahlung erfolgreich.').first()).toBeVisible()
    expect(buchungen).toBe(1)
  })
}
