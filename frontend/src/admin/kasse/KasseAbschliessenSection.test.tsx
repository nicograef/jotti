import { cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router'
import { afterEach, expect, it, vi } from 'vitest'

import { ABGESCHLOSSENE_KASSENSITZUNGEN_KEY } from '@/admin/components/reporting/hooks'
import type { LiveReportingData } from '@/admin/components/reporting/types'
import { BackendError } from '@/lib/Backend'
import { FakeBackend } from '@/test/FakeBackend'
import { refetchAll } from '@/test/refetch'
import { renderWithBackend } from '@/test/render'

import { KasseAbschliessenSection } from './KasseAbschliessenSection'

function backend(): FakeBackend {
  return new FakeBackend().respond('admin/get-kassenbestand', {
    sollBestandCents: 34000,
    anfangsbestandCents: 34000,
    bareinnahmenCents: 0,
    einlagenCents: 0,
    entnahmenCents: 0,
  })
}

const offenerTisch: LiveReportingData = {
  bezeichnung: 'Sommerfest',
  datum: '2026-07-11',
  offeneTische: [{ tischId: 1, tischName: 'Tisch 1', saldoCents: 25000 }],
  offeneSaldiCents: 25000,
  summary: {
    gesamtUmsatzCents: 0,
    gesamtBestellungenCents: 25000,
    gesamtStornierungenCents: 0,
    geldtransitCents: 0,
    anzahlBestellungen: 1,
    anzahlStornierungen: 0,
    anzahlDirektverkaeufe: 0,
    direktverkaufUmsatzCents: 0,
    anzahlPfandrueckgaben: 0,
    pfandrueckgabenCents: 0,
  },
  breakdowns: { servicekraefte: [] },
  stornierungen: [],
  produktStatistik: [],
}

afterEach(cleanup)

// Die alten Tische können abgerechnet sein; dann entscheidet das Backend.
it('gibt den Abschluss frei, wenn das Nachladen der offenen Tische scheitert', async () => {
  const fake = backend().respond('admin/get-live-reporting', offenerTisch)
  const { queryClient } = renderWithBackend(
    <MemoryRouter>
      <KasseAbschliessenSection
        kassensitzungNr={1}
        abschlussUnterbrochen={false}
        onSuccess={vi.fn<() => void>()}
      />
    </MemoryRouter>,
    fake,
  )
  await screen.findByText('340,00 €')
  await screen.findByText(/1 Tisch ist noch offen/)
  const knopf = screen.getByRole('button', { name: /abschließen…$/ })
  expect(knopf).toBeDisabled()

  fake.fail('admin/get-live-reporting')
  await refetchAll(queryClient)

  expect(knopf).toBeEnabled()
})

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
      backend()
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
