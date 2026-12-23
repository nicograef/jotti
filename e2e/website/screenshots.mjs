// App-Bilder für Website und Leitfaden, dazu das Vorschaubild für geteilte Links.
//
// Modi (Standard: beide nacheinander):
//   app  — gegen den e2e-Stack (JOTTI_ENABLE_TEST_API=1): Seed zurücksetzen und
//          jedes Motiv aufnehmen. Startseite hell und dunkel nach
//          `website/src/assets/screenshots/`, Leitfaden nur hell nach
//          `docs/leitfaden/bilder/`.
//   og   — `make website-build`, `dist/` hinter dem Static-Server aus
//          `csp-server.mjs` servieren und den Hero (hell) als 1200×630-Bild
//          aufnehmen. Ziel: `website/public/og.png`.
//
// Die App folgt der Systempräferenz (Theme-Default „system"), daher genügt
// Playwrights `emulateMedia({ colorScheme })` — kein Theme-Schalter-State.
//
// E2E_BASE_URL überschreibt den Compose-Default http://localhost:8080.
// Seed- und Login-Helfer kommen aus der e2e-Suite (`support/*.ts`); Node ≥ 24
// entfernt deren Typannotationen beim Import selbst (Make-Target
// `website-screenshots`).

import { spawnSync } from 'node:child_process'
import { mkdirSync } from 'node:fs'
import { join, relative, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { chromium, devices } from '@playwright/test'

import { anmelden } from '../support/anmelden.ts'
import { leseSollBestandCents } from '../support/kasse.ts'
import { resetAndSeed } from '../support/seed.ts'
import {
  bestellePosition,
  oeffneTisch,
  settleAlleOffenenTische,
  waehleAlleVollAus,
  waehleVariante,
  zeileMit,
} from '../support/servicekraft.ts'

const repoRoot = resolve(fileURLToPath(new URL('../..', import.meta.url)))
const BASE = process.env.E2E_BASE_URL ?? 'http://localhost:8080'
const SHOT_OUT = join(repoRoot, 'website', 'src', 'assets', 'screenshots')
const LEITFADEN_OUT = join(repoRoot, 'docs', 'leitfaden', 'bilder')
const OG_OUT = join(repoRoot, 'website', 'public', 'og.png')

const mode = process.argv[2] ?? 'all'

// Wartet auf Fonts, Animationen und Toasts und nimmt den Fokus vom aktiven
// Element und den Zeiger vom Knopf, damit nichts davon in die Aufnahme gerät.
// Endlosanimationen bleiben.
async function settle(page) {
  await page.evaluate(() => document.fonts.ready)
  await page.locator('[data-sonner-toast]').first().waitFor({ state: 'hidden' })
  await page.evaluate(() =>
    Promise.allSettled(
      document
        .getAnimations()
        .filter((a) => a.effect?.getComputedTiming().endTime !== Infinity)
        .map((a) => a.finished),
    ).then(() => undefined),
  )
  await page.evaluate(() => document.activeElement?.blur?.())
  await page.mouse.move(0, 0)
  await page.waitForTimeout(450)
}

// Rechteck um das Element, ringsum mit Rand, in Koordinaten der ganzen Seite.
/**
 * @param {import('@playwright/test').Page} page
 * @param {{ element: import('@playwright/test').Locator, rand: number }} bereich
 */
async function ausschnitt(page, { element, rand }) {
  const box = await element.boundingBox()
  const scrollY = await page.evaluate(() => window.scrollY)
  return {
    x: box.x - rand,
    y: box.y + scrollY - rand,
    width: box.width + 2 * rand,
    height: box.height + 2 * rand,
  }
}

async function capture(page, path, bereich) {
  await settle(page)
  const clip = bereich && (await ausschnitt(page, bereich))
  await page.screenshot({ path, clip, fullPage: clip !== undefined })
  console.log(`  ✓ ${relative(repoRoot, path)}`)
}

// Gleicher DOM-Zustand, nur `prefers-color-scheme` gekippt.
async function captureLightDark(page, name, bereich) {
  for (const scheme of ['light', 'dark']) {
    await page.emulateMedia({ colorScheme: scheme })
    await capture(page, join(SHOT_OUT, `${name}-${scheme}.png`), bereich)
  }
}

async function captureLeitfaden(page, name, bereich) {
  await page.emulateMedia({ colorScheme: 'light' })
  await capture(page, join(LEITFADEN_OUT, `${name}.png`), bereich)
}

// Scrollt den nächsten scrollbaren Vorfahren des Elements auf diese Höhe.
async function scrolleSpalte(element, hoehe) {
  await element.evaluate((start, top) => {
    let spalte = start.parentElement
    while (getComputedStyle(spalte).overflowY !== 'auto') {
      spalte = spalte.parentElement
    }
    spalte.scrollTop = top
  }, hoehe)
}

const handy = {
  ...devices['Pixel 7'],
  // Seitenverhältnis des Telefons im Hero (.hero-phone-screen), sonst schnitte es ab.
  viewport: { width: 405, height: 860 },
  deviceScaleFactor: 2,
}
// Querformat-Tablet (≥ 1024 px): zeigt den Direktverkauf im Split-Screen.
const tablet = {
  viewport: { width: 1194, height: 834 },
  deviceScaleFactor: 2,
}
const verwaltung = {
  viewport: { width: 1024, height: 900 },
  deviceScaleFactor: 2,
}

// Im Drehbuch hat „maria" nichts Eigenes offen; die Tischübersicht soll es zeigen.
async function nimmEigeneBestellungenAuf(page) {
  await oeffneTisch(page, 'Tisch 3')
  await bestellePosition(page, 'Bratwurst', 'Normal', 2)
  await bestellePosition(page, 'Pommes', 'Groß')
  await oeffneTisch(page, 'Tisch 5')
  await bestellePosition(page, 'Flammkuchen', 'Classic', 2)
}

async function captureTischservice(page) {
  await nimmEigeneBestellungenAuf(page)
  await page.goto('/service/tische')
  await page.getByText('Deine offenen Tische').waitFor()
  await captureLightDark(page, 'tischuebersicht')

  await page.getByRole('button', { name: 'Benutzermenü' }).click()
  await page
    .getByRole('menuitem', { name: 'Zu Direktverkauf wechseln' })
    .waitFor()
  await captureLeitfaden(page, 'modus-wechseln')
  await page.keyboard.press('Escape')

  // Lokaler Warenkorb, noch nicht abgeschickt. Die Bratwurst kommt zuletzt, damit
  // die Kategorie „Essen" offen ist.
  await oeffneTisch(page, 'Tisch 1')
  await page.getByRole('tab', { name: 'Bestellen' }).click()
  await waehleVariante(page, 'Hugo/Aperol', 'Hugo', 2)
  await waehleVariante(page, 'Pommes', 'Groß', 2)
  await waehleVariante(page, 'Bratwurst', 'Normal', 2)
  await page.evaluate(() => {
    window.scrollTo(0, 0)
  })
  await page.getByRole('button', { name: /Bestellung überprüfen/ }).waitFor()
  await captureLightDark(page, 'bestellansicht')

  await oeffneTisch(page, 'Tisch 5')
  await page.getByRole('tab', { name: 'Kassieren' }).click()
  await waehleAlleVollAus(page)
  await page.getByRole('button', { name: /Kassieren/ }).click()
  const zahlung = page.getByRole('dialog')
  await zahlung.getByRole('button', { name: /Pfand zurücknehmen/ }).click()
  await zeileMit(zahlung, 'Glas', 'Variante hinzufügen')
    .getByRole('button', { name: 'Variante hinzufügen' })
    .click()
  await zahlung.getByLabel('Erhalten').fill('50,00')
  // 50 px: So endet der Inhalt oben und unten an einer ganzen Zeile.
  await scrolleSpalte(zahlung.getByLabel('Erhalten'), 50)
  await captureLightDark(page, 'zahlung')
}

async function captureDirektverkauf(page) {
  await page.goto('/service/direktverkauf')
  await waehleVariante(page, 'Pommes', 'Groß')
  await waehleVariante(page, 'Bratwurst', 'Currywurst', 2)
  await page.getByRole('button', { name: 'Verkauf abschließen' }).waitFor()
  // 18 px: So endet die Liste unten an einer ganzen Zeile.
  await scrolleSpalte(
    page.getByRole('heading', { name: 'Bratwurst', exact: true }),
    18,
  )
  await captureLightDark(page, 'direktverkauf')
}

// Der Ausschnitt lässt Seitenleiste und Sitzungsnamen weg: Dort stünden die
// Entwicklerversion und ein Wochentag, der nicht zum Datum passt.
async function captureAuswertung(page) {
  await page.goto('/admin/kassenberichte')
  await page.getByText('Sommerfest 26 Samstag').first().click()
  await captureLightDark(page, 'auswertung', {
    element: page.getByText('Umsatz nach Steuersatz').locator('..'),
    rand: 12,
  })
}

async function captureVerwaltung(page) {
  const inhalt = page.locator('main > div')

  await page.goto('/admin/druckstationen')
  // Das Drehbuch hinterlässt fehlgeschlagene Bons; ihre Warnung gehört nicht ins Bild.
  await page.getByRole('button', { name: 'Alle verwerfen' }).click()
  await page.getByRole('alertdialog').getByRole('button').last().click()
  await page.getByText(/Aufträge verworfen/).waitFor()
  await captureLeitfaden(page, 'bondrucker', { element: inhalt, rand: 0 })

  await page.goto('/admin/tse-einrichtung')
  await page.getByLabel('API-Key').waitFor()
  await captureLeitfaden(page, 'tse-assistent', { element: inhalt, rand: 0 })

  await page.goto('/admin/benutzer')
  await page.getByRole('button', { name: 'Neuer Helfer' }).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByLabel('Name', { exact: true }).fill('Petra Neumann')
  await dialog.getByLabel('Benutzername').fill('petra')
  await dialog.getByRole('button', { name: 'Helfer anlegen' }).click()
  const code = await page.getByTestId('onetime-password').textContent()
  // Nach innen beschnitten: An den runden Ecken schiene sonst der Hintergrund durch.
  await captureLeitfaden(page, 'helfer-code', { element: dialog, rand: -8 })
  return code
}

async function capturePasswort(page, code) {
  await page.goto('/login')
  await page.getByRole('link', { name: 'Neues Passwort festlegen' }).click()
  await page.getByLabel('Einmalpasswort (6 Ziffern)').fill(code)
  await page.getByPlaceholder('Benutzername').fill('petra')
  await page.getByPlaceholder('Neues Passwort').fill('petra-passwort-42')
  await captureLeitfaden(page, 'passwort-festlegen', {
    element: page.locator('[data-slot="card"]'),
    rand: 16,
  })
}

// Zuletzt: Danach ist die Demo-Sitzung abgeschlossen. Alle Tische sind bezahlt.
async function captureKassentag(page) {
  const gezaehltCents = (await leseSollBestandCents(page)) - 250
  const zaehlung = page.getByLabel('Gezählter Ist-Bestand')
  await zaehlung.fill((gezaehltCents / 100).toFixed(2).replace('.', ','))
  await captureLeitfaden(page, 'kasse-abschliessen', {
    element: page.locator('[data-slot="card"]').filter({ has: zaehlung }),
    rand: 12,
  })
  await page
    .getByRole('button', { name: /Kasse endgültig abschließen/ })
    .click()
  await page
    .getByRole('alertdialog')
    .getByRole('button', { name: 'Kasse abschließen' })
    .click()

  await page.getByLabel('Bezeichnung').fill('Sommerfest Tag 1')
  await page.getByLabel('Anfangsbestand').fill('150,00')
  await captureLeitfaden(page, 'kasse-eroeffnen', {
    element: page.locator('main > div'),
    rand: 0,
  })
}

async function captureApp() {
  mkdirSync(SHOT_OUT, { recursive: true })
  mkdirSync(LEITFADEN_OUT, { recursive: true })
  const browser = await chromium.launch()
  const neueSeite = async (geraet, zugangsdaten) => {
    const context = await browser.newContext({
      baseURL: BASE,
      locale: 'de-DE',
      timezoneId: 'Europe/Berlin',
      ...geraet,
    })
    const page = await context.newPage()
    if (zugangsdaten) await anmelden(page, zugangsdaten)
    return page
  }
  try {
    const apiContext = await browser.newContext({ baseURL: BASE })
    const { admin, service } = await resetAndSeed(apiContext.request)

    await captureTischservice(await neueSeite(handy, service))
    await captureDirektverkauf(await neueSeite(tablet, service))

    const adminPage = await neueSeite(verwaltung, admin)
    await captureAuswertung(adminPage)
    const code = await captureVerwaltung(adminPage)
    await capturePasswort(await neueSeite(handy), code)

    // Frisches Gerät: Auf dem ersten liegt an Tisch 5 noch eine Auswahl.
    await settleAlleOffenenTische(await neueSeite(handy, service))
    await captureKassentag(adminPage)
  } finally {
    await browser.close()
  }
  console.log('App-Bilder fertig →', SHOT_OUT, LEITFADEN_OUT)
}

async function captureOg() {
  console.log('Baue Website (make website-build) …')
  const build = spawnSync('make', ['website-build'], {
    cwd: repoRoot,
    stdio: 'inherit',
  })
  if (build.status !== 0) throw new Error('make website-build fehlgeschlagen')

  const { startStaticServer } = await import('./csp-server.mjs')
  const distDir = join(repoRoot, 'website', 'dist')
  const server = await startStaticServer(distDir)
  const browser = await chromium.launch()
  try {
    const context = await browser.newContext({
      viewport: { width: 1200, height: 630 },
      deviceScaleFactor: 1,
      colorScheme: 'light',
    })
    const page = await context.newPage()
    // Reduzierte Bewegung erzwingen, damit der animierte Hero-Crossfade
    // deterministisch auf seinem festen ersten Frame steht (stabiles OG-Bild).
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await page.goto(server.url + '/', { waitUntil: 'networkidle' })
    await settle(page)
    await page.screenshot({ path: OG_OUT })
    console.log('  ✓ OG-Bild', OG_OUT)
  } finally {
    await browser.close()
    await server.close()
  }
}

if (mode === 'app' || mode === 'all') await captureApp()
if (mode === 'og' || mode === 'all') await captureOg()
