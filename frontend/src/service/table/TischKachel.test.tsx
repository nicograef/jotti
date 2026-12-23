import { cleanup, render, screen } from '@testing-library/react'
import type { NavigateFunction } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { AktiverTisch } from './Tisch'
import { TischKachel } from './TischKachel'

vi.mock('react-router', () => ({
  useNavigate: () => vi.fn<NavigateFunction>(),
}))

afterEach(() => {
  cleanup()
})

describe('TischKachel', () => {
  it.each<{
    fall: string
    tisch: Partial<AktiverTisch>
    name: RegExp
    punkt: boolean
  }>([
    {
      fall: 'eigene offene Positionen',
      tisch: { saldoCents: 1000, anzahlEigeneOffen: 2 },
      name: /^Tisch 1, 10,00\s€ offen, 2 von dir$/,
      punkt: true,
    },
    {
      fall: 'nur fremde offene Positionen',
      tisch: { saldoCents: 1000 },
      name: /^Tisch 1, 10,00\s€ offen$/,
      punkt: false,
    },
    { fall: 'nichts offen', tisch: {}, name: /^Tisch 1$/, punkt: false },
  ])('$fall', ({ tisch, name, punkt }) => {
    const { container } = render(
      <TischKachel
        tisch={{
          id: 1,
          name: 'Tisch 1',
          saldoCents: 0,
          anzahlEigeneOffen: 0,
          ...tisch,
        }}
      />,
    )

    expect(screen.getByRole('button', { name })).toBeInTheDocument()
    expect(container.querySelector('[data-slot="eigene-offen"]') !== null).toBe(
      punkt,
    )
  })
})
