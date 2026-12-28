import type { Locator, Page } from '@playwright/test'
import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'

// Die aria-Labels stehen in der Reihenfolge im DOM, in der das Backend die Liste liefert.
function namenAus(labels: string[], muster: RegExp): string[] {
  return labels.map((label) => muster.exec(label)?.[1] ?? label)
}

// Die unsichtbare Trefferfläche des Switch (after:-inset-x-3) darf die zugewandte Kante
// des Pfeils nicht verschlucken.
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

    const produktItem = page
      .locator('div')
      .filter({ has: page.getByRole('button', { name: 'Produkt bearbeiten' }) })
      .filter({ hasText: 'Eistee' })
      .last()
    await expect(
      produktItem.getByRole('button', { name: 'Variante „Normal" bearbeiten' }),
    ).toContainText('2,20')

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

    await expect(produktItem.getByText('2,80')).toBeVisible()
    const ausMarker = produktItem.getByText('aus', { exact: true })
    const variantSwitch = produktItem.getByRole('switch').last()
    await expect(variantSwitch).toBeChecked()
    await expect(ausMarker).toBeHidden()

    await variantSwitch.click()
    await expect(variantSwitch).not.toBeChecked()
    await expect(ausMarker).toBeVisible()

    await variantSwitch.click()
    await expect(variantSwitch).toBeChecked()
    await expect(ausMarker).toBeHidden()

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
