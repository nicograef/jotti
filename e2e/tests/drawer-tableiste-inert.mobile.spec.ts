import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'
import { oeffneTisch, waehleVariante } from '../support/servicekraft'

// Radix macht die Umgebung eines modalen Dialogs per aria-hidden und Fokus-Falle inert;
// die Spec hält das fest.

test.describe('Tab-Leiste bei offenem Drawer', () => {
  test('ist nicht interaktiv und nicht per Tastatur fokussierbar', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.service)
    await oeffneTisch(page, 'Tisch 1')

    await page.getByRole('tab', { name: 'Bestellen' }).click()
    await expect(page.getByRole('tab', { name: 'Kassieren' })).toBeVisible()

    await waehleVariante(page, 'Bratwurst', 'Normal')
    await page.getByRole('button', { name: /Bestellung überprüfen/ }).click()
    await expect(page.getByRole('dialog')).toBeVisible()

    await expect(page.getByRole('tab')).toHaveCount(0)

    const pointerEvents = await page.evaluate(() => {
      const tab = [
        ...document.querySelectorAll<HTMLElement>('[role="tab"]'),
      ].find((t) => t.textContent.includes('Kassieren'))
      return tab ? getComputedStyle(tab).pointerEvents : null
    })
    expect(pointerEvents).toBe('none')

    for (let i = 0; i < 12; i++) {
      await page.keyboard.press('Tab')
      const aufTab = await page.evaluate(
        () => document.activeElement?.getAttribute('role') === 'tab',
      )
      expect(aufTab).toBe(false)
    }

    await page.getByRole('button', { name: 'Abbrechen' }).click()
    await expect(page.getByRole('dialog')).toBeHidden()
    await expect(page.getByRole('tab', { name: 'Kassieren' })).toBeVisible()
    await page.getByRole('tab', { name: 'Kassieren' }).click()
  })
})
