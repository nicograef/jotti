import {
  ArrowDownAZ,
  ChevronDown,
  ChevronUp,
  MoreHorizontal,
  Pen,
  Plus,
  PowerOff,
  Trash2,
} from 'lucide-react'
import { useState } from 'react'

import { produktBackend } from '@/admin/components/produkte/hooks'
import { Richtung } from '@/admin/components/produkte/Produkt'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import { useActionSubmit } from '@/hooks/use-action-submit'
import { EntityStatus } from '@/lib/entityStatus'
import type { Produkt } from '@/lib/produktSchemas'

import { NewVariantDialog } from './NewVariantDialog'
import { verliertPfand } from './pfandVerknuepfung'
import { VariantChip } from './VariantChip'

interface ProduktItemProps {
  loading: boolean
  produkt: Produkt
  katalog: Produkt[]
  isFirst: boolean
  isLast: boolean
  onEdit: (produkt: Produkt) => void
  onDelete: (produktId: number) => Promise<void>
  onChanged: () => void
  onVariantCreated: (variante: { name: string }) => void
  onVariantDeleted: () => void
}

export function ProduktItem(props: ProduktItemProps) {
  const [deleteOpen, setDeleteOpen] = useState(false)

  const { loading: deleteLoading, run: runDeleteProdukt } = useActionSubmit({
    actionLabel: 'Produkt löschen',
  })
  const { loading: activateVariantLoading, run: runActivateVariant } =
    useActionSubmit({ actionLabel: 'Variante aktivieren' })
  const { loading: deactivateVariantLoading, run: runDeactivateVariant } =
    useActionSubmit({ actionLabel: 'Variante deaktivieren' })
  const {
    loading: deactivateAllVariantsLoading,
    run: runDeactivateAllVariants,
  } = useActionSubmit({ actionLabel: 'Varianten deaktivieren' })
  const { loading: moveProduktLoading, run: runMoveProdukt } = useActionSubmit({
    actionLabel: 'Produkt verschieben',
  })
  const { loading: moveVariantLoading, run: runMoveVariant } = useActionSubmit({
    actionLabel: 'Variante verschieben',
  })
  const { loading: sortVariantsLoading, run: runSortVariants } =
    useActionSubmit({ actionLabel: 'Varianten sortieren' })

  const variantLoading =
    activateVariantLoading ||
    deactivateVariantLoading ||
    deactivateAllVariantsLoading ||
    moveVariantLoading ||
    sortVariantsLoading

  const activeVarianten = props.produkt.varianten.filter(
    (v) => v.status === EntityStatus.ACTIVE,
  )

  const handleActivateVariant = async (variantId: number) => {
    await runActivateVariant(async () => {
      await produktBackend.aktiviereVariante(variantId)
      props.onChanged()
    })
  }

  const handleDeactivateVariant = async (variantId: number) => {
    await runDeactivateVariant(async () => {
      await produktBackend.deaktiviereVariante(variantId)
      props.onChanged()
    })
  }

  const handleDeactivateAllVariants = async () => {
    await runDeactivateAllVariants(async () => {
      await produktBackend.deaktiviereAlleVarianten(props.produkt.id)
      props.onChanged()
    })
  }

  const handleMoveProdukt = async (richtung: Richtung) => {
    await runMoveProdukt(async () => {
      await produktBackend.verschiebeProdukt(props.produkt.id, richtung)
      props.onChanged()
    })
  }

  const handleMoveVariant = async (variantId: number, richtung: Richtung) => {
    await runMoveVariant(async () => {
      await produktBackend.verschiebeVariante(variantId, richtung)
      props.onChanged()
    })
  }

  const handleSortVariants = async () => {
    await runSortVariants(async () => {
      await produktBackend.sortiereVariantenAlphabetisch(props.produkt.id)
      props.onChanged()
    })
  }

  const handleDelete = async () => {
    await runDeleteProdukt(async () => {
      await props.onDelete(props.produkt.id)
      setDeleteOpen(false)
    })
  }

  return (
    <div className="flex flex-wrap items-start gap-x-4 gap-y-2 border-b py-3 last:border-b-0">
      <span className="flex min-w-32 shrink-0 items-center gap-2 pt-1 font-medium">
        {props.produkt.name}
        {props.produkt.pfand && <Badge variant="secondary">Pfand</Badge>}
      </span>

      <div className="flex flex-1 flex-wrap items-center gap-2 max-sm:min-w-0 max-sm:basis-full">
        {props.produkt.varianten.map((variant, index) => (
          <VariantChip
            key={variant.id}
            produkt={props.produkt}
            katalog={props.katalog}
            variant={variant}
            loading={props.loading || variantLoading}
            isFirst={index === 0}
            isLast={index === props.produkt.varianten.length - 1}
            onActivate={handleActivateVariant}
            onDeactivate={handleDeactivateVariant}
            onMove={handleMoveVariant}
            onUpdated={props.onChanged}
            onDeleted={props.onVariantDeleted}
          />
        ))}
        <NewVariantDialog
          produkt={props.produkt}
          katalog={props.katalog}
          created={props.onVariantCreated}
        >
          <button
            type="button"
            className="inline-flex h-8 cursor-pointer items-center gap-1 rounded-full border border-dashed px-3 text-sm text-muted-foreground"
          >
            <Plus className="size-3.5" /> Variante
          </button>
        </NewVariantDialog>
      </div>

      <div className="flex shrink-0 items-center gap-1">
        <Button
          size="icon-sm"
          variant="ghost"
          className="cursor-pointer rounded-full"
          aria-label={`Produkt „${props.produkt.name}" nach oben`}
          disabled={props.loading || moveProduktLoading || props.isFirst}
          onClick={() => void handleMoveProdukt(Richtung.HOCH)}
        >
          <ChevronUp />
        </Button>
        <Button
          size="icon-sm"
          variant="ghost"
          className="cursor-pointer rounded-full"
          aria-label={`Produkt „${props.produkt.name}" nach unten`}
          disabled={props.loading || moveProduktLoading || props.isLast}
          onClick={() => void handleMoveProdukt(Richtung.RUNTER)}
        >
          <ChevronDown />
        </Button>

        <Tooltip>
          <TooltipTrigger asChild>
            <Button
              size="icon-sm"
              variant="ghost"
              className="cursor-pointer rounded-full"
              aria-label="Produkt bearbeiten"
              onClick={() => {
                props.onEdit(props.produkt)
              }}
            >
              <Pen />
            </Button>
          </TooltipTrigger>
          <TooltipContent>Bearbeiten</TooltipContent>
        </Tooltip>

        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button
              size="icon-sm"
              variant="ghost"
              className="cursor-pointer rounded-full"
              aria-label="Weitere Aktionen"
            >
              <MoreHorizontal />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuItem
              onSelect={() => {
                props.onEdit(props.produkt)
              }}
            >
              <Pen /> Bearbeiten
            </DropdownMenuItem>
            <DropdownMenuItem
              disabled={props.produkt.varianten.length < 2 || variantLoading}
              onSelect={() => void handleSortVariants()}
            >
              <ArrowDownAZ /> Varianten alphabetisch sortieren
            </DropdownMenuItem>
            <DropdownMenuItem
              disabled={activeVarianten.length === 0 || variantLoading}
              onSelect={() => void handleDeactivateAllVariants()}
            >
              <PowerOff /> Alle Varianten deaktivieren
            </DropdownMenuItem>
            <DropdownMenuSeparator />
            <DropdownMenuItem
              variant="destructive"
              onSelect={() => {
                setDeleteOpen(true)
              }}
            >
              <Trash2 /> Löschen…
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>

      <AlertDialog open={deleteOpen} onOpenChange={setDeleteOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Produkt löschen?</AlertDialogTitle>
            <AlertDialogDescription>
              Das Produkt &quot;{props.produkt.name}&quot; und alle zugehörigen
              Varianten werden unwiderruflich gelöscht.
              {verliertPfand(
                props.katalog,
                props.produkt.varianten.map((v) => v.id),
              ) && ' Verknüpfte Varianten verlieren ihr Pfand.'}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Abbrechen</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive-solid"
              onClick={(e) => {
                e.preventDefault()
                void handleDelete()
              }}
              disabled={deleteLoading}
            >
              Löschen
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
