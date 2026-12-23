import { Fragment, useEffect, useRef, useState } from 'react'
import { GraphQLError, errorMessage, graphql, isUnauthenticated } from '../api/graphql'
import type { CardState, Rating, ScheduledCard } from '../api/types'

// Both lists in one request. Due reviews come first, then cards never studied.
// The two lists never overlap: a card is "new" only while it has no schedule.
const QUEUE = `
  query StudyQueue($first: Int!) {
    dueCards(first: $first) { edges { node { ...Study } } pageInfo { hasNextPage } }
    newCards(first: $first) { edges { node { ...Study } } }
  }
  fragment Study on ScheduledCard {
    card { id front back }
    schedule { state }
  }
`

const ANSWER = `
  mutation AnswerCard($input: AnswerCardInput!) {
    answerCard(input: $input) { cardId }
  }
`

// The server's default page size (it allows up to 50). Any size works, because
// the queue is fetched again from the first page whenever it runs out.
const PAGE_SIZE = 20

const CONFLICT_NOTICE = 'That card changed on the server before your answer was saved, so your cards were reloaded.'
const DELETED_NOTICE = 'That card was deleted, so your cards were reloaded.'

type Page = { edges: { node: ScheduledCard }[]; pageInfo?: { hasNextPage: boolean } }

type Load =
  | { status: 'loading' }
  | { status: 'error'; message: string }
  | { status: 'done' }
  | { status: 'studying'; queue: ScheduledCard[] }

const RATINGS: { rating: Rating; label: string }[] = [
  { rating: 'AGAIN', label: 'Again' },
  { rating: 'HARD', label: 'Hard' },
  { rating: 'GOOD', label: 'Good' },
  { rating: 'EASY', label: 'Easy' },
]

const STATE_LABEL: Record<CardState, string> = {
  NEW: 'New card',
  LEARNING: 'Learning',
  REVIEW: 'Review',
  RELEARNING: 'Relearning',
}

type Props = {
  onBack: () => void
  // Called when the counts in the header may no longer match the queue.
  onCountsChanged: () => void
  onUnauthenticated: () => void
}

export function StudyScreen({ onBack, onCountsChanged, onUnauthenticated }: Props) {
  const [load, setLoad] = useState<Load>({ status: 'loading' })
  // Bumping this fetches the queue again from the start.
  const [fetches, setFetches] = useState(0)
  const [notice, setNotice] = useState<string | null>(null)

  // Always fetch the first page, never `after: endCursor`. The lists change as
  // you study: answered cards leave them, and a card you answered "Again"
  // becomes due again a minute later, ahead of any cursor you held.
  useEffect(() => {
    let cancelled = false
    graphql<{ dueCards: Page; newCards: Page }>(QUEUE, { first: PAGE_SIZE }).then(
      (data) => {
        if (cancelled) return
        // A page is a window, not the whole list. While more due cards wait
        // beyond this page, study only due cards: appending new ones here would
        // put them ahead of the due cards on the next page.
        const moreDue = data.dueCards.pageInfo?.hasNextPage ?? false
        const edges = moreDue ? data.dueCards.edges : [...data.dueCards.edges, ...data.newCards.edges]
        const queue = edges.map((edge) => edge.node)
        setLoad(queue.length > 0 ? { status: 'studying', queue } : { status: 'done' })
      },
      (err) => {
        if (cancelled) return
        if (isUnauthenticated(err)) onUnauthenticated()
        else setLoad({ status: 'error', message: errorMessage(err) })
      },
    )
    return () => {
      cancelled = true
    }
  }, [fetches, onUnauthenticated])

  // A new queue can hold cards that became due since the last one, so the
  // counts are fetched again with it.
  function refetch() {
    setLoad({ status: 'loading' })
    setFetches((n) => n + 1)
    onCountsChanged()
  }

  function next() {
    setNotice(null)
    if (load.status !== 'studying') return
    const rest = load.queue.slice(1)
    if (rest.length > 0) {
      setLoad({ status: 'studying', queue: rest })
      onCountsChanged()
    } else {
      refetch()
    }
  }

  // The card on screen is out of date, so rating it again can't work. Reload the
  // queue and say why, in our own words: the server's message asks you to
  // reload, which we just did.
  //
  // NOT_FOUND means the card was deleted, for example in another tab.
  //
  // CONFLICT means another answer to the same card was saved while the server
  // was handling this one (two requests overlapping on the server), so the
  // card's schedule has moved on.
  //
  // CONFLICT does NOT catch a stale screen: answerCard sends no version of what
  // you saw, so answering a card that another tab already answered minutes ago
  // succeeds and is logged as a second review. The same happens if you retry
  // after a save whose response was lost.
  function outdated(reason: string) {
    setNotice(reason)
    refetch()
  }

  return (
    <main>
      <p>
        <button type="button" onClick={onBack}>
          ← All decks
        </button>
      </p>
      <h2>Study</h2>

      {notice && <p role="status">{notice}</p>}

      {load.status === 'loading' && <p aria-busy="true">Loading cards…</p>}

      {load.status === 'error' && (
        <div role="alert">
          <p>Couldn't load your cards: {load.message}</p>
          <button type="button" onClick={refetch}>
            Try again
          </button>
        </div>
      )}

      {load.status === 'done' && (
        <div>
          <p>You're done for now. Nothing is due and there are no new cards left for today.</p>
          <button type="button" onClick={refetch}>
            Check again
          </button>
        </div>
      )}

      {load.status === 'studying' && (
        // The key gives each card a fresh component, so "revealed" and errors
        // never carry over from the previous card.
        <StudyCard
          key={load.queue[0].card.id}
          item={load.queue[0]}
          onAnswered={next}
          onOutdated={outdated}
          onUnauthenticated={onUnauthenticated}
        />
      )}
    </main>
  )
}

type CardProps = {
  item: ScheduledCard
  onAnswered: () => void
  onOutdated: (notice: string) => void
  onUnauthenticated: () => void
}

function StudyCard({ item, onAnswered, onOutdated, onUnauthenticated }: CardProps) {
  const [revealed, setRevealed] = useState(false)
  const [answering, setAnswering] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const showRef = useRef<HTMLButtonElement>(null)
  const answerRef = useRef<HTMLDivElement>(null)

  // Keep keyboard and screen reader focus on the card: the button you used
  // disappears when it's replaced, which would drop focus to the page.
  useEffect(() => {
    if (revealed) answerRef.current?.focus()
    else showRef.current?.focus()
  }, [revealed])

  async function answer(rating: Rating) {
    setAnswering(true)
    setError(null)
    try {
      await graphql(ANSWER, { input: { cardId: item.card.id, rating } })
      onAnswered()
    } catch (err) {
      if (isUnauthenticated(err)) return onUnauthenticated()
      if (err instanceof GraphQLError && err.code === 'CONFLICT') return onOutdated(CONFLICT_NOTICE)
      if (err instanceof GraphQLError && err.code === 'NOT_FOUND') return onOutdated(DELETED_NOTICE)
      // Anything else (network, server error): keep the card so you can retry.
      setError(errorMessage(err))
      setAnswering(false)
    }
  }

  return (
    <section aria-labelledby="study-front">
      <p>
        <small>{STATE_LABEL[item.schedule.state]}</small>
      </p>
      <h3 id="study-front" lang="ja">
        {item.card.front}
      </h3>

      {!revealed && (
        <button type="button" ref={showRef} onClick={() => setRevealed(true)}>
          Show answer
        </button>
      )}

      {revealed && (
        <>
          <div ref={answerRef} tabIndex={-1}>
            <p>{item.card.back}</p>
          </div>
          <p>How well did you remember it?</p>
          {/* Disabled while saving, so a double click can't answer twice. The
              server's conflict check would reject the second one anyway. */}
          <div role="group" aria-label="Rate your recall" aria-busy={answering}>
            {RATINGS.map(({ rating, label }) => (
              <Fragment key={rating}>
                <button type="button" disabled={answering} onClick={() => answer(rating)}>
                  {label}
                </button>{' '}
              </Fragment>
            ))}
          </div>
          {error && <p role="alert">Couldn't save your answer: {error}</p>}
        </>
      )}
    </section>
  )
}
