import { loadToken } from './token'

// GraphQLError is a failure the API reported, with its extensions.code
// (BAD_USER_INPUT, NOT_FOUND, RATE_LIMITED...). Its message is written for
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
const TOO_MANY_REQUESTS = 'Too many requests. Wait a few seconds and try again.'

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

  let body: GraphQLResponse<T> | null = null
  try {
    body = (await response.json()) as GraphQLResponse<T>
  } catch {
    // Not JSON, for example an HTML error page. Handled below.
  }

  // A failed status without an errors list didn't come from the API but from
  // something in front of it: API Gateway's own 429 and 5xx replies, or the Vite
  // dev proxy's 502 when the API is stopped.
  if (response.status >= 400 && !Array.isArray(body?.errors)) {
    if (response.status === 429) throw new GraphQLError(TOO_MANY_REQUESTS, 'RATE_LIMITED')
    throw new GraphQLError(UNREACHABLE, 'NETWORK_ERROR')
  }
  if (body === null) {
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
