import { act, cleanup, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { UserRole } from '@/lib/identity'
import { signIn, signOut } from '@/test/auth'
import { FakeBackend } from '@/test/FakeBackend'
import { renderWithBackend } from '@/test/render'

import { KassenstatusBanner } from './KassenstatusBanner'

afterEach(() => {
  vi.useRealTimers()
  cleanup()
  signOut()
})

function renderBanner(role: UserRole, status: string) {
  signIn({ role })
  const fake = new FakeBackend().respond('service/get-kassenstatus', { status })
  renderWithBackend(
    <MemoryRouter>
      <KassenstatusBanner />
    </MemoryRouter>,
    fake,
  )
  return fake
}

describe('KassenstatusBanner', () => {
  it.each<[UserRole, string, string]>([
    [
      'service',
      'geschlossen',
      'Die Kasse ist noch geschlossen. Bitte beim Admin melden.',
    ],
    [
      'serviceleitung',
      'wird_abgeschlossen',
      'Die Kasse wird gerade abgeschlossen. Neue Buchungen sind nicht möglich.',
    ],
  ])('zeigt %s bei %s den Hinweis ohne Link', async (role, status, text) => {
    renderBanner(role, status)

    expect(await screen.findByText(text)).toBeInTheDocument()
    expect(screen.queryByRole('link')).not.toBeInTheDocument()
  })

  it.each([
    ['geschlossen', 'Die Kasse ist noch geschlossen.'],
    [
      'wird_abgeschlossen',
      'Die Kasse wird gerade abgeschlossen. Neue Buchungen sind nicht möglich.',
    ],
  ])('zeigt Admins bei %s den Link zum Kassentag', async (status, text) => {
    renderBanner('admin', status)

    expect(await screen.findByText(text)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Zum Kassentag' })).toHaveAttribute(
      'href',
      '/admin/kasse',
    )
  })

  it('verschwindet innerhalb von 30 s nach dem Eröffnen', async () => {
    vi.useFakeTimers()
    const fake = renderBanner('service', 'geschlossen')
    await act(() => vi.advanceTimersByTimeAsync(10))
    expect(screen.getByRole('status')).toBeInTheDocument()

    fake.respond('service/get-kassenstatus', { status: 'offen' })
    await act(() => vi.advanceTimersByTimeAsync(30_000))
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
  })
})
