import { useQuery } from '@tanstack/react-query'
import { act, cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { BackendError, VerbindungsFehler } from '@/lib/Backend'
import { SERVICE_ABFRAGE } from '@/lib/queryClient'
import { FakeBackend } from '@/test/FakeBackend'
import { renderWithBackend } from '@/test/render'

import { VerbindungsBanner } from './VerbindungsBanner'

function Abfrage({
  name,
  antwort,
}: {
  name: string
  antwort: () => Promise<string>
}) {
  const { data } = useQuery({
    queryKey: [name],
    queryFn: antwort,
    meta: SERVICE_ABFRAGE,
    retry: false,
  })
  return <p>{data}</p>
}

// Zwei Abfragen, geladen um 11:55 und 11:58; danach scheitern beide an `fehler`.
async function renderNachFehlschlag(fehler: Error) {
  const saldo = vi.fn<() => Promise<string>>(() => Promise.resolve('Saldo alt'))
  const historie = vi.fn<() => Promise<string>>(() =>
    Promise.resolve('Historie alt'),
  )
  const { queryClient } = renderWithBackend(
    <>
      <VerbindungsBanner />
      <Abfrage name="saldo" antwort={saldo} />
      <Abfrage name="historie" antwort={historie} />
    </>,
    new FakeBackend(),
  )
  await screen.findByText('Saldo alt')
  await screen.findByText('Historie alt')
  act(() => {
    queryClient.setQueryData(['saldo'], 'Saldo alt', {
      updatedAt: new Date(2026, 5, 8, 11, 58).getTime(),
    })
    queryClient.setQueryData(['historie'], 'Historie alt', {
      updatedAt: new Date(2026, 5, 8, 11, 55).getTime(),
    })
  })
  expect(screen.queryByRole('status')).not.toBeInTheDocument()

  saldo.mockRejectedValue(fehler)
  historie.mockRejectedValue(fehler)
  await act(() => queryClient.refetchQueries())
  return { saldo, historie }
}

beforeEach(() => {
  vi.spyOn(console, 'error').mockImplementation(() => undefined)
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

describe('VerbindungsBanner', () => {
  it.each([
    [
      new VerbindungsFehler('keine-verbindung'),
      'Keine Verbindung – Stand von 11:55',
    ],
    [
      new VerbindungsFehler('keine-antwort'),
      'Keine Verbindung – Stand von 11:55',
    ],
    [
      new BackendError(500, 'internal_server_error'),
      'Aktualisieren fehlgeschlagen – Stand von 11:55',
    ],
  ])('nennt bei %s den ältesten Stand', async (fehler, text) => {
    await renderNachFehlschlag(fehler)

    expect(await screen.findByText(text)).toBeInTheDocument()
    expect(screen.getByText('Saldo alt')).toBeInTheDocument()
  })

  it('lädt mit einem Tipp alles neu', async () => {
    const user = userEvent.setup()
    const { saldo, historie } = await renderNachFehlschlag(
      new VerbindungsFehler('keine-verbindung'),
    )
    saldo.mockResolvedValue('Saldo neu')
    historie.mockResolvedValue('Historie neu')

    await user.click(
      await screen.findByRole('button', { name: 'Erneut versuchen' }),
    )

    expect(await screen.findByText('Saldo neu')).toBeInTheDocument()
    expect(await screen.findByText('Historie neu')).toBeInTheDocument()
    await waitFor(() => {
      expect(screen.queryByRole('status')).not.toBeInTheDocument()
    })
  })
})
