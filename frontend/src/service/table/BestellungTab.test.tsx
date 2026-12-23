import { act, cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ComponentProps } from 'react'
import type { toast } from 'sonner'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { useVorgang } from '@/hooks/use-vorgang'
import type { Produkt } from '@/lib/produktSchemas'
import { VorgangsRegisterSingleton } from '@/lib/VorgangsRegister'
import { FakeBackend } from '@/test/FakeBackend'
import { testProdukt, testVariante } from '@/test/fixtures'
import { renderWithBackend, setViewportWidth } from '@/test/render'

import { ServiceDock } from '../ServiceDock'
import { BestellungTab } from './BestellungTab'
import type { Tisch } from './Tisch'

// Der Bestell-Korb liegt in TablePage; für die isolierten Komponenten-Tests
// stellt dieser Harness die gehobene Steuerung bereit.
function BestellungHarness(
  props: Omit<ComponentProps<typeof BestellungTab>, 'vorgang'>,
) {
  return (
    <BestellungTab
      {...props}
      vorgang={useVorgang<number>({ art: 'bestellung', tischId: 1 })}
    />
  )
}

vi.mock('sonner', () => ({
  toast: {
    success: vi.fn<typeof toast.success>(),
    error: vi.fn<typeof toast.error>(),
  },
}))

// Standardmäßig Handy-Layout (Dock-Aktionsbutton); ein Test unten schaltet auf
// Desktop, um die Verdrahtung der festen Spalte zu prüfen. Deren
// container-neutrales Verhalten deckt BestellungAbschluss.test.tsx ab.
beforeEach(() => {
  VorgangsRegisterSingleton.zuruecksetzen()
  setViewportWidth(375)
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  setViewportWidth(1024)
})

function backend(): FakeBackend {
  return new FakeBackend().respond('service/bestellung-aufnehmen', {})
}

// The matchMedia polyfill in setup.ts never reports changes; this one collects
// the listeners so a test can cross the breakpoint.
function beobachteBreakpoint(): (px: number) => void {
  const listeners: (() => void)[] = []
  const matchMedia = window.matchMedia.bind(window)
  vi.spyOn(window, 'matchMedia').mockImplementation((query) =>
    Object.assign(matchMedia(query), {
      addEventListener: (_type: string, listener: () => void) => {
        listeners.push(listener)
      },
    }),
  )
  return (px) => {
    setViewportWidth(px)
    act(() => {
      listeners.forEach((listener) => {
        listener()
      })
    })
  }
}

const tisch: Tisch = { id: 1, name: 'Stammtisch', saldoCents: 0 }

describe('BestellungTab Aktionsleiste', () => {
  it('ist ohne Auswahl deaktiviert und zeigt nach Auswahl Anzahl und Summe', async () => {
    const user = userEvent.setup()
    renderWithBackend(
      <ServiceDock leiste={null}>
        <BestellungHarness
          tisch={tisch}
          products={[testProdukt]}
          productsLoading={false}
          onErfolg={vi.fn<(nachricht: string) => void>()}
        />
      </ServiceDock>,
      backend(),
    )

    expect(
      screen.getByRole('button', { name: /Bestellung überprüfen/ }),
    ).toBeDisabled()

    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )

    const bar = screen.getByRole('button', { name: /Bestellung überprüfen/ })
    expect(bar).toBeEnabled()
    expect(bar).toHaveTextContent('3,50')
  })

  it('rendert ab lg die feste Abschluss-Spalte statt Dock und Drawer', async () => {
    setViewportWidth(1024)
    const user = userEvent.setup()
    // Kein ServiceDock: die feste Spalte trägt den Aktionsbutton selbst.
    renderWithBackend(
      <BestellungHarness
        tisch={tisch}
        products={[testProdukt]}
        productsLoading={false}
        onErfolg={vi.fn<(nachricht: string) => void>()}
      />,
      backend(),
    )

    expect(screen.getByText('Bratwurst')).toBeInTheDocument()
    const button = screen.getByRole('button', { name: 'Bestellung aufnehmen' })
    expect(button).toBeDisabled()
    expect(
      screen.queryByRole('button', { name: /Bestellung überprüfen/ }),
    ).not.toBeInTheDocument()

    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )
    expect(
      screen.getByRole('button', { name: 'Bestellung aufnehmen' }),
    ).toBeEnabled()
  })
})

// Der Layout-Wechsel tauscht über den harten if(!isMobile)-Zweig ganze Teilbäume
// aus. Der Korb liegt darüber und bleibt derselbe Vorgang — er darf sich im
// Vorgangs-Register weder ein zweites Mal melden noch stehen bleiben.
function bestellungUi() {
  return (
    <ServiceDock leiste={null}>
      <BestellungHarness
        tisch={tisch}
        products={[testProdukt]}
        productsLoading={false}
        onErfolg={vi.fn<(nachricht: string) => void>()}
      />
    </ServiceDock>
  )
}

describe('BestellungTab im Vorgangs-Register', () => {
  it('meldet den Korb über einen Layout-Wechsel hinweg genau einmal', async () => {
    const user = userEvent.setup()
    const wechsleBreite = beobachteBreakpoint()
    const { rerender, unmount } = renderWithBackend(bestellungUi(), backend())

    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(1)

    wechsleBreite(1024)
    rerender(bestellungUi())

    expect(
      screen.getByRole('button', { name: 'Bestellung aufnehmen' }),
    ).toBeEnabled()
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(1)

    unmount()
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)
  })
})

// Bier (Getränke) verknüpft das Glaspfand (Sonstiges); nur die Getränke-Zeile ist sichtbar.
const bier: Produkt = {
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
const pfandProdukt: Produkt = {
  ...testProdukt,
  id: 9,
  name: 'Pfand',
  kategorie: 'sonstiges',
  steuersatz: 'regel',
  pfand: true,
  varianten: [{ ...testVariante, id: 19, name: 'Glas', preisCents: 200 }],
}

describe('BestellungTab mit Auto-Pfand', () => {
  it('zeigt das Pfand an der Zeile und bestellt es mit der Variante', async () => {
    setViewportWidth(1024)
    const user = userEvent.setup()
    const fake = backend()
    renderWithBackend(
      <BestellungHarness
        tisch={tisch}
        products={[bier, pfandProdukt]}
        productsLoading={false}
        onErfolg={vi.fn<(nachricht: string) => void>()}
      />,
      fake,
    )

    expect(screen.getByText('+ 2,00 € Pfand')).toBeInTheDocument()

    await user.click(
      screen.getByRole('button', { name: 'Variante hinzufügen' }),
    )
    await user.click(
      screen.getByRole('button', { name: 'Bestellung aufnehmen' }),
    )

    await waitFor(() => {
      expect(fake.bodies('service/bestellung-aufnehmen')).toHaveLength(1)
    })
    expect(fake.bodies('service/bestellung-aufnehmen')).toEqual([
      expect.objectContaining({
        positionen: [
          { produktId: 2, varianteId: 2, menge: 1 },
          { produktId: 9, varianteId: 19, menge: 1 },
        ],
      }),
    ])
  })
})
