import { cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ComponentProps } from 'react'
import type { toast } from 'sonner'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { useVorgang } from '@/hooks/use-vorgang'
import { VerbindungsFehler } from '@/lib/Backend'
import type { Produkt } from '@/lib/produktSchemas'
import { at, erste } from '@/test/at'
import { FakeBackend } from '@/test/FakeBackend'
import { testProdukt } from '@/test/fixtures'
import { anyUuid } from '@/test/matchers'
import { renderWithBackend } from '@/test/render'

import type { BelegPosition } from '../BelegListe'
import type { BestellungAufnehmen } from './Bestellung'
import { BestellungAbschluss } from './BestellungAbschluss'
import { BestellungTab } from './BestellungTab'
import type { Tisch } from './Tisch'

vi.mock('sonner', () => ({
  toast: {
    success: vi.fn<typeof toast.success>(),
    error: vi.fn<typeof toast.error>(),
  },
}))

afterEach(() => {
  cleanup()
})

// Der Vorgang liegt auf der Seite; der Harness übernimmt ihre Rolle.
function BestellungAbschlussHarness(
  props: Omit<ComponentProps<typeof BestellungAbschluss>, 'vorgang'>,
) {
  return (
    <BestellungAbschluss
      {...props}
      vorgang={useVorgang<number>({ art: 'bestellung', tischId: 1 })}
    />
  )
}

const tisch: Tisch = { id: 1, name: 'Stammtisch', saldoCents: 0 }
const belegPositionen: BelegPosition[] = [
  { id: '1', name: 'Bratwurst Normal', einzelpreisCents: 350, menge: 2 },
]
const positionen = [{ produktId: 1, varianteId: 1, menge: 2 }]

// Die feste Spalte (variant="spalte") ist container-neutral testbar: kein
// Drawer, kein Dock.
function renderSpalte(
  fake = new FakeBackend().respond('service/bestellung-aufnehmen', {}),
) {
  const bestellungAufgenommen = vi.fn<() => void>()
  renderWithBackend(
    <BestellungAbschlussHarness
      variant="spalte"
      tisch={tisch}
      belegPositionen={belegPositionen}
      positionen={positionen}
      gesamtCents={700}
      bestellungAufgenommen={bestellungAufgenommen}
    />,
    fake,
  )
  return { fake, bestellungAufgenommen }
}

const aufnehmen = () =>
  screen.getByRole('button', { name: 'Bestellung aufnehmen' })

describe('BestellungAbschluss (Spalte)', () => {
  it('zeigt im Leerzustand einen Hinweis und deaktiviert den Aktionsbutton', () => {
    renderWithBackend(
      <BestellungAbschlussHarness
        variant="spalte"
        tisch={tisch}
        belegPositionen={[]}
        positionen={[]}
        gesamtCents={0}
        bestellungAufgenommen={vi.fn<() => void>()}
      />,
      new FakeBackend(),
    )

    expect(screen.getByText(/Produkte auswählen/)).toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: 'Bestellung aufnehmen' }),
    ).toBeDisabled()
  })

  it('zeigt Beleg, Tischname und Gesamtsumme und nimmt mit genau einem Backend-Call auf', async () => {
    const user = userEvent.setup()
    const { fake, bestellungAufgenommen } = renderSpalte()

    expect(screen.getByRole('heading', { name: 'Stammtisch' })).toBeVisible()
    expect(screen.getByText(/Bratwurst/)).toBeInTheDocument()
    // Gesamt-Zeile im Footer zeigt die Summe (der Beleg zeigt dieselbe Zahl
    // zusätzlich in der Positionszeile).
    expect(screen.getByText('Gesamt').nextElementSibling).toHaveTextContent(
      '7,00',
    )

    await user.click(
      screen.getByRole('button', { name: 'Bestellung aufnehmen' }),
    )

    await waitFor(() => {
      expect(bestellungAufgenommen).toHaveBeenCalledTimes(1)
    })
    expect(fake.bodies('service/bestellung-aufnehmen')).toEqual([
      {
        bestellungId: anyUuid(),
        tischId: 1,
        positionen,
        kommentar: '',
      },
    ])
  })

  // Eine verlorene Antwort darf nicht doppelt bestellen: auch mit geändertem
  // Kommentar wiederholt der Retry dieselbe Bestellung.
  it('behält den bestellungId, wenn sich der Kommentar nach einem Fehlversuch ändert', async () => {
    const user = userEvent.setup()
    const { fake } = renderSpalte(
      new FakeBackend().respond(
        'service/bestellung-aufnehmen',
        vi
          .fn()
          .mockRejectedValueOnce(new VerbindungsFehler('keine-antwort'))
          .mockReturnValue({}),
      ),
    )
    const bestellungen = () =>
      // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- FakeBackend records request bodies untyped
      fake.bodies('service/bestellung-aufnehmen') as BestellungAufnehmen[]

    await user.click(aufnehmen())
    await waitFor(() => {
      expect(bestellungen()).toHaveLength(1)
    })
    const ersterKey = at(bestellungen(), 0).bestellungId

    await user.type(screen.getByPlaceholderText(/Kommentar/), 'Ohne Zwiebeln')
    await user.click(aufnehmen())
    await waitFor(() => {
      expect(bestellungen()).toHaveLength(2)
    })
    expect(at(bestellungen(), 1).bestellungId).toBe(ersterKey)
    expect(at(bestellungen(), 1).kommentar).toBe('Ohne Zwiebeln')
  })
})

// Dieselbe Kategorie wie testProdukt: die Produktliste zeigt eine Kategorie zur Zeit.
const pommes: Produkt = {
  ...testProdukt,
  id: 2,
  name: 'Pommes',
  varianten: [
    {
      id: 2,
      name: 'Groß',
      preisCents: 400,
      status: 'active',
      pfandVarianteId: null,
    },
  ],
}

// Die Positionskommentare laufen vom Abschluss über den Vorgang zurück in die
// Positionen, die der Tab baut; der Harness nimmt deshalb den ganzen Tab.
function TabHarness({
  produkte = [testProdukt, pommes],
}: {
  produkte?: Produkt[]
}) {
  return (
    <BestellungTab
      tisch={tisch}
      produkte={produkte}
      produkteLoading={false}
      vorgang={useVorgang<number>({ art: 'bestellung', tischId: 1 })}
      onErfolg={vi.fn<(nachricht: string) => void>()}
    />
  )
}

async function waehleBratwurstUndPommes(
  user: ReturnType<typeof userEvent.setup>,
) {
  const [bratwurst, pommesHinzufuegen] = erste(
    screen.getAllByRole('button', {
      name: 'Variante hinzufügen',
    }),
    2,
  )
  await user.click(bratwurst)
  await user.click(pommesHinzufuegen)
}

describe('BestellungAbschluss (Positionskommentar)', () => {
  it('sendet den Positionskommentar nur an seiner Position', async () => {
    const user = userEvent.setup()
    const fake = new FakeBackend().respond('service/bestellung-aufnehmen', {})
    renderWithBackend(<TabHarness />, fake)

    await waehleBratwurstUndPommes(user)
    await user.click(
      at(screen.getAllByRole('button', { name: 'Kommentar' }), 0),
    )
    await user.type(
      screen.getByPlaceholderText('Kommentar zur Position'),
      ' ohne Senf ',
    )
    await user.click(
      screen.getByRole('button', { name: 'Bestellung aufnehmen' }),
    )

    await waitFor(() => {
      expect(fake.bodies('service/bestellung-aufnehmen')).toHaveLength(1)
    })
    const [body] = erste(
      // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- FakeBackend records request bodies untyped
      fake.bodies('service/bestellung-aufnehmen') as BestellungAufnehmen[],
      1,
    )
    expect(body.positionen).toStrictEqual([
      { produktId: 1, varianteId: 1, menge: 1, kommentar: 'ohne Senf' },
      { produktId: 2, varianteId: 2, menge: 1 },
    ])
  })

  // Die Bestellung kann gebucht sein: Bis der alte Versuch beantwortet ist, darf
  // sie sich nicht ändern, sonst bucht die geänderte ein zweites Mal.
  it('sperrt nach einem Versuch ohne Antwort Mengen und Positionskommentare bis zum Erfolg', async () => {
    const user = userEvent.setup()
    const fake = new FakeBackend().respond(
      'service/bestellung-aufnehmen',
      vi
        .fn()
        .mockRejectedValueOnce(new VerbindungsFehler('keine-antwort'))
        .mockReturnValue({}),
    )
    renderWithBackend(<TabHarness />, fake)

    await waehleBratwurstUndPommes(user)
    await user.click(aufnehmen())
    await screen.findByText(/Keine Antwort von der Kasse/)

    for (const knopf of screen.getAllByRole('button', { name: /Variante / })) {
      expect(knopf).toBeDisabled()
    }
    expect(
      screen.queryByRole('button', { name: 'Kommentar' }),
    ).not.toBeInTheDocument()

    await user.click(aufnehmen())
    await waitFor(() => {
      expect(aufnehmen()).toBeDisabled()
    })
    const [original, zweite] = fake.bodies('service/bestellung-aufnehmen')
    expect(zweite).toEqual(original)
    expect(
      at(screen.getAllByRole('button', { name: 'Variante hinzufügen' }), 0),
    ).toBeEnabled()
  })

  // Der Artikel ist nach der verlorenen Antwort aus dem Sortiment gefallen.
  it('wiederholt einen Versuch auch ohne seinen Artikel in der Liste', async () => {
    const user = userEvent.setup()
    const fake = new FakeBackend().fail(
      'service/bestellung-aufnehmen',
      new VerbindungsFehler('keine-antwort'),
    )
    const { rerender } = renderWithBackend(
      <TabHarness produkte={[testProdukt]} />,
      fake,
    )
    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )
    await user.click(aufnehmen())
    await screen.findByText(/Keine Antwort von der Kasse/)

    rerender(<TabHarness produkte={[pommes]} />)
    await user.click(aufnehmen())
    await waitFor(() => {
      expect(fake.bodies('service/bestellung-aufnehmen')).toHaveLength(2)
    })
    const [original, zweite] = fake.bodies('service/bestellung-aufnehmen')
    expect(zweite).toEqual(original)
  })
})
