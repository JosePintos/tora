import type { Deck } from '../api/decks'
import { readyCards, type StudyStats } from '../api/study'
import { nextTextChange, waitingText } from './studySession'

// What the Today page says, and when that changes. Pure functions, so `now`
// comes in as a parameter. All times are milliseconds on this device's clock.

// The counts, and when they arrived. The API sends lengths of time, not dates,
// so adding them to `loadedAt` is right even on a device with a wrong clock.
export type LoadedCounts = { stats: StudyStats; loadedAt: number }

// `failed` is only for decks that never loaded: older ones are still useful.
export type KnownDecks = Deck[] | 'loading' | 'failed'

export type TodayView = {
  kind: 'loading' | 'ready' | 'no-decks' | 'no-cards' | 'waiting' | 'done'
  message: string
  // New cards that the daily limit holds back.
  note?: string
  action?: { label: string; to: string; primary: boolean }
  // Off where the numbers would all be zeros or unknown.
  showNumbers: boolean
}

const MINUTE = 60_000

// A card due this soon is worth waiting for.
const WAITING_LIMIT = 60 * MINUTE

const nextCardAt = ({ stats, loadedAt }: LoadedCounts): number | null =>
  stats.nextDueInSeconds == null ? null : loadedAt + stats.nextDueInSeconds * 1000

const limitResetsAt = ({ stats, loadedAt }: LoadedCounts): number => loadedAt + stats.newCardsResetInSeconds * 1000

// todayView picks the page's state. The first match wins, and "done" is last:
// it is only true when nothing else is.
export function todayView(counts: LoadedCounts | null, decks: KnownDecks, now: number): TodayView {
  if (!counts) return LOADING
  const { stats } = counts

  const ready = readyCards(stats)
  if (ready > 0) {
    return {
      kind: 'ready',
      message: ready === 1 ? '1 card is ready.' : `${ready} cards are ready.`,
      action: { label: 'Study', to: '/study', primary: true },
      showNumbers: true,
    }
  }

  const { new: unstudied, learning, review, relearning } = stats.cardsByState
  if (unstudied + learning + review + relearning === 0) return withoutCards(decks)

  const addCards = { label: 'Add cards', to: '/decks', primary: false }
  const next = nextCardAt(counts)
  if (next !== null && next - now <= WAITING_LIMIT) {
    return { kind: 'waiting', message: waitingText([next], now), action: addCards, showNumbers: true }
  }
  return {
    kind: 'done',
    message: next === null ? "You're done for now." : `You're done for now. ${nextCardText(next, now)}`,
    note: unstudied > 0 ? heldBackText(unstudied, limitResetsAt(counts), now) : undefined,
    action: addCards,
    showNumbers: true,
  }
}

const LOADING: TodayView = { kind: 'loading', message: 'Loading your counts…', showNumbers: false }

function withoutCards(decks: KnownDecks): TodayView {
  if (decks === 'loading') return LOADING
  const step = (kind: TodayView['kind'], message: string, label: string, to = '/decks'): TodayView => ({
    kind,
    message,
    action: { label, to, primary: true },
    showNumbers: false,
  })
  if (decks === 'failed') return step('no-cards', 'You have no cards yet.', 'Go to your decks')
  if (decks.length === 0) return step('no-decks', 'You have no decks yet.', 'Create your first deck')
  if (decks.length > 1) return step('no-cards', 'Your decks have no cards yet.', 'Choose a deck')
  const [{ id, name }] = decks
  return step('no-cards', `${name} has no cards yet.`, `Add cards to ${name}`, `/decks/${id}`)
}

function nextCardText(next: number, now: number): string {
  const days = calendarDays(now, next)
  if (days <= 0) return `Next card at ${clockTime(next)}.`
  return days === 1 ? 'Next card tomorrow.' : `Next card in ${days} days.`
}

function heldBackText(held: number, reset: number, now: number): string {
  const cards = held === 1 ? '1 more new card waits.' : `${held} more new cards wait.`
  const day = calendarDays(now, reset) > 0 ? 'tomorrow ' : ''
  return `${cards} The daily limit resets ${day}at ${clockTime(reset)}.`
}

// calendarDays counts local midnights, not 24 hour steps: tonight and tomorrow
// morning are a day apart. Going through UTC keeps a day of 23 or 25 hours, when
// the clocks change, one day long.
function calendarDays(from: number, to: number): number {
  const date = (time: number) => {
    const local = new Date(time)
    return Date.UTC(local.getFullYear(), local.getMonth(), local.getDate())
  }
  return Math.round((date(to) - date(from)) / (24 * 60 * MINUTE))
}

const clockTime = (time: number): string => new Intl.DateTimeFormat(undefined, { timeStyle: 'short' }).format(time)

// nextLook is when to read the clock again, or null when no text depends on it.
//
// Never more than a minute away. That keeps "tomorrow" right after midnight, and
// setTimeout fires at once for a wait over about 24 days, which a card can have.
export function nextLook(counts: LoadedCounts, kind: TodayView['kind'], now: number): number | null {
  const next = nextCardAt(counts)
  const times: (number | null)[] = []
  if (kind === 'waiting' && next !== null) times.push(nextTextChange([next], now))
  if (kind === 'done') times.push(next, limitResetsAt(counts))

  const toCome = times.filter((time) => time !== null && time > now) as number[]
  return toCome.length > 0 ? Math.min(...toCome, now + MINUTE) : null
}

// outdated tells that a card became due, or the daily limit started again, after
// these counts arrived.
export function outdated(counts: LoadedCounts, now: number): boolean {
  const next = nextCardAt(counts)
  return (next !== null && next <= now) || limitResetsAt(counts) <= now
}
