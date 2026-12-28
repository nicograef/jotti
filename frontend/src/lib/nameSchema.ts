import { z } from 'zod'

// `.trim()` mirrors the backend zog `.Trim()`, so a blank name fails in the form instead of
// as an anonymous validation_error.
export function createNameSchema(maxLength: number) {
  return z
    .string()
    .trim()
    .min(3, { error: 'Das sieht nicht nach einem echten Namen aus.' })
    .max(maxLength, { error: 'Der Name ist zu lang.' })
}
