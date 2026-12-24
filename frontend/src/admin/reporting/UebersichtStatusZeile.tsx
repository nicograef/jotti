import {
  CheckCircle2,
  type LucideIcon,
  Printer,
  ShieldCheck,
  TriangleAlert,
} from 'lucide-react'
import { NavLink } from 'react-router'

import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

function StatusZelle({
  icon: Icon,
  titel,
  text,
  fehler,
  neutral,
  behebenHref,
}: {
  icon: LucideIcon
  titel: string
  text: string
  fehler?: boolean
  neutral?: boolean
  behebenHref?: string
}) {
  return (
    <div
      className={cn(
        'flex items-center gap-2.5 rounded-lg border p-3',
        fehler && 'border-destructive/40 bg-destructive/4',
      )}
    >
      <span className={cn('shrink-0', fehler && 'text-destructive')}>
        {fehler ? (
          <TriangleAlert className="size-4" />
        ) : (
          <Icon
            className={cn(
              'size-4',
              neutral ? 'text-muted-foreground' : 'text-primary',
            )}
          />
        )}
      </span>
      <div className="flex min-w-0 flex-1 flex-col">
        <span
          className={cn(
            'text-[13px] font-semibold',
            fehler && 'text-destructive',
          )}
        >
          {titel}
        </span>
        <span className="text-xs text-muted-foreground">{text}</span>
      </div>
      {fehler && behebenHref && (
        <Button
          asChild
          size="sm"
          variant="destructive"
          className="h-7 shrink-0 bg-destructive/5 px-2.5 text-xs"
        >
          <NavLink to={behebenHref}>Beheben</NavLink>
        </Button>
      )}
    </div>
  )
}

// Fehlerlogik und Schwellen liegen im Aufrufer (AdminDashboardPage); diese
// Komponente ist reine Darstellung.
export function UebersichtStatusZeile({
  kasseTitel,
  kasseFehler,
  kasseText,
  tseFehler,
  tseNeutral,
  tseTitel,
  tseText,
  druckFehler,
  druckNeutral,
  druckTitel,
  druckText,
}: {
  kasseTitel: string
  kasseFehler: boolean
  kasseText: string
  tseFehler: boolean
  tseNeutral: boolean
  tseTitel: string
  tseText: string
  druckFehler: boolean
  druckNeutral: boolean
  druckTitel: string
  druckText: string
}) {
  return (
    <div className="grid grid-cols-1 gap-3 xl:grid-cols-3">
      <StatusZelle
        icon={CheckCircle2}
        titel={kasseTitel}
        text={kasseText}
        fehler={kasseFehler}
        behebenHref="/admin/kasse"
      />
      <StatusZelle
        icon={ShieldCheck}
        titel={tseTitel}
        text={tseText}
        fehler={tseFehler}
        neutral={tseNeutral}
        behebenHref="/admin/finanzamt"
      />
      <StatusZelle
        icon={Printer}
        titel={druckTitel}
        text={druckText}
        fehler={druckFehler}
        neutral={druckNeutral}
        behebenHref="/admin/druckstationen"
      />
    </div>
  )
}
