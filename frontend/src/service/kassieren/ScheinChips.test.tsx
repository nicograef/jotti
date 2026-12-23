import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { afterEach, describe, expect, it } from 'vitest'

import { BarzahlungFelder } from './BarzahlungFelder'

afterEach(() => {
  cleanup()
})

function Harness({ gesamtCents }: { gesamtCents: number }) {
  const [erhaltenEuro, setErhaltenEuro] = useState('')
  const [zielbetragEuro, setZielbetragEuro] = useState('')
  const [andererAktiv, setAndererAktiv] = useState(false)
  return (
    <BarzahlungFelder
      gesamtCents={gesamtCents}
      erhaltenEuro={erhaltenEuro}
      onErhaltenEuroChange={setErhaltenEuro}
      zielbetragEuro={zielbetragEuro}
      onZielbetragEuroChange={setZielbetragEuro}
      andererAktiv={andererAktiv}
      onAndererAktivChange={setAndererAktiv}
    />
  )
}

const chips = () =>
  screen
    .getAllByRole('button')
    .filter((button) => button.hasAttribute('aria-pressed'))
    .map((button) => button.textContent.replaceAll('\u00A0', ' '))

describe('ScheinChips', () => {
  it('setzt „Erhalten" mit einem Tipp und zeigt das Rückgeld', async () => {
    const user = userEvent.setup()
    render(<Harness gesamtCents={800} />)

    expect(chips()).toEqual([
      'Passend',
      '10 € · 2,00 € zurück',
      '20 € · 12,00 € zurück',
      '50 € · 42,00 € zurück',
    ])

    const zwanzig = screen.getByRole('button', { name: /^20/ })
    await user.click(zwanzig)
    expect(zwanzig).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByLabelText('Erhalten')).toHaveValue('20,00')
    expect(screen.getByText('Rückgeld').nextElementSibling).toHaveTextContent(
      '12,00 €',
    )

    await user.click(screen.getByRole('button', { name: 'Passend' }))
    expect(zwanzig).toHaveAttribute('aria-pressed', 'false')
    expect(screen.getByLabelText('Erhalten')).toHaveValue('8,00')
    expect(screen.getByText('Rückgeld').nextElementSibling).toHaveTextContent(
      '0,00 €',
    )
  })

  it('rechnet mit Trinkgeld ab dem Zielbetrag', async () => {
    const user = userEvent.setup()
    render(<Harness gesamtCents={5350} />)

    await user.click(screen.getByRole('button', { name: 'Trinkgeld' }))
    await user.click(screen.getByRole('button', { name: 'Anderer …' }))
    // Solange der Zielbetrag unter der Summe liegt, zählt die Summe.
    await user.type(screen.getByLabelText('Zahlbetrag inkl. Trinkgeld'), '6')
    expect(chips().slice(0, 3)).toEqual([
      'Passend',
      '60 € · 6,50 € zurück',
      '100 € · 46,50 € zurück',
    ])

    await user.type(screen.getByLabelText('Zahlbetrag inkl. Trinkgeld'), '0')
    expect(chips().slice(0, 4)).toEqual([
      'Passend',
      '70 € · 10,00 € zurück',
      '80 € · 20,00 € zurück',
      '100 € · 40,00 € zurück',
    ])
  })
})
