import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { VorgangsRegisterSingleton } from '@/lib/VorgangsRegister'

import { ZaehlhilfeDialog } from './ZaehlhilfeDialog'

beforeEach(() => {
  VorgangsRegisterSingleton.zuruecksetzen()
})

afterEach(() => {
  cleanup()
})

describe('ZaehlhilfeDialog', () => {
  it('summiert Stückzahlen je Nennwert live und übernimmt die Summe', async () => {
    const user = userEvent.setup()
    const onUebernehmen = vi.fn<(summeCents: number) => void>()
    const onOpenChange = vi.fn<(open: boolean) => void>()
    render(
      <ZaehlhilfeDialog
        open
        onOpenChange={onOpenChange}
        onUebernehmen={onUebernehmen}
      />,
    )

    // 2×50 € (10000) + 3×2 € (600) + 5×20 ct (100) = 10700 → 107,00 €.
    await user.type(screen.getByLabelText('50 €'), '2')
    await user.type(screen.getByLabelText('2 €'), '3')
    await user.type(screen.getByLabelText('20 ct'), '5')

    expect(screen.getByTestId('zaehlhilfe-summe')).toHaveTextContent('107,00 €')

    await user.click(screen.getByRole('button', { name: 'Übernehmen' }))

    expect(onUebernehmen).toHaveBeenCalledWith(10700)
    expect(onOpenChange).toHaveBeenCalledWith(false)
  })

  it('übernimmt erst nach einer Eingabe; eine gezählte Null gilt', async () => {
    const user = userEvent.setup()
    const onUebernehmen = vi.fn<(summeCents: number) => void>()
    render(
      <ZaehlhilfeDialog
        open
        onOpenChange={vi.fn<(open: boolean) => void>()}
        onUebernehmen={onUebernehmen}
      />,
    )
    const uebernehmen = screen.getByRole('button', { name: 'Übernehmen' })
    expect(uebernehmen).toBeDisabled()

    const feld = screen.getByLabelText('50 €')
    await user.type(feld, '0')
    expect(feld).toHaveValue('0')
    expect(uebernehmen).toBeEnabled()

    await user.clear(feld)
    expect(uebernehmen).toBeDisabled()

    await user.type(feld, '0')
    await user.click(uebernehmen)
    expect(onUebernehmen).toHaveBeenCalledWith(0)
  })

  it('zeigt ohne Eingaben die Summe 0,00 €', () => {
    render(
      <ZaehlhilfeDialog
        open
        onOpenChange={vi.fn<(open: boolean) => void>()}
        onUebernehmen={vi.fn<(summeCents: number) => void>()}
      />,
    )

    expect(screen.getByTestId('zaehlhilfe-summe')).toHaveTextContent('0,00 €')
  })

  it('nutzt Text-Felder ohne native Number-Spinner', () => {
    render(
      <ZaehlhilfeDialog
        open
        onOpenChange={vi.fn<(open: boolean) => void>()}
        onUebernehmen={vi.fn<(summeCents: number) => void>()}
      />,
    )

    // type="number" zeigt native Spinner-Pfeile; deshalb Text-Feld mit
    // numerischer Tastatur (wie EuroInput).
    const feld = screen.getByLabelText('50 €')
    expect(feld).toHaveAttribute('type', 'text')
    expect(feld).toHaveAttribute('inputmode', 'numeric')
  })
})

describe('ZaehlhilfeDialog im Vorgangs-Register', () => {
  it('meldet eine begonnene Zählung und gibt sie beim Schließen frei', async () => {
    const user = userEvent.setup()
    const { rerender } = render(
      <ZaehlhilfeDialog
        open
        onOpenChange={vi.fn<(open: boolean) => void>()}
        onUebernehmen={vi.fn<(summeCents: number) => void>()}
      />,
    )

    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)

    await user.type(screen.getByLabelText('50 €'), '2')
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(1)

    // Ein zweiter Nennwert ist dieselbe Zählung, kein zweiter Vorgang.
    await user.type(screen.getByLabelText('2 €'), '3')
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(1)

    rerender(
      <ZaehlhilfeDialog
        open={false}
        onOpenChange={vi.fn<(open: boolean) => void>()}
        onUebernehmen={vi.fn<(summeCents: number) => void>()}
      />,
    )
    expect(VorgangsRegisterSingleton.anzahlOffen()).toBe(0)
  })
})
