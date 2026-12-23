import { useNavigate } from 'react-router'

import { useEintritt } from '@/hooks/use-eintritt'
import { cn, formatEuro } from '@/lib/utils'

import type { AktiverTisch } from './Tisch'

interface TischKachelProps {
  tisch: AktiverTisch
  // Position in der Eintritts-Staffelung; `undefined` = kein animierter Eintritt.
  eintrittIndex?: number | undefined
}

export function TischKachel({ tisch, eintrittIndex }: TischKachelProps) {
  const navigate = useNavigate()
  const eintritt = useEintritt(eintrittIndex)

  const offen =
    tisch.saldoCents === 0 ? null : `${formatEuro(tisch.saldoCents)} offen`
  const vonDir =
    tisch.anzahlEigeneOffen === 0
      ? null
      : `${tisch.anzahlEigeneOffen.toString()} von dir`

  return (
    <button
      type="button"
      // Ohne Trenner läse sich die Kachel als „Tisch 110,00 €".
      aria-label={[tisch.name, offen, vonDir].filter(Boolean).join(', ')}
      onClick={() => {
        void navigate(`/service/tische/${tisch.id.toString()}`)
      }}
      style={eintritt.style}
      className={cn(
        'flex min-h-20 min-w-0 flex-col gap-1 rounded-xl bg-card p-3 text-left ring-1 ring-foreground/10 transition-colors hover:bg-accent/50',
        eintritt.className,
      )}
    >
      <span className="flex w-full items-start gap-2">
        <span className="min-w-0 flex-1 text-base leading-snug font-semibold wrap-break-word hyphens-auto">
          {tisch.name}
        </span>
        {vonDir && (
          <span
            data-slot="eigene-offen"
            className="mt-1.5 size-2.5 shrink-0 rounded-full bg-amber-500"
          />
        )}
      </span>
      {offen && (
        <span className="text-sm font-medium text-primary tabular-nums">
          {offen}
        </span>
      )}
      {vonDir && (
        <span className="text-[13px] text-muted-foreground">{vonDir}</span>
      )}
    </button>
  )
}
