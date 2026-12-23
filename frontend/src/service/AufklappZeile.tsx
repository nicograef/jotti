import { ChevronDown } from 'lucide-react'

import { Button } from '@/components/ui/button'

// Öffnet einen selten gebrauchten Teil des Blatts. Der geöffnete Teil ersetzt die Zeile.
export function AufklappZeile({
  label,
  onOeffnen,
}: {
  label: string
  onOeffnen: () => void
}) {
  return (
    <Button
      variant="outline"
      className="h-11 w-full justify-between px-3"
      onClick={onOeffnen}
    >
      {label}
      <ChevronDown aria-hidden="true" />
    </Button>
  )
}
