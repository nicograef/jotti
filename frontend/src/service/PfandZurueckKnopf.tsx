import { Button } from '@/components/ui/button'

/** Zweitknopf im Dock, solange nichts ausgewählt ist: Das Blatt öffnet dann mit aufgeklapptem Pfand. */
export function PfandZurueckKnopf({ onOeffnen }: { onOeffnen: () => void }) {
  return (
    <Button
      variant="outline"
      aria-haspopup="dialog"
      className="h-11 w-full"
      onClick={onOeffnen}
    >
      Pfand zurück
    </Button>
  )
}
