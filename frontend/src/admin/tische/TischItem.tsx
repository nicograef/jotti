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

// Ein offener Saldo sperrt den Switch — das Backend erzwingt den Schutz
// zusätzlich als Single Source of Truth. Die Begründung steht als sichtbare
// Zeile: auf Touch-Handys gibt es kein Hover für einen Tooltip.
export function TischItem(props: TischItemProps) {
  const isActive = props.tisch.status === EntityStatus.ACTIVE
  const hatSaldo = props.tisch.saldoCents > 0

  const oeffneEdit = () => {
    props.onEdit(props.tisch)
  }

  return (
    // Ein <button> im <button> ist ungültiges HTML, deshalb ein
    // role="button"-<div> mit Tastaturbedienung.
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
            // Switch-Klick darf den Kachel-Klick (Bearbeiten-Dialog) nicht auslösen.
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
