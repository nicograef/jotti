import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'
import {
  oeffneHistorienDetail,
  waehleVariante,
  zeileMit,
} from '../support/servicekraft'

// Stornieren dürfen nur Admin und Serviceleitung.

test.describe('Servicekraft tätigt einen Direktverkauf und storniert ihn', () => {
  test('Verkauf erscheint in der Historie, Storno reduziert ihn auf den Restbetrag', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.serviceleitung)

    await page.goto('/service/direktverkauf')
    await expect(page.getByRole('tab', { name: 'Verkaufen' })).toBeVisible()

    await waehleVariante(page, 'Festbändchen', 'Erwachsene')
    await waehleVariante(page, 'Festbändchen', 'Kinder')

    await page.getByRole('button', { name: /Kassieren.*8,00/ }).click()
    const kassierenDrawer = page.getByRole('dialog')
    await expect(kassierenDrawer).toBeVisible()
    await kassierenDrawer
      .getByRole('button', { name: 'Verkauf abschließen' })
      .click()
    await expect(page.getByText('Verkauf abgeschlossen.')).toBeVisible()

    await page.getByRole('tab', { name: 'Historie' }).click()
    const detail = await oeffneHistorienDetail(page, /Verkauf.*8,00/)
    await detail.getByRole('button', { name: /Stornieren…/ }).click()

    const drawer = page.getByRole('dialog')
    await expect(drawer.getByText('Verkauf stornieren')).toBeVisible()

    const stornoKinder = zeileMit(page, 'Kinder', 'hinzufügen')
    await stornoKinder.getByRole('button', { name: /hinzufügen/ }).click()

    await drawer
      .getByPlaceholder('Kommentar (erforderlich)')
      .fill('Kind doch nicht mit')
    await drawer.getByRole('button', { name: 'Stornierung erteilen' }).click()

    await expect(page.getByText('Stornierung gebucht.')).toBeVisible()

    await expect(page.getByText(/3,00\s*€\s*storniert/)).toBeVisible()
  })
})
