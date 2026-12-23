import type { Locator, Page } from '@playwright/test'
import { expect } from '@playwright/test'

// Misst scrollWidth des Scroll-Wurzelelements gegen innerWidth. scrollWidth
// kommt roh (kein "?? 0"): fehlt document.scrollingElement, ginge eine
// stillschweigende 0 als "kein Überlauf" durch — die Vorbedingung
// toBeGreaterThan(0) deckt das auf.
export async function erwarteKeinenHorizontalenUeberlauf(
  page: Page,
  screen: string,
): Promise<void> {
  const { scrollWidth, innerWidth } = await page.evaluate(() => ({
    scrollWidth: document.scrollingElement?.scrollWidth,
    innerWidth: window.innerWidth,
  }))
  expect(
    scrollWidth,
    `${screen}: Vorbedingung — document.scrollingElement muss existieren und eine scrollWidth tragen, sonst ist die Überlauf-Prüfung nicht aussagekräftig`,
  ).toBeGreaterThan(0)
  expect(
    scrollWidth,
    `${screen}: scrollWidth ${String(scrollWidth)} darf innerWidth ${innerWidth.toString()} nicht überschreiten`,
  ).toBeLessThanOrEqual(innerWidth)

  await erwarteKeinenAbgeschnittenenBehaelter(page, screen)
}

// Kein Behälter im Hauptbereich darf breiter werden als sein Platz: overflow-hidden
// schneidet den Inhalt sonst ab, ohne dass die Seite selbst überläuft.
// Nicht sichtbar für die Prüfung: links oder senkrecht Abgeschnittenes und alles,
// was direkt in einem Behälter mit overflow-y: auto übersteht.
async function erwarteKeinenAbgeschnittenenBehaelter(
  page: Page,
  screen: string,
): Promise<void> {
  const messung = await page.evaluate(() => {
    const elemente = [...document.querySelectorAll<HTMLElement>('main, main *')]
    // oxlint-disable-next-line unicorn/consistent-function-scoping -- evaluate() serialises this callback into the page, so it cannot reach module scope
    const traegtPseudoText = (el: HTMLElement) =>
      [el, ...el.querySelectorAll('*')].some((knoten) =>
        ['::before', '::after'].some(
          (pseudo) =>
            !['none', 'normal', '""'].includes(
              getComputedStyle(knoten, pseudo).content,
            ),
        ),
      )
    // scrollWidth zählt auch unsichtbare Tippflächen (::after) mit. Der Range
    // misst nur, was wirklich im Behälter steht, aber keinen Pseudo-Text.
    // oxlint-disable-next-line unicorn/consistent-function-scoping -- evaluate() serialises this callback into the page, so it cannot reach module scope
    const inhaltRagtHinaus = (el: HTMLElement) => {
      const inhalt = document.createRange()
      inhalt.selectNodeContents(el)
      const innenkante =
        el.getBoundingClientRect().left + el.clientLeft + el.clientWidth
      return inhalt.getBoundingClientRect().right > innenkante
    }
    const zuBreit = elemente.filter((el) => {
      // Inline-Elemente und SVG-Teile haben keine eigene Breite (clientWidth 0).
      if (el.clientWidth === 0 || el.scrollWidth <= el.clientWidth) return false
      if (!inhaltRagtHinaus(el) && !traegtPseudoText(el)) return false
      // Schmuck wie der Farbschein im Seitenkopf trägt keinen Inhalt.
      if (
        el.ariaHidden === 'true' &&
        el.textContent === '' &&
        el.querySelector('svg, img') === null &&
        !traegtPseudoText(el)
      )
        return false
      const { overflowX, textOverflow } = getComputedStyle(el)
      return !(
        overflowX === 'auto' ||
        overflowX === 'scroll' ||
        textOverflow === 'ellipsis' ||
        el.classList.contains('sr-only')
      )
    })
    return {
      geprueft: elemente.length,
      befunde: zuBreit.map(
        (el) =>
          `<${el.tagName.toLowerCase()} class="${el.getAttribute('class') ?? ''}"> ${el.scrollWidth.toString()} > ${el.clientWidth.toString()}: ${el.textContent.trim().slice(0, 60)}`,
      ),
    }
  })
  expect(
    messung.geprueft,
    `${screen}: Vorbedingung — die Seite muss einen Hauptbereich <main> tragen`,
  ).toBeGreaterThan(0)
  expect(
    messung.befunde,
    `${screen}: Behälter schneiden Inhalt ab\n${messung.befunde.join('\n')}`,
  ).toEqual([])
}

// Prüft an der scrollenden Auswahl-Spalte (ab lg) zwei Symptome: kein
// horizontaler Überlauf (scrollWidth ≤ clientWidth) und bündiges Kleben der
// Kategorieleiste (Offset ≈ 0, nicht ≈ 56). Gemessen wird die Spalte, nicht
// document.scrollingElement: sie ist overflow-y-auto, ⇒ overflow-x rechnet zu
// auto, eine zu breite Leiste träte also als Scrollbalken der Spalte auf.
// Startpunkt ist ein Kategorie-Chip statt eines Test-Hooks.
export async function erwarteBuendigeKategorieleisteImSplit(
  kategorieChip: Locator,
  screen: string,
): Promise<void> {
  const messung = await kategorieChip.evaluate((start) => {
    // oxlint-disable-next-line unicorn/consistent-function-scoping -- evaluate() serialises this callback into the page, so it cannot reach module scope
    const istScrollbar = (el: HTMLElement) => {
      const overflowY = getComputedStyle(el).overflowY
      return overflowY === 'auto' || overflowY === 'scroll'
    }
    let leiste: HTMLElement | null = start.parentElement
    while (leiste && getComputedStyle(leiste).position !== 'sticky') {
      leiste = leiste.parentElement
    }
    if (!leiste) return null
    let spalte: HTMLElement | null = leiste.parentElement
    while (spalte && !istScrollbar(spalte)) {
      spalte = spalte.parentElement
    }
    if (!spalte) return null

    const scrollWidth = spalte.scrollWidth
    const clientWidth = spalte.clientWidth
    // Ans Ende scrollen: bei scrollTop 0 läge die Leiste ohnehin bündig.
    spalte.scrollTop = spalte.scrollHeight
    const scrollTop = spalte.scrollTop
    const klebeOffset =
      leiste.getBoundingClientRect().top - spalte.getBoundingClientRect().top
    return { scrollWidth, clientWidth, scrollTop, klebeOffset }
  })

  if (messung === null) {
    throw new Error(
      `${screen}: klebende Kategorieleiste oder scrollende Auswahl-Spalte nicht gefunden`,
    )
  }

  // Soft, damit sich die beiden Symptome im Fehlerfall nicht maskieren.
  expect
    .soft(
      messung.scrollWidth,
      `${screen}: scrollWidth ${messung.scrollWidth.toString()} der Auswahl-Spalte darf clientWidth ${messung.clientWidth.toString()} nicht überschreiten`,
    )
    .toBeLessThanOrEqual(messung.clientWidth)

  // Hart: ohne vertikalen Scroll wäre die Klebe-Prüfung bedeutungslos.
  expect(
    messung.scrollTop,
    `${screen}: Vorbedingung — die Auswahl-Spalte muss vertikal scrollen (scrollTop > 0), sonst ist die Klebe-Prüfung nicht aussagekräftig`,
  ).toBeGreaterThan(0)

  expect
    .soft(
      Math.abs(messung.klebeOffset),
      `${screen}: Kategorieleiste muss bündig oben an der Spalte kleben (Offset ${messung.klebeOffset.toString()} px ≈ 0, nicht ≈ 56)`,
    )
    .toBeLessThanOrEqual(2)
}

// Ungekürzt heißt scrollWidth ≤ clientWidth des Namensknotens: eine CSS-Kürzung
// (overflow hidden + nowrap) ließe scrollWidth wachsen, während textContent den
// vollen Namen trägt — der Text allein beweist die Lesbarkeit nicht.
export async function erwarteVollstaendigLesbarenNamen(
  nameKnoten: Locator,
  erwarteterName: string,
  screen: string,
): Promise<void> {
  const messung = await nameKnoten.evaluate((el) => ({
    scrollWidth: el.scrollWidth,
    clientWidth: el.clientWidth,
    text: el.textContent.trim(),
  }))

  expect(messung.text, `${screen}: gemessener Knoten trägt den Namen`).toBe(
    erwarteterName,
  )
  expect(
    messung.scrollWidth,
    `${screen}: „${erwarteterName}" wird gekürzt — scrollWidth ${messung.scrollWidth.toString()} überschreitet clientWidth ${messung.clientWidth.toString()}`,
  ).toBeLessThanOrEqual(messung.clientWidth)
}

// Die beiden Größen, die der erste Tap auf eine Variantenzeile nicht verändern
// darf: Oberkante der Folgezeile und Breite des Namensknotens. Dokumentbezogen
// (scrollY eingerechnet), damit Scrollen zwischen zwei Messungen nicht
// verfälscht.
export async function zeilenGeometrie(
  folgeZeile: Locator,
  nameKnoten: Locator,
): Promise<{ folgeZeileY: number; nameBreite: number }> {
  const folgeZeileY = await folgeZeile.evaluate(
    (el) => el.getBoundingClientRect().top + window.scrollY,
  )
  const nameBreite = await nameKnoten.evaluate(
    (el) => el.getBoundingClientRect().width,
  )
  return { folgeZeileY, nameBreite }
}

const TOUCH_MINDESTMASS_PX = 44

// Misst jedes sichtbare Bedienelement, auch gesperrte. Hinter einem offenen Blatt
// zählt nichts: Radix setzt dort aria-hidden. Laufende Animationen skalieren die
// Maße, deshalb wartet die Messung sie ab.
export async function erwarteTouchGroessen(
  page: Page,
  screen: string,
): Promise<void> {
  const { gemessen, zuKlein } = await page.evaluate(async (mindestmass) => {
    await Promise.allSettled(
      document.getAnimations().map((animation) => animation.finished),
    )
    const elemente = [
      ...document.querySelectorAll<HTMLElement>(
        'button, a[href], input, select, textarea, [role="tab"], [role="menuitem"]',
      ),
    ].filter(
      (element) =>
        element.checkVisibility({ visibilityProperty: true }) &&
        element.closest('[aria-hidden="true"], [inert]') === null,
    )
    return {
      gemessen: elemente.length,
      zuKlein: elemente.flatMap((element) => {
        const { width, height } = element.getBoundingClientRect()
        // Ein Zehntel Toleranz für Subpixel.
        if (Math.min(width, height) >= mindestmass - 0.1) return []
        const name =
          element.getAttribute('aria-label') ??
          (element.textContent.trim() || element.getAttribute('placeholder'))
        return [
          `${element.tagName.toLowerCase()} „${name ?? element.id}": ${width.toFixed(1)} × ${height.toFixed(1)} px`,
        ]
      }),
    }
  }, TOUCH_MINDESTMASS_PX)
  expect(gemessen, `${screen}: kein Bedienelement gefunden`).toBeGreaterThan(0)
  expect
    .soft(zuKlein, `${screen}: unter ${TOUCH_MINDESTMASS_PX.toString()} px`)
    .toEqual([])
}
