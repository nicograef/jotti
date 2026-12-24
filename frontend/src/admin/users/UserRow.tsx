import { KeyRound, MoreHorizontal, Pen, Trash2 } from 'lucide-react'
import { useState } from 'react'

import type { User } from '@/admin/components/benutzer/User'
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
import { Switch } from '@/components/ui/switch'
import { EntityStatus } from '@/lib/entityStatus'

import { RolleBadge } from './UserRolle'
import { BENUTZER_SPALTEN } from './UsersSpalten'

interface UserRowProps {
  loading: boolean
  user: User
  isSelf: boolean
  onEdit: (user: User) => void
  onActivate: (userId: number) => Promise<void>
  onDeactivate: (userId: number) => Promise<void>
  onResetPassword: (userId: number) => Promise<void>
  // Meldet, ob das Löschen gelang.
  onDelete: (userId: number) => Promise<boolean>
}

// Ersetzt am Handy die Spaltenüberschrift, die dort entfällt.
function ZellenLabel({ children }: { children: string }) {
  return (
    <span className="hidden w-14 shrink-0 text-xs text-muted-foreground max-sm:not-print:inline">
      {children}
    </span>
  )
}

// Am eigenen Konto sind Löschen und Status-Switch gesperrt; die Backend-Schutze
// `cannot_delete_self` und `cannot_deactivate_self` bleiben die zweite
// Verteidigung.
export function UserRow(props: UserRowProps) {
  const [deleteOpen, setDeleteOpen] = useState(false)
  const isActive = props.user.status === EntityStatus.ACTIVE

  return (
    <div className={`${BENUTZER_SPALTEN} gap-y-1 px-4 py-3 text-sm`}>
      <span className="font-medium">
        {props.user.name}{' '}
        <span className="font-mono text-xs text-muted-foreground">
          {props.user.username}
        </span>
        {props.isSelf && (
          <Badge variant="secondary" className="ml-1.5 align-middle">
            das bist du
          </Badge>
        )}
      </span>

      <span className="flex items-center gap-2 max-sm:not-print:col-span-2">
        <ZellenLabel>Rolle</ZellenLabel>
        <RolleBadge role={props.user.role} />
      </span>

      <span className="flex items-center gap-2 text-xs text-muted-foreground max-sm:not-print:col-span-2">
        <ZellenLabel>Status</ZellenLabel>
        <Switch
          className="cursor-pointer"
          aria-label={isActive ? 'Helfer deaktivieren' : 'Helfer aktivieren'}
          disabled={props.loading || props.isSelf}
          checked={isActive}
          onCheckedChange={(checked) => {
            if (checked) {
              void props.onActivate(props.user.id)
            } else {
              void props.onDeactivate(props.user.id)
            }
          }}
        />
        {isActive ? 'aktiv' : 'deaktiviert'}
      </span>

      <span className="flex items-center justify-end gap-1 max-sm:not-print:col-start-2 max-sm:not-print:row-start-1">
        <Button
          size="icon-sm"
          variant="ghost"
          className="cursor-pointer rounded-full"
          aria-label="Helfer bearbeiten"
          onClick={() => {
            props.onEdit(props.user)
          }}
        >
          <Pen />
        </Button>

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
              disabled={props.loading}
              onSelect={() => void props.onResetPassword(props.user.id)}
            >
              <KeyRound /> Passwort zurücksetzen
            </DropdownMenuItem>
            {!props.isSelf && (
              <>
                <DropdownMenuSeparator />
                <DropdownMenuItem
                  variant="destructive"
                  onSelect={() => {
                    setDeleteOpen(true)
                  }}
                >
                  <Trash2 /> Löschen…
                </DropdownMenuItem>
              </>
            )}
          </DropdownMenuContent>
        </DropdownMenu>
      </span>

      <AlertDialog open={deleteOpen} onOpenChange={setDeleteOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Helfer löschen?</AlertDialogTitle>
            <AlertDialogDescription>
              Der Helfer &ldquo;{props.user.name}&rdquo; wird unwiderruflich
              gelöscht.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Abbrechen</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive-solid"
              onClick={(e) => {
                e.preventDefault()
                void props.onDelete(props.user.id).then((geloescht) => {
                  if (geloescht) setDeleteOpen(false)
                })
              }}
              disabled={props.loading}
            >
              Löschen
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
