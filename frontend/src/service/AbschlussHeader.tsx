import {
  DrawerDescription,
  DrawerHeader,
  DrawerTitle,
} from '@/components/ui/drawer'

interface AbschlussHeaderProps {
  // DrawerTitle und DrawerDescription brauchen den Dialog-Kontext, den nur 'sheet' hat.
  variant: 'sheet' | 'spalte'
  eyebrow: string
  title: string
  // Nur im Sheet, für Screenreader.
  description: string
}

export function AbschlussHeader({
  variant,
  eyebrow,
  title,
  description,
}: AbschlussHeaderProps) {
  return (
    <DrawerHeader className="mx-auto w-full max-w-sm flach:py-2">
      <p className="text-xs font-medium uppercase tracking-wide text-muted-foreground flach:hidden">
        {eyebrow}
      </p>
      {variant === 'sheet' ? (
        <>
          <DrawerTitle className="text-[22px] font-semibold flach:text-base">
            {title}
          </DrawerTitle>
          <DrawerDescription className="sr-only">
            {description}
          </DrawerDescription>
        </>
      ) : (
        <h2 className="font-heading text-[22px] font-semibold text-foreground">
          {title}
        </h2>
      )}
    </DrawerHeader>
  )
}
