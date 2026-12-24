import { cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ComponentProps } from 'react'
import type { toast } from 'sonner'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { type Tisch } from '@/admin/components/tische/Tisch'
import { FakeBackend } from '@/test/FakeBackend'
import { refetchAll } from '@/test/refetch'
import { renderWithBackend } from '@/test/render'

import { AdminTablesPage } from './AdminTablesPage'
import { NewTischDialog } from './NewTischDialog'
import { Tische } from './Tische'

vi.mock('sonner', () => ({
  toast: {
    success: vi.fn<typeof toast.success>(),
    error: vi.fn<typeof toast.error>(),
  },
}))

function tisch(overrides: Partial<Tisch> = {}): Tisch {
  return {
    id: 1,
    name: 'Tisch 1',
    status: 'active',
    saldoCents: 0,
    ...overrides,
  }
}

function backend(): FakeBackend {
  return new FakeBackend()
    .respond('admin/activate-tisch', {})
    .respond('admin/deactivate-tisch', {})
}

function renderTische(
  tische: Tisch[],
  onEdit = vi.fn<(tisch: Tisch) => void>(),
) {
  const fake = backend()
  renderWithBackend(
    <Tische
      loading={false}
      tische={tische}
      onEdit={onEdit}
      onStatusChange={vi.fn<() => void>()}
    />,
    fake,
  )
  return fake
}

afterEach(cleanup)

describe('Tische', () => {
  it('renders tische grouped by name prefix with group headings', () => {
    renderTische([
      tisch({ id: 1, name: 'Zelt 1' }),
      tisch({ id: 2, name: 'Zelt 2' }),
      tisch({ id: 3, name: 'Biergarten 1' }),
    ])

    const headings = screen.getAllByRole('heading', { level: 2 })
    expect(headings.map((h) => h.textContent)).toEqual(['Zelt', 'Biergarten'])
    expect(screen.getByText('Zelt 1')).toBeInTheDocument()
    expect(screen.getByText('Biergarten 1')).toBeInTheDocument()
  })

  it('shows the open amount and disables the switch when a tisch has a saldo', () => {
    renderTische([tisch({ id: 1, name: 'Tisch 4', saldoCents: 9850 })])

    expect(screen.getByText('98,50 € offen')).toBeInTheDocument()
    expect(screen.getByRole('switch')).toBeDisabled()
    expect(
      screen.getByText('Erst abrechnen, dann deaktivieren'),
    ).toBeInTheDocument()
  })

  it('deactivates a tisch via its switch', async () => {
    const user = userEvent.setup()
    const fake = renderTische([
      tisch({ id: 7, name: 'Tisch 7', status: 'active' }),
    ])

    await user.click(screen.getByRole('switch', { name: /deaktivieren/i }))

    await waitFor(() => {
      expect(fake.bodies('admin/deactivate-tisch')).toEqual([{ id: 7 }])
    })
  })

  it('opens the edit dialog when a kachel is clicked, not when the switch is toggled', async () => {
    const user = userEvent.setup()
    const onEdit = vi.fn<(tisch: Tisch) => void>()
    const tisch3 = tisch({ id: 3, name: 'Tisch 3' })
    renderTische([tisch3], onEdit)

    await user.click(screen.getByText('Tisch 3'))
    expect(onEdit).toHaveBeenCalledWith(tisch3)

    onEdit.mockClear()
    await user.click(screen.getByRole('switch'))
    expect(onEdit).not.toHaveBeenCalled()
  })
})

async function oeffneDialog(tische: Tisch[]) {
  const user = userEvent.setup()
  const fake = new FakeBackend().respond('admin/create-tisch', { ids: [9] })
  renderWithBackend(
    <NewTischDialog
      tische={tische}
      created={vi.fn<ComponentProps<typeof NewTischDialog>['created']>()}
    />,
    fake,
  )
  await user.click(screen.getByRole('button', { name: 'Neuer Tisch' }))
  return { user, fake }
}

describe('NewTischDialog', () => {
  it('sends only the name for a single tisch', async () => {
    const { user, fake } = await oeffneDialog([])

    await user.type(screen.getByLabelText('Name'), 'Biertisch')
    await user.click(screen.getByRole('button', { name: 'Tisch anlegen' }))

    await waitFor(() => {
      expect(fake.bodies('admin/create-tisch')).toEqual([{ name: 'Biertisch' }])
    })
  })

  it('previews the continued series and sends anzahl', async () => {
    const { user, fake } = await oeffneDialog([
      tisch({ id: 1, name: 'Tisch 20' }),
      tisch({ id: 2, name: 'Tisch 3' }),
      tisch({ id: 3, name: 'Tischlein 90' }),
    ])

    await user.type(screen.getByLabelText('Name'), 'Tisch')
    await user.click(screen.getByRole('switch', { name: 'Mehrere Tische' }))
    expect(
      screen.getByRole('button', { name: 'Tische anlegen' }),
    ).toBeDisabled()
    await user.type(screen.getByLabelText('Anzahl'), '3')

    expect(screen.getByText('Tisch 21 bis Tisch 23')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Tische anlegen' }))

    await waitFor(() => {
      expect(fake.bodies('admin/create-tisch')).toEqual([
        { name: 'Tisch', anzahl: 3 },
      ])
    })
  })

  it('drops the anzahl when the switch goes off again', async () => {
    const { user, fake } = await oeffneDialog([])

    await user.type(screen.getByLabelText('Name'), 'Biertisch')
    const schalter = screen.getByRole('switch', { name: 'Mehrere Tische' })
    await user.click(schalter)
    await user.type(screen.getByLabelText('Anzahl'), '51')
    expect(
      screen.getByRole('button', { name: 'Tische anlegen' }),
    ).toBeDisabled()
    await user.click(schalter)
    await user.click(screen.getByRole('button', { name: 'Tisch anlegen' }))

    await waitFor(() => {
      expect(fake.bodies('admin/create-tisch')).toEqual([{ name: 'Biertisch' }])
    })
  })
})

describe('AdminTablesPage', () => {
  it('names a failed load instead of an empty list, and keeps a loaded list', async () => {
    const fake = new FakeBackend().fail('admin/get-all-tische')
    const { queryClient } = renderWithBackend(<AdminTablesPage />, fake)

    expect(
      await screen.findByText('Tische konnten nicht geladen werden'),
    ).toBeInTheDocument()
    expect(screen.queryByText('Keine Tische vorhanden')).not.toBeInTheDocument()

    fake.respond('admin/get-all-tische', { tische: [] })
    await refetchAll(queryClient)
    expect(screen.getByText('Keine Tische vorhanden')).toBeInTheDocument()

    fake.fail('admin/get-all-tische')
    await refetchAll(queryClient)
    expect(screen.getByText('Keine Tische vorhanden')).toBeInTheDocument()
  })
})
