import { execFile } from 'node:child_process'
import { randomBytes } from 'node:crypto'
import path from 'node:path'
import { promisify } from 'node:util'

import type { Page } from '@playwright/test'
import { devices, expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { leseSollBestandCents } from '../support/kasse'
import {
  bestellePosition,
  kassierePosition,
  oeffneHistorienDetail,
  oeffneTisch,
  tischSaldo,
  zeileMit,
} from '../support/servicekraft'

// Der Weg eines Vereins von der leeren Installation bis zum Export. Den
// Einrichtungslink von der Status-Seite liefert der Aufrufer in
// E2E_EINRICHTUNGSLINK; benutzt wird nur sein Fragment, weil die Adresse darin die
// des Kassenrechners im eigenen Netz ist.

const starteProgramm = promisify(execFile)

// Beschriftungen, die kein Helfer aus ../support kennt.
const TEXT = {
  passwortFestlegen: 'Passwort festlegen',
  bearbeiten: 'Bearbeiten',
  vereinsname: /^Vereinsname/,
  strasse: /^Straße/,
  plz: /^PLZ/,
  ort: /^Ort/,
  speichern: 'Speichern',
  betreiberGespeichert: 'Betreiber-Stammdaten gespeichert.',
  neuesProdukt: 'Neues Produkt',
  produktAnlegen: 'Produkt anlegen',
  neuerTisch: 'Neuer Tisch',
  tischAnlegen: 'Tisch anlegen',
  neuerHelfer: 'Neuer Helfer',
  helferAnlegen: 'Helfer anlegen',
  serviceleitung: 'Serviceleitung',
  bezeichnung: 'Bezeichnung',
  anfangsbestand: 'Anfangsbestand',
  eroeffnen: 'Kassentag eröffnen',
  trotzdemEroeffnen: 'Trotzdem eröffnen',
  laufenderBetrieb: 'Laufender Betrieb',
  istBestand: 'Gezählter Ist-Bestand',
  endgueltigAbschliessen: /Kasse endgültig abschließen/,
  abschliessen: 'Kasse abschließen',
  abgeschlossen: /Kasse abgeschlossen\./,
  archivLaden: 'Archiv herunterladen (ZIP)',
} as const

const KASSENTAG = 'Prüfstand Tag 1'

// Playwright nennt in seiner Fehlermeldung den Wert, den es eintragen sollte, und
// fotografiert danach die Seite. Schritte mit Code oder Passwort schwärzen deshalb die
// Meldung und hinterlassen eine leere Seite.
async function vertraulich<T>(
  page: Page,
  geheimnisse: string[],
  ablauf: () => Promise<T>,
): Promise<T> {
  try {
    return await ablauf()
  } catch (error: unknown) {
    const pfad = new URL(page.url()).pathname
    await page.goto('about:blank')
    let meldung = error instanceof Error ? error.message : String(error)
    for (const geheimnis of geheimnisse) {
      meldung = meldung.replaceAll(geheimnis, '***')
    }
    // oxlint-disable-next-line preserve-caught-error -- the cause carries the message with the secret
    throw new Error(
      `Auf der Seite ${pfad}: ${meldung.replaceAll(/\d{6}/g, '***')}`,
    )
  }
}

function neuesPasswort(): string {
  return randomBytes(12).toString('hex')
}

async function setzePasswort(
  page: Page,
  fragment: string,
  passwort: string,
): Promise<void> {
  await page.goto(`/set-password${fragment}`)
  await page.getByPlaceholder('Neues Passwort').fill(passwort)
  await page.getByRole('button', { name: TEXT.passwortFestlegen }).click()
  await expect(page).toHaveURL(/\/(admin|service)\//)
}

test('Verein richtet jotti ein, kassiert, schließt ab und exportiert', async ({
  page,
  browser,
}, testInfo) => {
  const fragment = new URL(process.env.E2E_EINRICHTUNGSLINK ?? 'fehlt:').hash
  expect(fragment !== '', 'E2E_EINRICHTUNGSLINK fehlt').toBe(true)

  await test.step('Einrichtungslink öffnen und Passwort setzen', () => {
    const passwort = neuesPasswort()
    return vertraulich(page, [passwort], () =>
      setzePasswort(page, fragment, passwort),
    )
  })

  await test.step('Vereinsdaten eintragen', async () => {
    await page.goto('/admin/finanzamt')
    await page.getByRole('button', { name: TEXT.bearbeiten }).click()
    await page.getByLabel(TEXT.vereinsname).fill('Prüfstand e.V.')
    await page.getByLabel(TEXT.strasse).fill('Testweg 1')
    await page.getByLabel(TEXT.plz).fill('79098')
    await page.getByLabel(TEXT.ort).fill('Freiburg')
    await page.getByRole('button', { name: TEXT.speichern }).click()
    await expect(page.getByText(TEXT.betreiberGespeichert)).toBeVisible()
  })

  await test.step('Produkt und Tisch anlegen', async () => {
    await page.goto('/admin/produkte')
    await page.getByRole('button', { name: TEXT.neuesProdukt }).first().click()
    const produkt = page.getByRole('dialog')
    await produkt.getByLabel('Name', { exact: true }).fill('Bratwurst')
    await produkt.getByLabel('Preis').fill('3,50')
    await produkt.getByRole('button', { name: TEXT.produktAnlegen }).click()
    await expect(produkt).toBeHidden()

    await page.goto('/admin/tische')
    await page.getByRole('button', { name: TEXT.neuerTisch }).first().click()
    const tisch = page.getByRole('dialog')
    await tisch.getByLabel('Name').fill('Tisch 1')
    await tisch.getByRole('button', { name: TEXT.tischAnlegen }).click()
    await expect(tisch).toBeHidden()
  })

  const helfer = {
    username: 'petra',
    password: neuesPasswort(),
    startseite: /\/service\/(tische|direktverkauf)$/,
  }
  const helferCode = await test.step('Helfer anlegen', async () => {
    await page.goto('/admin/benutzer')
    await page.getByRole('button', { name: TEXT.neuerHelfer }).first().click()
    const neu = page.getByRole('dialog')
    await neu.getByLabel('Name', { exact: true }).fill('Petra Neumann')
    await neu.getByLabel('Benutzername').fill(helfer.username)
    // Nur Serviceleitung und Admin dürfen stornieren.
    await neu.getByRole('combobox').click()
    await page.getByRole('option', { name: TEXT.serviceleitung }).click()
    await neu.getByRole('button', { name: TEXT.helferAnlegen }).click()
    return vertraulich(page, [], async () => {
      const code = page.getByTestId('onetime-password')
      await expect(code).toHaveText(/^\s*\d{6}\s*$/)
      const text = ((await code.textContent()) ?? '').trim()
      await page.goto('/admin/kasse')
      return text
    })
  })

  await test.step('Kasse öffnen', async () => {
    await page.getByLabel(TEXT.bezeichnung).fill(KASSENTAG)
    await page.getByLabel(TEXT.anfangsbestand).fill('100,00')
    await page.getByRole('button', { name: TEXT.eroeffnen }).click()
    // Die Testkasse hat keine TSE.
    await page.getByRole('button', { name: TEXT.trotzdemEroeffnen }).click()
    await expect(page.getByText(TEXT.laufenderBetrieb)).toBeVisible()
  })

  // Das Handy des Helfers: eigener Browser-Kontext, also eigene Anmeldung.
  const kontext = await browser.newContext({
    ...devices['Pixel 7'],
    ignoreHTTPSErrors: true,
    locale: 'de-DE',
  })
  const handy = await kontext.newPage()

  await test.step('Helfer setzt sein Passwort und meldet sich neu an', () =>
    vertraulich(handy, [helfer.password], async () => {
      await setzePasswort(
        handy,
        `#benutzer=${helfer.username}&code=${helferCode}`,
        helfer.password,
      )
      await kontext.clearCookies()
      await handy.evaluate(() => {
        localStorage.clear()
        sessionStorage.clear()
      })
      await anmelden(handy, helfer)
    }))

  await test.step('Bestellen und geteilt kassieren', async () => {
    await oeffneTisch(handy, 'Tisch 1')
    await bestellePosition(handy, 'Bratwurst', 'Normal', 3)
    await expect(tischSaldo(handy)).toHaveText('10,50 €')
    await kassierePosition(handy, 'Bratwurst Normal')
    await expect(tischSaldo(handy)).toHaveText('7,00 €')
    await kassierePosition(handy, 'Bratwurst Normal')
    await expect(tischSaldo(handy)).toHaveText('3,50 €')
  })

  await test.step('Den Rest stornieren', async () => {
    await handy.getByRole('tab', { name: 'Historie' }).click()
    const detail = await oeffneHistorienDetail(handy, /Bestellung.*\+10,50/)
    await detail.getByRole('button', { name: /Stornieren…/ }).click()
    const drawer = handy.getByRole('dialog')
    await zeileMit(drawer, 'Bratwurst Normal', 'hinzufügen')
      .getByRole('button', { name: /hinzufügen/ })
      .click()
    await drawer
      .getByPlaceholder('Kommentar (erforderlich)')
      .fill('Falsch bestellt')
    await drawer.getByRole('button', { name: 'Stornierung erteilen' }).click()
    await expect(tischSaldo(handy)).toHaveText('0,00 €')
  })
  await kontext.close()

  await test.step('Kasse abschließen', async () => {
    // 100,00 € Wechselgeld und zwei Bratwürste zu 3,50 €.
    expect(await leseSollBestandCents(page)).toBe(10700)
    await page.getByLabel(TEXT.istBestand).fill('107,00')
    await page
      .getByRole('button', { name: TEXT.endgueltigAbschliessen })
      .click()
    await page
      .getByRole('alertdialog')
      .getByRole('button', { name: TEXT.abschliessen })
      .click()
    await expect(page.getByText(TEXT.abgeschlossen)).toBeVisible()
  })

  await test.step('DSFinV-K-Export laden und prüfen', async () => {
    await page.goto('/admin/kassenberichte')
    await page.getByRole('button', { name: new RegExp(KASSENTAG) }).click()
    const download = page.waitForEvent('download')
    await page.getByRole('button', { name: TEXT.archivLaden }).click()
    const archiv = testInfo.outputPath('dsfinvk.zip')
    await (await download).saveAs(archiv)

    const pruefung = await starteProgramm(
      'go',
      ['run', '.', 'dsfinvk-pruefen', '-ohne-tse', archiv],
      { cwd: path.resolve(import.meta.dirname, '../../backend') },
    )
    expect(pruefung.stdout.trim()).toBe('Befunde: 0')
  })
})
