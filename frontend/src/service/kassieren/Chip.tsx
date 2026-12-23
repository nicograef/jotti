import type { ReactNode } from 'react'

import { cn } from '@/lib/utils'

interface ChipProps {
  aktiv: boolean
  onClick: () => void
  className?: string
  children: ReactNode
}

export function Chip({ aktiv, onClick, className, children }: ChipProps) {
  return (
    <button
      type="button"
      aria-pressed={aktiv}
      className={cn(
        'inline-flex min-h-11 items-center justify-center rounded-full border px-4 text-sm font-medium tabular-nums transition-colors outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:opacity-50',
        aktiv
          ? 'border-primary bg-primary text-primary-foreground'
          : 'border-border bg-background text-foreground hover:bg-muted',
        className,
      )}
      onClick={onClick}
    >
      {children}
    </button>
  )
}
