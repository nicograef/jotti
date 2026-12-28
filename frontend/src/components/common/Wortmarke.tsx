import type { ElementType } from 'react'

import { cn } from '@/lib/utils'

interface WortmarkeProps {
  as?: ElementType
  className?: string
}

export function Wortmarke({
  as: Component = 'span',
  className,
}: WortmarkeProps) {
  return (
    <Component
      className={cn(
        'bg-[image:var(--spectral)] bg-clip-text font-heading font-bold text-transparent',
        className,
      )}
    >
      jotti
    </Component>
  )
}
