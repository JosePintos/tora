import { loadToken } from './token'

// GraphQLError is a failure the API reported, with its extensions.code
// (BAD_USER_INPUT, NOT_FOUND, UNAUTHENTICATED...). Its message is written for
// users by the API's error presenter, so it's safe to show.
export class GraphQLError extends Error {
  readonly code: string

  constructor(message: string, code: string) {
    super(message)
    this.name = 'GraphQLError'
    this.code = code
  }
}

export const isUnauthenticated = (err: unknown): boolean =>
  err instanceof GraphQLError && err.code === 'UNAUTHENTICATED'

const UNREACHABLE = 'Could not reach the server. Is the API running?'

type GraphQLResponse<T> = {
  data?: T | null
  errors?: { message: string; extensions?: { code?: string } }[]
}

// graphql sends one operation to the API. User input always travels in
// `variables`, never pasted into the query text, so it can't change the query
// (the GraphQL version of SQL injection).
export async function graphql<T>(query: string, variables?: Record<string, unknown>): Promise<T> {
  const token = loadToken()
  let response: Response
  try {
    response = await fetch('/query', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
      body: JSON.stringify({ query, variables }),
    })
  } catch {
    throw new GraphQLError(UNREACHABLE, 'NETWORK_ERROR')
  }

  // A proxy or load balancer in front of a stopped API answers with a gateway
  // error and no GraphQL body (the Vite dev proxy sends 502).
  if (response.status === 502 || response.status === 503 || response.status === 504) {
    throw new GraphQLError(UNREACHABLE, 'NETWORK_ERROR')
  }

  let body: GraphQLResponse<T>
  try {
    body = (await response.json()) as GraphQLResponse<T>
  } catch {
    throw new GraphQLError(`The server answered with HTTP ${response.status}.`, 'NETWORK_ERROR')
  }

  const first = body.errors?.[0]
  if (first) {
    throw new GraphQLError(first.message, first.extensions?.code ?? 'UNKNOWN')
  }
  if (body.data == null) {
    throw new GraphQLError('The server returned no data.', 'UNKNOWN')
  }
  return body.data
}

// errorMessage turns anything thrown into text for the UI.
export function errorMessage(err: unknown): string {
  if (err instanceof GraphQLError) return err.message
  return 'Something went wrong.'
}
