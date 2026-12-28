import type { Tisch } from '@/admin/components/tische/Tisch'
import { Switch } from '@/components/ui/switch'
import { EntityStatus } from '@/lib/entityStatus'
import { cn, formatEuro } from '@/lib/utils'

interface TischItemProps {
  loading: boolean
  tisch: Tisch
  onEdit: (tisch: Tisch) => void
  onActivate: (tischId: number) => Promise<void>
  onDeactivate: (tischId: number) => Promise<void>
}

// Auch das Backend sperrt den Switch bei offenem Saldo. Die Begründung steht als Zeile,
// weil es auf Touch-Handys keinen Tooltip gibt.
export function TischItem(props: TischItemProps) {
  const isActive = props.tisch.status === EntityStatus.ACTIVE
  const hatSaldo = props.tisch.saldoCents > 0

  const oeffneEdit = () => {
    props.onEdit(props.tisch)
  }

  return (
    // Ein <button> im <button> ist ungültiges HTML.
    <div
      role="button"
      tabIndex={0}
      onClick={oeffneEdit}
      onKeyDown={(e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault()
          oeffneEdit()
        }
      }}
      className={cn(
        'flex cursor-pointer flex-col gap-2 rounded-lg border p-3 text-left transition-colors hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
        !isActive && 'bg-muted/50 text-muted-foreground',
      )}
    >
      <span className="font-semibold">{props.tisch.name}</span>
      <div className="flex items-center gap-2 text-xs text-muted-foreground">
        <span
          onClick={(e) => {
            // Sonst öffnete der Switch den Bearbeiten-Dialog der Kachel.
            e.stopPropagation()
          }}
        >
          <Switch
            className="cursor-pointer"
            aria-label={isActive ? 'Tisch deaktivieren' : 'Tisch aktivieren'}
            disabled={props.loading || hatSaldo}
            checked={isActive}
            onCheckedChange={(checked) => {
              if (checked) {
                void props.onActivate(props.tisch.id)
              } else {
                void props.onDeactivate(props.tisch.id)
              }
            }}
          />
        </span>
        {hatSaldo ? (
          <span className="font-medium text-primary">
            {formatEuro(props.tisch.saldoCents)} offen
          </span>
        ) : (
          <span>{isActive ? 'aktiv' : 'aus'}</span>
        )}
      </div>
      {hatSaldo && (
        <span className="text-xs text-muted-foreground">
          Erst abrechnen, dann deaktivieren
        </span>
      )}
    </div>
  )
}
