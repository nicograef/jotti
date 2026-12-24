import type { QueryClient } from '@tanstack/react-query'
import { act } from '@testing-library/react'

/** Refetches every query and returns once the UI shows the outcome, also a failed one. */
export async function refetchAll(queryClient: QueryClient): Promise<void> {
  await act(async () => {
    await queryClient.refetchQueries()
    // TanStack Query notifies its observers in the next macrotask.
    await new Promise((resolve) => setTimeout(resolve, 0))
  })
}
