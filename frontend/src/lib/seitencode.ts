import type { ComponentType } from 'react'

import { VerbindungsFehler } from './Backend'

/** Route module of a page in its own file. A failed download becomes a `VerbindungsFehler`, which ErrorPage answers with a retry. */
export function seite(laden: () => Promise<ComponentType>) {
  return async () => {
    try {
      return { Component: await laden() }
    } catch (error: unknown) {
      throw new VerbindungsFehler('keine-verbindung', { cause: error })
    }
  }
}
