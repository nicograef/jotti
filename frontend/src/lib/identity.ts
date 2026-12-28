import { z } from 'zod'

// Mirrors the zog rules in domain/user. The backend stores the trimmed value, so an
// untrimmed pasted credential would not match.

export const UserRole = {
  ADMIN: 'admin',
  SERVICELEITUNG: 'serviceleitung',
  SERVICE: 'service',
} as const
export type UserRole = (typeof UserRole)[keyof typeof UserRole]
export const UserRoleSchema = z.enum(UserRole)

export const UsernameSchema = z
  .string()
  .trim()
  .min(3, { error: 'Benutzername muss mindestens 3 Zeichen lang sein.' })
  .max(20, { error: 'Benutzername darf maximal 20 Zeichen lang sein.' })
  .regex(/^[a-z0-9]+$/, {
    error: 'Benutzername darf nur aus Kleinbuchstaben und Zahlen bestehen.',
  })

export const PasswordSchema = z
  .string()
  .trim()
  .min(6, { error: 'Passwort muss mindestens 6 Zeichen lang sein.' })
  .max(72, { error: 'Passwort darf maximal 72 Zeichen lang sein.' })

export const OnetimePasswordSchema = z
  .string()
  .trim()
  .regex(/^\d{6}$/, {
    error: 'Das Einmalpasswort besteht aus genau 6 Ziffern.',
  })

// Fits the field to UsernameSchema instead of naming the rule on error.
export function toUsername(name: string) {
  return name
    .toLowerCase()
    .replace(/\s+/g, '')
    .replace(/ä/g, 'ae')
    .replace(/ö/g, 'oe')
    .replace(/ü/g, 'ue')
    .replace(/ß/g, 'ss')
    .replace(/[^a-z0-9]/g, '')
}
