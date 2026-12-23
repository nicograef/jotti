import { cleanup, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ComponentProps } from 'react'
import type { toast } from 'sonner'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { useErfolgsPop } from '@/hooks/use-erfolgs-pop'
import { useVorgang } from '@/hooks/use-vorgang'
import { BackendError } from '@/lib/Backend'
import type { Produkt } from '@/lib/produktSchemas'
import { at } from '@/test/at'
import type { Handler } from '@/test/FakeBackend'
import { FakeBackend } from '@/test/FakeBackend'
import { testProdukt, testVariante } from '@/test/fixtures'
import { anyUuid } from '@/test/matchers'
import { renderWithBackend, setViewportWidth } from '@/test/render'

import { ErfolgsPop } from '../ErfolgsPop'
import { ServiceDock } from '../ServiceDock'
import { DirektverkaufTab } from './DirektverkaufTab'

// Verkauf und Pfand-Vorgang liegen auf der Seite; der Harness übernimmt ihre Rolle.
function DirektverkaufTabHarness(
  props: Omit<
    ComponentProps<typeof DirektverkaufTab>,
    'vorgang' | 'pfandVorgang'
  >,
) {
  return (
    <DirektverkaufTab
      {...props}
      vorgang={useVorgang<number>({ art: 'direktverkauf', tischId: 0 })}
      pfandVorgang={useVorgang<number>({ art: 'pfand', tischId: 0 })}
    />
  )
}

vi.mock('sonner', () => ({
  toast: {
    success: vi.fn<typeof toast.success>(),
    error: vi.fn<typeof toast.error>(),
  },
}))

// Standardmäßig Handy-Layout (Dock-Aktionsbutton plus Bottom-Sheet); ein Test
// unten schaltet auf Desktop, um die Verdrahtung der festen Spalte zu prüfen.
// Das container-neutrale Verhalten der Spalte deckt DirektverkaufAbschluss.test.
beforeEach(() => {
  setViewportWidth(375)
})

afterEach(() => {
  cleanup()
  setViewportWidth(1024)
})

function backend(): FakeBackend {
  return new FakeBackend().respond('service/direktverkauf-taetigen', {})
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

const bier: Produkt = {
  ...testProdukt,
  id: 5,
  name: 'Bier',
  kategorie: 'getraenk',
  steuersatz: 'regel',
  varianten: [
    { ...testVariante, id: 50, name: '0,3 l', preisCents: 300 },
    { ...testVariante, id: 51, name: '0,5 l', preisCents: 450 },
  ],
}

function renderDirektverkauf(
  products: Produkt[] = [testProdukt],
  pfandProdukte: Produkt[] = [],
) {
  const fake = backend()
  // Der Aktionsbutton rendert per Portal in den ServiceDock; deshalb wird der
  // DirektverkaufTab hier in ein Dock eingebettet (leiste bleibt leer).
  renderWithBackend(
    <ServiceDock leiste={null}>
      <DirektverkaufTabHarness
        pfandProdukte={pfandProdukte}
        products={products}
        productsLoading={false}
        onErfolg={vi.fn<(nachricht: string) => void>()}
      />
    </ServiceDock>,
    fake,
  )
  return { fake }
}

describe('DirektverkaufTab', () => {
  it('zeigt die flache Produktliste und den deaktivierten Kassieren-Button ohne Auswahl', () => {
    renderDirektverkauf()

    expect(screen.getByText('Bratwurst')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Kassieren' })).toBeDisabled()
    expect(screen.queryAllByRole('tab')).toHaveLength(0)
  })

  it('bietet ohne Auswahl nur die Pfandrückgabe an', async () => {
    const user = userEvent.setup()
    renderDirektverkauf([testProdukt], [pfandProdukt])

    expect(screen.getByRole('button', { name: /Kassieren/ })).toBeDisabled()
    await user.click(screen.getByRole('button', { name: 'Pfand zurück' }))
    const blatt = await screen.findByRole('dialog')
    expect(
      within(blatt).getByRole('button', { name: 'Variante hinzufügen' }),
    ).toBeVisible()
    await user.click(within(blatt).getByRole('button', { name: 'Abbrechen' }))

    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )
    expect(screen.getByRole('button', { name: /Kassieren/ })).toBeEnabled()
    expect(
      screen.queryByRole('button', { name: 'Pfand zurück' }),
    ).not.toBeInTheDocument()
  })

  it('schließt einen Verkauf über den Drawer mit genau einem Backend-Call ab und setzt zurück', async () => {
    const user = userEvent.setup()
    const { fake } = renderDirektverkauf()

    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )

    const kassierenButton = screen.getByRole('button', { name: /Kassieren/ })
    expect(kassierenButton).toBeEnabled()
    expect(kassierenButton).toHaveTextContent('3,50')

    await user.click(kassierenButton)
    const dialog = await screen.findByRole('dialog')
    await user.click(
      screen.getByRole('button', { name: 'Verkauf abschließen' }),
    )

    await waitFor(() => {
      expect(fake.bodies('service/direktverkauf-taetigen')).toHaveLength(1)
    })
    expect(fake.bodies('service/direktverkauf-taetigen')).toEqual([
      expect.objectContaining({
        verkaufId: anyUuid(),
        positionen: [{ produktId: 1, varianteId: 1, menge: 1 }],
        kommentar: '',
      }),
    ])

    await waitFor(() => {
      expect(dialog).not.toBeInTheDocument()
    })
    expect(screen.getByRole('button', { name: /Kassieren/ })).toBeDisabled()
  })

  it('verkauft die gewählte Variante aus der gewählten Kategorie', async () => {
    const user = userEvent.setup()
    const { fake } = renderDirektverkauf([testProdukt, bier])

    expect(screen.getByText('Bratwurst')).toBeInTheDocument()
    expect(screen.queryByText('Bier')).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Getränke' }))
    expect(screen.queryByText('Bratwurst')).not.toBeInTheDocument()
    await user.click(
      at(screen.getAllByRole('button', { name: 'Variante hinzufügen' }), 1),
    )

    const kassierenButton = screen.getByRole('button', { name: /Kassieren/ })
    expect(kassierenButton).toHaveTextContent('4,50 €')
    await user.click(kassierenButton)
    await user.click(
      await screen.findByRole('button', { name: 'Verkauf abschließen' }),
    )

    await waitFor(() => {
      expect(fake.bodies('service/direktverkauf-taetigen')).toHaveLength(1)
    })
    expect(fake.bodies('service/direktverkauf-taetigen')).toEqual([
      expect.objectContaining({
        positionen: [{ produktId: 5, varianteId: 51, menge: 1 }],
      }),
    ])
  })

  // Ein verrechneter Verkauf, dessen Antwort verloren ging, weicht beim Wiederholen mit anderem
  // Pfand ab. Mit stehendem Korb und alter verkaufId würde jeder weitere Versuch abgewiesen.
  it('leert nach pfandrueckgabe_abweichend den Korb, der nächste Verkauf trägt eine neue verkaufId', async () => {
    setViewportWidth(1024)
    const user = userEvent.setup()
    const direktverkaufTaetigen = vi
      .fn<Handler>()
      .mockImplementationOnce(() => {
        throw new BackendError(409, 'pfandrueckgabe_abweichend')
      })
      .mockReturnValue({})
    const fake = new FakeBackend().respond(
      'service/direktverkauf-taetigen',
      direktverkaufTaetigen,
    )
    renderWithBackend(
      <DirektverkaufTabHarness
        pfandProdukte={[pfandProdukt]}
        products={[testProdukt]}
        productsLoading={false}
        onErfolg={vi.fn<(nachricht: string) => void>()}
      />,
      fake,
    )

    // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- the screen renders exactly these two buttons
    const [bratwurst, glas] = screen.getAllByRole('button', {
      name: 'Variante hinzufügen',
    }) as [HTMLElement, HTMLElement]
    await user.click(bratwurst)
    await user.click(glas)
    await user.click(
      screen.getByRole('button', { name: 'Verkauf abschließen' }),
    )
    await waitFor(() => {
      expect(
        screen.getByRole('button', { name: 'Verkauf abschließen' }),
      ).toBeDisabled()
    })

    await user.click(
      at(screen.getAllByRole('button', { name: 'Variante hinzufügen' }), 0),
    )
    await user.click(
      screen.getByRole('button', { name: 'Verkauf abschließen' }),
    )
    await waitFor(() => {
      expect(fake.bodies('service/direktverkauf-taetigen')).toHaveLength(2)
    })

    // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- FakeBackend records request bodies untyped
    const [erster, zweiter] = fake.bodies('service/direktverkauf-taetigen') as [
      { verkaufId: string },
      { verkaufId: string; positionen: unknown; pfand?: unknown },
    ]
    expect(zweiter.verkaufId).not.toBe(erster.verkaufId)
    expect(zweiter.positionen).toEqual([
      { produktId: 1, varianteId: 1, menge: 1 },
    ])
    expect(zweiter.pfand).toBeUndefined()
  })

  it('rendert ab lg die feste Abschluss-Spalte statt Dock und Drawer', async () => {
    setViewportWidth(1024)
    const user = userEvent.setup()
    // Kein ServiceDock: die feste Spalte trägt den Aktionsbutton selbst.
    renderWithBackend(
      <DirektverkaufTabHarness
        pfandProdukte={[]}
        products={[testProdukt]}
        productsLoading={false}
        onErfolg={vi.fn<(nachricht: string) => void>()}
      />,
      backend(),
    )

    expect(screen.getByText('Bratwurst')).toBeInTheDocument()
    const button = screen.getByRole('button', { name: 'Verkauf abschließen' })
    expect(button).toBeDisabled()
    expect(
      screen.queryByRole('button', { name: /Kassieren/ }),
    ).not.toBeInTheDocument()

    // Auswahl links aktiviert den Button rechts (gemeinsamer Mengen-State).
    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )
    expect(
      screen.getByRole('button', { name: 'Verkauf abschließen' }),
    ).toBeEnabled()
  })
})

describe('DirektverkaufTab mit Auto-Pfand', () => {
  it('verkauft das verknüpfte Pfand mit der Variante', async () => {
    setViewportWidth(1024)
    const user = userEvent.setup()
    const fake = backend()
    // Bier (Getränke) verknüpft das Glaspfand (Sonstiges); nur die Getränke-Zeile ist sichtbar.
    const bierMitPfand: Produkt = {
      ...testProdukt,
      id: 2,
      name: 'Bier',
      kategorie: 'getraenk',
      steuersatz: 'regel',
      varianten: [
        {
          ...testVariante,
          id: 2,
          name: '0,5 l',
          preisCents: 450,
          pfandVarianteId: 19,
        },
      ],
    }
    renderWithBackend(
      <DirektverkaufTabHarness
        pfandProdukte={[]}
        products={[bierMitPfand, pfandProdukt]}
        productsLoading={false}
        onErfolg={vi.fn<(nachricht: string) => void>()}
      />,
      fake,
    )

    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )
    await user.click(
      screen.getByRole('button', { name: 'Verkauf abschließen' }),
    )

    await waitFor(() => {
      expect(fake.bodies('service/direktverkauf-taetigen')).toHaveLength(1)
    })
    expect(fake.bodies('service/direktverkauf-taetigen')).toEqual([
      expect.objectContaining({
        positionen: [
          { produktId: 2, varianteId: 2, menge: 1 },
          { produktId: 9, varianteId: 19, menge: 1 },
        ],
      }),
    ])
  })
})

// Verdrahtet wie die Buchungsseiten: Der Erfolg öffnet den Pop, der Refetch
// (hier `reload`) läuft erst beim Schließen.
function DirektverkaufMitPop({ reload }: { reload: () => void }) {
  const { zeigeErfolg, pop } = useErfolgsPop(reload)
  return (
    <ServiceDock leiste={null}>
      <DirektverkaufTabHarness
        pfandProdukte={[]}
        products={[testProdukt]}
        productsLoading={false}
        onErfolg={zeigeErfolg}
      />
      <ErfolgsPop {...pop} />
    </ServiceDock>
  )
}

describe('Erfolgs-Pop im Buchungsflow', () => {
  it('öffnet den Pop ohne Erfolgs-Toast und lädt erst nach dem Schließen nach', async () => {
    const { toast } = await import('sonner')
    const user = userEvent.setup()
    const reload = vi.fn<() => void>()
    const fake = new FakeBackend().respond('service/direktverkauf-taetigen', {})
    renderWithBackend(<DirektverkaufMitPop reload={reload} />, fake)

    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )
    await user.click(screen.getByRole('button', { name: /Kassieren/ }))
    await screen.findByRole('dialog')
    await user.click(
      screen.getByRole('button', { name: 'Verkauf abschließen' }),
    )

    await screen.findByText('Verkauf abgeschlossen.')
    expect(reload).not.toHaveBeenCalled()
    expect(toast.success).not.toHaveBeenCalled()

    await waitFor(
      () => {
        expect(
          screen.queryByText('Verkauf abgeschlossen.'),
        ).not.toBeInTheDocument()
      },
      { timeout: 2000 },
    )
    expect(reload).toHaveBeenCalledTimes(1)
  })
})
