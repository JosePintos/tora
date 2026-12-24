import { describe, expect, it } from 'vitest'
import type { AnsweredSchedule } from '../api/study'
import {
  EMPTY_SESSION,
  answerCount,
  comingBackAfter,
  emptyQueueMessage,
  forgetCard,
  nextTextChange,
  recordAnswer,
  waitingText,
} from './studySession'

const MINUTE = 60_000
const NOW = 1_800_000_000_000

const schedule = (cardId: string, state: AnsweredSchedule['state'], waitMs: number, server = NOW): AnsweredSchedule => ({
  cardId,
  state,
  due: new Date(server + waitMs).toISOString(),
  lastReview: new Date(server).toISOString(),
})

describe('recordAnswer', () => {
  it('counts each answer by its rating', () => {
    let session = recordAnswer(EMPTY_SESSION, 'GOOD', schedule('a', 'REVIEW', MINUTE), NOW)
    session = recordAnswer(session, 'AGAIN', schedule('b', 'LEARNING', MINUTE), NOW)
    session = recordAnswer(session, 'GOOD', schedule('b', 'REVIEW', MINUTE), NOW)

    expect(session.tally).toEqual({ AGAIN: 1, HARD: 0, GOOD: 2, EASY: 0 })
    expect(answerCount(session)).toBe(3)
    expect(answerCount(EMPTY_SESSION)).toBe(0)
  })

  it.each(['LEARNING', 'RELEARNING'] as const)('waits for a card in %s, until it is answered into another state', (state) => {
    const session = recordAnswer(EMPTY_SESSION, 'AGAIN', schedule('a', state, 10 * MINUTE), NOW)
    expect(comingBackAfter(session, NOW)).toEqual([NOW + 10 * MINUTE])

    expect(comingBackAfter(recordAnswer(session, 'GOOD', schedule('a', 'REVIEW', MINUTE), NOW), NOW)).toEqual([])
  })

  it('measures the wait between server times, so a wrong device clock changes nothing', () => {
    const hourAhead = schedule('a', 'LEARNING', MINUTE, NOW + 60 * MINUTE)

    expect(comingBackAfter(recordAnswer(EMPTY_SESSION, 'AGAIN', hourAhead, NOW), NOW)).toEqual([NOW + MINUTE])
  })

  it('uses the due time as it is when there is no last review', () => {
    const answered = { ...schedule('a', 'LEARNING', MINUTE), lastReview: null }

    expect(comingBackAfter(recordAnswer(EMPTY_SESSION, 'AGAIN', answered, NOW + 5), NOW)).toEqual([NOW + MINUTE])
  })
})

describe('comingBackAfter', () => {
  const session = recordAnswer(
    recordAnswer(EMPTY_SESSION, 'AGAIN', schedule('a', 'LEARNING', MINUTE), NOW),
    'GOOD',
    schedule('b', 'LEARNING', 10 * MINUTE),
    NOW,
  )

  it('leaves out cards that were ready by then, even at that very moment', () => {
    expect(comingBackAfter(session, NOW + MINUTE - 1)).toHaveLength(2)
    expect(comingBackAfter(session, NOW + MINUTE)).toEqual([NOW + 10 * MINUTE])
  })

  it('leaves out one card, and cards that were forgotten', () => {
    expect(comingBackAfter(session, NOW, 'b')).toEqual([NOW + MINUTE])
    expect(comingBackAfter(forgetCard(session, 'a'), NOW)).toEqual([NOW + 10 * MINUTE])
  })
})

describe('waitingText and nextTextChange', () => {
  it.each([
    [1, 'Next card in less than a minute.'],
    [MINUTE, 'Next card in less than a minute.'],
    [MINUTE + 1, 'Next card in about 2 minutes.'],
    [10 * MINUTE, 'Next card in about 10 minutes.'],
  ])('%i ms: %s', (left, text) => {
    expect(waitingText([NOW + left], NOW)).toBe(text)
  })

  it('names the earliest card and counts them all', () => {
    expect(waitingText([NOW + 9 * MINUTE, NOW + 3 * MINUTE], NOW)).toBe(
      'Next card in about 3 minutes. 2 cards come back soon.',
    )
  })

  it.each([30_000, MINUTE, 90_000, 2 * MINUTE, 10 * MINUTE])('with %i ms left, the text changes exactly then', (left) => {
    const times = [NOW + left]
    const change = nextTextChange(times, NOW)!

    expect(change).toBeGreaterThan(NOW)
    expect(waitingText(times, change - 1)).toBe(waitingText(times, NOW))
    if (change < times[0]) expect(waitingText(times, change)).not.toBe(waitingText(times, NOW))
  })

  it('has nothing to wait for once every time has passed', () => {
    expect(nextTextChange([NOW], NOW)).toBeNull()
    expect(nextTextChange([], NOW)).toBeNull()
  })
})

// The order matters: the page may only say "done" when nothing else is true.
describe('emptyQueueMessage', () => {
  const soon = [NOW + MINUTE]
  const nothing = { ready: 0, learning: 0 }

  it.each([
    ['a waiting card is ready', [NOW, NOW + MINUTE], nothing, 'ready', 'A card is ready.'],
    ['the counts show one ready card', soon, { ready: 1, learning: 1 }, 'ready', 'A card is ready.'],
    ['the counts show ready cards', [], { ready: 4, learning: 0 }, 'ready', 'Cards are ready.'],
    ['a card is waiting', soon, 'failed', 'waiting', 'Next card in less than a minute.'],
    ['the counts are loading', [], 'loading', 'nothing', 'Nothing is ready right now.'],
    ['the counts failed', [], 'failed', 'nothing', 'Nothing is ready right now.'],
    ['cards are in learning', [], { ready: 0, learning: 2 }, 'nothing', 'Cards you are learning come back in a few minutes.'],
  ] as const)('when %s', (_, times, counts, kind, text) => {
    expect(emptyQueueMessage([...times], counts, NOW)).toMatchObject({ kind, text })
  })

  it('says you are done only when nothing is ready, waiting or in learning', () => {
    expect(emptyQueueMessage([], nothing, NOW).text).toMatch(/^You're done for now/)
  })

  it('announces nothing until the counts are in, and never the minutes', () => {
    expect(emptyQueueMessage([], 'loading', NOW).announcement).toBe('')
    expect(emptyQueueMessage([], 'failed', NOW).announcement).toBe('Nothing is ready right now.')
    expect(emptyQueueMessage(soon, 'loading', NOW).announcement).toBe('The next card comes back soon.')
  })
})
