import { useQueryClient } from '@tanstack/react-query'

import { AuthSingleton } from '@/lib/Auth'
import { authBackend } from '@/lib/AuthBackend'

/** Logs in, stores the token and resolves to the start page of the role. */
export function useAnmeldung(): (
  username: string,
  password: string,
) => Promise<string> {
  const queryClient = useQueryClient()

  return async (username, password) => {
    const token = await authBackend.login(username, password)
    AuthSingleton.validateAndSetToken(token)
    // Jeder Weg zur Anmeldung (Abmelden, abgelaufenes Token) endet hier; auf
    // einem geteilten Gerät sähe die neue Servicekraft sonst kurz fremde Daten.
    queryClient.clear()
    return AuthSingleton.isAdmin ? '/admin' : '/'
  }
}
