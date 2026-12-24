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

import { NewVarianteDialog } from './NewVarianteDialog'
import { verliertPfand } from './pfandVerknuepfung'
import { VarianteChip } from './VarianteChip'

interface ProduktItemProps {
  loading: boolean
  produkt: Produkt
  katalog: Produkt[]
  isFirst: boolean
  isLast: boolean
  onEdit: (produkt: Produkt) => void
  onDelete: (produktId: number) => Promise<void>
  onChanged: () => void
  onVarianteCreated: (variante: { name: string }) => void
  onVarianteDeleted: () => void
}

export function ProduktItem(props: ProduktItemProps) {
  const [deleteOpen, setDeleteOpen] = useState(false)

  const { loading: deleteLoading, run: runDeleteProdukt } = useActionSubmit({
    actionLabel: 'Produkt löschen',
  })
  const { loading: activateVarianteLoading, run: runActivateVariante } =
    useActionSubmit({ actionLabel: 'Variante aktivieren' })
  const { loading: deactivateVarianteLoading, run: runDeactivateVariante } =
    useActionSubmit({ actionLabel: 'Variante deaktivieren' })
  const {
    loading: deactivateAlleVariantenLoading,
    run: runDeactivateAlleVarianten,
  } = useActionSubmit({ actionLabel: 'Varianten deaktivieren' })
  const { loading: moveProduktLoading, run: runMoveProdukt } = useActionSubmit({
    actionLabel: 'Produkt verschieben',
  })
  const { loading: moveVarianteLoading, run: runMoveVariante } =
    useActionSubmit({
      actionLabel: 'Variante verschieben',
    })
  const { loading: sortVariantenLoading, run: runSortVarianten } =
    useActionSubmit({ actionLabel: 'Varianten sortieren' })

  const varianteLoading =
    activateVarianteLoading ||
    deactivateVarianteLoading ||
    deactivateAlleVariantenLoading ||
    moveVarianteLoading ||
    sortVariantenLoading

  const aktiveVarianten = props.produkt.varianten.filter(
    (v) => v.status === EntityStatus.ACTIVE,
  )

  const handleActivateVariante = async (varianteId: number) => {
    await runActivateVariante(async () => {
      await produktBackend.aktiviereVariante(varianteId)
      props.onChanged()
    })
  }

  const handleDeactivateVariante = async (varianteId: number) => {
    await runDeactivateVariante(async () => {
      await produktBackend.deaktiviereVariante(varianteId)
      props.onChanged()
    })
  }

  const handleDeactivateAlleVarianten = async () => {
    await runDeactivateAlleVarianten(async () => {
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

  const handleMoveVariante = async (varianteId: number, richtung: Richtung) => {
    await runMoveVariante(async () => {
      await produktBackend.verschiebeVariante(varianteId, richtung)
      props.onChanged()
    })
  }

  const handleSortVarianten = async () => {
    await runSortVarianten(async () => {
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
        {props.produkt.varianten.map((variante, index) => (
          <VarianteChip
            key={variante.id}
            produkt={props.produkt}
            katalog={props.katalog}
            variante={variante}
            loading={props.loading || varianteLoading}
            isFirst={index === 0}
            isLast={index === props.produkt.varianten.length - 1}
            onActivate={handleActivateVariante}
            onDeactivate={handleDeactivateVariante}
            onMove={handleMoveVariante}
            onUpdated={props.onChanged}
            onDeleted={props.onVarianteDeleted}
          />
        ))}
        <NewVarianteDialog
          produkt={props.produkt}
          katalog={props.katalog}
          created={props.onVarianteCreated}
        >
          <button
            type="button"
            className="inline-flex h-8 cursor-pointer items-center gap-1 rounded-full border border-dashed px-3 text-sm text-muted-foreground"
          >
            <Plus className="size-3.5" /> Variante
          </button>
        </NewVarianteDialog>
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
              disabled={props.produkt.varianten.length < 2 || varianteLoading}
              onSelect={() => void handleSortVarianten()}
            >
              <ArrowDownAZ /> Varianten alphabetisch sortieren
            </DropdownMenuItem>
            <DropdownMenuItem
              disabled={aktiveVarianten.length === 0 || varianteLoading}
              onSelect={() => void handleDeactivateAlleVarianten()}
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
