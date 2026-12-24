import { cleanup, screen } from '@testing-library/react'
import type { ReactElement } from 'react'
import { MemoryRouter } from 'react-router'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'

import { TooltipProvider } from '@/components/ui/tooltip'
import { signIn, signOut } from '@/test/auth'
import { FakeBackend } from '@/test/FakeBackend'
import { refetchAll } from '@/test/refetch'
import { renderWithBackend } from '@/test/render'

import { AdminProductsPage } from './products/AdminProductsPage'
import { AdminTablesPage } from './tables/AdminTablesPage'
import { AdminUsersPage } from './users/AdminUsersPage'

beforeEach(() => {
  signIn({ userId: 1, role: 'admin' })
})

afterEach(() => {
  cleanup()
  signOut()
})

function renderSeite(seite: ReactElement, fake: FakeBackend) {
  return renderWithBackend(
    <MemoryRouter>
      <TooltipProvider>{seite}</TooltipProvider>
    </MemoryRouter>,
    fake.respond('admin/get-druckstationen', { druckstationen: [] }),
  )
}

describe.each([
  {
    Seite: AdminProductsPage,
    endpoint: 'admin/get-all-produkte',
    leer: { produkte: [] },
    fehler: 'Produkte konnten nicht geladen werden',
    leerText: 'Keine Produkte vorhanden',
  },
  {
    Seite: AdminTablesPage,
    endpoint: 'admin/get-all-tische',
    leer: { tische: [] },
    fehler: 'Tische konnten nicht geladen werden',
    leerText: 'Keine Tische vorhanden',
  },
  {
    Seite: AdminUsersPage,
    endpoint: 'admin/get-all-users',
    leer: { users: [] },
    fehler: 'Helfer konnten nicht geladen werden',
    leerText: 'Keine Helfer vorhanden',
  },
])('$fehler', ({ Seite, endpoint, leer, fehler, leerText }) => {
  it('erscheint statt der leeren Liste', async () => {
    renderSeite(<Seite />, new FakeBackend().fail(endpoint))

    expect(await screen.findByText(fehler)).toBeInTheDocument()
    expect(screen.queryByText(leerText)).not.toBeInTheDocument()
    expect(screen.queryByText(/^0 /)).not.toBeInTheDocument()
  })

  it('ersetzt eine geladene Liste nicht', async () => {
    const fake = new FakeBackend().respond(endpoint, leer)
    const { queryClient } = renderSeite(<Seite />, fake)
    await screen.findByText(leerText)

    fake.fail(endpoint)
    await refetchAll(queryClient)

    expect(screen.getByText(leerText)).toBeInTheDocument()
  })
})
