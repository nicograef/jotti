import { readFile } from 'node:fs/promises'

import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'

// Die inhaltliche Prüfung des Archivs übernimmt der DSFinV-K-Validator.

test.describe('Admin lädt den DSFinV-K-Export herunter', () => {
  test('DSFinV-K-Export einer abgeschlossenen Kassensitzung herunterladen', async ({
    page,
    request,
  }) => {
    const zugangsdaten = await resetAndSeed(request)
    await anmelden(page, zugangsdaten.admin)

    await page.goto('/admin/kassenberichte')
    await expect(
      page.getByRole('heading', { name: 'Berichte & Export' }),
    ).toBeVisible()

    // Im Seed ist Samstag abgeschlossen, Sonntag die laufende Sitzung.
    await page.getByRole('button', { name: /Sommerfest 26 Samstag/ }).click()

    const downloadPromise = page.waitForEvent('download')
    await page
      .getByRole('button', { name: 'Archiv herunterladen (ZIP)' })
      .click()
    const download = await downloadPromise

    await expect(
      page.getByText('DSFinV-K-Archiv heruntergeladen.'),
    ).toBeVisible()

    const downloadPath = await download.path()
    expect(
      downloadPath,
      'Download muss eine lokale Datei erzeugen',
    ).toBeTruthy()
    const archiv = await readFile(downloadPath)
    expect(
      archiv.subarray(0, 4).toString('hex'),
      'Download muss ein ZIP-Archiv sein (Signatur PK, 0x03, 0x04)',
    ).toBe('504b0304')
    // Dateinamen stehen unkomprimiert in den ZIP-Headern.
    expect(
      archiv.includes('index.xml'),
      'Archiv muss index.xml enthalten',
    ).toBe(true)
    expect(download.suggestedFilename()).toMatch(/\.zip$/)
  })
})
