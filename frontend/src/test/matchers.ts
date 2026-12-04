import { expect } from 'vitest'

export const UUID =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/

/** Asymmetric matcher for a UUID, typed as the string it stands in for. */
export function anyUuid(): string {
  const matcher: unknown = expect.stringMatching(UUID)
  return matcher as string
}
