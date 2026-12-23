import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { createMemoryRouter } from 'react-router'
import { RouterProvider } from 'react-router/dom'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { BackendSingleton, VerbindungsFehler } from '@/lib/Backend'
import { Seite } from '@/lib/reload'
import { seite } from '@/lib/seitencode'

import { ErrorPage } from './ErrorPage'

afterEach(() => {
  vi.restoreAllMocks()
})

describe('ErrorPage bei fehlendem Seitencode', () => {
  it('lädt erst neu, wenn die Kasse wieder antwortet', async () => {
    const neuLaden = vi.spyOn(Seite, 'neuLaden').mockReturnValue(undefined)
    const post = vi
      .spyOn(BackendSingleton, 'post')
      .mockRejectedValueOnce(new VerbindungsFehler('keine-verbindung'))
      .mockResolvedValue({ version: 'dev' })
    const router = createMemoryRouter([
      {
        path: '/',
        ErrorBoundary: ErrorPage,
        lazy: seite(() =>
          Promise.reject(new TypeError('Failed to fetch module')),
        ),
      },
    ])
    render(<RouterProvider router={router} />)

    const erneut = await screen.findByRole('button', {
      name: 'Erneut versuchen',
    })
    expect(
      screen.getByRole('heading', { name: 'Keine Verbindung zur Kasse' }),
    ).toBeVisible()

    await userEvent.click(erneut)
    expect(post).toHaveBeenCalledTimes(1)
    expect(neuLaden).not.toHaveBeenCalled()

    await userEvent.click(erneut)
    expect(neuLaden).toHaveBeenCalledTimes(1)
  })
})
