import { useQueryClient } from '@tanstack/react-query'

import { AuthSingleton } from '@/lib/Auth'
import { authBackend } from '@/lib/AuthBackend'

export function useAnmeldung(): (
  username: string,
  password: string,
) => Promise<string> {
  const queryClient = useQueryClient()

  return async (username, password) => {
    const token = await authBackend.login(username, password)
    AuthSingleton.validateAndSetToken(token)
    // Auf einem geteilten Gerät sähe die neue Servicekraft sonst kurz fremde Daten.
    queryClient.clear()
    return AuthSingleton.isAdmin ? '/admin' : '/'
  }
}
