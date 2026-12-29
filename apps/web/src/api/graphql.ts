import type { TypedDocumentString } from './generated/graphql'
import { endSession, getSession } from './session'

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

export const hasCode = (err: unknown, code: string): boolean => err instanceof GraphQLError && err.code === code

const UNREACHABLE = 'Could not reach the server. Check your connection, or try again in a few minutes.'
const TOO_MANY_REQUESTS = 'Too many requests. Wait a few seconds and try again.'

// On a weak connection a request can hang for minutes, and would keep a form or
// a dialog locked. graphql() reports giving up as a NETWORK_ERROR.
const GIVE_UP_AFTER_MS = 30_000
export const giveUp = () => AbortSignal.timeout(GIVE_UP_AFTER_MS)

// eitherSignal aborts as soon as one of the two does, with the same reason. It
// stands in for AbortSignal.any, which some browsers that the build supports don't
// have (Safari before 17.4, Chrome before 116).
export function eitherSignal(a: AbortSignal, b: AbortSignal): AbortSignal {
  const either = new AbortController()
  for (const signal of [a, b]) {
    // A signal that has already aborted never sends the event again.
    if (signal.aborted) either.abort(signal.reason)
    else signal.addEventListener('abort', () => either.abort(signal.reason), { once: true })
  }
  return either.signal
}

type GraphQLResponse<T> = {
  data?: T | null
  errors?: { message: string; extensions?: { code?: string } }[]
}

// graphql sends one operation to the API. User input always travels in
// `variables`, never pasted into the query text, so it can't change the query
// (the GraphQL version of SQL injection). The document comes from `gql(...)`,
// which knows the types of its variables and its result.
export async function graphql<TResult, TVariables>(
  document: TypedDocumentString<TResult, TVariables>,
  // Required only when the operation has variables.
  ...[variables, signal]: TVariables extends Record<string, never>
    ? [variables?: undefined, signal?: AbortSignal]
    : [variables: TVariables, signal?: AbortSignal]
): Promise<TResult> {
  const { token } = getSession()
  let response: Response
  try {
    response = await fetch('/query', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
      body: JSON.stringify({ query: document.toString(), variables }),
      signal,
    })
  } catch {
    throw new GraphQLError(UNREACHABLE, 'NETWORK_ERROR')
  }

  let body: GraphQLResponse<TResult> | null = null
  try {
    body = (await response.json()) as GraphQLResponse<TResult>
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
    const code = first.extensions?.code ?? 'UNKNOWN'
    // Only the session this request belonged to can expire here. `login` uses the
    // same code for a wrong password but sends no token, and a late reply from an
    // earlier session carries a token that is no longer current.
    if (code === 'UNAUTHENTICATED' && token !== null && token === getSession().token) endSession('expired')
    throw new GraphQLError(first.message, code)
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
