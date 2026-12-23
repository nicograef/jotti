import {
  DrawerDescription,
  DrawerHeader,
  DrawerTitle,
} from '@/components/ui/drawer'

interface AbschlussHeaderProps {
  // 'sheet' braucht die Radix-Dialog-Primitive DrawerTitle/DrawerDescription für
  // die A11y des Bottom-Sheets; in 'spalte' gibt es keinen Dialog-Kontext.
  variant: 'sheet' | 'spalte'
  eyebrow: string
  title: string
  // Nur im Sheet als sr-only Dialog-Description verwendet.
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
