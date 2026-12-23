interface AbschlussFehlerProps {
  // Text des letzten Fehlschlags; `null` = kein Fehler.
  text: string | null
}

// Steht im Fuß des Blatts direkt über dem Bestätigen-Knopf: Ein Toast läge am
// Handy über den Knöpfen und verschwände, bevor ihn jemand liest.
export function AbschlussFehler({ text }: AbschlussFehlerProps) {
  if (text === null) {
    return null
  }

  return (
    <p
      role="alert"
      className="text-center text-sm font-medium text-destructive"
    >
      {text}
    </p>
  )
}
