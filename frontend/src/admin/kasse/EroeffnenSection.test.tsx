import type { QueryClient } from '@tanstack/react-query'
import { cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { TSE_STATUS_KEY } from '@/admin/components/tse/hooks'
import { BackendError } from '@/lib/Backend'
import { FakeBackend } from '@/test/FakeBackend'
import { renderWithBackend } from '@/test/render'

import { EroeffnenSection } from './EroeffnenSection'

function backend({
  tseKonfiguriert,
  tseUmgebung = 'LIVE',
}: {
  tseKonfiguriert: boolean
  tseUmgebung?: 'TEST' | 'LIVE'
}): FakeBackend {
  return new FakeBackend()
    .respond('admin/get-tse-status', {
      umgebung: tseUmgebung,
      istKonfiguriert: tseKonfiguriert,
    })
    .respond('admin/kassensitzung-eroeffnen', { zNr: 1 })
}

// Waits for a query whose data leaves no visible trace in the UI.
async function geladen(queryClient: QueryClient, key: string) {
  await waitFor(() => {
    expect(queryClient.getQueryState([key])?.status).toBe('success')
  })
}

async function renderEroeffnen(fake: FakeBackend) {
  const { queryClient } = renderWithBackend(
    <EroeffnenSection onSuccess={vi.fn<() => void>()} />,
    fake,
  )
  await geladen(queryClient, TSE_STATUS_KEY)
}

afterEach(() => {
  cleanup()
})

describe('EroeffnenSection', () => {
  it('fragt ohne TSE-Konfiguration nach; Abbrechen eröffnet nicht, Bestätigen eröffnet', async () => {
    const fake = backend({ tseKonfiguriert: false })
    const user = userEvent.setup()
    await renderEroeffnen(fake)

    await user.type(screen.getByLabelText('Bezeichnung'), 'Sommerfest Tag 1')
    await user.type(screen.getByLabelText('Anfangsbestand'), '150,00')
    await user.click(screen.getByRole('button', { name: 'Kassentag eröffnen' }))

    expect(screen.getByText('Keine TSE konfiguriert')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Abbrechen' }))
    expect(fake.bodies('admin/kassensitzung-eroeffnen')).toEqual([])

    await user.click(screen.getByRole('button', { name: 'Kassentag eröffnen' }))
    await user.click(screen.getByRole('button', { name: 'Trotzdem eröffnen' }))
    await waitFor(() => {
      expect(fake.bodies('admin/kassensitzung-eroeffnen')).toEqual([
        { bezeichnung: 'Sommerfest Tag 1', betragCents: 15000 },
      ])
    })
  })

  it('eröffnet mit konfigurierter TSE direkt ohne Dialog', async () => {
    const fake = backend({ tseKonfiguriert: true })
    const user = userEvent.setup()
    await renderEroeffnen(fake)

    await user.type(screen.getByLabelText('Bezeichnung'), 'Sommerfest Tag 1')
    await user.type(screen.getByLabelText('Anfangsbestand'), '150,00')
    await user.click(screen.getByRole('button', { name: 'Kassentag eröffnen' }))

    expect(screen.queryByText('Keine TSE konfiguriert')).not.toBeInTheDocument()
    await waitFor(() => {
      expect(fake.bodies('admin/kassensitzung-eroeffnen')).toEqual([
        { bezeichnung: 'Sommerfest Tag 1', betragCents: 15000 },
      ])
    })
  })

  it('fragt bei einer TSE in der Test-Umgebung nach', async () => {
    const fake = backend({ tseKonfiguriert: true, tseUmgebung: 'TEST' })
    const user = userEvent.setup()
    await renderEroeffnen(fake)

    await user.type(screen.getByLabelText('Bezeichnung'), 'Sommerfest Tag 1')
    await user.click(screen.getByRole('button', { name: 'Kassentag eröffnen' }))

    expect(
      screen.getByText('TSE läuft in der Test-Umgebung'),
    ).toBeInTheDocument()
    expect(fake.bodies('admin/kassensitzung-eroeffnen')).toEqual([])
  })

  it.each([
    [
      'einer gescheiterten Abfrage',
      () => {
        throw new BackendError(400, 'test_fehler')
      },
    ],
    [
      'einer nicht lesbaren Umgebung',
      () => ({ umgebung: '', istKonfiguriert: true }),
    ],
  ])(
    'fragt nach %s des TSE-Status nach und eröffnet auf Wunsch',
    async (_fall, status) => {
      const fake = backend({ tseKonfiguriert: true }).respond(
        'admin/get-tse-status',
        status,
      )
      const user = userEvent.setup()
      const { queryClient } = renderWithBackend(
        <EroeffnenSection onSuccess={vi.fn<() => void>()} />,
        fake,
      )
      await waitFor(() => {
        expect(queryClient.isFetching()).toBe(0)
      })

      await user.type(screen.getByLabelText('Bezeichnung'), 'Sommerfest Tag 1')
      await user.click(
        screen.getByRole('button', { name: 'Kassentag eröffnen' }),
      )
      expect(screen.getByText('TSE-Status unbekannt')).toBeInTheDocument()
      expect(fake.bodies('admin/kassensitzung-eroeffnen')).toEqual([])

      await user.click(
        screen.getByRole('button', { name: 'Trotzdem eröffnen' }),
      )
      await waitFor(() => {
        expect(fake.bodies('admin/kassensitzung-eroeffnen')).toHaveLength(1)
      })
    },
  )

  it('wartet mit dem Eröffnen auf den TSE-Status', () => {
    renderWithBackend(
      <EroeffnenSection onSuccess={vi.fn<() => void>()} />,
      backend({ tseKonfiguriert: true }).respond(
        'admin/get-tse-status',
        () => new Promise<never>(() => undefined),
      ),
    )

    expect(
      screen.getByRole('button', { name: 'Kassentag eröffnen' }),
    ).toBeDisabled()
  })

  it('eröffnet mit 0 € Anfangsbestand (kein Wechselgeld)', async () => {
    const fake = backend({ tseKonfiguriert: true })
    const user = userEvent.setup()
    await renderEroeffnen(fake)

    await user.type(screen.getByLabelText('Bezeichnung'), 'Sommerfest')
    await user.type(screen.getByLabelText('Anfangsbestand'), '0,00')
    await user.click(screen.getByRole('button', { name: 'Kassentag eröffnen' }))

    await waitFor(() => {
      expect(fake.bodies('admin/kassensitzung-eroeffnen')).toEqual([
        { bezeichnung: 'Sommerfest', betragCents: 0 },
      ])
    })
  })

  it('akzeptiert Standardwert 0 € (leeres Betrag-Feld) ohne Validierungsfehler', async () => {
    const fake = backend({ tseKonfiguriert: true })
    const user = userEvent.setup()
    await renderEroeffnen(fake)

    await user.type(screen.getByLabelText('Bezeichnung'), 'Sommerfest')
    await user.click(screen.getByRole('button', { name: 'Kassentag eröffnen' }))

    expect(
      screen.queryByText('Betrag muss mindestens 0 Cent sein.'),
    ).not.toBeInTheDocument()
    await waitFor(() => {
      expect(fake.bodies('admin/kassensitzung-eroeffnen')).toEqual([
        { bezeichnung: 'Sommerfest', betragCents: 0 },
      ])
    })
  })
})
