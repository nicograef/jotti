import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'
import { oeffneTisch } from '../support/servicekraft'
import { erwarteBuendigeKategorieleisteImSplit } from '../support/viewport'

// Die Leiste klebte sonst 56 px (top-14) zu tief. Unter lg deckt
// tischservice-viewport-ueberlauf.mobile.spec.ts den Überlauf ab.

// Eine an xl gebundene Regel oder eine von useIsMobile abweichende lg-Grenze fällt bei
// 1024 px auf.
const LG_BREITEN = [1024, 1280] as const

test.describe('Sticky-Kategorieleiste im Split-Layout ab lg', () => {
  for (const breite of LG_BREITEN) {
    test.describe(`bei ${breite.toString()}px`, () => {
      // isMobile und Touch des Projekts bleiben wirkungslos: Die App wählt das Layout über
      // window.innerWidth. Die Höhe hält die Auswahl-Spalte scrollbar.
      test.use({ viewport: { width: breite, height: 720 } })

      test('Tisch-Bestellen: Leiste klebt bündig, kein Überlauf der Auswahl-Spalte', async ({
        page,
        request,
      }) => {
        const zugangsdaten = await resetAndSeed(request)
        await anmelden(page, zugangsdaten.serviceleitung)

        await oeffneTisch(page, 'Tisch 3')

        const essenChip = page.getByRole('button', {
          name: 'Essen',
          exact: true,
        })
        await expect(essenChip).toBeVisible()

        await erwarteBuendigeKategorieleisteImSplit(
          essenChip,
          `Tisch-Bestellen @ ${breite.toString()}px`,
        )
      })

      test('Direktverkauf: Leiste klebt bündig, kein Überlauf der Auswahl-Spalte', async ({
        page,
        request,
      }) => {
        const zugangsdaten = await resetAndSeed(request)
        await anmelden(page, zugangsdaten.serviceleitung)

        await page.goto('/service/direktverkauf')
        await expect(page.getByRole('tab', { name: 'Verkaufen' })).toBeVisible()

        const essenChip = page.getByRole('button', {
          name: 'Essen',
          exact: true,
        })
        await expect(essenChip).toBeVisible()

        await erwarteBuendigeKategorieleisteImSplit(
          essenChip,
          `Direktverkauf @ ${breite.toString()}px`,
        )
      })
    })
  }
})
