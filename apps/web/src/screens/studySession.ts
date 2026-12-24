import type { AnsweredSchedule, Rating } from '../api/study'

// The study session: what you answered on this visit, and which of those cards
// come back within minutes. Pure functions, so every time comes in as a
// parameter. All times are milliseconds on this device's clock.

export type Tally = Record<Rating, number>

export type Session = {
  // Answers the server confirmed.
  tally: Tally
  // Card ID to the time it is ready again.
  waiting: ReadonlyMap<string, number>
}

export const EMPTY_SESSION: Session = {
  tally: { AGAIN: 0, HARD: 0, GOOD: 0, EASY: 0 },
  waiting: new Map(),
}

export const answerCount = ({ tally }: Session): number => tally.AGAIN + tally.HARD + tally.GOOD + tally.EASY

export function recordAnswer(session: Session, rating: Rating, schedule: AnsweredSchedule, repliedAt: number): Session {
  const { cardId, state } = schedule
  const waiting = new Map(session.waiting)
  // Only these two states have steps of minutes. Other cards return in a day or more.
  if (state === 'LEARNING' || state === 'RELEARNING') waiting.set(cardId, readyAt(schedule, repliedAt))
  else waiting.delete(cardId)
  return { tally: { ...session.tally, [rating]: session.tally[rating] + 1 }, waiting }
}

// The wait is the difference between two server times, so a wrong clock on this
// device doesn't change it. The reply arrives after the server's `lastReview`,
// so the result is never too early.
function readyAt({ due, lastReview }: AnsweredSchedule, repliedAt: number): number {
  // The schema allows null, though an answered card always has one.
  if (lastReview == null) return Date.parse(due)
  return repliedAt + Date.parse(due) - Date.parse(lastReview)
}

export function forgetCard(session: Session, cardId: string): Session {
  const waiting = new Map(session.waiting)
  waiting.delete(cardId)
  return { ...session, waiting }
}

// comingBackAfter lists when the waiting cards are ready, leaving out any that
// was ready by `time`, and `exceptCardId`.
export function comingBackAfter(session: Session, time: number, exceptCardId?: string): number[] {
  return [...session.waiting].filter(([id, ready]) => id !== exceptCardId && ready > time).map(([, ready]) => ready)
}

const MINUTE = 60_000

// waitingText needs at least one time still to come.
export function waitingText(times: number[], now: number): string {
  const left = Math.min(...times) - now
  const next =
    left <= MINUTE ? 'Next card in less than a minute.' : `Next card in about ${Math.ceil(left / MINUTE)} minutes.`
  return times.length > 1 ? `${next} ${times.length} cards come back soon.` : next
}

// nextTextChange is when waitingText says something else, or a card gets ready.
export function nextTextChange(times: number[], now: number): number | null {
  const next = Math.min(...times.filter((time) => time > now))
  if (next === Infinity) return null
  const minutes = Math.ceil((next - now) / MINUTE)
  return next - (minutes - 1) * MINUTE
}

// The API's counts, as far as this round can trust them. `loading` also stands
// for counts from before the round: they could wrongly say that you are done.
export type Counts = 'loading' | 'failed' | { ready: number; learning: number }

export type EmptyQueueMessage = {
  kind: 'ready' | 'waiting' | 'nothing'
  text: string
  // What a screen reader hears. Empty until the message is settled, and without
  // minutes, so it isn't spoken again each minute.
  announcement: string
}

// emptyQueueMessage says what an empty queue means. `times` are the waiting
// cards the queue could not have held yet. The first match wins, and "done" is
// last: it is only true when nothing else is.
export function emptyQueueMessage(times: number[], counts: Counts, now: number): EmptyQueueMessage {
  const say = (kind: EmptyQueueMessage['kind'], text: string, announcement = text) => ({ kind, text, announcement })
  const known = typeof counts === 'object' ? counts : null

  if (times.some((time) => time <= now)) return say('ready', 'A card is ready.')
  if (known && known.ready > 0) return say('ready', known.ready === 1 ? 'A card is ready.' : 'Cards are ready.')
  if (times.length > 0) return say('waiting', waitingText(times, now), 'The next card comes back soon.')
  if (!known) {
    const text = 'Nothing is ready right now.'
    return say('nothing', text, counts === 'failed' ? text : '')
  }
  if (known.learning > 0) return say('nothing', 'Cards you are learning come back in a few minutes.')
  return say('nothing', "You're done for now. Nothing is due and there are no new cards left for today.")
}
