import { cleanup, render, screen } from '@testing-library/react'
import type { NavigateFunction } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { testUnbezahltePosition } from '@/test/fixtures'

import { MeinTischCard } from './MeinTischCard'
import type { TischSession, UnbezahltePosition } from './Tisch'

vi.mock('react-router', () => ({
  useNavigate: () => vi.fn<NavigateFunction>(),
}))

afterEach(() => {
  cleanup()
})

function position(positionId: string, eigene: boolean): UnbezahltePosition {
  return testUnbezahltePosition({ positionId, eigene })
}

function tischSession(overrides: Partial<TischSession>): TischSession {
  return {
    tischId: 1,
    tischName: 'Stammtisch',
    saldoCents: 0,
    unbezahltePositionen: [],
    anzahlEigeneOffen: 0,
    ...overrides,
  }
}

// Der Status-Punkt ist das einzige aria-hidden `rounded-full`-Element der Karte.
function statusPunkt(container: HTMLElement): HTMLElement {
  const punkt = container.querySelector('span.rounded-full')
  if (!(punkt instanceof HTMLElement)) {
    throw new Error('Status-Punkt nicht gefunden')
  }
  return punkt
}

describe('MeinTischCard', () => {
  it('zählt offene (unbezahlte) Positionen und hebt die eigenen hervor', () => {
    const state = tischSession({
      saldoCents: 1050,
      unbezahltePositionen: [
        position('p1', true),
        position('p2', false),
        position('p3', true),
      ],
      anzahlEigeneOffen: 2,
    })

    render(<MeinTischCard state={state} />)

    expect(screen.getByText('3 offen · 2 von dir')).toBeInTheDocument()
    expect(screen.queryByText('Alles bezahlt')).not.toBeInTheDocument()
    expect(screen.getByText('Offen')).toBeInTheDocument()
    expect(screen.getByText(/10,50\s*€/)).toBeInTheDocument()
  })

  it('zeigt "Alles bezahlt" ohne unbezahlte Positionen', () => {
    const state = tischSession({ unbezahltePositionen: [] })

    render(<MeinTischCard state={state} />)

    expect(screen.getByText('Alles bezahlt')).toBeInTheDocument()
    expect(screen.queryByText(/offen/)).not.toBeInTheDocument()
  })

  it('färbt den Status-Punkt amber bei eigenen offenen Positionen', () => {
    const state = tischSession({
      unbezahltePositionen: [position('p1', true)],
      anzahlEigeneOffen: 1,
    })

    const { container } = render(<MeinTischCard state={state} />)

    expect(statusPunkt(container)).toHaveClass('bg-amber-500')
  })

  it('färbt den Status-Punkt neutral bei nur fremden offenen Positionen', () => {
    const state = tischSession({
      unbezahltePositionen: [position('p1', false)],
      anzahlEigeneOffen: 0,
    })

    const { container } = render(<MeinTischCard state={state} />)

    expect(statusPunkt(container)).toHaveClass('bg-muted-foreground')
  })

  it('färbt den Status-Punkt grün, wenn alles erledigt ist', () => {
    const state = tischSession({ unbezahltePositionen: [] })

    const { container } = render(<MeinTischCard state={state} />)

    expect(statusPunkt(container)).toHaveClass('bg-green-600')
  })
})
