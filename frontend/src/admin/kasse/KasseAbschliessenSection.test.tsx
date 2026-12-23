import { cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it, vi } from 'vitest'

import { ABGESCHLOSSENE_KASSENSITZUNGEN_KEY } from '@/admin/components/reporting/hooks'
import { BackendError } from '@/lib/Backend'
import { FakeBackend } from '@/test/FakeBackend'
import { renderWithBackend } from '@/test/render'

import { KasseAbschliessenSection } from './KasseAbschliessenSection'

afterEach(cleanup)

// Sonst zeigt die Übersicht nach dem ersten Abschluss kurz die Erststart-Liste.
it.each([
  [
    'dem Abschluss',
    () => ({
      ausfallResteAnzahl: 0,
      fehlgeschlagenAnzahl: 0,
      ohneKonfigurationAnzahl: 0,
    }),
  ],
  [
    'einem Retry auf die abgeschlossene Kasse',
    () => {
      throw new BackendError(409, 'kasse_nicht_geoeffnet')
    },
  ],
])(
  'verwirft nach %s die geladene Liste der Abschlüsse',
  async (_fall, antwort) => {
    const user = userEvent.setup()
    const onSuccess = vi.fn<() => void>()
    const { queryClient } = renderWithBackend(
      <KasseAbschliessenSection
        kassensitzungNr={1}
        abschlussUnterbrochen
        onSuccess={onSuccess}
      />,
      new FakeBackend()
        .respond('admin/get-kassenbestand', {
          sollBestandCents: 34000,
          anfangsbestandCents: 34000,
          bareinnahmenCents: 0,
          einlagenCents: 0,
          entnahmenCents: 0,
        })
        .respond('admin/get-live-reporting', null)
        .respond('admin/kasse-abschliessen', antwort),
    )
    queryClient.setQueryData([ABGESCHLOSSENE_KASSENSITZUNGEN_KEY], [])

    await screen.findByText('340,00 €')
    await user.type(screen.getByLabelText('Gezählter Ist-Bestand'), '340')
    await user.click(screen.getByRole('button', { name: /abschließen…$/ }))
    await user.click(
      await screen.findByRole('button', { name: /abschließen$/ }),
    )

    await waitFor(() => {
      expect(onSuccess).toHaveBeenCalledOnce()
    })
    expect(
      queryClient.getQueryData([ABGESCHLOSSENE_KASSENSITZUNGEN_KEY]),
    ).toBeUndefined()
  },
)
