import type { Locator, Page } from '@playwright/test'
import { expect, test } from '@playwright/test'

import { anmelden } from '../support/anmelden'
import { resetAndSeed } from '../support/seed'
import { oeffneTisch, produktGruppe, zeileMit } from '../support/servicekraft'
import {
  erwarteVollstaendigLesbarenNamen,
  zeilenGeometrie,
} from '../support/viewport'

// Gekürzte Variantennamen sähen gleich aus, die Servicekraft griffe zur falschen. Und
// bräche der erste Tap den Namen neu um, landete der zweite auf der Nachbarzeile.

// Beide liegen unter der lg-Schwelle (1024 px), also im einspaltigen Layout.
const HANDY_LAGEN = [
  { lage: 'Hochformat', viewport: { width: 412, height: 915 } },
  { lage: 'Querformat', viewport: { width: 915, height: 412 } },
] as const

// Beide Namen enden gleich („…schorle 0,5l"): Gekürzt sähen sie gleich aus.
const PRODUKT = 'Saftschorle'
const ERSTE_VARIANTE = 'Johannisbeerschorle 0,5l'
const FOLGE_VARIANTE = 'Rhabarberschorle 0,5l'

async function erwarteLesbareVariantenOhneShift(
  page: Page,
  screen: string,
): Promise<void> {
  await page.getByRole('button', { name: 'Getränke', exact: true }).click()

  const gruppe = produktGruppe(page, PRODUKT)
  const ersteZeile = zeileMit(gruppe, ERSTE_VARIANTE, 'Variante hinzufügen')
  const folgeZeile = zeileMit(gruppe, FOLGE_VARIANTE, 'Variante hinzufügen')
  await expect(ersteZeile).toBeVisible()
  await expect(folgeZeile).toBeVisible()
  await ersteZeile.scrollIntoViewIfNeeded()

  const ersterName = ersteZeile.getByText(ERSTE_VARIANTE, { exact: true })
  const folgeName = folgeZeile.getByText(FOLGE_VARIANTE, { exact: true })

  await erwarteVollstaendigLesbarenNamen(
    ersterName,
    ERSTE_VARIANTE,
    `${screen}: erste Variante`,
  )
  await erwarteVollstaendigLesbarenNamen(
    folgeName,
    FOLGE_VARIANTE,
    `${screen}: zweite Variante`,
  )

  const vorher = await zeilenGeometrie(folgeZeile, ersterName)
  await ersteZeile.getByRole('button', { name: 'Variante hinzufügen' }).click()
  await expect(ersteZeile.getByText('1', { exact: true })).toBeVisible()
  const nachher = await zeilenGeometrie(folgeZeile, ersterName)

  expect(
    Math.abs(nachher.nameBreite - vorher.nameBreite),
    `${screen}: Namensspalte muss beim ersten Tap gleich breit bleiben (${vorher.nameBreite.toString()} → ${nachher.nameBreite.toString()} px)`,
  ).toBeLessThanOrEqual(1)
  expect(
    Math.abs(nachher.folgeZeileY - vorher.folgeZeileY),
    `${screen}: Folgezeile darf beim ersten Tap nicht verrutschen (${vorher.folgeZeileY.toString()} → ${nachher.folgeZeileY.toString()} px)`,
  ).toBeLessThanOrEqual(1)
}

for (const { lage, viewport } of HANDY_LAGEN) {
  test.describe(`Variantennamen am Handy im ${lage}`, () => {
    test.use({ viewport })

    test('Tisch-Bestellen: Namen ungekürzt, kein Versatz beim ersten Tap', async ({
      page,
      request,
    }) => {
      const zugangsdaten = await resetAndSeed(request)
      await anmelden(page, zugangsdaten.serviceleitung)

      await oeffneTisch(page, 'Tisch 3')

      await erwarteLesbareVariantenOhneShift(page, `Tisch-Bestellen @ ${lage}`)
    })

    test('Direktverkauf: Namen ungekürzt, kein Versatz beim ersten Tap', async ({
      page,
      request,
    }) => {
      const zugangsdaten = await resetAndSeed(request)
      await anmelden(page, zugangsdaten.serviceleitung)

      await page.goto('/service/direktverkauf')
      await expect(page.getByRole('tab', { name: 'Verkaufen' })).toBeVisible()

      await erwarteLesbareVariantenOhneShift(page, `Direktverkauf @ ${lage}`)
    })
  })
}

async function tippeGehalten(page: Page, ziel: Locator): Promise<void> {
  await ziel.scrollIntoViewIfNeeded()
  const box = await ziel.boundingBox()
  if (box === null) throw new Error('Ziel nicht im Bild')
  // Gedrückt halten: Zöge der Knopf seine Fläche dabei zusammen, bliebe der Klick aus.
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2)
  await page.mouse.down()
  await page.evaluate(
    () =>
      new Promise((resolve) => {
        setTimeout(resolve, 150)
      }),
  )
  await page.mouse.up()
}

test('Tipp auf den Namen legt ein Stück in den Korb, Minus nimmt eines heraus', async ({
  page,
  request,
}) => {
  const zugangsdaten = await resetAndSeed(request)
  await anmelden(page, zugangsdaten.service)
  await oeffneTisch(page, 'Tisch 3')
  const zeile = zeileMit(
    produktGruppe(page, 'Bratwurst'),
    'Normal',
    'Variante hinzufügen',
  )

  await tippeGehalten(page, zeile.getByText('Normal', { exact: true }))
  await expect(zeile.getByText('1', { exact: true })).toBeVisible()
  await tippeGehalten(page, zeile.getByText('3,50 €'))
  await expect(zeile.getByText('2', { exact: true })).toBeVisible()
  await tippeGehalten(
    page,
    zeile.getByRole('button', { name: 'Variante entfernen' }),
  )
  await expect(zeile.getByText('1', { exact: true })).toBeVisible()

  // Der erste Tipp blendet Minus aus, der zweite trifft dieselbe Stelle.
  await zeile
    .getByRole('button', { name: 'Variante entfernen' })
    .dblclick({ delay: 60 })
  await expect(
    zeile.getByRole('button', { name: 'Variante entfernen' }),
  ).toHaveCount(0)
  await expect(
    page.getByRole('button', { name: /Bestellung überprüfen/ }),
  ).toBeDisabled()
})
