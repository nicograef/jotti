import { toUsername } from './identity'

export interface Einladung {
  benutzername: string
  code: string
}

/** Reads `#benutzer=…&code=…`. A code that is not six digits counts as empty. */
export function leseEinladung(hash: string): Einladung {
  const angaben = new URLSearchParams(hash.replace(/^#/, ''))
  const code = angaben.get('code') ?? ''
  return {
    benutzername: toUsername(angaben.get('benutzer') ?? ''),
    code: /^\d{6}$/.test(code) ? code : '',
  }
}
