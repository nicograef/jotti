import { useQuery } from '@tanstack/react-query'

import { BackendSingleton } from '@/lib/Backend'
import type { QueryResult } from '@/lib/queryClient'

import type { User } from './User'
import { UserBackend } from './UserBackend'

export const userBackend = new UserBackend(BackendSingleton)

export const ALLE_USERS_KEY = 'alle-users'

export function useAllUsers(): QueryResult<User[]> & { users: User[] } {
  const {
    data: users = [] as User[],
    isPending,
    isLoadingError,
    refetch,
  } = useQuery({
    queryKey: [ALLE_USERS_KEY],
    queryFn: () => userBackend.getAllUsers(),
  })
  return { users, isPending, isLoadingError, refetch }
}
