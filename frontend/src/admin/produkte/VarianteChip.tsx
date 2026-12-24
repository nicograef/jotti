import { ChevronLeft, ChevronRight } from 'lucide-react'
import { useState } from 'react'

import { Richtung } from '@/admin/components/produkte/Produkt'
import { VarianteNamePreis } from '@/components/common/VarianteNamePreis'
import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'
import { EntityStatus } from '@/lib/entityStatus'
import type { Produkt, Variante } from '@/lib/produktSchemas'
import { cn } from '@/lib/utils'

import { EditVarianteDialog } from './EditVarianteDialog'

interface VarianteChipProps {
  produkt: Produkt
  katalog: Produkt[]
  variante: Variante
  loading: boolean
  isFirst: boolean
  isLast: boolean
  onActivate: (varianteId: number) => Promise<void>
  onDeactivate: (varianteId: number) => Promise<void>
  onMove: (varianteId: number, richtung: Richtung) => Promise<void>
  onUpdated: () => void
  onDeleted: () => void
}

// Die Chevrons zeigen nach links und rechts, weil die Chips horizontal
// umbrechen — die Pfeilrichtung folgt der sichtbaren Anordnung, nicht der
// Richtungs-Benennung der API.
export function VarianteChip(props: VarianteChipProps) {
  const [editOpen, setEditOpen] = useState(false)
  const isActive = props.variante.status === EntityStatus.ACTIVE
  const verschiebbar = !(props.isFirst && props.isLast)

  // `relative z-10` is required: the Switch's invisible hit-area extension (after:-inset-x-3) otherwise
  // covers the unpositioned siblings, and a tap on the near edge of arrow or name button would toggle the variant.
  const chevronClass =
    'relative z-10 -my-1 shrink-0 cursor-pointer rounded-full'

  return (
    <>
      <span
        className={cn(
          'inline-flex max-w-full items-center gap-1.5 rounded-full border py-1 pl-1 pr-1.5 text-sm',
          isActive ? 'bg-background' : 'bg-muted/50 text-muted-foreground',
        )}
      >
        {verschiebbar && (
          <Button
            size="icon-sm"
            variant="ghost"
            className={chevronClass}
            disabled={props.loading || props.isFirst}
            aria-label={`Variante „${props.variante.name}" nach vorne`}
            onClick={() => {
              void props.onMove(props.variante.id, Richtung.HOCH)
            }}
          >
            <ChevronLeft />
          </Button>
        )}

        <button
          type="button"
          className="relative z-10 flex min-w-0 cursor-pointer items-center gap-1.5"
          aria-label={`Variante „${props.variante.name}" bearbeiten`}
          onClick={() => {
            setEditOpen(true)
          }}
        >
          <VarianteNamePreis
            name={props.variante.name}
            preisCents={props.variante.preisCents}
          />
          {props.variante.pfandVarianteId !== null && (
            <span className="shrink-0 text-xs text-muted-foreground">
              + Pfand
            </span>
          )}
          {!isActive && (
            <span className="shrink-0 text-xs uppercase tracking-wide">
              aus
            </span>
          )}
        </button>

        <Switch
          className="shrink-0 cursor-pointer"
          disabled={props.loading}
          checked={isActive}
          aria-label={
            isActive
              ? `Variante „${props.variante.name}" deaktivieren`
              : `Variante „${props.variante.name}" aktivieren`
          }
          onCheckedChange={(checked) => {
            if (checked) {
              void props.onActivate(props.variante.id)
            } else {
              void props.onDeactivate(props.variante.id)
            }
          }}
        />

        {verschiebbar && (
          <Button
            size="icon-sm"
            variant="ghost"
            className={chevronClass}
            disabled={props.loading || props.isLast}
            aria-label={`Variante „${props.variante.name}" nach hinten`}
            onClick={() => {
              void props.onMove(props.variante.id, Richtung.RUNTER)
            }}
          >
            <ChevronRight />
          </Button>
        )}
      </span>

      {editOpen && (
        <EditVarianteDialog
          produkt={props.produkt}
          katalog={props.katalog}
          variante={props.variante}
          updated={props.onUpdated}
          deleted={props.onDeleted}
          close={() => {
            setEditOpen(false)
          }}
        />
      )}
    </>
  )
}
