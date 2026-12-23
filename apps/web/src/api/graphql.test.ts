import { describe, expect, it, vi } from 'vitest'
import { mockApi } from '../test/api'
import { graphql } from './graphql'

const QUERY = 'query Health { health }'
const UNREACHABLE = 'Could not reach the server. Is the API running?'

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
