import { DrawerContent } from '@/components/ui/drawer'

interface AbschlussContainerProps {
  // 'sheet' am Handy, 'spalte' ab lg.
  variant: 'sheet' | 'spalte'
  pending: boolean
  // Nur das Sheet; die Spalte bekommt ihre Höhe vom Layout.
  sheetClassName?: string
  children: React.ReactNode
}

// group/drawer-content und data-pending dimmen DrawerBody auch in der Spalte.
export function AbschlussContainer({
  variant,
  pending,
  sheetClassName,
  children,
}: AbschlussContainerProps) {
  if (variant === 'sheet') {
    return (
      <DrawerContent pending={pending} className={sheetClassName}>
        {children}
      </DrawerContent>
    )
  }

  return (
    <aside
      data-pending={pending || undefined}
      className="group/drawer-content flex min-h-0 flex-col overflow-hidden rounded-xl border bg-popover text-sm text-popover-foreground"
    >
      {children}
    </aside>
  )
}
