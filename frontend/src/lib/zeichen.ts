// Codepoints wie im Backend (utf8.RuneCountInString), nicht Grapheme: Ein Emoji mit Hautfarbe
// zählt zwei Zeichen.
function codepoints(text: string): string[] {
  return Array.from(text)
}

export function zeichenAnzahl(text: string): number {
  return codepoints(text).length
}

export function kuerzeAufZeichen(text: string, max: number): string {
  return codepoints(text).slice(0, max).join('')
}
