import { vi } from 'vitest'
import type { StudyStories } from '../api/stories'
import type { StudyStats } from '../api/study'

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
      const reply = await Promise.race([handler(op), aborted(init.signal)])
      const { status = 200, ...payload } = reply
      return { status, json: async () => payload }
    }),
  )
  return sent
}

// aborted rejects once the request is given up, as fetch does.
function aborted(signal: AbortSignal | null | undefined): Promise<never> {
  return new Promise((_, reject) => signal?.addEventListener('abort', () => reject(signal.reason)))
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

// studyStories is the reply to StudyStories. By default the card has none.
export function studyStories(cardStories: Partial<StudyStories> = {}): Reply {
  return { data: { cardStories: { wordStory: null, kanji: [], ...cardStories } } }
}

// studyStats is the reply to StudyStats, which every page asks for.
export function studyStats(dueNow = 0, newLeftToday = 0, reviewedToday = 0, learning = 2, relearning = 1): Reply {
  return counts({
    dueNow,
    newLeftToday,
    reviewedToday,
    cardsByState: { new: 30, learning, review: 5, relearning },
  })
}

// counts is the same reply, for tests that care about only some of the values.
// By default nothing is ready, one card is in review, and none is due later.
export function counts(values: Partial<StudyStats>): Reply {
  const studyStats: StudyStats = {
    dueNow: 0,
    newLeftToday: 0,
    reviewedToday: 0,
    cardsByState: { new: 0, learning: 0, review: 1, relearning: 0 },
    nextDueInSeconds: null,
    newCardsResetInSeconds: 12 * 60 * 60,
    ...values,
  }
  return { data: { studyStats } }
}

export const count = (sent: Operation[], name: string): number => sent.filter((op) => op.name === name).length
