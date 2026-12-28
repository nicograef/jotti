import type { Locator } from '@playwright/test'
import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'
import { erwarteKeinenHorizontalenUeberlauf } from '../support/viewport'

// Der Seed lässt die ELSTER-Kassenmeldung offen, deshalb steht die WarnKarte mit Aktion
// und Seriennummer da. Die drei Schritte stehen erst ab xl nebeneinander.

async function erwarteVollstaendigImViewport(
  element: Locator,
  viewportBreite: number,
  screen: string,
): Promise<void> {
  await expect(element).toBeVisible()
  const box = await element.boundingBox()
  expect(box, `${screen}: Element hat keine Bounding-Box`).not.toBeNull()
  if (box === null) return
  expect(
    box.x + box.width,
    `${screen}: rechter Rand ${(box.x + box.width).toString()} darf Viewport-Breite ${viewportBreite.toString()} nicht überschreiten`,
  ).toBeLessThanOrEqual(viewportBreite)
}

test.describe('Finanzamt-Einrichtung bleibt bei jeder Breite bedienbar', () => {
  test('„Als erledigt markieren" und die ELSTER-Seriennummer sind bei 1440px und 1024px voll sichtbar', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.admin)
    await page.goto('/admin/finanzamt')

    const markieren = page.getByRole('button', {
      name: 'Als erledigt markieren',
    })
    const seriennummerFeld = page.getByText(
      'Seriennummer des elektronischen Aufzeichnungssystems',
    )
    const seriennummer = page.locator('code')

    for (const width of [1440, 1024]) {
      await page.setViewportSize({ width, height: 900 })

      await erwarteVollstaendigImViewport(
        markieren,
        width,
        `Aktion ${width.toString()}px`,
      )
      await expect(seriennummerFeld).toBeVisible()
      await expect(seriennummer).toBeVisible()

      const feldUeberlauf = await seriennummer.evaluate(
        (el) => el.scrollWidth - el.clientWidth,
      )
      expect(
        feldUeberlauf,
        `Seriennummer-Feld läuft bei ${width.toString()}px über (scrollWidth − clientWidth = ${feldUeberlauf.toString()})`,
      ).toBeLessThanOrEqual(1)

      await erwarteKeinenHorizontalenUeberlauf(
        page,
        `Finanzamt ${width.toString()}px`,
      )
    }

    await markieren.click()
    await expect(
      page.getByText('Kassenmeldung als erledigt markiert.'),
    ).toBeVisible()
  })
})
