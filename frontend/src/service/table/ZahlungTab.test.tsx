import { cleanup, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ComponentProps } from 'react'
import type { toast } from 'sonner'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { useVorgang } from '@/hooks/use-vorgang'
import { VerbindungsFehler } from '@/lib/Backend'
import type { Produkt } from '@/lib/produktSchemas'
import { signIn, signOut } from '@/test/auth'
import { FakeBackend } from '@/test/FakeBackend'
import {
  testProdukt,
  testUnbezahltePosition,
  testVariante,
} from '@/test/fixtures'
import { renderWithBackend, setViewportWidth } from '@/test/render'

import { ServiceDock } from '../ServiceDock'
import type { Tisch, UnbezahltePosition } from './Tisch'
import { ZahlungTab } from './ZahlungTab'

// Der Kassieren-Vorgang liegt in TablePage; dieser Harness stellt ihn
// inklusive der Deckelung auf die unbezahlte Menge bereit.
function ZahlungHarness(
  props: Omit<ComponentProps<typeof ZahlungTab>, 'vorgang' | 'pfandVorgang'>,
) {
  const unbezahlteMengen: Record<string, number> = {}
  props.positionen.forEach((position) => {
    unbezahlteMengen[position.positionId] = position.menge
  })
  const vorgang = useVorgang<string>(
    { art: 'zahlung', tischId: 1 },
    (positionId) => unbezahlteMengen[positionId] ?? 0,
  )
  return (
    <ZahlungTab
      {...props}
      vorgang={vorgang}
      pfandVorgang={useVorgang<number>({ art: 'pfand', tischId: 1 })}
    />
  )
}

vi.mock('sonner', () => ({
  toast: {
    success: vi.fn<typeof toast.success>(),
    error: vi.fn<typeof toast.error>(),
  },
}))

// Standardmäßig Handy-Layout (Dock-Button, Restbetrag im Dock-Slot); ein Test
// unten schaltet auf Desktop, um die Verdrahtung der festen Spalte zu prüfen.
// Deren container-neutrales Verhalten deckt ZahlungAbschluss.test.tsx ab.
beforeEach(() => {
  setViewportWidth(375)
  signIn({ userId: 1 })
})

afterEach(() => {
  cleanup()
  sessionStorage.clear()
  setViewportWidth(1024)
  signOut()
})

function backend(): FakeBackend {
  return new FakeBackend().respond('service/zahlung-kassieren', {})
}

const tisch: Tisch = { id: 1, name: 'Stammtisch', saldoCents: 900 }

const position = testUnbezahltePosition({ menge: 2 })

// Position einer anderen Servicekraft.
const fremdePosition: UnbezahltePosition = {
  positionId: '00000000-0000-4000-8000-000000000002',
  varianteId: 2,
  produktName: 'Pommes',
  varianteName: 'Normal',
  kategorie: 'essen',
  steuersatz: 'regel',
  einzelpreisCents: 250,
  menge: 1,
  bestellerUserId: 2,
  bestellerName: 'Kollegin',
  eigene: false,
}

const pfandProdukt: Produkt = {
  ...testProdukt,
  id: 9,
  name: 'Pfand',
  kategorie: 'sonstiges',
  steuersatz: 'regel',
  pfand: true,
  varianten: [{ ...testVariante, id: 19, name: 'Glas', preisCents: 200 }],
}

function zahlung(
  positionen: UnbezahltePosition[],
  pfandProdukte: Produkt[] = [],
) {
  return (
    <ServiceDock leiste={null}>
      <ZahlungHarness
        ueberholt={false}
        hinweis={null}
        onAbgewiesen={vi.fn<() => void>()}
        pfandProdukte={pfandProdukte}
        tisch={tisch}
        positionen={positionen}
        onErfolg={vi.fn<(nachricht: string) => void>()}
      />
    </ServiceDock>
  )
}

function renderZahlung(
  positionen: UnbezahltePosition[] = [position],
  pfandProdukte: Produkt[] = [],
  fake = backend(),
) {
  return {
    fake,
    ...renderWithBackend(zahlung(positionen, pfandProdukte), fake),
  }
}

function pluszeichen(gruppe: HTMLElement = document.body) {
  return within(gruppe).getByRole('button', { name: 'Produkt hinzufügen' })
}

function vonKollegin() {
  return screen.getByRole('region', { name: 'Von Kollegin' })
}

describe('ZahlungTab feste Spalte (ab lg)', () => {
  it('rendert die Abschluss-Spalte mit Restbetrag statt Dock und Drawer', async () => {
    setViewportWidth(1024)
    const user = userEvent.setup()
    // Kein ServiceDock: die feste Spalte trägt Aktionsbutton und Restbetrag.
    renderWithBackend(
      <ZahlungHarness
        ueberholt={false}
        hinweis={null}
        onAbgewiesen={vi.fn<() => void>()}
        pfandProdukte={[]}
        tisch={tisch}
        positionen={[position]}
        onErfolg={vi.fn<(nachricht: string) => void>()}
      />,
      backend(),
    )

    expect(screen.getByText('Bratwurst Normal')).toBeInTheDocument()
    expect(screen.getByText('Nach dieser Zahlung noch offen')).toBeVisible()
    const button = screen.getByRole('button', { name: 'Kassieren' })
    expect(button).toBeDisabled()

    await user.click(
      screen.getByRole('button', { name: /^1 Position auswählen · 7,00/ }),
    )
    expect(button).toBeEnabled()
    expect(screen.getByText('2 von 2 ausgewählt · 7,00 €')).toBeInTheDocument()
  })
})

describe('ZahlungTab „Alle auswählen"', () => {
  it('wählt am Desktop auch fremde Positionen', async () => {
    setViewportWidth(1024)
    const user = userEvent.setup()
    renderZahlung([position, fremdePosition])

    await user.click(
      screen.getByRole('button', {
        name: /^Alle 2 Positionen auswählen · 9,50/,
      }),
    )
    expect(screen.getByText('1 von 1 ausgewählt · 2,50 €')).toBeInTheDocument()
  })

  it('fehlt am Handy neben „Alles kassieren"', () => {
    renderZahlung([position, fremdePosition])

    expect(
      screen.queryByRole('button', { name: /^Alle 2 Positionen auswählen/ }),
    ).not.toBeInTheDocument()
  })
})

describe('ZahlungTab ohne Auswahl', () => {
  it('kassiert ohne Auswahl alle offenen Positionen', async () => {
    const user = userEvent.setup()
    const { fake, rerender } = renderZahlung([position, fremdePosition])

    await user.click(
      screen.getByRole('button', { name: /^Alles kassieren · 9,50/ }),
    )

    const blatt = await screen.findByRole('dialog')
    expect(
      within(blatt).getByText('Zu kassieren').nextElementSibling,
    ).toHaveTextContent('9,50 €')

    // Bucht ein anderes Handy etwas dazu, bleibt das offene Blatt bei seiner Summe.
    rerender(
      zahlung([
        { ...position, positionId: '00000000-0000-4000-8000-000000000003' },
        position,
        fremdePosition,
      ]),
    )
    expect(
      within(blatt).getByText('Zu kassieren').nextElementSibling,
    ).toHaveTextContent('9,50 €')

    await user.click(within(blatt).getByRole('button', { name: 'Kassieren' }))
    await waitFor(() => {
      expect(fake.bodies('service/zahlung-kassieren')).toEqual([
        expect.objectContaining({
          positionen: [
            { positionId: position.positionId, menge: 2 },
            { positionId: fremdePosition.positionId, menge: 1 },
          ],
        }),
      ])
    })
  })

  it('nimmt „Alles kassieren" mit „Abbrechen" samt Pfand und Bargeld zurück', async () => {
    const user = userEvent.setup()
    renderZahlung([position, fremdePosition], [pfandProdukt])
    const alles = { name: /^Alles kassieren · 9,50/ }

    await user.click(screen.getByRole('button', alles))
    let blatt = await screen.findByRole('dialog')
    await user.type(within(blatt).getByLabelText('Erhalten'), '20')
    await user.click(
      within(blatt).getByRole('button', { name: 'Pfand zurücknehmen' }),
    )
    await user.click(
      within(blatt).getByRole('button', { name: 'Variante hinzufügen' }),
    )
    await user.click(within(blatt).getByRole('button', { name: 'Abbrechen' }))

    await user.click(screen.getByRole('button', alles))
    blatt = await screen.findByRole('dialog')
    expect(within(blatt).getByLabelText('Erhalten')).toHaveValue('')
    expect(
      within(blatt).getByText('Zu kassieren').nextElementSibling,
    ).toHaveTextContent('9,50 €')
  })

  it('nimmt „Alles kassieren" auch zurück, wenn die Seite mit offenem Blatt verschwindet', async () => {
    const user = userEvent.setup()
    const { unmount } = renderZahlung()
    await user.click(screen.getByRole('button', { name: /^Alles kassieren/ }))
    await screen.findByRole('dialog')
    unmount()

    renderZahlung()
    expect(
      screen.getByRole('button', { name: /^Alles kassieren/ }),
    ).toBeEnabled()
  })

  it('behält beim Verlassen mit offenem Blatt das Pfand von vorher', async () => {
    const user = userEvent.setup()
    const { unmount } = renderZahlung([position], [pfandProdukt])
    await user.click(screen.getByRole('button', { name: 'Pfand zurück' }))
    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )
    await user.click(screen.getByRole('button', { name: 'Abbrechen' }))
    await user.click(screen.getByRole('button', { name: /^Alles kassieren/ }))
    const blatt = await screen.findByRole('dialog')
    await user.click(
      within(blatt).getByRole('button', { name: 'Variante hinzufügen' }),
    )
    unmount()

    renderZahlung([position], [pfandProdukt])
    expect(
      screen.getByRole('button', { name: /^Pfand zurück · 2,00/ }),
    ).toBeEnabled()
  })

  it('behält eine von Hand getroffene Auswahl beim Abbrechen', async () => {
    const user = userEvent.setup()
    renderZahlung()

    await user.click(pluszeichen())
    await user.click(screen.getByRole('button', { name: /Kassieren.*3,50/ }))
    await user.click(await screen.findByRole('button', { name: 'Abbrechen' }))

    expect(
      screen.getByRole('button', { name: /Kassieren.*3,50/ }),
    ).toBeEnabled()
  })

  it('zeigt mit Auswahl Anzahl und Summe statt „Alles kassieren"', async () => {
    const user = userEvent.setup()
    renderZahlung([position], [pfandProdukt])

    await user.click(pluszeichen())

    const kassieren = screen.getByRole('button', {
      name: /1.*Kassieren.*3,50/,
    })
    expect(kassieren).toBeEnabled()
    expect(
      screen
        .getByText('Nach dieser Zahlung noch offen')
        .compareDocumentPosition(kassieren),
    ).toBe(Node.DOCUMENT_POSITION_FOLLOWING)
    expect(
      screen.queryByRole('button', { name: /Alles kassieren/ }),
    ).not.toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: 'Pfand zurück' }),
    ).not.toBeInTheDocument()
  })

  it('öffnet mit „Pfand zurück" nur das Pfand und wählt nichts aus', async () => {
    const user = userEvent.setup()
    renderZahlung([position], [pfandProdukt])

    await user.click(screen.getByRole('button', { name: 'Pfand zurück' }))

    const blatt = await screen.findByRole('dialog')
    expect(
      within(blatt).getByRole('button', { name: 'Variante hinzufügen' }),
    ).toBeVisible()
    expect(within(blatt).queryByText('Zu kassieren')).not.toBeInTheDocument()
    await user.click(within(blatt).getByRole('button', { name: 'Abbrechen' }))
    expect(screen.getByText('2 unbezahlt · 7,00 €')).toBeInTheDocument()
  })

  it('zeigt am beglichenen Tisch nur die Pfandrückgabe', () => {
    renderZahlung([], [pfandProdukt])

    expect(
      screen.getByText('Alles bezahlt. Hier ist nichts offen.'),
    ).toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: /kassieren/i }),
    ).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Pfand zurück' })).toBeEnabled()
  })

  it('nennt ein stehen gelassenes Pfand im Dock, auch neben einer Auswahl', async () => {
    const user = userEvent.setup()
    renderZahlung([position], [pfandProdukt])
    await user.click(screen.getByRole('button', { name: 'Pfand zurück' }))
    const blatt = await screen.findByRole('dialog')
    await user.click(
      within(blatt).getByRole('button', { name: 'Variante hinzufügen' }),
    )
    await user.click(within(blatt).getByRole('button', { name: 'Abbrechen' }))

    const pfand = { name: /^Pfand zurück · 2,00/ }
    expect(screen.getByRole('button', pfand)).toBeEnabled()
    await user.click(pluszeichen())
    expect(screen.getByRole('button', pfand)).toBeEnabled()
  })

  it('wählt nach einer Pfandauszahlung ohne Antwort nichts dazu', async () => {
    const user = userEvent.setup()
    renderZahlung(
      [position],
      [pfandProdukt],
      new FakeBackend().respond('service/pfand-zurueckgeben', () => {
        throw new VerbindungsFehler('keine-antwort')
      }),
    )

    await user.click(screen.getByRole('button', { name: 'Pfand zurück' }))
    const blatt = await screen.findByRole('dialog')
    await user.click(
      within(blatt).getByRole('button', { name: 'Variante hinzufügen' }),
    )
    await user.click(
      within(blatt).getByRole('button', { name: 'Pfand auszahlen' }),
    )
    await within(blatt).findByRole('alert')
    await user.click(within(blatt).getByRole('button', { name: 'Abbrechen' }))

    expect(
      screen.getByRole('button', { name: /^Alles kassieren · 7,00/ }),
    ).toBeDisabled()
    await user.click(
      screen.getByRole('button', { name: /^Pfand zurück · 2,00/ }),
    )
    expect(
      within(await screen.findByRole('dialog')).getByRole('button', {
        name: 'Pfand auszahlen',
      }),
    ).toBeEnabled()
  })

  it('sendet nach „Alles kassieren" ohne Antwort beim zweiten Öffnen dasselbe', async () => {
    const user = userEvent.setup()
    const { fake } = renderZahlung(
      [position, fremdePosition],
      [pfandProdukt],
      new FakeBackend().respond('service/zahlung-kassieren', () => {
        throw new VerbindungsFehler('keine-antwort')
      }),
    )

    for (const [versuch, knopf] of [
      [1, /^Alles kassieren · 9,50/],
      [2, /Kassieren.*9,50/],
    ] as const) {
      await user.click(screen.getByRole('button', { name: knopf }))
      const blatt = await screen.findByRole('dialog')
      await user.click(within(blatt).getByRole('button', { name: 'Kassieren' }))
      await within(blatt).findByRole('alert')
      await user.click(within(blatt).getByRole('button', { name: 'Abbrechen' }))
      expect(fake.bodies('service/zahlung-kassieren')).toHaveLength(versuch)
    }

    const [erster, zweiter] = fake.bodies('service/zahlung-kassieren')
    expect(zweiter).toEqual(erster)
    expect(
      screen.queryByRole('button', { name: 'Pfand zurück' }),
    ).not.toBeInTheDocument()
  })
})

describe('ZahlungTab Positionsgruppen', () => {
  it('zeigt fremde Positionen offen mit Namen', () => {
    const vonAnna: UnbezahltePosition = {
      ...fremdePosition,
      positionId: '00000000-0000-4000-8000-000000000004',
      produktName: 'Brezel',
      bestellerUserId: 3,
      bestellerName: 'Anna',
    }
    const zweiteVonKollegin: UnbezahltePosition = {
      ...fremdePosition,
      positionId: '00000000-0000-4000-8000-000000000005',
      produktName: 'Cola',
    }
    renderZahlung([fremdePosition, vonAnna, position, zweiteVonKollegin])

    expect(
      screen
        .getAllByText(/^(Von |Bratwurst|Pommes|Brezel|Cola)/)
        .map((element) => element.textContent),
    ).toEqual([
      'Bratwurst Normal',
      'Von Kollegin',
      'Pommes Normal',
      'Cola Normal',
      'Von Anna',
      'Brezel Normal',
    ])
  })
})

describe('ZahlungTab „Meine auswählen"', () => {
  it('wählt nur eigene Positionen und lässt eine Fremd-Auswahl stehen', async () => {
    const user = userEvent.setup()
    renderZahlung([position, fremdePosition])
    await user.click(pluszeichen(vonKollegin()))

    // Genau eine eigene Position → Singular „Meine Position auswählen".
    await user.click(
      screen.getByRole('button', { name: /^Meine Position auswählen · 7,00/ }),
    )
    expect(screen.getByText('2 von 2 ausgewählt · 7,00 €')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Kassieren/ })).toHaveTextContent(
      '9,50',
    )

    await user.click(
      screen.getByRole('button', { name: 'Meine Auswahl aufheben' }),
    )
    expect(screen.getByText('2 unbezahlt · 7,00 €')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Kassieren/ })).toHaveTextContent(
      '2,50',
    )
  })

  it('entfällt, wenn alle offenen Positionen eigene sind', () => {
    renderZahlung([position])

    expect(
      screen.queryByRole('button', { name: /^Meine/ }),
    ).not.toBeInTheDocument()
  })
})

describe('ZahlungTab Restbetrag', () => {
  it('zeigt den Restbetrag nach der Zahlung und rechnet mit der Auswahl live', async () => {
    const user = userEvent.setup()
    // Saldo 9,00 €; volle eigene Auswahl 7,00 € → Rest 2,00 €.
    renderZahlung([position, fremdePosition])

    // Neben „Alles kassieren" widerspräche ein Restbetrag dem Knopf.
    expect(
      screen.queryByText('Nach dieser Zahlung noch offen'),
    ).not.toBeInTheDocument()

    await user.click(
      screen.getByRole('button', { name: /^Meine Position auswählen/ }),
    )

    expect(screen.getByText('2,00 €')).toBeInTheDocument()
  })

  it('beschriftet den Sammel-Button bei mehreren eigenen Positionen im Plural', () => {
    // Zweite eigene Position → Plural „Meine 2 Positionen".
    const zweite: UnbezahltePosition = {
      ...position,
      positionId: '00000000-0000-4000-8000-000000000003',
      produktName: 'Brezel',
      einzelpreisCents: 200,
      menge: 1,
    }
    renderZahlung([position, zweite, fremdePosition])

    expect(
      screen.getByRole('button', { name: /^Meine 2 Positionen auswählen/ }),
    ).toBeInTheDocument()
  })
})
