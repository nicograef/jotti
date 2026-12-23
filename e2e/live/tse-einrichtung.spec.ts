import { spawnSync } from 'node:child_process'
import { writeFileSync } from 'node:fs'
import { readFile } from 'node:fs/promises'
import { fileURLToPath } from 'node:url'

import type { Page } from '@playwright/test'
import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { leseSollBestandCents } from '../support/kasse'
import { resetAndSeed } from '../support/seed'
import {
  abmelden,
  bestellePosition,
  kassierePosition,
  oeffneTisch,
  settleAlleOffenenTische,
  tischSaldo,
} from '../support/servicekraft'

// Der Weg eines Admins von der geführten Einrichtung bis zum geprüften Export,
// gegen fiskaly TEST. PUK und PIN dürfen in keiner Fehlermeldung landen: Die
// Spec vergleicht sie nur als Wahrheitswert.

const PROJEKT = fileURLToPath(new URL('../..', import.meta.url))
const FISKALY_FRIST = 60_000
const EINRICHTUNG_FRIST = 5 * 60_000

const SITZUNG = 'Live-Lauf'
const TISCH = 'Tisch 12'

// Alle Beschriftungen des Assistenten.
const assistent = (page: Page) => ({
  apiKey: page.getByLabel('API-Key').first(),
  apiSecret: page.getByLabel('API-Secret').first(),
  pruefen: page.getByRole('button', { name: 'fiskaly-Konto prüfen' }),
  trotzdemNeu: page.getByRole('button', {
    name: 'Stattdessen neue TSE anlegen',
  }),
  einrichten: page.getByRole('button', { name: 'TSE einrichten' }),
  verwahrt: page.getByLabel(
    'Ich habe Admin-PUK und Admin-PIN sicher verwahrt.',
  ),
  abschliessen: page.getByRole('button', {
    name: 'Verbindung testen & abschließen',
  }),
  bestaetigt: page.getByText('Verbindung bestätigt'),
  fertig: page.getByRole('button', { name: 'Fertig' }),
})

interface Geheimnisse {
  tssId?: string
  puk?: string
  adminPin?: string
}

function ausUmgebung(name: string): string {
  const wert = process.env[name]
  if (!wert) throw new Error(`${name} fehlt, siehe scripts/test-tse-live.sh`)
  return wert
}

// Sichert PUK und PIN für den Abbau der TSS, bevor irgendetwas geprüft wird.
// Eine unvollständige Einrichtung liefert sie in `details`.
async function sichereGeheimnisse(page: Page): Promise<boolean> {
  const antwort = await page.waitForResponse(
    (response) => response.url().endsWith('/api/admin/tse-einrichten'),
    { timeout: EINRICHTUNG_FRIST },
  )
  // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- the API answers untyped JSON
  const inhalt = (await antwort.json()) as Geheimnisse & {
    details?: Geheimnisse
  }
  const { tssId, puk, adminPin } = inhalt.details ?? inhalt
  if (tssId) {
    writeFileSync(
      ausUmgebung('JOTTI_TSE_GEHEIMNISSE'),
      `tssId=${tssId}\npuk=${puk ?? ''}\nadminPin=${adminPin ?? ''}\n`,
      { mode: 0o600 },
    )
  }
  return antwort.ok() && !!tssId && !!puk && !!adminPin
}

async function richteTSEEin(page: Page): Promise<void> {
  const schritt = assistent(page)
  await page.goto('/admin/tse-einrichtung')
  await schritt.apiKey.fill(ausUmgebung('FISKALY_TEST_API_KEY'))
  await schritt.apiSecret.fill(ausUmgebung('FISKALY_TEST_API_SECRET'))
  await schritt.pruefen.click()

  // Mit einer aktiven TSS im Konto bietet der Assistent zuerst die Übernahme an.
  await expect(schritt.trotzdemNeu.or(schritt.einrichten).first()).toBeVisible({
    timeout: FISKALY_FRIST,
  })
  if (await schritt.trotzdemNeu.isVisible()) await schritt.trotzdemNeu.click()

  // Ab dem Klick legt das Backend die TSS an, auch wenn dieser Lauf vorher endet.
  // Die Marke bleibt stehen, bis TSS-ID, PUK und PIN da sind; das Skript wertet sie aus.
  writeFileSync(
    ausUmgebung('JOTTI_TSE_GEHEIMNISSE'),
    `begonnen=${String(Math.floor(Date.now() / 1000))}\n`,
    { mode: 0o600 },
  )
  const gesichert = sichereGeheimnisse(page)
  await schritt.einrichten.click()
  expect(await gesichert, 'Einrichtung liefert TSS-ID, PUK und PIN').toBe(true)

  await schritt.verwahrt.check()
  await schritt.abschliessen.click()
  await schritt.fertig.waitFor({ timeout: FISKALY_FRIST })
  // Erst die Ergebnisseite verlassen, dann prüfen: Kein Fehlerbild zeigt PUK und PIN.
  const bestaetigt = (await schritt.bestaetigt.count()) === 1
  await schritt.fertig.click()
  await expect(schritt.pruefen).toBeVisible()
  expect(bestaetigt, 'Verbindung zur TSE bestätigt').toBe(true)
}

async function schliesseKasseAb(page: Page): Promise<void> {
  const cents = await leseSollBestandCents(page)
  await page
    .getByLabel('Gezählter Ist-Bestand')
    .fill((cents / 100).toFixed(2).replace('.', ','))
  await page
    .getByRole('button', { name: /Kasse endgültig abschließen/ })
    .click()
  await page
    .getByRole('alertdialog', { name: 'Kasse abschließen?' })
    .getByRole('button', { name: 'Kasse abschließen' })
    .click()
  await expect(page.getByText(/Kasse abgeschlossen\./)).toBeVisible()
}

async function eroeffneKasse(page: Page): Promise<void> {
  await page.goto('/admin/kasse')
  await page.getByLabel('Bezeichnung').fill(SITZUNG)
  await page.getByLabel('Anfangsbestand').fill('100,00')
  await page.getByRole('button', { name: 'Kassensitzung eröffnen' }).click()
  await page
    .getByRole('alertdialog', { name: 'TSE läuft in der Test-Umgebung' })
    .getByRole('button', { name: 'Trotzdem eröffnen' })
    .click()
  await expect(page.getByText('Laufender Betrieb')).toBeVisible()
}

async function warteAufSignaturen(page: Page): Promise<void> {
  const warteschlange = page.getByText('Signatur-Warteschlange').locator('..')
  await expect(async () => {
    await page.goto('/admin/finanzamt')
    // Der Knopf erscheint erst mit den geladenen Zahlen; ohne sie stünde dort auch „Keine Vorgänge".
    await expect(
      warteschlange.getByRole('button', { name: 'Technische Details' }),
    ).toBeVisible()
    await expect(warteschlange).toContainText(
      'Keine Vorgänge in der Warteschlange.',
      { timeout: 1_000 },
    )
  }).toPass({ timeout: 90_000 })
}

async function ladeExport(page: Page): Promise<Buffer> {
  await page.goto('/admin/kassenberichte')
  await page.getByRole('button', { name: new RegExp(SITZUNG) }).click()
  const download = page.waitForEvent('download')
  await page.getByRole('button', { name: 'Archiv herunterladen (ZIP)' }).click()
  return readFile(await (await download).path())
}

function pruefeExport(archiv: Buffer): void {
  const stack = ausUmgebung('E2E_STACK_PROJECT')
  const { status, stdout, stderr } = spawnSync(
    'docker',
    // prettier-ignore
    [
      'compose', '-p', stack, '-f', 'docker-compose.e2e.yml',
      'exec', '-T', 'backend', 'jotti', 'dsfinvk-pruefen', '-signaturen', '-',
    ],
    { cwd: PROJEKT, input: archiv, encoding: 'utf8' },
  )
  expect(status, `${stdout}${stderr}`).toBe(0)
  // Bareinlage, Bestellung und Zahlung; den Tagesabschluss kann der Export nicht belegen.
  expect(stdout).toContain(
    'Signaturen: 3 gültig, 1 nicht prüfbar, 0 ohne Signatur',
  )
}

test('Geführte Einrichtung, Verkauf und Export gegen fiskaly TEST', async ({
  page,
  request,
}) => {
  const zugangsdaten = await resetAndSeed(request)

  // Der Seed lässt eine Kassensitzung offen, und die sperrt die Einrichtung.
  await anmelden(page, zugangsdaten.service)
  await settleAlleOffenenTische(page)
  await abmelden(page)
  await anmelden(page, zugangsdaten.admin)
  await schliesseKasseAb(page)

  await richteTSEEin(page)
  await eroeffneKasse(page)
  await abmelden(page)

  await anmelden(page, zugangsdaten.service)
  await oeffneTisch(page, TISCH)
  await bestellePosition(page, 'Kaffee', 'Tasse')
  await kassierePosition(page, 'Kaffee Tasse')
  await expect(tischSaldo(page)).toHaveText('0,00 €')
  await abmelden(page)

  await anmelden(page, zugangsdaten.admin)
  await warteAufSignaturen(page)
  await schliesseKasseAb(page)
  await warteAufSignaturen(page)
  pruefeExport(await ladeExport(page))
})
