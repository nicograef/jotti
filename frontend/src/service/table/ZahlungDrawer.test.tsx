import { cleanup, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ComponentProps } from 'react'
import type { toast } from 'sonner'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { useVorgang } from '@/hooks/use-vorgang'
import { VerbindungsFehler } from '@/lib/Backend'
import { FakeBackend } from '@/test/FakeBackend'
import { testPosition } from '@/test/fixtures'
import { renderWithBackend } from '@/test/render'

import { ServiceDock } from '../ServiceDock'
import type { Tisch } from './Tisch'
import { ZahlungDrawer } from './ZahlungDrawer'

// Kassieren- und Pfand-Vorgang liegen auf der Seite; der Harness übernimmt ihre Rolle.
function ZahlungDrawerHarness(
  props: Omit<ComponentProps<typeof ZahlungDrawer>, 'pfandVorgang' | 'vorgang'>,
) {
  return (
    <ZahlungDrawer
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

const tisch: Tisch = { id: 1, name: 'Stammtisch', saldoCents: 0 }

const position = testPosition({ menge: 2 })

// Eine Funktion als `antwort` beantwortet die Anfrage selbst (FakeBackend.respond).
function renderDrawer(antwort: unknown = {}) {
  const zahlungKassiert = vi.fn<() => void>()
  // Der Aktionsbutton rendert per Portal in den ServiceDock; deshalb wird der
  // Drawer hier in ein Dock eingebettet (leiste bleibt leer).
  renderWithBackend(
    <ServiceDock leiste={null}>
      <ZahlungDrawerHarness
        hinweis={null}
        pfandProdukte={[]}
        pfandAusgezahlt={vi.fn<() => void>()}
        tisch={tisch}
        positionenToPay={[{ ...position, menge: 1 }]}
        totalCents={350}
        anzahl={1}
        restNachZahlungCents={350}
        zahlungKassiert={zahlungKassiert}
      />
    </ServiceDock>,
    new FakeBackend().respond('service/zahlung-kassieren', antwort),
  )
  return { zahlungKassiert }
}

async function openDrawer(user: ReturnType<typeof userEvent.setup>) {
  await user.click(screen.getByRole('button', { name: /Kassieren/ }))
  return await screen.findByRole('dialog')
}

describe('ZahlungDrawer', () => {
  it('öffnet über den Trigger und schließt über Abbrechen', async () => {
    const user = userEvent.setup()
    renderDrawer()

    const dialog = await openDrawer(user)
    expect(dialog).toBeVisible()
    expect(
      document.querySelector('[data-slot="drawer-overlay"]'),
    ).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Abbrechen' }))
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    })
  })

  it('schließt ohne laufenden Submit über Escape', async () => {
    const user = userEvent.setup()
    renderDrawer()

    await openDrawer(user)
    await user.keyboard('{Escape}')

    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    })
  })

  it('scrollt nur im DrawerBody; der Kassieren-Button liegt im Footer außerhalb', async () => {
    const user = userEvent.setup()
    renderDrawer()

    const dialog = await openDrawer(user)
    const body = dialog.querySelector('[data-slot="drawer-body"]')
    expect(body).not.toBeNull()

    // Einziger Scrollbereich: kein weiteres overflow-y-auto im Drawer.
    const scrollContainers = dialog.querySelectorAll(
      '[class*="overflow-y-auto"]',
    )
    expect(scrollContainers).toHaveLength(1)
    expect(scrollContainers[0]).toBe(body)

    expect(body).toContainElement(screen.getByText(/Bratwurst/))
    const submit = screen.getByRole('button', { name: 'Kassieren' })
    const abbrechen = screen.getByRole('button', { name: 'Abbrechen' })
    expect(body).not.toContainElement(submit)
    expect(body).not.toContainElement(abbrechen)
  })

  it('ignoriert Escape und Backdrop-Tap während des Submits und schließt nach Erfolg', async () => {
    const user = userEvent.setup()
    let resolveSubmit: ((antwort: object) => void) | undefined
    const { zahlungKassiert } = renderDrawer(
      () =>
        new Promise<object>((resolve) => {
          resolveSubmit = resolve
        }),
    )

    const dialog = await openDrawer(user)
    await user.click(screen.getByRole('button', { name: 'Kassieren' }))

    expect(dialog).toHaveAttribute('data-pending')
    expect(
      screen.getByRole('status', { name: 'Wird geladen' }),
    ).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Abbrechen' })).toBeDisabled()

    await user.keyboard('{Escape}')
    expect(screen.getByRole('dialog')).toBeInTheDocument()

    const overlay = document.querySelector('[data-slot="drawer-overlay"]')
    if (overlay === null) throw new Error('Overlay nicht gefunden')
    await user.pointer({
      keys: '[MouseLeft]',
      target: overlay,
    })
    expect(screen.getByRole('dialog')).toBeInTheDocument()

    resolveSubmit?.({})
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    })
    expect(zahlungKassiert).toHaveBeenCalled()
  })

  it('zeigt den Tischnamen als Überschrift, das Erhalten-Feld und die Aufrunden-Chips', async () => {
    const user = userEvent.setup()
    renderDrawer()

    await openDrawer(user)

    expect(
      screen.getByRole('heading', { name: tisch.name }),
    ).toBeInTheDocument()

    expect(screen.getByLabelText('Erhalten')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /genau/ })).toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: 'Anderer …' }),
    ).toBeInTheDocument()
    expect(
      screen.queryByLabelText('Zahlbetrag inkl. Trinkgeld'),
    ).not.toBeInTheDocument()
  })

  it('zeigt den Fehler über dem Knopf bis zum nächsten Versuch', async () => {
    const { toast } = await import('sonner')
    const user = userEvent.setup()
    renderDrawer(
      vi
        .fn()
        .mockRejectedValueOnce(new VerbindungsFehler('keine-antwort'))
        .mockReturnValue(
          new Promise<never>(() => {
            /* bleibt pending */
          }),
        ),
    )

    const dialog = await openDrawer(user)
    await user.click(screen.getByRole('button', { name: 'Kassieren' }))

    const meldung = await within(dialog).findByRole('alert')
    expect(meldung).toHaveTextContent(
      'Keine Antwort von der Kasse. Tippe nochmal – es wird nicht doppelt gebucht.',
    )
    expect(meldung.nextElementSibling).toBe(
      screen.getByRole('button', { name: 'Kassieren' }),
    )
    expect(toast.error).not.toHaveBeenCalled()
    expect(dialog).not.toHaveAttribute('data-pending')
    expect(screen.getByRole('button', { name: 'Kassieren' })).toBeEnabled()
    expect(screen.getByRole('button', { name: 'Abbrechen' })).toBeEnabled()

    await user.click(screen.getByRole('button', { name: 'Kassieren' }))
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })
})
