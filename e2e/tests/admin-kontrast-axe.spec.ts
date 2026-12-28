import type { Page } from '@playwright/test'
import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { erwarteKeineAxeVerstoesse, setzeTheme } from '../support/axe'
import { resetAndSeed } from '../support/seed'

// `color-contrast` deckt WCAG 1.4.3 (Text 4,5:1) ab, nicht 1.4.11 (UI-Ränder 3:1).
// Die Ränder sichern die Token `--input` und `--border` in frontend/src/index.css.

const REGELN = ['color-contrast']

// ladeText ist der Ladeplatzhalter der Seite, siehe pruefeKontrast.
const screens: { url: string; sichtbar: RegExp; ladeText?: string }[] = [
  {
    url: '/admin/druckstationen',
    sichtbar: /Bondrucker/,
    ladeText: 'Lade Druckstationen…',
  },
  {
    url: '/admin/finanzamt',
    sichtbar: /Finanzamt/,
    ladeText: 'Lade Einrichtung…',
  },
  { url: '/admin/kasse', sichtbar: /Kassentag/, ladeText: 'Laden…' },
  // Roter „Beheben"-Button auf der roten Statuszelle.
  { url: '/admin/auswertung', sichtbar: /^Beheben$/ },
  // Deaktivierter Tisch.
  { url: '/admin/tische', sichtbar: /^aus$/ },
]

const loeschDialoge: {
  name: string
  oeffne: (page: Page) => Promise<void>
}[] = [
  {
    name: 'Produkt löschen',
    oeffne: async (page) => {
      await page.goto('/admin/produkte')
      await page.getByRole('heading', { name: 'Produkte & Preise' }).waitFor()
      const weitereAktionen = page
        .getByRole('button', { name: 'Weitere Aktionen' })
        .first()
      await weitereAktionen.waitFor()
      await weitereAktionen.click()
      await page.getByRole('menuitem', { name: /Löschen/ }).click()
    },
  },
  {
    name: 'Variante löschen',
    oeffne: async (page) => {
      await page.goto('/admin/produkte')
      await page.getByRole('heading', { name: 'Produkte & Preise' }).waitFor()
      const varianteChip = page
        .getByRole('button', { name: /^Variante „.+" bearbeiten$/ })
        .first()
      await varianteChip.waitFor()
      await varianteChip.click()
      await page.getByRole('button', { name: 'Variante löschen' }).click()
    },
  },
  {
    name: 'Tisch löschen',
    oeffne: async (page) => {
      await page.goto('/admin/tische')
      await page.getByRole('heading', { name: 'Tische' }).waitFor()
      // Ein frisch angelegter Tisch trägt keinen Saldo; ein offener sperrt das Löschen.
      const neuerTisch = page.getByRole('button', { name: 'Neuer Tisch' })
      await neuerTisch.waitFor()
      await neuerTisch.click()
      const neuerDialog = page.getByRole('dialog')
      await neuerDialog.getByLabel('Name').fill('Tisch 99')
      await neuerDialog.getByRole('button', { name: 'Tisch anlegen' }).click()
      await page.getByText('Tisch "Tisch 99" wurde angelegt.').waitFor()
      await page
        .getByRole('button', { name: /Tisch 99/ })
        .getByText('Tisch 99')
        .click()
      await page
        .getByRole('dialog')
        .getByRole('button', { name: 'Tisch löschen' })
        .click()
    },
  },
  {
    name: 'Helfer löschen',
    oeffne: async (page) => {
      await page.goto('/admin/benutzer')
      await page.getByRole('heading', { name: 'Helfer & Zugänge' }).waitFor()
      // Das eigene Konto bietet kein Löschen, deshalb jedes Menü probieren. Ohne das Warten
      // liefe count() gegen die noch leere Liste.
      const menues = page.getByRole('button', { name: 'Weitere Aktionen' })
      await menues.first().waitFor()
      const anzahl = await menues.count()
      for (let i = 0; i < anzahl; i++) {
        await menues.nth(i).click()
        const loeschen = page.getByRole('menuitem', { name: /Löschen/ })
        if (await loeschen.isVisible().catch(() => false)) {
          await loeschen.click()
          return
        }
        await page.keyboard.press('Escape')
      }
      throw new Error('Kein löschbarer Helfer gefunden')
    },
  },
]

async function pruefeKontrast(
  page: Page,
  theme: 'light' | 'dark',
  url: string,
  sichtbar: RegExp,
  ladeText: string | undefined,
): Promise<void> {
  await setzeTheme(page, theme)
  await page.goto(url)
  await page.getByText(sichtbar).first().waitFor()
  // WarnKarten und Fehlertexte hängen an Queries; der Header allein belegt sie nicht.
  if (ladeText !== undefined) {
    await page.getByText(ladeText).waitFor({ state: 'hidden' })
  }

  await erwarteKeineAxeVerstoesse(page, `${theme} ${url}`, { regeln: REGELN })
}

// Misst nur den Dialog, damit die Seite dahinter nicht mitzählt.
async function pruefeDialogKontrast(
  page: Page,
  theme: 'light' | 'dark',
  name: string,
  oeffne: (page: Page) => Promise<void>,
): Promise<void> {
  await setzeTheme(page, theme)
  await oeffne(page)
  const dialog = page.locator('[data-slot="alert-dialog-content"]')
  await expect(dialog, `${name}: Lösch-Dialog sichtbar`).toBeVisible()

  await erwarteKeineAxeVerstoesse(page, `${theme} ${name}`, {
    regeln: REGELN,
    bereich: '[data-slot="alert-dialog-content"]',
  })
}

test.describe('WCAG-AA-Kontrast auf Recovery-/Compliance-Screens', () => {
  for (const theme of ['light', 'dark'] as const) {
    test(`${theme}: Screens und Lösch-Dialoge erfüllen AA`, async ({
      page,
      request,
    }) => {
      const zugangsdaten = await resetAndSeed(request)
      await anmelden(page, zugangsdaten.admin)

      for (const { url, sichtbar, ladeText } of screens) {
        await pruefeKontrast(page, theme, url, sichtbar, ladeText)
      }

      for (const { name, oeffne } of loeschDialoge) {
        await pruefeDialogKontrast(page, theme, name, oeffne)
      }
    })
  }
})
