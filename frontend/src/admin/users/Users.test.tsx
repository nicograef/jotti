import { cleanup, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { toast } from 'sonner'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { type User } from '@/admin/components/benutzer/User'
import { signIn, signOut } from '@/test/auth'
import { FakeBackend } from '@/test/FakeBackend'
import { refetchAll } from '@/test/refetch'
import { renderWithBackend } from '@/test/render'

import { AdminUsersPage } from './AdminUsersPage'
import { Users } from './Users'

vi.mock('sonner', () => ({
  toast: {
    success: vi.fn<typeof toast.success>(),
    error: vi.fn<typeof toast.error>(),
  },
}))

// The own account comes from the auth singleton; in the test the userId is 1.
beforeEach(() => {
  signIn({ userId: 1, role: 'admin' })
})

function user(overrides: Partial<User> = {}): User {
  return {
    id: 2,
    name: 'Sophie Renz',
    username: 'sophie',
    role: 'service',
    status: 'active',
    ...overrides,
  }
}

function backend(): FakeBackend {
  return new FakeBackend()
    .respond('admin/activate-user', {})
    .respond('admin/deactivate-user', {})
    .respond('admin/delete-user', {})
}

function renderUsers(
  users: User[],
  overrides: Partial<Parameters<typeof Users>[0]> = {},
) {
  const fake = backend()
  const onResetPassword = vi
    .fn<(userId: number) => Promise<void>>()
    .mockResolvedValue(undefined)
  renderWithBackend(
    <Users
      loading={false}
      users={users}
      onEdit={vi.fn<(user: User) => void>()}
      onStatusChange={vi.fn<() => void>()}
      onResetPassword={onResetPassword}
      onDeleted={vi.fn<() => void>()}
      {...overrides}
    />,
    fake,
  )
  return { fake, onResetPassword }
}

afterEach(() => {
  cleanup()
  signOut()
})

describe('Users', () => {
  it('renders labelled role badges instead of star symbols', () => {
    renderUsers([
      user({ id: 2, name: 'Nadine Admin', role: 'admin' }),
      user({ id: 3, name: 'Sophie Renz', role: 'serviceleitung' }),
      user({ id: 4, name: 'Felix Maier', role: 'service' }),
    ])

    expect(screen.getByText('Admin')).toBeInTheDocument()
    expect(screen.getByText('Serviceleitung')).toBeInTheDocument()
    expect(screen.getByText('Service')).toBeInTheDocument()
  })

  it('marks the own account with "das bist du" and offers no delete in its menu', async () => {
    const u = userEvent.setup()
    renderUsers([user({ id: 1, name: 'Ich Selbst', role: 'admin' })])

    expect(screen.getByText('das bist du')).toBeInTheDocument()

    await u.click(screen.getByRole('button', { name: 'Weitere Aktionen' }))
    const menu = screen.getByRole('menu')
    expect(
      within(menu).getByRole('menuitem', { name: /Passwort zurücksetzen/ }),
    ).toBeInTheDocument()
    expect(
      within(menu).queryByRole('menuitem', { name: /Löschen/ }),
    ).not.toBeInTheDocument()
  })

  it('offers delete for other accounts', async () => {
    const u = userEvent.setup()
    renderUsers([user({ id: 5, name: 'Felix Maier' })])

    await u.click(screen.getByRole('button', { name: 'Weitere Aktionen' }))
    const menu = screen.getByRole('menu')
    expect(
      within(menu).getByRole('menuitem', { name: /Löschen/ }),
    ).toBeInTheDocument()
  })

  it('keeps the delete dialog open when deleting fails, for a retry', async () => {
    const u = userEvent.setup()
    const { fake } = renderUsers([user({ id: 5, name: 'Felix Maier' })])
    fake.fail('admin/delete-user')

    await u.click(screen.getByRole('button', { name: 'Weitere Aktionen' }))
    await u.click(screen.getByRole('menuitem', { name: /Löschen/ }))
    await u.click(screen.getByRole('button', { name: 'Löschen' }))
    await waitFor(() => {
      expect(toast.error).toHaveBeenCalled()
    })
    expect(screen.getByRole('alertdialog')).toBeInTheDocument()

    fake.respond('admin/delete-user', {})
    await u.click(screen.getByRole('button', { name: 'Löschen' }))
    await waitFor(() => {
      expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument()
    })
    expect(fake.bodies('admin/delete-user')).toEqual([{ id: 5 }, { id: 5 }])
  })

  it('reaches password reset via the row menu', async () => {
    const u = userEvent.setup()
    const { onResetPassword } = renderUsers([
      user({ id: 5, name: 'Felix Maier' }),
    ])

    await u.click(screen.getByRole('button', { name: 'Weitere Aktionen' }))
    await u.click(
      screen.getByRole('menuitem', { name: /Passwort zurücksetzen/ }),
    )

    expect(onResetPassword).toHaveBeenCalledWith(5)
  })

  it('locks the status switch on the own account', () => {
    renderUsers([user({ id: 1, name: 'Ich Selbst', role: 'admin' })])

    expect(screen.getByRole('switch', { name: /deaktivieren/i })).toBeDisabled()
  })

  it('deactivates a user via the status switch', async () => {
    const u = userEvent.setup()
    const { fake } = renderUsers([
      user({ id: 7, name: 'Felix Maier', status: 'active' }),
    ])

    await u.click(screen.getByRole('switch', { name: /deaktivieren/i }))

    expect(fake.bodies('admin/deactivate-user')).toEqual([{ id: 7 }])
  })
})

describe('AdminUsersPage', () => {
  it('names a failed load instead of an empty list, and keeps a loaded list', async () => {
    const fake = new FakeBackend().fail('admin/get-all-users')
    const { queryClient } = renderWithBackend(<AdminUsersPage />, fake)

    expect(
      await screen.findByText('Helfer konnten nicht geladen werden'),
    ).toBeInTheDocument()
    expect(screen.queryByText('Keine Helfer vorhanden')).not.toBeInTheDocument()

    fake.respond('admin/get-all-users', { users: [] })
    await refetchAll(queryClient)
    expect(screen.getByText('Keine Helfer vorhanden')).toBeInTheDocument()

    fake.fail('admin/get-all-users')
    await refetchAll(queryClient)
    expect(screen.getByText('Keine Helfer vorhanden')).toBeInTheDocument()
  })
})
