import { cleanup, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it } from 'vitest'

import type { TSESetupBefund } from '@/admin/components/tse/TSEBackend'
import { FakeBackend } from '@/test/FakeBackend'
import { renderWithBackend } from '@/test/render'

import { TSEEinrichtungPage } from './TSEEinrichtungPage'

const MANUELL = { name: 'Manuelle Konfiguration (Experten)' }

afterEach(() => {
  cleanup()
})

async function pruefeKonto(befund: TSESetupBefund) {
  const user = userEvent.setup()
  renderWithBackend(
    <TSEEinrichtungPage />,
    new FakeBackend()
      .respond('admin/tse-setup-pruefen', befund)
      .respond('admin/get-tse-konfiguration', {
        apiKeyGesetzt: false,
        apiSecretGesetzt: false,
        tssId: '',
        clientId: '',
        istKonfiguriert: false,
      })
      .respond('admin/tse-einrichten', {
        tssId: 'tss-1',
        clientId: 'client-1',
        puk: '',
        adminPin: '',
        umgebung: 'TEST',
      })
      .respond('admin/test-tse-verbindung', {
        umgebung: 'TEST',
        tssState: 'INITIALIZED',
        clientState: 'REGISTERED',
        clientSerialNumber: 'fremd-1',
        seriennummerKorrekt: false,
        signiertfaehig: false,
      }),
  )
  expect(screen.getByRole('button', MANUELL)).toHaveAttribute(
    'aria-expanded',
    'false',
  )

  await user.type(screen.getByLabelText('API-Key'), 'key')
  await user.type(screen.getByLabelText('API-Secret'), 'secret')
  await user.click(screen.getByRole('button', { name: 'fiskaly-Konto prüfen' }))
  await screen.findByRole('button', { name: 'Andere Zugangsdaten' })
  return user
}

describe('TSEEinrichtungPage', () => {
  it('blendet die manuelle Konfiguration während der Einrichtung aus', async () => {
    const user = await pruefeKonto({
      umgebung: 'TEST',
      vorhandeneTss: [],
      neuanlageMoeglich: true,
    })
    expect(screen.queryByRole('button', MANUELL)).not.toBeInTheDocument()

    await user.click(
      screen.getByRole('button', { name: 'Andere Zugangsdaten' }),
    )
    expect(screen.getByRole('button', MANUELL)).toBeInTheDocument()
  })

  it('lässt sie stehen, wenn die vorhandene TSE nicht übernehmbar ist', async () => {
    await pruefeKonto({
      umgebung: 'LIVE',
      vorhandeneTss: [
        {
          id: 'tss-1',
          state: 'DISABLED',
          passenderClient: null,
          uebernehmbar: false,
          einsatzbereit: false,
          pinErforderlich: false,
        },
      ],
      neuanlageMoeglich: false,
    })
    expect(
      screen.getByText('TSE in nicht übernehmbarem Zustand'),
    ).toBeInTheDocument()
    expect(screen.getByRole('button', MANUELL)).toBeInTheDocument()
  })

  it('zeigt sie wieder, wenn der Verbindungstest Auffälligkeiten meldet', async () => {
    const user = await pruefeKonto({
      umgebung: 'TEST',
      vorhandeneTss: [],
      neuanlageMoeglich: true,
    })
    await user.click(screen.getByRole('button', { name: 'TSE einrichten' }))
    const abschliessen = await screen.findByRole('button', {
      name: 'Verbindung testen & abschließen',
    })
    expect(screen.queryByRole('button', MANUELL)).not.toBeInTheDocument()

    await user.click(abschliessen)
    await screen.findByText('Verbindung mit Auffälligkeiten')
    expect(screen.getByRole('button', MANUELL)).toBeInTheDocument()
  })
})
