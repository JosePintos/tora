import { describe, expect, it, vi } from 'vitest'
import type { StudyStats } from '../api/study'
import { nextLook, outdated, todayView, type KnownDecks, type LoadedCounts } from './today'

const SECOND = 1000
const MINUTE = 60 * SECOND
const HOUR = 60 * MINUTE
const DAY = 24 * HOUR

// Its clocks go back on 25 October 2026, a day of 25 hours, and forward on 28
// March 2027, a day of 23.
// Set here, not in beforeEach, because the tables below already use it.
vi.stubEnv('TZ', 'Europe/Madrid')

const local = (day: number, hour: number, minute = 0, month = 3) => new Date(2026, month - 1, day, hour, minute).getTime()
const NOW = local(10, 15)
const at = (time: number) => new Intl.DateTimeFormat(undefined, { timeStyle: 'short' }).format(time)

function counts(values: Partial<StudyStats> = {}, loadedAt = NOW): LoadedCounts {
  return {
    stats: {
      dueNow: 0,
      newLeftToday: 0,
      reviewedToday: 0,
      cardsByState: { new: 0, learning: 0, review: 1, relearning: 0 },
      nextDueInSeconds: null,
      newCardsResetInSeconds: 12 * 3600,
      ...values,
    },
    loadedAt,
  }
}

const dueIn = (ms: number, now = NOW) => counts({ nextDueInSeconds: ms / SECOND }, now)
const deck = (id: string, name: string) => ({ id, name, cardCount: 0 })
const noCards = counts({ cardsByState: { new: 0, learning: 0, review: 0, relearning: 0 } })

// covers: AC-2, AC-3, AC-4, AC-5, AC-7
describe('todayView', () => {
  const kana = deck('d1', 'Kana')
  it.each<[string, LoadedCounts | null, KnownDecks, object]>([
    ['no counts yet', null, [kana], { kind: 'loading', message: 'Loading your counts…', showNumbers: false }],
    [
      'several ready cards',
      counts({ dueNow: 12, newLeftToday: 8 }),
      'failed',
      { kind: 'ready', message: '20 cards are ready.', action: { label: 'Study', to: '/study', primary: true }, showNumbers: true },
    ],
    ['one ready card', counts({ newLeftToday: 1 }), 'loading', { kind: 'ready', message: '1 card is ready.' }],
    ['no cards, and the decks still loading', noCards, 'loading', { kind: 'loading', showNumbers: false }],
    [
      'no decks',
      noCards,
      [],
      {
        kind: 'no-decks',
        message: 'You have no decks yet.',
        action: { label: 'Create your first deck', to: '/decks', primary: true },
        showNumbers: false,
      },
    ],
    [
      'one empty deck',
      noCards,
      [kana],
      {
        kind: 'no-cards',
        message: 'Kana has no cards yet.',
        action: { label: 'Add cards to Kana', to: '/decks/d1', primary: true },
        showNumbers: false,
      },
    ],
    [
      'several empty decks',
      noCards,
      [kana, deck('d2', 'Verbs')],
      { kind: 'no-cards', message: 'Your decks have no cards yet.', action: { label: 'Choose a deck', to: '/decks', primary: true } },
    ],
    [
      'no cards, and the decks failed',
      noCards,
      'failed',
      { kind: 'no-cards', message: 'You have no cards yet.', action: { label: 'Go to your decks', to: '/decks', primary: true } },
    ],
    [
      'a card in 8 minutes',
      dueIn(7.5 * MINUTE),
      'loading',
      { kind: 'waiting', message: 'Next card in about 8 minutes.', action: { label: 'Add cards', to: '/decks', primary: false }, showNumbers: true },
    ],
    ['a card in exactly one hour', dueIn(HOUR), [], { kind: 'waiting', message: 'Next card in about 60 minutes.' }],
    ['a card a second later than that', dueIn(HOUR + SECOND), [], { kind: 'done' }],
    [
      'nothing due later',
      counts(),
      'failed',
      { kind: 'done', message: "You're done for now.", note: undefined, action: { label: 'Add cards', to: '/decks', primary: false }, showNumbers: true },
    ],
  ])('%s', (_, known, decks, want) => {
    expect(todayView(known, decks, NOW)).toMatchObject(want)
  })

  it('keeps the last minute while the time has passed and new counts load', () => {
    expect(todayView(dueIn(MINUTE), [], NOW + 2 * MINUTE).message).toBe('Next card in less than a minute.')
  })

  // covers: AC-7. Local calendar days, not steps of 24 hours.
  it.each([
    ['later today', NOW, 3 * HOUR + 40 * MINUTE, `Next card at ${at(local(10, 18, 40))}.`],
    ['just before midnight', NOW, 9 * HOUR - MINUTE, `Next card at ${at(local(10, 23, 59))}.`],
    ['at midnight', NOW, 9 * HOUR, 'Next card tomorrow.'],
    ['a few hours later, but after midnight', local(10, 22), 4 * HOUR, 'Next card tomorrow.'],
    ['at the end of tomorrow', NOW, 33 * HOUR - MINUTE, 'Next card tomorrow.'],
    ['in three days', NOW, 3 * DAY, 'Next card in 3 days.'],
    ['in years', NOW, 36500 * DAY, 'Next card in 36500 days.'],
    ['two dates later, over a day of 25 hours', local(24, 23, 30, 10), 26 * HOUR, 'Next card in 2 days.'],
    ['the next date, in a day of 25 hours', local(25, 0, 0, 10), 25 * HOUR, 'Next card tomorrow.'],
    ['the same date, 24 hours later', local(25, 0, 0, 10), 24 * HOUR, `Next card at ${at(local(25, 23, 0, 10))}.`],
    ['the next date, in a day of 23 hours', new Date(2027, 2, 28).getTime(), 23 * HOUR, 'Next card tomorrow.'],
  ])('done, with the next card %s', (_, now, wait, text) => {
    expect(todayView(dueIn(wait, now), [], now).message).toBe(`You're done for now. ${text}`)
  })

  // covers: AC-8
  it.each([
    [30, 6 * HOUR, `30 more new cards wait. The daily limit resets at ${at(local(10, 21))}.`],
    [1, 6 * HOUR, `1 more new card waits. The daily limit resets at ${at(local(10, 21))}.`],
    [2, 18 * HOUR, `2 more new cards wait. The daily limit resets tomorrow at ${at(local(11, 9))}.`],
  ])('says that %i new cards are held back', (held, reset, note) => {
    const stats = { cardsByState: { new: held, learning: 0, review: 1, relearning: 0 }, newCardsResetInSeconds: reset / SECOND }
    expect(todayView(counts(stats), [], NOW)).toMatchObject({ kind: 'done', note })
  })
})

// covers: AC-7, AC-8
it.each([
  ['en-GB', '18:40', '21:00'],
  ['en-US', '6:40 PM', '9:00 PM'],
])('writes times the way a device in %s does', (language, next, reset) => {
  const { DateTimeFormat } = Intl
  // Used only when the code doesn't choose a language itself.
  const spy = vi.spyOn(Intl, 'DateTimeFormat').mockImplementation(function (chosen, options) {
    return new DateTimeFormat(chosen ?? language, options)
  })
  const { message, note } = todayView(
    counts({
      nextDueInSeconds: (3 * HOUR + 40 * MINUTE) / SECOND,
      cardsByState: { new: 2, learning: 0, review: 1, relearning: 0 },
      newCardsResetInSeconds: (6 * HOUR) / SECOND,
    }),
    [],
    NOW,
  )
  spy.mockRestore()

  // Some versions put a narrow space before PM.
  const plain = (text = '') => text.replace(/\s/g, ' ')
  expect(plain(message)).toBe(`You're done for now. Next card at ${next}.`)
  expect(plain(note)).toBe(`2 more new cards wait. The daily limit resets at ${reset}.`)
})

// covers: AC-5, AC-6, AC-7
describe('nextLook', () => {
  it.each<[string, LoadedCounts, 'waiting' | 'done' | 'ready' | 'no-decks', number | null]>([
    ['when the minutes change', dueIn(7.5 * MINUTE), 'waiting', 30 * SECOND],
    ['when the card is due', dueIn(40 * SECOND), 'waiting', 40 * SECOND],
    ['never more than a minute away', dueIn(60 * DAY), 'done', MINUTE],
    ['at the reset', counts({ newCardsResetInSeconds: 20 }), 'done', 20 * SECOND],
    ['not at all once cards are ready', dueIn(5 * MINUTE), 'ready', null],
    ['not at all without cards', counts(), 'no-decks', null],
  ])('%s', (_, known, kind, wait) => {
    expect(nextLook(known, kind, NOW)).toBe(wait === null ? null : NOW + wait)
  })

  it('has nothing more to look at once the time passed', () => {
    expect(nextLook(dueIn(MINUTE), 'waiting', NOW + MINUTE)).toBeNull()
  })
})

describe('outdated', () => {
  it.each([
    ['before both times', dueIn(2 * MINUTE), false],
    ['when the card is due', dueIn(MINUTE), true],
    ['at the reset', counts({ newCardsResetInSeconds: 60 }), true],
    ['with no next card', counts(), false],
  ])('%s: %s', (_, known, want) => {
    expect(outdated(known, NOW + MINUTE)).toBe(want)
  })
})
