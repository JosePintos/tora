import { QueryClient, type QueryKey } from '@tanstack/react-query'
import { hasCode } from './graphql'

// createQueryClient makes the cache for one session. Never share one between
// sessions: a late reply for the previous user could then reach the next one.
export function createQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: {
        // The default waits for a connection. This tries, and shows the error.
        networkMode: 'always',
        retry: (failures, err) => failures < 1 && hasCode(err, 'NETWORK_ERROR'),
        // Cached data shows at once and is always refreshed behind.
        staleTime: 0,
        // Kept until the session ends. It is small.
        gcTime: Infinity,
        refetchOnWindowFocus: true,
      },
      mutations: {
        // The default pauses a save made offline and sends it later by itself.
        networkMode: 'always',
        // A repeated answerCard can record a second review.
        retry: false,
      },
    },
  })
}

// refresh fetches lists again after a change. Cancelling comes first: while a
// list loads for the first time, invalidateQueries alone keeps waiting for the
// old request, and its reply would hide the change.
export async function refresh(client: QueryClient, ...keys: QueryKey[]): Promise<void> {
  await Promise.all(keys.map((queryKey) => client.cancelQueries({ queryKey, exact: true })))
  await Promise.all(keys.map((queryKey) => client.invalidateQueries({ queryKey, exact: true })))
}
