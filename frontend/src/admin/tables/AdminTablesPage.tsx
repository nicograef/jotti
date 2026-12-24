import { useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { toast } from 'sonner'

import { ALLE_TISCHE_KEY, useAllTische } from '@/admin/components/tische/hooks'
import type { Tisch } from '@/admin/components/tische/Tisch'
import { LadefehlerAlert } from '@/components/common/LadefehlerAlert'
import { EntityStatus } from '@/lib/entityStatus'
import { formatAnzahl } from '@/lib/utils'

import { AdminPageHeader } from '../components/AdminPageHeader'
import { EditTischDialog } from './EditTischDialog'
import { NewTischDialog } from './NewTischDialog'
import { Tische } from './Tische'

export function AdminTablesPage() {
  const queryClient = useQueryClient()
  const { isPending, isLoadingError, refetch, tische } = useAllTische()
  const [zuBearbeiten, setZuBearbeiten] = useState<Tisch | null>(null)

  const invalidateTische = () =>
    void queryClient.invalidateQueries({ queryKey: [ALLE_TISCHE_KEY] })

  const aktiveAnzahl = tische.filter(
    (t) => t.status === EntityStatus.ACTIVE,
  ).length
  const mitSaldoAnzahl = tische.filter((t) => t.saldoCents > 0).length
  const unterzeile = [
    formatAnzahl(tische.length, 'Tisch', 'Tische'),
    `${String(aktiveAnzahl)} aktiv`,
    mitSaldoAnzahl > 0
      ? `${String(mitSaldoAnzahl)} mit offenem Saldo`
      : 'Tische mit offenem Saldo lassen sich nicht deaktivieren',
  ].join(' · ')

  return (
    <>
      {zuBearbeiten && (
        <EditTischDialog
          tisch={zuBearbeiten}
          updated={() => {
            invalidateTische()
          }}
          deleted={() => {
            invalidateTische()
            toast.success('Tisch wurde gelöscht.')
          }}
          close={() => {
            setZuBearbeiten(null)
          }}
        />
      )}
      <AdminPageHeader
        titel="Tische"
        unterzeile={isLoadingError ? undefined : unterzeile}
        aktionen={
          <NewTischDialog
            tische={tische}
            created={({ name, anzahl }) => {
              invalidateTische()
              toast.success(
                anzahl === null
                  ? `Tisch "${name}" wurde angelegt.`
                  : `${formatAnzahl(anzahl, 'Tisch', 'Tische')} angelegt.`,
              )
            }}
          />
        }
      />
      {isLoadingError ? (
        <LadefehlerAlert
          titel="Tische konnten nicht geladen werden"
          onErneutVersuchen={() => void refetch()}
          className="mt-4"
        />
      ) : (
        <Tische
          loading={isPending}
          tische={tische}
          onEdit={(tisch) => {
            setZuBearbeiten(tisch)
          }}
          onStatusChange={() => {
            invalidateTische()
          }}
        />
      )}
    </>
  )
}
