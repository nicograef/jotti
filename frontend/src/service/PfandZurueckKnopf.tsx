import { Button } from '@/components/ui/button'

/** Zweitknopf im Dock, solange nichts ausgewählt ist: Das Blatt öffnet dann mit aufgeklapptem Pfand. */
export function PfandZurueckKnopf({ onOeffnen }: { onOeffnen: () => void }) {
  return (
    <Button
      variant="outline"
      size="touch"
      aria-haspopup="dialog"
      className="w-full"
      onClick={onOeffnen}
    >
      Pfand zurück
    </Button>
  )
}
