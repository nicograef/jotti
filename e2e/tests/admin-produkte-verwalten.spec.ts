import type { Locator, Page } from '@playwright/test'
import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'

// Deckt den Verwaltungspfad für Produkte samt Varianten ab: Anlegen samt Preis,
// Bearbeiten, eine Variante deaktivieren und wieder aktivieren, sowie das
// Umsortieren von Produkten und Varianten. Die Seite „Produkte & Preise"
// listet Produkte je Kategorie mit Varianten als Chips (Name, Preis,
// Mini-Switch); eine inaktive Variante trägt die „aus"-Markierung.

// Liest die Namen aus den aria-Labels der Bedienelemente: Sie tragen den Namen
// und stehen in der Reihenfolge im DOM, in der das Backend die Liste liefert.
function namenAus(labels: string[], muster: RegExp): string[] {
  return labels.map((label) => muster.exec(label)?.[1] ?? label)
}

// Der Pfeil neben dem Switch muss ein echtes 32-px-Ziel sein und die
// unsichtbare Trefferfläche des Switch (after:-inset-x-3) darf seine
// zugewandte Kante nicht verschlucken.
async function erwarteKlickzielMitFreierKante(
  page: Page,
  pfeil: Locator,
  ariaLabel: string,
): Promise<void> {
  const box = await pfeil.boundingBox()
  expect(box, `${ariaLabel}: keine Bounding-Box`).not.toBeNull()
  if (box === null) return
  expect(box.width).toBeGreaterThanOrEqual(32)
  expect(box.height).toBeGreaterThanOrEqual(32)

  const treffer = await page.evaluate(
    ({ x, y }) =>
      document
        .elementFromPoint(x, y)
        ?.closest('button')
        ?.getAttribute('aria-label') ?? '',
    { x: box.x + 1, y: box.y + box.height / 2 },
  )
  expect(treffer).toBe(ariaLabel)
}

test.describe('Admin verwaltet Produkte und Varianten', () => {
  test('Produkt samt Variante anlegen, ändern und Variante aus- und einschalten', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.admin)

    await page.goto('/admin/produkte')
    await expect(
      page.getByRole('heading', { name: 'Produkte & Preise' }),
    ).toBeVisible()

    await page.getByRole('button', { name: 'Neues Produkt' }).click()
    const newProduktDialog = page.getByRole('dialog')
    await newProduktDialog.getByLabel('Name', { exact: true }).fill('Eistee')
    await newProduktDialog.getByLabel('Preis').fill('2,20')
    await newProduktDialog
      .getByRole('button', { name: 'Produkt anlegen' })
      .click()
    await expect(
      page.getByText('Produkt "Eistee" wurde angelegt.'),
    ).toBeVisible()

    // Die Produktzeile über den Namen und ihren Bearbeiten-Button auflösen.
    const produktItem = page
      .locator('div')
      .filter({ has: page.getByRole('button', { name: 'Produkt bearbeiten' }) })
      .filter({ hasText: 'Eistee' })
      .last()
    // Der eine Dialog hat Produkt und Preis angelegt.
    await expect(
      produktItem.getByRole('button', { name: 'Variante „Normal" bearbeiten' }),
    ).toContainText('2,20')

    // Eine weitere Größe über den gestrichelten „Variante"-Button der Zeile.
    await produktItem
      .getByRole('button', { name: 'Variante', exact: true })
      .click()

    const newVarianteDialog = page.getByRole('dialog')
    await newVarianteDialog.getByLabel('Name').fill('0,5l')
    await newVarianteDialog.getByLabel('Preis').fill('2,80')
    await newVarianteDialog
      .getByRole('button', { name: 'Variante anlegen' })
      .click()
    await expect(
      page.getByText('Variante "0,5l" wurde angelegt.'),
    ).toBeVisible()

    // Die neue Variante ist sofort verkaufbar: Preis-Chip sichtbar, Switch an
    // und keine „aus"-Markierung.
    await expect(produktItem.getByText('2,80')).toBeVisible()
    const ausMarker = produktItem.getByText('aus', { exact: true })
    const variantSwitch = produktItem.getByRole('switch').last()
    await expect(variantSwitch).toBeChecked()
    await expect(ausMarker).toBeHidden()

    // Variante deaktivieren: Switch aus, „aus"-Markierung erscheint.
    await variantSwitch.click()
    await expect(variantSwitch).not.toBeChecked()
    await expect(ausMarker).toBeVisible()

    // Variante wieder aktivieren.
    await variantSwitch.click()
    await expect(variantSwitch).toBeChecked()
    await expect(ausMarker).toBeHidden()

    // Produkt bearbeiten: Namen ändern.
    await produktItem
      .getByRole('button', { name: 'Produkt bearbeiten' })
      .click()
    const editDialog = page.getByRole('dialog')
    await editDialog.getByLabel('Name').fill('Eistee Pfirsich')
    await editDialog.getByRole('button', { name: 'Speichern' }).click()

    await expect(page.getByText('Eistee Pfirsich')).toBeVisible()
  })

  test('Varianten und Produkte umsortieren', async ({ page, request }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.admin)

    await page.goto('/admin/produkte')
    await expect(
      page.getByRole('heading', { name: 'Produkte & Preise' }),
    ).toBeVisible()

    const bratwurst = page
      .locator('div')
      .filter({ has: page.getByRole('button', { name: 'Produkt bearbeiten' }) })
      .filter({ hasText: 'Bratwurst' })
      .last()

    const variantenReihenfolge = async () =>
      namenAus(
        await bratwurst
          .getByRole('button', { name: /^Variante .+ bearbeiten$/ })
          .evaluateAll((elemente) =>
            elemente.map((el) => el.getAttribute('aria-label') ?? ''),
          ),
        /^Variante „(.+)" bearbeiten$/,
      )

    // Seed-Reihenfolge der Bratwurst-Varianten.
    expect(await variantenReihenfolge()).toEqual([
      'Normal',
      'XXL',
      'Currywurst',
    ])

    await bratwurst
      .getByRole('button', { name: 'Variante „XXL" nach vorne' })
      .click()

    await expect
      .poll(variantenReihenfolge)
      .toEqual(['XXL', 'Normal', 'Currywurst'])

    // Produkte verschieben sich innerhalb ihrer Kategorie.
    const produktReihenfolge = async () =>
      namenAus(
        await page
          .getByRole('button', { name: /^Produkt .+ nach oben$/ })
          .evaluateAll((elemente) =>
            elemente.map((el) => el.getAttribute('aria-label') ?? ''),
          ),
        /^Produkt „(.+)" nach oben$/,
      )

    expect((await produktReihenfolge()).slice(0, 3)).toEqual([
      'Bratwurst',
      'Pommes',
      'Flammkuchen',
    ])

    await page
      .getByRole('button', { name: 'Produkt „Pommes" nach oben' })
      .click()

    await expect
      .poll(async () => (await produktReihenfolge()).slice(0, 3))
      .toEqual(['Pommes', 'Bratwurst', 'Flammkuchen'])

    await erwarteKlickzielMitFreierKante(
      page,
      bratwurst.getByRole('button', { name: 'Variante „XXL" nach hinten' }),
      'Variante „XXL" nach hinten',
    )
  })
})
