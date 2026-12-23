import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'

// Deckt den Verwaltungspfad für Tische ab: einen Tisch und eine Reihe anlegen,
// den Namen ändern. Die Tische erscheinen als präfixgruppierte Kacheln; ein Klick auf die Kachel
// öffnet den Bearbeiten-Dialog (Umbenennen, Löschen).

test.describe('Admin verwaltet Tische', () => {
  test('Tisch anlegen und Namen ändern', async ({ page, request }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.admin)

    await page.goto('/admin/tische')
    await expect(page.getByRole('heading', { name: 'Tische' })).toBeVisible()

    await page.getByRole('button', { name: 'Neuer Tisch' }).click()
    const newDialog = page.getByRole('dialog')
    await newDialog.getByLabel('Name').fill('Tisch 99')
    await newDialog.getByRole('button', { name: 'Tisch anlegen' }).click()
    await expect(
      page.getByText('Tisch "Tisch 99" wurde angelegt.'),
    ).toBeVisible()

    // Die Kachel öffnet per Klick den Bearbeiten-Dialog.
    const tischKachel = page.getByRole('button', { name: /Tisch 99/ })
    await expect(tischKachel).toBeVisible()
    await tischKachel.getByText('Tisch 99').click()

    // Namen ändern.
    const editDialog = page.getByRole('dialog')
    await editDialog.getByLabel('Name').fill('Zelt B3')
    await editDialog.getByRole('button', { name: 'Speichern' }).click()

    await expect(page.getByRole('button', { name: /Zelt B3/ })).toBeVisible()
  })

  test('eine Reihe von Tischen in einem Zug anlegen', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.admin)

    await page.goto('/admin/tische')
    // Der Seed endet bei „Tisch 15"; die Vorschau zählt aus der geladenen Liste.
    await expect(page.getByText('Tisch 15', { exact: true })).toBeVisible()

    await page.getByRole('button', { name: 'Neuer Tisch' }).click()
    const dialog = page.getByRole('dialog')
    await dialog.getByLabel('Name').fill('Tisch')
    await dialog.getByRole('switch', { name: 'Mehrere Tische' }).click()
    await dialog.getByLabel('Anzahl').fill('3')
    await expect(dialog.getByText('Tisch 16 bis Tisch 18')).toBeVisible()
    await dialog.getByRole('button', { name: 'Tische anlegen' }).click()

    await expect(page.getByText('3 Tische angelegt.')).toBeVisible()
    for (const name of ['Tisch 16', 'Tisch 17', 'Tisch 18']) {
      await expect(page.getByText(name, { exact: true })).toBeVisible()
    }
  })
})
