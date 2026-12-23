import { AxeBuilder } from '@axe-core/playwright'
import type { Page } from '@playwright/test'
import { expect } from '@playwright/test'

// Setzt das Farbschema im localStorage-Schlüssel des ThemeProviders
// (frontend/src/components/theme-provider.tsx). Es gilt ab der nächsten
// Navigation, weil erst der Neustart der App den Wert liest.
export async function setzeTheme(
  page: Page,
  theme: 'light' | 'dark',
): Promise<void> {
  await page.evaluate((t) => {
    localStorage.setItem('vite-ui-theme', t)
  }, theme)
}

// Lässt axe genau die genannten Regeln laufen, etwa ['color-contrast'].
// bereich: CSS-Selektor, der die Prüfung auf einen Ausschnitt begrenzt.
export async function erwarteKeineAxeVerstoesse(
  page: Page,
  screen: string,
  { regeln, bereich }: { regeln: string[]; bereich?: string },
): Promise<void> {
  // Ein laufender Übergang, etwa beim Wechsel ins dunkle Design, zeigt
  // Zwischenfarben. Endlose Animationen wie der Spinner zählen nicht, und eine
  // angehaltene würde nie fertig.
  await page.evaluate(async () => {
    const endlich = document
      .getAnimations()
      .filter(
        (a) =>
          a.playState === 'running' &&
          a.effect?.getComputedTiming().endTime !== Infinity,
      )
    await Promise.allSettled(endlich.map((a) => a.finished))
  })

  const builder = new AxeBuilder({ page }).withRules(regeln)
  if (bereich !== undefined) builder.include(bereich)
  const ergebnis = await builder.analyze()

  const befunde = ergebnis.violations.flatMap((v) =>
    v.nodes.map(
      (n) => `${v.id}: ${n.target.join(' ')} :: ${n.failureSummary ?? ''}`,
    ),
  )
  expect(befunde, `${screen}: axe-Verstöße\n${befunde.join('\n')}`).toEqual([])
}
