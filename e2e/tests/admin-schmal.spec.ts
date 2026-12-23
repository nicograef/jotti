import type { Page } from '@playwright/test'
import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'
import { erwarteKeinenHorizontalenUeberlauf } from '../support/viewport'

// Am Handy (390 px) darf kein Admin-Bereich Inhalt abschneiden. geladen wartet
// auf Daten aus dem Seed, denn eine leere Seite liefe nie über.
const bereiche: {
  name: string
  url: string
  geladen: (page: Page) => Promise<void>
}[] = [
  {
    name: 'Übersicht',
    url: '/admin/auswertung',
    geladen: async (page) => {
      await expect(page.getByText('Offene Tische').first()).toBeVisible()
    },
  },
  {
    name: 'Kassentag',
    url: '/admin/kasse',
    geladen: async (page) => {
      await expect(page.getByText('Heutige Kassenbewegungen')).toBeVisible()
      await expect(page.getByText(/Soll-Bestand · Stand/)).toBeVisible()
      await page.getByLabel('Gezählter Ist-Bestand').fill('12345,67')
      await expect(page.getByText('12.345,67')).toBeVisible()
    },
  },
  {
    name: 'Berichte',
    url: '/admin/kassenberichte',
    geladen: async (page) => {
      await expect(page.getByText('Umsatz nach Steuersatz')).toBeVisible()
    },
  },
  {
    name: 'Helfer',
    url: '/admin/benutzer',
    geladen: async (page) => {
      await expect(page.getByText('das bist du')).toBeVisible()
    },
  },
  {
    name: 'Tische',
    url: '/admin/tische',
    geladen: async (page) => {
      await expect(page.getByText('Tisch 3', { exact: true })).toBeVisible()
    },
  },
  {
    name: 'Produkte',
    url: '/admin/produkte',
    geladen: async (page) => {
      await expect(
        page
          .getByRole('button', { name: /^Variante „.+" bearbeiten$/ })
          .first(),
      ).toBeVisible()
    },
  },
  {
    name: 'Finanzamt',
    url: '/admin/finanzamt',
    geladen: async (page) => {
      await expect(
        page.getByRole('button', { name: 'Als erledigt markieren' }),
      ).toBeVisible()
    },
  },
]

test.use({ viewport: { width: 390, height: 844 } })

test.describe('Kein Admin-Bereich schneidet bei 390px Inhalt ab', () => {
  let zugangsdaten: Awaited<ReturnType<typeof resetAndSeed>>

  test.beforeAll(async ({ request }) => {
    zugangsdaten = await resetAndSeed(request)
  })

  for (const { name, url, geladen } of bereiche) {
    test(name, async ({ page }) => {
      await anmelden(page, zugangsdaten.admin)
      await page.goto(url)
      await geladen(page)
      await erwarteKeinenHorizontalenUeberlauf(page, `${name} 390px`)
    })
  }
})
