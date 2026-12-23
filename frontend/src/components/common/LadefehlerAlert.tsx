import { TriangleAlert } from 'lucide-react'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'

interface LadefehlerAlertProps {
  titel: string
  onErneutVersuchen: () => void
  className?: string
  // Fingergroßer Knopf im Service.
  touch?: boolean
}

// Für eine fehlgeschlagene Query, deren leerer Standardzustand irreführend wäre
// (z. B. Tisch scheinbar abgerechnet).
export function LadefehlerAlert({
  titel,
  onErneutVersuchen,
  className,
  touch = false,
}: LadefehlerAlertProps) {
  return (
    <Alert variant="destructive" className={className}>
      <TriangleAlert className="size-4" />
      <AlertTitle>{titel}</AlertTitle>
      <AlertDescription>
        <p>Bitte die Verbindung prüfen und erneut versuchen.</p>
        <Button
          variant="outline"
          size={touch ? 'touch' : 'sm'}
          onClick={onErneutVersuchen}
        >
          Erneut versuchen
        </Button>
      </AlertDescription>
    </Alert>
  )
}
