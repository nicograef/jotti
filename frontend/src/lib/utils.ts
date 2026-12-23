import { z } from 'zod'

export { cn } from 'cn'

export const DateStringSchema = z
  .string()
  .refine((date) => !isNaN(Date.parse(date)), {
    error: 'Ungültiges Datumsformat',
  })

export function formatCents(cents: number): string {
  return (cents / 100).toFixed(2).replace('.', ',')
}

/** 129000 → "1.290,00 €", joined by NBSP (U+00A0) so it never wraps apart. */
export function formatEuro(cents: number): string {
  const gruppiert = formatCents(cents).replace(/\B(?=(?:\d{3})+,)/g, '.')
  return `${gruppiert}\u00A0€`
}

// "1 Tisch" / "3 Tische". The forms may be whole noun phrases ("Vorgang wartet" / "Vorgänge warten").
export function formatAnzahl(
  anzahl: number,
  singular: string,
  plural: string,
): string {
  return `${String(anzahl)} ${anzahl === 1 ? singular : plural}`
}

/**
 * Like {@link formatEuro} but prefixes "+" for a positive amount — for
 * difference displays where positive means surplus (Kassensturz-Differenz).
 */
export function formatEuroMitVorzeichen(cents: number): string {
  return cents > 0 ? `+${formatEuro(cents)}` : formatEuro(cents)
}

export function formatPositionName(
  produktName: string,
  varianteName: string,
): string {
  return `${produktName} ${varianteName}`.trim()
}

// Full timestamp of a history detail drawer, e.g. "8.6.2026, 11:00".
export function formatZeitpunkt(date: string): string {
  return new Date(date).toLocaleString('de-DE', {
    day: 'numeric',
    month: 'numeric',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

// HH:MM in local time; takes an ISO timestamp or epoch ms (React Query's dataUpdatedAt).
export function formatUhrzeit(zeitpunkt: string | number): string {
  return new Date(zeitpunkt).toLocaleTimeString('de-DE', {
    hour: '2-digit',
    minute: '2-digit',
  })
}

// The calendar day of a Kassensitzung is UTC-normalised.
export function formatDatum(datum: string): string {
  return new Date(datum).toLocaleDateString('de-DE', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    timeZone: 'UTC',
  })
}

export function formatDatumKurz(datum: string): string {
  return new Date(datum).toLocaleDateString('de-DE', {
    weekday: 'short',
    day: '2-digit',
    month: '2-digit',
    timeZone: 'UTC',
  })
}

export function formatDatumLang(datum: string): string {
  return new Date(datum).toLocaleDateString('de-DE', {
    weekday: 'short',
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    timeZone: 'UTC',
  })
}

/**
 * Relative timestamp for history lists. No live ticker — the value only changes
 * on re-render/refetch, which is accepted; the full timestamp stays in the
 * detail drawer.
 */
export function formatRelativeTime(
  date: string,
  now: Date = new Date(),
): string {
  const then = new Date(date)
  const diffMs = now.getTime() - then.getTime()
  const diffMin = Math.floor(diffMs / 60_000)

  if (diffMin < 1) return 'gerade eben'
  if (diffMin < 60) return `vor ${diffMin.toString()} min`

  const diffStd = Math.floor(diffMin / 60)
  if (diffStd < 6) return `vor ${diffStd.toString()} Std`

  const uhrzeit = then.toLocaleTimeString('de-DE', {
    hour: '2-digit',
    minute: '2-digit',
  })
  const gleicherTag =
    then.getFullYear() === now.getFullYear() &&
    then.getMonth() === now.getMonth() &&
    then.getDate() === now.getDate()
  if (gleicherTag) return uhrzeit

  const datum = then.toLocaleDateString('de-DE', {
    day: 'numeric',
    month: 'numeric',
  })
  return `${datum}, ${uhrzeit}`
}

const TAUSENDERPUNKTE = /^-?[1-9]\d{0,2}(?:\.\d{3})+(?:,\d{0,2})?$/

/**
 * Euro string to cents without float arithmetic. A dot before exactly three digits groups
 * thousands ("1.290,00" → 129000), otherwise it is the decimal separator; empty and invalid input
 * parse to null.
 */
export function parseCentsOderNull(euroInput: string): number | null {
  const eingabe = euroInput.trim()
  const ohneGruppierung = TAUSENDERPUNKTE.test(eingabe)
    ? eingabe.replaceAll('.', '')
    : eingabe
  const match = /^(-?)(\d*)(?:[,.](\d{0,2}))?$/.exec(ohneGruppierung)
  if (!match) return null
  const [, sign, euros, decimals = ''] = match
  if (euros === '' && decimals === '') return null
  const cents = Number(euros ?? '0') * 100 + Number(decimals.padEnd(2, '0'))
  return sign === '-' ? -cents : cents
}

export function parseCents(euroInput: string): number {
  return parseCentsOderNull(euroInput) ?? 0
}
