import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'

test.describe('Admin sieht das Live-Dashboard', () => {
  test('Live-Dashboard zeigt Umsätze der Seed-Daten', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.admin)

    await page.goto('/admin/auswertung')
    const liveSection = page.getByTestId('live-reporting-section')
    await expect(
      liveSection.getByRole('heading', { name: 'Übersicht' }),
    ).toBeVisible()

    await expect(liveSection.getByText('Kassierter Umsatz')).toBeVisible()
    await expect(liveSection.getByText('Noch offen')).toBeVisible()
    await expect(liveSection.getByText('Bestellt gesamt')).toBeVisible()

    await expect(
      liveSection.getByText(/aktualisiert \d{2}:\d{2}/),
    ).toBeVisible()
    await expect(
      liveSection.getByRole('button', { name: 'Aktualisieren' }),
    ).toBeVisible()

    await expect(
      liveSection.getByRole('heading', { name: 'Offene Tische' }),
    ).toBeVisible()

    await expect(
      liveSection.getByRole('heading', { name: 'Team' }),
    ).toBeVisible()
    await expect(liveSection.getByText('maria (Maria Schmidt)')).toBeVisible()

    // Beide Warenrücknahmen zählen bei lisa: Sie hat kassiert, sophie und felix haben nur
    // stellvertretend storniert. Der exakte Text belegt, dass lisa der einzige Eintrag ist.
    await expect(
      liveSection.getByText('Betroffen: lisa (Lisa Braun) 2', { exact: true }),
    ).toBeVisible()
    await liveSection.getByRole('button', { name: 'Details' }).click()
    await expect(
      liveSection.getByText('Reklamation Tagesgericht, Kulanz'),
    ).toBeVisible()
  })
})
