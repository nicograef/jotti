import { cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { at } from '@/test/at'
import { FakeBackend } from '@/test/FakeBackend'
import { renderWithBackend } from '@/test/render'

import { LaufenderBetriebSection } from './LaufenderBetriebSection'

function backend(): FakeBackend {
  return new FakeBackend()
    .respond('admin/get-kassenbestand', {
      sollBestandCents: 34000,
      anfangsbestandCents: 15000,
      bareinnahmenCents: 17000,
      einlagenCents: 3000,
      entnahmenCents: 1000,
    })
    .respond('admin/get-geldtransit-liste', [])
    .respond('admin/geldtransit-buchen', {})
}

afterEach(() => {
  cleanup()
})

describe('LaufenderBetriebSection', () => {
  it('öffnet über „Geld entnehmen" den Dialog mit vorbelegter Richtung und bucht', async () => {
    const fake = backend()
    const user = userEvent.setup()
    renderWithBackend(
      <LaufenderBetriebSection
        kassensitzungNr={12}
        buchenMoeglich
        onBuchung={vi.fn<() => void>()}
      />,
      fake,
    )

    await user.click(
      await screen.findByRole('button', { name: 'Geld entnehmen' }),
    )

    expect(
      screen.getByRole('heading', { name: 'Geld entnehmen' }),
    ).toBeInTheDocument()

    await user.type(screen.getByLabelText('Betrag'), '30,00')
    await user.type(screen.getByLabelText('Kommentar'), 'Getränke-Nachkauf')
    const dialogButtons = screen.getAllByRole('button', {
      name: 'Geld entnehmen',
    })
    await user.click(at(dialogButtons, -1))

    await waitFor(() => {
      expect(fake.bodies('admin/geldtransit-buchen')).toEqual([
        {
          geldtransitId: expect.any(String) as unknown,
          richtung: 'entnahme',
          betragCents: 3000,
          kommentar: 'Getränke-Nachkauf',
        },
      ])
    })
  })
})
