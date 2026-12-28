import { useEffect, useRef } from 'react'

/**
 * `true` only on the first render where `bereit` holds, so the entry animates on first build, never
 * on refetch. The flag is a ref because an extra render would cut the fresh animation.
 */
export function useErstAufbau(bereit: boolean): boolean {
  const aufgebautRef = useRef(false)
  useEffect(() => {
    if (bereit) {
      aufgebautRef.current = true
    }
  }, [bereit])
  // oxlint-disable-next-line react/refs -- reading the ref during render is intended, see above
  return bereit && !aufgebautRef.current
}
