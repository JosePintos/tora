import { vi } from 'vitest'

// A fake API at the network boundary. Tests stub `fetch`, not our own graphql
// client, so the real request building and error mapping run too.

export type Operation = {
  name: string
  variables: Record<string, unknown>
}

export type Reply = {
  data?: unknown
  errors?: { message: string; extensions?: { code?: string } }[]
  // HTTP status, 200 unless set.
  status?: number
}

// mockApi answers each GraphQL operation with whatever `handler` returns.
// A handler that throws simulates an unreachable server. Returns the list of
// operations sent, in order.
export function mockApi(handler: (op: Operation) => Reply | Promise<Reply>): Operation[] {
  const sent: Operation[] = []
  vi.stubGlobal(
    'fetch',
    vi.fn(async (_url: string, init: RequestInit) => {
      const body = JSON.parse(String(init.body)) as { query: string; variables?: Record<string, unknown> }
      const name = /(?:query|mutation)\s+(\w+)/.exec(body.query)?.[1] ?? ''
      const op = { name, variables: body.variables ?? {} }
      sent.push(op)
      const reply = await handler(op)
      const { status = 200, ...payload } = reply
      return { status, json: async () => payload }
    }),
  )
  return sent
}

export function apiError(code: string, message = `Server said ${code}`): Reply {
  return { errors: [{ message, extensions: { code } }] }
}

// deferred gives a promise you settle by hand, to hold a request in flight.
export function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

// studyStats is the reply to StudyStats, which every page asks for.
export function studyStats(dueNow = 0, newLeftToday = 0, reviewedToday = 0, learning = 2, relearning = 1): Reply {
  return {
    data: {
      studyStats: {
        dueNow,
        newLeftToday,
        reviewedToday,
        cardsByState: { new: 30, learning, review: 5, relearning },
      },
    },
  }
}

export const count = (sent: Operation[], name: string): number => sent.filter((op) => op.name === name).length
