import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'

// Haftender Fokus nach einem Mausklick sähe im Dark Mode wie die aktive Seite aus.
// Bei Tastaturbedienung muss der Fokus bleiben.

test.describe('Theme-Umschalter (Admin-Sidebar)', () => {
  test('stabiles Label und kein haftendes Highlight nach Maus-Klick', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.admin)
    await page.goto('/admin/auswertung')

    const toggle = page.getByRole('button', { name: 'Design wechseln' })
    await expect(toggle).toBeVisible()

    await toggle.click()
    await expect
      .poll(() =>
        page.evaluate(() =>
          document.documentElement.classList.contains('dark'),
        ),
      )
      .toBe(true)
    await expect(toggle).toHaveText('Design wechseln')

    await page.mouse.move(0, 0)
    const rest = await page.evaluate(() => {
      const t = [...document.querySelectorAll('button')].find((b) =>
        b.textContent.includes('Design wechseln'),
      )
      return {
        dataActive: t?.getAttribute('data-active'),
        bg: t ? getComputedStyle(t).backgroundColor : null,
        focused: document.activeElement === t,
      }
    })
    expect(rest.dataActive).not.toBe('true')
    expect(rest.bg).toBe('rgba(0, 0, 0, 0)')
    expect(rest.focused).toBe(false)

    await toggle.focus()
    await page.keyboard.press('Enter')
    await expect(toggle).toBeFocused()
    await expect(toggle).toHaveText('Design wechseln')
  })
})
