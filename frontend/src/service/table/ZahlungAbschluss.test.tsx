import { cleanup, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ComponentProps } from 'react'
import type { toast } from 'sonner'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { useVorgang } from '@/hooks/use-vorgang'
import { BackendError, VerbindungsFehler } from '@/lib/Backend'
import type { Produkt } from '@/lib/produktSchemas'
import { erste } from '@/test/at'
import { FakeBackend } from '@/test/FakeBackend'
import { testPosition } from '@/test/fixtures'
import { anyUuid, UUID } from '@/test/matchers'
import { renderWithBackend } from '@/test/render'

import type { Tisch } from './Tisch'
import type { ZahlungKassieren } from './Zahlung'
import { ZahlungAbschluss } from './ZahlungAbschluss'

// Kassieren- und Pfand-Vorgang liegen auf der Seite; der Harness übernimmt ihre Rolle.
function ZahlungAbschlussHarness(
  props: Omit<
    ComponentProps<typeof ZahlungAbschluss>,
    'pfandVorgang' | 'vorgang'
  >,
) {
  return (
    <ZahlungAbschluss
      {...props}
      vorgang={useVorgang<string>({ art: 'zahlung', tischId: 1 })}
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

afterEach(() => {
  cleanup()
})

const tisch: Tisch = { id: 1, name: 'Stammtisch', saldoCents: 900 }

const pfandProdukt: Produkt = {
  id: 9,
  name: 'Pfand',
  kategorie: 'sonstiges',
  steuersatz: 'regel',
  pfand: true,
  status: 'active',
  varianten: [
    {
      id: 19,
      name: 'Glas',
      preisCents: 200,
      status: 'active',
      pfandVarianteId: null,
    },
  ],
}

const position = testPosition({ menge: 2 })

function backend(): FakeBackend {
  return new FakeBackend()
    .respond('service/zahlung-kassieren', {})
    .respond('service/pfand-zurueckgeben', {})
}

const zahlungen = (fake: FakeBackend) =>
  // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- FakeBackend records request bodies untyped
  fake.bodies('service/zahlung-kassieren') as ZahlungKassieren[]
const rueckgaben = (fake: FakeBackend) =>
  // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- FakeBackend records request bodies untyped
  fake.bodies('service/pfand-zurueckgeben') as { rueckgabeId: string }[]

// Die feste Spalte (variant="spalte") ist container-neutral testbar: kein
// Drawer, kein Dock.
function renderSpalte(fake = backend()) {
  const zahlungKassiert = vi.fn<() => void>()
  renderWithBackend(
    <ZahlungAbschlussHarness
      hinweis={null}
      pfandProdukte={[]}
      pfandAusgezahlt={vi.fn<() => void>()}
      variant="spalte"
      tisch={tisch}
      positionenToPay={[{ ...position, menge: 2 }]}
      totalCents={700}
      restNachZahlungCents={200}
      zahlungKassiert={zahlungKassiert}
    />,
    fake,
  )
  return { fake, zahlungKassiert }
}

describe('ZahlungAbschluss (Spalte)', () => {
  it('zeigt im Leerzustand einen Hinweis und deaktiviert den Aktionsbutton', () => {
    renderWithBackend(
      <ZahlungAbschlussHarness
        hinweis={null}
        pfandProdukte={[]}
        pfandAusgezahlt={vi.fn<() => void>()}
        variant="spalte"
        tisch={tisch}
        positionenToPay={[]}
        totalCents={0}
        restNachZahlungCents={900}
        zahlungKassiert={vi.fn<() => void>()}
      />,
      backend(),
    )

    expect(screen.getByText(/Positionen auswählen/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Kassieren' })).toBeDisabled()
  })

  it('sends only the Pfand return with the table id', async () => {
    const user = userEvent.setup()
    const fake = backend()
    const pfandAusgezahlt = vi.fn<() => void>()
    renderWithBackend(
      <ZahlungAbschlussHarness
        variant="spalte"
        hinweis={null}
        pfandProdukte={[pfandProdukt]}
        tisch={tisch}
        positionenToPay={[]}
        totalCents={0}
        restNachZahlungCents={900}
        zahlungKassiert={vi.fn<() => void>()}
        pfandAusgezahlt={pfandAusgezahlt}
      />,
      fake,
    )

    expect(
      screen.getByRole('heading', { name: 'Pfand zurücknehmen' }),
    ).toBeInTheDocument()
    expect(screen.queryByText(/Positionen auswählen/)).not.toBeInTheDocument()
    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )
    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )
    await user.click(screen.getByRole('button', { name: 'Kommentar' }))
    await user.type(screen.getByPlaceholderText(/Kommentar/), 'Zwei Gläser')
    await user.click(screen.getByRole('button', { name: 'Pfand auszahlen' }))

    await waitFor(() => {
      expect(pfandAusgezahlt).toHaveBeenCalledTimes(1)
    })
    expect(fake.bodies('service/pfand-zurueckgeben')).toEqual([
      {
        rueckgabeId: anyUuid(),
        tischId: 1,
        positionen: [{ produktId: 9, varianteId: 19, menge: 2 }],
        kommentar: 'Zwei Gläser',
      },
    ])
    expect(zahlungen(fake)).toHaveLength(0)
  })

  it('nets the Pfand against the payment', async () => {
    const user = userEvent.setup()
    const fake = backend()
    renderWithBackend(
      <ZahlungAbschlussHarness
        variant="spalte"
        hinweis={null}
        pfandProdukte={[pfandProdukt]}
        tisch={tisch}
        positionenToPay={[{ ...position, menge: 2 }]}
        totalCents={700}
        restNachZahlungCents={200}
        zahlungKassiert={vi.fn<() => void>()}
        pfandAusgezahlt={vi.fn<() => void>()}
      />,
      fake,
    )

    await user.click(screen.getByRole('button', { name: 'Pfand zurücknehmen' }))
    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )
    const verrechnung = within(screen.getByLabelText('Verrechnung'))
    expect(
      verrechnung.getByText('Kaufsumme').nextElementSibling,
    ).toHaveTextContent('7,00')
    expect(
      verrechnung.getByText('Pfand zurück').nextElementSibling,
    ).toHaveTextContent('-2,00')
    expect(
      screen.getByText('Zu kassieren').nextElementSibling,
    ).toHaveTextContent('5,00')

    await user.type(screen.getByLabelText('Erhalten'), '10,00')
    expect(screen.getByText('Rückgeld').nextElementSibling).toHaveTextContent(
      '5,00',
    )

    await user.click(screen.getByRole('button', { name: 'Kassieren' }))
    await waitFor(() => {
      expect(zahlungen(fake)).toEqual([
        {
          zahlungId: anyUuid(),
          tischId: 1,
          positionen: [{ positionId: position.positionId, menge: 2 }],
          kommentar: '',
          pfand: {
            rueckgabeId: anyUuid(),
            positionen: [{ produktId: 9, varianteId: 19, menge: 1 }],
          },
        },
      ])
    })
  })

  it('klappt Pfand erst auf Tipp auf und lässt es nach dem letzten Minus offen', async () => {
    const user = userEvent.setup()
    renderWithBackend(
      <ZahlungAbschlussHarness
        variant="spalte"
        hinweis={null}
        pfandProdukte={[pfandProdukt]}
        tisch={tisch}
        positionenToPay={[{ ...position, menge: 2 }]}
        totalCents={700}
        restNachZahlungCents={200}
        zahlungKassiert={vi.fn<() => void>()}
        pfandAusgezahlt={vi.fn<() => void>()}
      />,
      backend(),
    )
    expect(
      screen.queryByRole('button', { name: 'Variante hinzufügen' }),
    ).not.toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Pfand zurücknehmen' }))
    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )
    await user.click(screen.getByRole('button', { name: 'Variante entfernen' }))
    expect(
      screen.queryByRole('button', { name: 'Variante hinzufügen' }),
    ).toBeInTheDocument()
  })

  it('gibt nach einem Pfandabzug mehr Rückgeld statt mehr Trinkgeld', async () => {
    const user = userEvent.setup()
    renderWithBackend(
      <ZahlungAbschlussHarness
        variant="spalte"
        hinweis={null}
        pfandProdukte={[pfandProdukt]}
        tisch={tisch}
        positionenToPay={[{ ...position, menge: 2 }]}
        totalCents={700}
        restNachZahlungCents={200}
        zahlungKassiert={vi.fn<() => void>()}
        pfandAusgezahlt={vi.fn<() => void>()}
      />,
      backend(),
    )

    await user.click(screen.getByRole('button', { name: /^10/ }))
    await user.click(screen.getByRole('button', { name: 'Trinkgeld' }))
    await user.click(screen.getByRole('button', { name: /^8,00/ }))
    expect(screen.getByText('Rückgeld').nextElementSibling).toHaveTextContent(
      '2,00',
    )

    await user.click(screen.getByRole('button', { name: 'Pfand zurücknehmen' }))
    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )
    expect(screen.getByText('Rückgeld').nextElementSibling).toHaveTextContent(
      '5,00',
    )
    expect(screen.getByRole('button', { name: /genau/ })).toHaveAttribute(
      'aria-pressed',
      'true',
    )
    const hinweis = 'Betrag geändert – Trinkgeld neu wählen'
    expect(screen.getByText(hinweis)).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: /^6,00/ }))
    expect(screen.queryByText(hinweis)).not.toBeInTheDocument()
  })

  it('übernimmt weder Bargeld noch Trinkgeld in eine andere Auswahl', async () => {
    const user = userEvent.setup()
    const props = {
      variant: 'spalte' as const,
      hinweis: null,
      pfandProdukte: [],
      tisch,
      restNachZahlungCents: 0,
      zahlungKassiert: vi.fn<() => void>(),
      pfandAusgezahlt: vi.fn<() => void>(),
    }
    const a = testPosition({ positionId: 'aaa-001', menge: 1 })
    const b = testPosition({ positionId: 'bbb-001', menge: 1 })
    const { rerender } = renderWithBackend(
      <ZahlungAbschlussHarness
        {...props}
        positionenToPay={[a]}
        totalCents={350}
      />,
      backend(),
    )
    await user.click(screen.getByRole('button', { name: /^50/ }))
    expect(screen.getByLabelText('Erhalten')).toHaveValue('50,00')

    // Gleiche Summe, anderer Gast: Die Auswahl war dazwischen nie leer.
    rerender(
      <ZahlungAbschlussHarness
        {...props}
        positionenToPay={[b]}
        totalCents={350}
      />,
    )
    expect(screen.getByLabelText('Erhalten')).toHaveValue('')
  })

  it('hält den Fokus beim Öffnen von Trinkgeld mit der Tastatur', async () => {
    const user = userEvent.setup()
    renderSpalte()

    screen.getByRole('button', { name: 'Trinkgeld' }).focus()
    await user.keyboard('{Enter}')
    expect(screen.getByRole('heading', { name: 'Trinkgeld' })).toHaveFocus()
  })

  it('lässt mitgebrachtes Pfand nach dem letzten Minus offen', async () => {
    const user = userEvent.setup()
    const props = {
      variant: 'spalte' as const,
      hinweis: null,
      pfandProdukte: [pfandProdukt],
      tisch,
      restNachZahlungCents: 200,
      zahlungKassiert: vi.fn<() => void>(),
      pfandAusgezahlt: vi.fn<() => void>(),
    }
    const { rerender } = renderWithBackend(
      <ZahlungAbschlussHarness
        {...props}
        positionenToPay={[]}
        totalCents={0}
      />,
      backend(),
    )
    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )
    // Der Abschnitt entsteht mit den Positionen neu, das Pfand ist schon gewählt.
    rerender(
      <ZahlungAbschlussHarness
        {...props}
        positionenToPay={[{ ...position, menge: 2 }]}
        totalCents={700}
      />,
    )
    await user.click(screen.getByRole('button', { name: 'Variante entfernen' }))
    expect(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    ).toBeInTheDocument()
  })

  // Zahlung und Rückgabe können gebucht sein. Der Knopf wiederholt genau sie, auch
  // wenn die bezahlten Positionen schon fehlen; Pfand allein zahlte es doppelt aus.
  it('wiederholt Zahlung samt Pfand, wenn die bezahlten Positionen schon fehlen', async () => {
    const user = userEvent.setup()
    const fake = backend().fail(
      'service/zahlung-kassieren',
      new VerbindungsFehler('keine-antwort'),
    )
    const props = {
      variant: 'spalte' as const,
      hinweis: null,
      pfandProdukte: [pfandProdukt],
      tisch,
      restNachZahlungCents: 200,
      zahlungKassiert: vi.fn<() => void>(),
      pfandAusgezahlt: vi.fn<() => void>(),
    }
    const { rerender } = renderWithBackend(
      <ZahlungAbschlussHarness
        {...props}
        positionenToPay={[{ ...position, menge: 2 }]}
        totalCents={700}
      />,
      fake,
    )

    await user.click(screen.getByRole('button', { name: 'Pfand zurücknehmen' }))
    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )
    await user.click(screen.getByRole('button', { name: 'Kassieren' }))
    await waitFor(() => {
      expect(zahlungen(fake)).toHaveLength(1)
    })

    rerender(
      <ZahlungAbschlussHarness
        {...props}
        positionenToPay={[]}
        totalCents={0}
      />,
    )
    expect(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    ).toBeDisabled()
    await user.click(screen.getByRole('button', { name: 'Kassieren' }))
    await waitFor(() => {
      expect(zahlungen(fake)).toHaveLength(2)
    })

    const [zahlung, wiederholung] = erste(zahlungen(fake), 2)
    expect(zahlung.pfand?.rueckgabeId).toMatch(UUID)
    expect(wiederholung).toEqual(zahlung)
    expect(rueckgaben(fake)).toEqual([])
  })

  it('keeps the rueckgabeId across Pfand quantities and payment selections and renews it with an empty Pfand selection', async () => {
    const user = userEvent.setup()
    // Jede Zahlung wird klar abgewiesen: Auswahl und rueckgabeId bleiben stehen.
    const fake = backend().fail(
      'service/zahlung-kassieren',
      new BackendError(409, 'conflict'),
    )
    const props = {
      variant: 'spalte' as const,
      hinweis: null,
      pfandProdukte: [pfandProdukt],
      tisch,
      restNachZahlungCents: 200,
      zahlungKassiert: vi.fn<() => void>(),
      pfandAusgezahlt: vi.fn<() => void>(),
    }
    const { rerender } = renderWithBackend(
      <ZahlungAbschlussHarness
        {...props}
        positionenToPay={[{ ...position, menge: 2 }]}
        totalCents={700}
      />,
      fake,
    )
    const kassieren = async (aufrufe: number) => {
      await user.click(screen.getByRole('button', { name: 'Kassieren' }))
      await waitFor(() => {
        expect(zahlungen(fake)).toHaveLength(aufrufe)
      })
    }
    const hinzufuegen = () =>
      user.click(screen.getByRole('button', { name: 'Variante hinzufügen' }))
    const entfernen = () =>
      user.click(screen.getByRole('button', { name: 'Variante entfernen' }))

    await user.click(screen.getByRole('button', { name: 'Pfand zurücknehmen' }))
    await hinzufuegen()
    await kassieren(1)
    await hinzufuegen()
    await kassieren(2)
    rerender(
      <ZahlungAbschlussHarness
        {...props}
        positionenToPay={[{ ...position, menge: 1 }]}
        totalCents={350}
      />,
    )
    await kassieren(3)
    await entfernen()
    await entfernen()
    await hinzufuegen()
    await kassieren(4)

    const [erstes, mehrPfand, andereZahlung, neuesPfand] = zahlungen(fake).map(
      (zahlung) => zahlung.pfand,
    )
    expect(erstes?.positionen).toEqual([
      { produktId: 9, varianteId: 19, menge: 1 },
    ])
    expect(mehrPfand?.positionen).toEqual([
      { produktId: 9, varianteId: 19, menge: 2 },
    ])
    expect(erstes?.rueckgabeId).toMatch(UUID)
    expect(mehrPfand?.rueckgabeId).toBe(erstes?.rueckgabeId)
    expect(andereZahlung?.rueckgabeId).toBe(erstes?.rueckgabeId)
    expect(neuesPfand?.rueckgabeId).toMatch(UUID)
    expect(neuesPfand?.rueckgabeId).not.toBe(erstes?.rueckgabeId)
  })

  // Die abgewiesene Rückgabe ist anders gebucht: Erst die geleerte Auswahl gibt
  // der neu erfassten Rückgabe eine neue rueckgabeId.
  it('clears the Pfand selection after pfandrueckgabe_abweichend', async () => {
    const user = userEvent.setup()
    const fake = backend().respond(
      'service/pfand-zurueckgeben',
      vi
        .fn()
        .mockRejectedValueOnce(
          new BackendError(409, 'pfandrueckgabe_abweichend'),
        )
        .mockReturnValue({}),
    )
    renderWithBackend(
      <ZahlungAbschlussHarness
        variant="spalte"
        hinweis={null}
        pfandProdukte={[pfandProdukt]}
        tisch={tisch}
        positionenToPay={[]}
        totalCents={0}
        restNachZahlungCents={900}
        zahlungKassiert={vi.fn<() => void>()}
        pfandAusgezahlt={vi.fn<() => void>()}
      />,
      fake,
    )
    const auszahlen = () =>
      user.click(screen.getByRole('button', { name: 'Pfand auszahlen' }))

    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )
    await auszahlen()
    await waitFor(() => {
      expect(rueckgaben(fake)).toHaveLength(1)
    })
    expect(
      screen.queryByRole('button', { name: 'Pfand auszahlen' }),
    ).not.toBeInTheDocument()

    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )
    await auszahlen()
    await waitFor(() => {
      expect(rueckgaben(fake)).toHaveLength(2)
    })

    const [abgewiesen, neu] = erste(rueckgaben(fake), 2)
    expect(neu.rueckgabeId).toMatch(UUID)
    expect(neu.rueckgabeId).not.toBe(abgewiesen.rueckgabeId)
  })

  it('zeigt die Restbetrag-Zeile in der Spalte', () => {
    renderSpalte()
    expect(screen.getByText('Nach dieser Zahlung noch offen')).toBeVisible()
    expect(screen.getByText('2,00 €')).toBeInTheDocument()
  })

  it('öffnet Trinkgeld erst auf Tipp und rechnet es ins Rückgeld', async () => {
    const user = userEvent.setup()
    renderSpalte()

    // Ohne Zielbetrag („genau"): Rückgeld = Erhalten − Gesamt.
    await user.type(screen.getByLabelText('Erhalten'), '10,00')
    expect(screen.getByText('Rückgeld').nextElementSibling).toHaveTextContent(
      '3,00',
    )

    expect(
      screen.queryByRole('button', { name: /genau/ }),
    ).not.toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Trinkgeld' }))

    // Aufrunden-Chip auf 8,00 € (Gesamt 7,00 €): Trinkgeld = Zielbetrag − Gesamt.
    await user.click(screen.getByRole('button', { name: /8,00/ }))
    expect(screen.getByText('Trinkgeld').nextElementSibling).toHaveTextContent(
      '1,00',
    )
    expect(screen.getByText('Rückgeld').nextElementSibling).toHaveTextContent(
      '2,00',
    )
  })

  it('öffnet den Kommentar am Tisch erst auf Tipp', async () => {
    const user = userEvent.setup()
    renderSpalte()

    expect(screen.queryByPlaceholderText(/Kommentar/)).not.toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Kommentar' }))

    const feld = screen.getByPlaceholderText(/Kommentar/)
    expect(feld).toHaveFocus()
    await user.type(feld, 'x{Backspace}')
    expect(feld).toBeInTheDocument()
  })

  it('kassiert mit genau einem Backend-Call und der erwarteten Nutzlast', async () => {
    const user = userEvent.setup()
    const { fake, zahlungKassiert } = renderSpalte()

    await user.click(screen.getByRole('button', { name: 'Kassieren' }))

    await waitFor(() => {
      expect(zahlungKassiert).toHaveBeenCalledTimes(1)
    })
    expect(zahlungen(fake)).toEqual([
      {
        zahlungId: anyUuid(),
        tischId: 1,
        positionen: [{ positionId: position.positionId, menge: 2 }],
        kommentar: '',
      },
    ])
  })

  // Eine verlorene Antwort darf eine Teilzahlung nicht doppelt buchen: die
  // Wiederholung trägt dieselbe zahlungId, auch mit geändertem Kommentar.
  it('keeps the zahlungId for a retry of the same payment', async () => {
    const user = userEvent.setup()
    const { fake } = renderSpalte(
      backend().fail(
        'service/zahlung-kassieren',
        new VerbindungsFehler('keine-antwort'),
      ),
    )
    const kassieren = async (aufrufe: number) => {
      await user.click(screen.getByRole('button', { name: 'Kassieren' }))
      await waitFor(() => {
        expect(zahlungen(fake)).toHaveLength(aufrufe)
      })
    }

    await kassieren(1)
    await user.click(screen.getByRole('button', { name: 'Kommentar' }))
    await user.type(screen.getByPlaceholderText(/Kommentar/), 'Rest später')
    await kassieren(2)

    const [erster, wiederholung] = erste(zahlungen(fake), 2)
    expect(erster.zahlungId).toMatch(UUID)
    expect(wiederholung.kommentar).toBe('Rest später')
    expect(wiederholung.zahlungId).toBe(erster.zahlungId)
  })

  it('löst bei Doppelklick keinen zweiten Aufruf aus', async () => {
    const user = userEvent.setup()
    let resolve: ((antwort: object) => void) | undefined
    const { fake, zahlungKassiert } = renderSpalte(
      backend().respond(
        'service/zahlung-kassieren',
        () =>
          new Promise<object>((r) => {
            resolve = r
          }),
      ),
    )

    const button = screen.getByRole('button', { name: 'Kassieren' })
    await user.click(button)
    // Der Loading-Guard deaktiviert den Button: kein zweiter Aufruf.
    await user.click(button)
    resolve?.({})

    await waitFor(() => {
      expect(zahlungKassiert).toHaveBeenCalledTimes(1)
    })
    expect(zahlungen(fake)).toHaveLength(1)
  })
})
