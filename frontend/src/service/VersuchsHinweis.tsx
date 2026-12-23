import { AbschlussFehler } from './AbschlussFehler'

/** Steht auf der Seite über dem Knopf, der zum ungeklärten Versuch führt. */
export function VersuchsHinweis({ text }: { text: string | null }) {
  if (text === null) {
    return null
  }

  return (
    <p role="status" className="text-center text-sm font-medium">
      {text}
    </p>
  )
}

/** Im Blatt: der Fehler des letzten Versuchs, nach einem Neuladen der Hinweis. */
export function VersuchsMeldung({
  fehler,
  hinweis,
}: {
  fehler: string | null
  hinweis: string | null
}) {
  return fehler === null ? (
    <VersuchsHinweis text={hinweis} />
  ) : (
    <AbschlussFehler text={fehler} />
  )
}
