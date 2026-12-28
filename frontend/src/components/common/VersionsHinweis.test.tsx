import { cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { Dialog, DialogContent, DialogTitle } from '@/components/ui/dialog'
import { RELOAD_VERMERK_SCHLUESSEL } from '@/hooks/use-versions-guard'
import { Seite } from '@/lib/reload'
import { CLIENT_VERSION } from '@/lib/version'
import { VorgangsRegisterSingleton } from '@/lib/VorgangsRegister'
import { FakeBackend } from '@/test/FakeBackend'
import { renderWithBackend } from '@/test/render'

import { VersionsHinweis } from './VersionsHinweis'

// The test build runs as release v1.2.3 (vitest.config.ts); /health reports `serverVersion`.
let serverVersion = CLIENT_VERSION

// Waits until /health has answered, so the guard has decided on its state.
async function renderHinweis(
  umgebung: (hinweis: ReactNode) => ReactNode = (hinweis) => hinweis,
) {
  const backend = new FakeBackend().respond('health', () => ({
    version: serverVersion,
  }))
  const { queryClient } = renderWithBackend(
    <>{umgebung(<VersionsHinweis />)}</>,
    backend,
  )
  await waitFor(() => {
    expect(backend.bodies('health')).toHaveLength(1)
    expect(queryClient.isFetching()).toBe(0)
  })
}

function wartet() {
  serverVersion = 'v1.2.4'
  VorgangsRegisterSingleton.anmelden()
}

// A reload that already aimed at the server release brought no new bundle.
function gebremst() {
  serverVersion = 'v1.2.4'
  sessionStorage.setItem(RELOAD_VERMERK_SCHLUESSEL, 'v1.2.4')
}

let neuLaden: ReturnType<typeof vi.spyOn>

// Vitest verarbeitet kein CSS. Ohne diese Deklaration von `pointer-events-auto` sähe kein
// Test, ob der Hinweis neben einem offenen Modal bedienbar bleibt.
const tailwindErsatz = document.createElement('style')
tailwindErsatz.textContent = '.pointer-events-auto { pointer-events: auto }'
document.head.append(tailwindErsatz)

beforeEach(() => {
  serverVersion = CLIENT_VERSION
  sessionStorage.clear()
  VorgangsRegisterSingleton.zuruecksetzen()
  neuLaden = vi.spyOn(Seite, 'neuLaden').mockImplementation(() => undefined)
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

describe('VersionsHinweis', () => {
  it('bleibt aus, solange der Guard keinen Anlass sieht', async () => {
    await renderHinweis()

    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('bleibt während des Reloads aus', async () => {
    serverVersion = 'v1.2.4'

    await renderHinweis()

    expect(neuLaden).toHaveBeenCalledTimes(1)

    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('erklärt beim Warten, was den Reload noch aufhält', async () => {
    wartet()

    await renderHinweis()

    expect(screen.getByRole('alert')).toHaveTextContent(
      'Der Server läuft mit einer anderen Version als diese Seite. Bitte den laufenden Vorgang abschließen oder verwerfen — danach lädt sich die Seite von selbst neu.',
    )
    // Die Seite lädt von selbst neu.
    expect(screen.queryByRole('button')).toBeNull()
  })

  // Gebremst lädt dieser Client nicht mehr von selbst.
  it('verspricht gebremst kein automatisches Neuladen mehr', async () => {
    gebremst()

    await renderHinweis()

    expect(screen.getByRole('alert')).toHaveTextContent(
      'Der Server läuft mit einer anderen Version als diese Seite. Das automatische Neuladen hat nicht geklappt — bitte von Hand neu laden.',
    )
  })

  it('lädt gebremst auf Knopfdruck neu', async () => {
    gebremst()

    await renderHinweis()
    await userEvent.click(
      screen.getByRole('button', { name: 'Jetzt neu laden' }),
    )

    expect(neuLaden).toHaveBeenCalledTimes(1)
  })

  // Ein modaler Dialog sperrte genau die Bedienung aus, auf die der Hinweis wartet.
  it('lässt den laufenden Vorgang weiter bedienen und ist nicht wegklickbar', async () => {
    wartet()
    const kassieren = vi.fn<() => void>()

    await renderHinweis((hinweis) => (
      <div>
        {hinweis}
        <button onClick={kassieren}>Kassieren</button>
      </div>
    ))

    await userEvent.keyboard('{Escape}')
    await userEvent.click(screen.getByRole('button', { name: 'Kassieren' }))

    expect(kassieren).toHaveBeenCalledTimes(1)
    expect(screen.getByRole('alert')).toBeInTheDocument()
  })

  // Radix disables the page outside an open modal (`body { pointer-events: none }`) and sets
  // `aria-hidden` there, hence `hidden` in the role query.
  it('bleibt gebremst auch neben einem offenen Modal bedienbar', async () => {
    gebremst()

    await renderHinweis((hinweis) => (
      <>
        {hinweis}
        <Dialog open>
          <DialogContent>
            <DialogTitle>Zählhilfe</DialogTitle>
          </DialogContent>
        </Dialog>
      </>
    ))
    await userEvent.click(
      screen.getByRole('button', { name: 'Jetzt neu laden', hidden: true }),
    )

    expect(neuLaden).toHaveBeenCalledTimes(1)
  })
})
