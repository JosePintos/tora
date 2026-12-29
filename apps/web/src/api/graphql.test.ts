import { describe, expect, it, vi } from 'vitest'
import { apiError, deferred, mockApi, type Reply } from '../test/api'
import { TypedDocumentString } from './generated/graphql'
import { eitherSignal, graphql } from './graphql'
import { endSession, getSession, startSession } from './session'

const QUERY = new TypedDocumentString<{ health: string }, Record<string, never>>('query Health { health }')
const UNREACHABLE = 'Could not reach the server. Check your connection, or try again in a few minutes.'

describe('graphql: replies that did not come from the API', () => {
  it('reports the gateway limit as too many requests', async () => {
    mockApi(() => ({ status: 429 }))

    await expect(graphql(QUERY)).rejects.toMatchObject({
      code: 'RATE_LIMITED',
      message: 'Too many requests. Wait a few seconds and try again.',
    })
  })

  it.each([403, 500, 502, 503, 504])('reports HTTP %i without an errors list as unreachable', async (status) => {
    mockApi(() => ({ status }))

    await expect(graphql(QUERY)).rejects.toMatchObject({ code: 'NETWORK_ERROR', message: UNREACHABLE })
  })

  it('reports a failed status with an HTML page as unreachable', async () => {
    vi.stubGlobal('fetch', async () => new Response('<h1>Bad gateway</h1>', { status: 502 }))

    await expect(graphql(QUERY)).rejects.toMatchObject({ code: 'NETWORK_ERROR', message: UNREACHABLE })
  })

  it("keeps the API's own error when it comes with a failed status", async () => {
    mockApi(() => ({
      status: 422,
      errors: [{ message: 'introspection is disabled', extensions: { code: 'GRAPHQL_VALIDATION_FAILED' } }],
    }))

    await expect(graphql(QUERY)).rejects.toMatchObject({
      code: 'GRAPHQL_VALIDATION_FAILED',
      message: 'introspection is disabled',
    })
  })
})

// covers: AC-5, AC-11
describe('graphql: when a reply ends the session', () => {
  it('ends it when the current token is refused', async () => {
    startSession('a')
    mockApi(() => apiError('UNAUTHENTICATED'))

    await expect(graphql(QUERY)).rejects.toMatchObject({ code: 'UNAUTHENTICATED' })

    expect(getSession()).toEqual({ token: null, endReason: 'expired' })
    expect(localStorage.getItem('tora.token')).toBeNull()
  })

  it('does not call a wrong password an expired session', async () => {
    endSession('signed-out')
    mockApi(() => apiError('UNAUTHENTICATED'))

    await expect(graphql(QUERY)).rejects.toThrow()

    expect(getSession().endReason).toBe('signed-out')
  })

  it('ignores a late reply that belongs to the previous session', async () => {
    startSession('a')
    const late = deferred<Reply>()
    mockApi(() => late.promise)
    const request = graphql(QUERY)
    startSession('b')

    late.resolve(apiError('UNAUTHENTICATED'))
    await expect(request).rejects.toThrow()

    expect(getSession().token).toBe('b')
  })

  it('joins the session another tab has just started, instead of ending it for both', async () => {
    startSession('a')
    mockApi(() => {
      localStorage.setItem('tora.token', 'b') // its storage event has not arrived yet
      return apiError('UNAUTHENTICATED')
    })

    await expect(graphql(QUERY)).rejects.toThrow()

    expect(getSession()).toEqual({ token: 'b', endReason: null })
    expect(localStorage.getItem('tora.token')).toBe('b')
  })
})

// covers: spec 0012 AC-13
describe('eitherSignal', () => {
  it.each([
    ['first', 0],
    ['second', 1],
  ])('aborts with the reason of the %s signal, and keeps it', (_name, index) => {
    const pair = [new AbortController(), new AbortController()]
    const either = eitherSignal(pair[0].signal, pair[1].signal)
    expect(either.aborted).toBe(false)

    pair[index].abort('one')
    pair[1 - index].abort('other')

    expect(either.aborted).toBe(true)
    expect(either.reason).toBe('one')
  })

  it.each([
    ['first', 0],
    ['second', 1],
  ])('is aborted from the start when the %s signal already is', (_name, index) => {
    const pair = [new AbortController(), new AbortController()]
    pair[index].abort('early')

    const either = eitherSignal(pair[0].signal, pair[1].signal)

    expect(either.aborted).toBe(true)
    expect(either.reason).toBe('early')
  })
})
