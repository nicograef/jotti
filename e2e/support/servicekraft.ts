import type { Locator, Page } from '@playwright/test'
import { expect } from '@playwright/test'

// Innerste Zeile mit dem Text und einem Button dieses Namens. Der „has"-Filter geht von
// der Seite aus: vom selben scope verkettet, matcht Playwright ihn nicht zuverlässig.
export function zeileMit(
  scope: Page | Locator,
  text: string,
  buttonName: string | RegExp,
): Locator {
  const page = 'page' in scope ? scope.page() : scope
  return scope
    .locator('div')
    .filter({ hasText: text })
    .filter({ has: page.getByRole('button', { name: buttonName }) })
    .last()
}

// Der Text muss die Zeile eindeutig treffen, etwa über den Betrag.
export async function oeffneHistorienDetail(
  page: Page,
  text: string | RegExp,
): Promise<Locator> {
  await page.getByRole('button', { name: text }).click()
  const drawer = page.getByRole('dialog')
  await expect(drawer).toBeVisible()
  return drawer
}

export async function oeffneTisch(page: Page, tisch: string): Promise<void> {
  await page.goto('/service/tische')
  await tippeTisch(page, tisch)
  await expect(page.getByRole('tab', { name: 'Bestellen' })).toBeVisible()
}

// Der Kachelname endet nach dem Tischnamen oder geht mit „, 10,00 € offen" weiter.
export async function tippeTisch(page: Page, tisch: string): Promise<void> {
  await page.getByRole('button', { name: new RegExp(`^${tisch}(,|$)`) }).click()
}

// Nur die aktive Kategorie steht im DOM. Die Chips fehlen, wenn nur eine Kategorie
// belegt ist; daher ist jeder Wechsel tolerant.
const KATEGORIE_CHIPS = ['Essen', 'Getränke', 'Sonstiges']

// Variantennamen wie „Normal" kommen in mehreren Produkten vor; erst die Gruppe macht
// eine Zeile eindeutig.
export function produktGruppe(page: Page, produkt: string): Locator {
  return page
    .locator('div')
    .filter({ has: page.getByRole('heading', { name: produkt, exact: true }) })
    .filter({ has: page.getByRole('button', { name: 'Variante hinzufügen' }) })
    .last()
}

export async function waehleVariante(
  page: Page,
  produkt: string,
  variante: string,
  menge = 1,
): Promise<void> {
  const variantenZeile = zeileMit(
    produktGruppe(page, produkt),
    variante,
    'Variante hinzufügen',
  )
  // Die nicht wartenden isVisible-Prüfungen unten liefen vor dem Laden ins Leere.
  await expect(
    page.getByRole('button', { name: 'Variante hinzufügen' }).first(),
  ).toBeVisible()
  if (!(await variantenZeile.isVisible())) {
    for (const label of KATEGORIE_CHIPS) {
      const chip = page.getByRole('button', { name: label, exact: true })
      if (await chip.isVisible()) {
        await chip.click()
        if (await variantenZeile.isVisible()) break
      }
    }
  }
  await expect(variantenZeile).toBeVisible()

  for (let i = 0; i < menge; i++) {
    await variantenZeile
      .getByRole('button', { name: 'Variante hinzufügen' })
      .click()
  }
}

export async function bestellePosition(
  page: Page,
  produkt: string,
  variante: string,
  menge = 1,
): Promise<void> {
  await page.getByRole('tab', { name: 'Bestellen' }).click()

  await waehleVariante(page, produkt, variante, menge)

  await page.getByRole('button', { name: /Bestellung überprüfen/ }).click()
  await bestaetigeBestellung(page)
}

async function bestaetigeBestellung(page: Page): Promise<void> {
  await page
    .getByRole('dialog')
    .getByRole('button', { name: 'Bestellung aufnehmen' })
    .click()
  // Sonner hält bei mehreren Bestellungen kurzzeitig zwei gleiche Toasts im DOM.
  await expect(
    page.getByText('Bestellung wurde aufgenommen.').first(),
  ).toBeVisible()
}

// Summe 52,00 €. Die langen Namen liefern den Text für Footer- und
// Überlauf-Regressionen.
export const LANGE_BESTELLUNG_POSITIONEN: [
  produkt: string,
  variante: string,
][] = [
  ['Bratwurst', 'Normal'],
  ['Bratwurst', 'XXL'],
  ['Bratwurst', 'Currywurst'],
  ['Pommes', 'Klein'],
  ['Pommes', 'Groß'],
  ['Flammkuchen', 'Classic'],
  ['Flammkuchen', 'Speck & Zwiebel'],
  ['Flammkuchen', 'Mediterran'],
  ['Tagesgericht', 'Fr: Schnitzel mit Pommes'],
]

export async function nimmLangeBestellungAuf(page: Page): Promise<void> {
  await page.getByRole('tab', { name: 'Bestellen' }).click()
  for (const [produkt, variante] of LANGE_BESTELLUNG_POSITIONEN) {
    await waehleVariante(page, produkt, variante)
  }

  await page.getByRole('button', { name: /Bestellung überprüfen/ }).click()
  await expect(
    page.getByRole('dialog').getByText('Flammkuchen Mediterran'),
  ).toBeVisible()
  await bestaetigeBestellung(page)
}

export async function kassierePosition(
  page: Page,
  positionName: string,
): Promise<void> {
  await page.getByRole('tab', { name: 'Kassieren' }).click()
  const position = zeileMit(page, positionName, 'Produkt hinzufügen')
  await expect(position).toBeVisible()
  await position.getByRole('button', { name: 'Produkt hinzufügen' }).click()
  await bestaetigeZahlung(page)
}

async function bestaetigeZahlung(page: Page): Promise<void> {
  await page.getByRole('button', { name: /Kassieren/ }).click()
  await bucheImBlatt(page)
}

async function bucheImBlatt(page: Page): Promise<void> {
  await page
    .getByRole('dialog')
    .getByRole('button', { name: 'Kassieren' })
    .click()
  await expect(page.getByText('Zahlung erfolgreich.').first()).toBeVisible()
}

async function offeneTischNamen(page: Page): Promise<string[]> {
  await page.goto('/service/tische')
  const kacheln = page.getByRole('main').getByRole('button')
  // Ohne dieses Warten liefert evaluateAll() [] und kein Tisch würde abgerechnet.
  await expect(kacheln.first()).toBeVisible()
  const labels = await kacheln.evaluateAll((elemente) =>
    elemente.map((element) => element.getAttribute('aria-label') ?? ''),
  )
  return labels.flatMap((label) => {
    const treffer = /^(.+), -?[\d.]+,\d{2}\s*€ offen/.exec(label)
    return treffer?.[1] === undefined ? [] : [treffer[1]]
  })
}

// Der Button-Filter grenzt die Zeilen von der umschließenden ItemGroup ab.
function vollePositionsZeilen(page: Page): Locator {
  return page.locator('[data-slot="item"]').filter({
    has: page.getByRole('button', { name: 'Produkt hinzufügen' }),
  })
}

async function leseAuswahlZaehler(
  zeile: Locator,
): Promise<{ text: string; treffer: RegExpExecArray | null }> {
  const text = (await zeile.textContent()) ?? ''
  const treffer = /(\d+) von (\d+) ausgewählt/.exec(text)
  return { text, treffer }
}

// Auch fremde Zeilen. Die Obergrenze verhindert eine Endlosschleife, die Nachbedingung
// ein stilles Durchgehen erfolgloser Klicks.
export async function waehleAlleVollAus(page: Page): Promise<void> {
  const zeilen = vollePositionsZeilen(page)
  const anzahlZeilen = await zeilen.count()
  for (let i = 0; i < anzahlZeilen; i++) {
    const zeile = zeilen.nth(i)
    for (let klick = 0; klick < 50; klick++) {
      const { treffer } = await leseAuswahlZaehler(zeile)
      if (treffer && treffer[1] === treffer[2]) break
      await zeile.getByRole('button', { name: 'Produkt hinzufügen' }).click()
    }

    const { text, treffer } = await leseAuswahlZaehler(zeile)
    expect(
      treffer,
      `Zeile ${String(i)}: kein „N von N ausgewählt"-Text gefunden (Text: „${text}")`,
    ).not.toBeNull()
    expect(
      treffer?.[1],
      `Zeile ${String(i)}: nach 50 Klicks nicht voll ausgewählt (Text: „${text}")`,
    ).toBe(treffer?.[2])
  }
}

export function tischSaldo(page: Page): Locator {
  return page.locator('[data-slot="tisch-saldo"]')
}

// Der Kassenabschluss verlangt ausgeglichene Tische. „Alles kassieren" nimmt auch die
// Positionen anderer Helfer mit.
export async function settleAlleOffenenTische(page: Page): Promise<void> {
  const namen = await offeneTischNamen(page)
  for (const tisch of namen) {
    await oeffneTisch(page, tisch)
    await page.getByRole('tab', { name: 'Kassieren' }).click()
    await page.getByRole('button', { name: /^Alles kassieren/ }).click()
    await bucheImBlatt(page)
  }
}

export async function abmelden(page: Page): Promise<void> {
  await page.getByRole('button', { name: 'Benutzermenü' }).click()
  await page.getByRole('menuitem', { name: 'Abmelden' }).click()
  await expect(page).toHaveURL(/\/login$/)
}
