import { useEffect } from 'react'

import { VorgangsRegisterSingleton } from '@/lib/VorgangsRegister'

/**
 * The only way to write to the Vorgangs-Register. The cleanup is mandatory: a stale entry, e.g. after
 * a Tisch or layout switch, would block the forced reload forever.
 */
export function useOffenerVorgang(offen: boolean): void {
  useEffect(() => {
    if (!offen) return undefined
    VorgangsRegisterSingleton.anmelden()
    return () => {
      VorgangsRegisterSingleton.abmelden()
    }
  }, [offen])
}
