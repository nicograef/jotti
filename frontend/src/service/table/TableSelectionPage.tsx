import { Lamp, Search } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router'

import { EmptyState } from '@/components/common/EmptyState'
import { LadefehlerAlert } from '@/components/common/LadefehlerAlert'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { useErstAufbau } from '@/hooks/use-erst-aufbau'
import { AuthSingleton } from '@/lib/Auth'

import { EigeneUebersichtKarten } from './EigeneUebersicht'
import { useAktiveTische, useEigeneUebersicht } from './hooks'
import type { AktiverTisch } from './Tisch'
import { TischKachel } from './TischKachel'

const SUCHE_AB_TISCHEN = 21

// Spätere Kacheln erscheinen gemeinsam, sonst wartet die Helferin auf Tisch 50.
const MAX_EINTRITT_INDEX = 6

const raster = 'grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4'

export function TableSelectionPage() {
  const [suche, setSuche] = useState('')
  const {
    tische,
    isPending: tischeLoading,
    isLoadingError: tischeError,
    refetch: reloadTische,
  } = useAktiveTische()
  const {
    uebersicht,
    isPending: uebersichtLoading,
    isLoadingError: uebersichtError,
    refetch: reloadUebersicht,
  } = useEigeneUebersicht()

  const reload = () => {
    void reloadTische()
    void reloadUebersicht()
  }

  const erstAufbau = useErstAufbau(tische.length > 0)

  const mitSuche = tische.length >= SUCHE_AB_TISCHEN
  const suchbegriff = mitSuche ? suche.trim() : ''
  const treffer = tische.filter((tisch) =>
    tisch.name.toLowerCase().includes(suchbegriff.toLowerCase()),
  )

  if (tischeError) {
    return (
      <LadefehlerAlert
        touch
        titel="Tische konnten nicht geladen werden"
        onErneutVersuchen={reload}
      />
    )
  }

  return (
    <>
      {uebersichtError ? (
        <LadefehlerAlert
          touch
          className="my-4"
          titel="Deine Übersicht konnte nicht geladen werden"
          onErneutVersuchen={reload}
        />
      ) : (
        <EigeneUebersichtKarten
          uebersicht={uebersicht}
          loading={uebersichtLoading}
        />
      )}

      {mitSuche && (
        <div className="relative mb-4">
          <Search className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            className="h-11 pl-9"
            placeholder="Tisch suchen — Name oder Nummer"
            value={suche}
            onChange={(e) => {
              setSuche(e.target.value)
            }}
          />
        </div>
      )}

      {tischeLoading ? (
        <TischRasterSkeleton />
      ) : tische.length === 0 ? (
        <KeineTische />
      ) : treffer.length === 0 ? (
        <p className="py-8 text-center text-muted-foreground">
          Kein aktiver Tisch passt zu „{suchbegriff}“.
        </p>
      ) : (
        <TischRaster tische={treffer} animiert={erstAufbau} />
      )}
    </>
  )
}

function KeineTische() {
  const { isAdmin } = AuthSingleton
  return (
    <EmptyState
      icon={Lamp}
      title="Es gibt noch keine Tische."
      description={
        isAdmin
          ? 'Lege Tische an, um Bestellungen aufzunehmen.'
          : 'Bitte beim Admin melden.'
      }
      action={
        isAdmin && (
          <Button asChild variant="outline" className="h-11">
            <Link to="/admin/tische">Tische anlegen</Link>
          </Button>
        )
      }
    />
  )
}

function TischRaster({
  tische,
  animiert,
}: {
  tische: AktiverTisch[]
  animiert: boolean
}) {
  const eigene = tische.filter((tisch) => tisch.anzahlEigeneOffen > 0)
  const weitere = tische.filter((tisch) => tisch.anzahlEigeneOffen === 0)

  const kacheln = (gruppe: AktiverTisch[], start: number) => (
    <div className={raster}>
      {gruppe.map((tisch, index) => (
        <TischKachel
          key={tisch.id}
          tisch={tisch}
          eintrittIndex={
            animiert ? Math.min(start + index, MAX_EINTRITT_INDEX) : undefined
          }
        />
      ))}
    </div>
  )

  if (eigene.length === 0) return kacheln(weitere, 0)

  return (
    <div className="space-y-6">
      <section className="space-y-3">
        <Gruppentitel>Deine offenen Tische</Gruppentitel>
        {kacheln(eigene, 0)}
      </section>
      {weitere.length > 0 && (
        <section className="space-y-3">
          <Gruppentitel>Weitere Tische</Gruppentitel>
          {kacheln(weitere, eigene.length)}
        </section>
      )}
    </div>
  )
}

function Gruppentitel({ children }: { children: string }) {
  return (
    <h2 className="text-sm font-medium text-muted-foreground">{children}</h2>
  )
}

function TischRasterSkeleton() {
  return (
    <div className={raster}>
      {Array.from({ length: 8 }).map((_, index) => (
        <Skeleton
          key={`skeleton-${index.toString()}`}
          className="h-20 rounded-xl"
        />
      ))}
    </div>
  )
}
