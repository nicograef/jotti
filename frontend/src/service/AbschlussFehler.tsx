interface AbschlussFehlerProps {
  text: string | null
}

// Ein Toast läge am Handy über den Knöpfen und verschwände, bevor ihn jemand liest.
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
