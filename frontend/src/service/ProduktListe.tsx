import { Package } from 'lucide-react'
import { useState } from 'react'

import { EmptyState } from '@/components/common/EmptyState'
import { Skeleton } from '@/components/ui/skeleton'
import {
  type Kategorie,
  KATEGORIE_LABEL,
  KATEGORIE_ORDER,
  type Produkt,
  type Variante,
} from '@/lib/produktSchemas'
import { cn, formatEuro } from '@/lib/utils'

import { pfandVerknuepfungen } from './pfandKopplung'
import { Stepper } from './Stepper'

interface ProduktListeComponentProps {
  produkte: Produkt[]
  varianteMengen: Record<number, number>
  onAdd: (varianteId: number) => void
  onRemove: (varianteId: number) => void
  // Für eine Liste, deren Überschrift das einzige Produkt schon benennt.
  ohneProduktnamen?: boolean
}

function belegteKategorien(produkte: Produkt[]): Kategorie[] {
  return KATEGORIE_ORDER.filter((kategorie) =>
    produkte.some((p) => p.kategorie === kategorie),
  )
}

export function ProduktListe(props: ProduktListeComponentProps) {
  const kategorien = belegteKategorien(props.produkte)
  const verknuepfungen = pfandVerknuepfungen(props.produkte)
  const [aktiveKategorie, setAktiveKategorie] = useState<Kategorie | undefined>(
    kategorien[0],
  )

  if (props.produkte.length === 0) {
    return (
      <EmptyState
        icon={Package}
        title="Keine Produkte verfügbar"
        description="Bitte im Admin-Bereich mindestens eine aktive Variante anlegen."
      />
    )
  }

  const angezeigteKategorie =
    aktiveKategorie && kategorien.includes(aktiveKategorie)
      ? aktiveKategorie
      : kategorien[0]
  const sichtbareProdukte = props.produkte.filter(
    (p) => p.kategorie === angezeigteKategorie,
  )

  return (
    <div>
      {kategorien.length > 1 && (
        <div className="sticky top-14 z-20 border-b bg-background pt-1.5 pb-3 lg:top-0 flach:pb-1.5">
          <div className="flex flex-wrap gap-2">
            {kategorien.map((kategorie) => {
              const aktiv = kategorie === angezeigteKategorie
              return (
                <button
                  key={kategorie}
                  type="button"
                  onClick={() => {
                    setAktiveKategorie(kategorie)
                  }}
                  className={cn(
                    'h-12 rounded-full px-4 text-sm font-medium transition-colors',
                    aktiv
                      ? 'bg-foreground text-background'
                      : 'border text-foreground',
                  )}
                >
                  {KATEGORIE_LABEL[kategorie]}
                </button>
              )
            })}
          </div>
        </div>
      )}
      {/* Der Container umfasst nur die Produkte, die Kategorieleiste klebt außerhalb. */}
      <div
        className={cn(
          '@container',
          !props.ohneProduktnamen && 'mt-4 flach:mt-2',
        )}
      >
        <div className="grid grid-cols-1 gap-x-8 gap-y-5 @3xl:grid-cols-2">
          {sichtbareProdukte.map((produkt) => (
            <div key={produkt.id}>
              {!props.ohneProduktnamen && (
                <h2 className="mb-1 text-base font-semibold break-words">
                  {produkt.name}
                </h2>
              )}
              <div>
                {produkt.varianten.map((variante) => (
                  <VarianteRow
                    key={variante.id}
                    variante={variante}
                    pfandCents={verknuepfungen.get(variante.id)?.preisCents}
                    menge={props.varianteMengen[variante.id] ?? 0}
                    onAdd={() => {
                      props.onAdd(variante.id)
                    }}
                    onRemove={() => {
                      props.onRemove(variante.id)
                    }}
                  />
                ))}
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}

// Variant names wrap, never truncate: „Schorle weiß, sauer" and „Schorle weiß, süß" would truncate alike.
// The quantity slot has the full Stepper width (8.25 rem), so the first tap neither rewraps the name nor shifts rows.
function VarianteRow({
  variante,
  pfandCents,
  menge,
  onAdd,
  onRemove,
}: {
  variante: Variante
  pfandCents: number | undefined
  menge: number
  onAdd: () => void
  onRemove: () => void
}) {
  return (
    <div
      className={cn(
        'relative flex items-center gap-3 border-b py-2 last:border-b-0',
        menge > 0 && 'bg-primary/[0.04]',
      )}
    >
      <div className="min-w-0 flex-1">
        <div className="break-words text-[15px] font-medium leading-snug">
          {variante.name}
        </div>
        <div className="text-sm tabular-nums text-muted-foreground">
          {formatEuro(variante.preisCents)}
        </div>
        {pfandCents !== undefined && (
          <div className="text-sm tabular-nums text-muted-foreground">
            + {formatEuro(pfandCents)} Pfand
          </div>
        )}
      </div>
      <div className="flex w-[8.25rem] shrink-0 justify-end">
        <Stepper
          menge={menge}
          onAdd={onAdd}
          onRemove={onRemove}
          addLabel="Variante hinzufügen"
          removeLabel="Variante entfernen"
          minusNurAbEins
          ganzeZeile
        />
      </div>
    </div>
  )
}

export function ProduktListeSkeleton() {
  return (
    <div className="mt-4 space-y-5">
      {Array.from({ length: 2 }).map((_, gruppe) => (
        <div key={`skeleton-gruppe-${gruppe.toString()}`}>
          <Skeleton className="mb-1 h-6 w-24" />
          <div>
            {Array.from({ length: 2 }).map((_eintrag, zeile) => (
              <div
                key={`skeleton-zeile-${gruppe.toString()}-${zeile.toString()}`}
                className="flex items-center justify-between gap-3 border-b py-2 last:border-b-0"
              >
                <div className="flex-1">
                  <Skeleton className="h-5 w-40" />
                  <Skeleton className="mt-1 h-4 w-12" />
                </div>
                <Skeleton className="size-11 rounded-full" />
              </div>
            ))}
          </div>
        </div>
      ))}
    </div>
  )
}
