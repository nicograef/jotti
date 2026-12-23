import { useState } from 'react'

import { useOffenerVorgang } from './use-offener-vorgang'

export interface MengenSteuerung<K extends string | number> {
  mengen: Record<K, number>
  add: (key: K) => void
  remove: (key: K) => void
  reset: () => void
  setAll: (
    next:
      Record<K, number> | ((vorher: Record<K, number>) => Record<K, number>),
  ) => void
}

/**
 * Quantity-selector state keyed by id. `max` caps a key's quantity on `add`; `setAll` bypasses it, so its caller must stay within the cap.
 * `start` seeds the first render, e.g. with a selection restored after a reload.
 * `setAll` takes a value or an updater; the updater sees the latest state, so rapid taps compose.
 */
export function useMengen<K extends string | number>(
  max?: (key: K) => number,
  start?: Record<K, number>,
): MengenSteuerung<K> {
  const [mengen, setMengen] = useState<Record<K, number>>(
    // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- an empty record holds no key yet
    () => start ?? ({} as Record<K, number>),
  )

  // Any selected quantity is work that a forced reload would throw away.
  // Reported centrally here rather than at each call site.
  useOffenerVorgang(Object.values<number>(mengen).some((menge) => menge > 0))

  const add = (key: K) => {
    setMengen((prev) => {
      const current = prev[key] || 0
      if (max && current >= max(key)) return prev
      return { ...prev, [key]: current + 1 }
    })
  }

  const remove = (key: K) => {
    setMengen((prev) => {
      const current = prev[key] || 0
      if (current <= 0) return prev
      return { ...prev, [key]: current - 1 }
    })
  }

  const reset = () => {
    // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- an empty record holds no key yet
    setMengen({} as Record<K, number>)
  }

  const setAll: MengenSteuerung<K>['setAll'] = (next) => {
    setMengen(next)
  }

  return { mengen, add, remove, reset, setAll }
}
