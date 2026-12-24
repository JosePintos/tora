import { Fragment, useEffect, useRef, useState } from 'react'
import { Link } from 'react-router'
import { errorMessage, hasCode } from '../api/graphql'
import {
  useAnswerCard,
  useRefreshStudyStats,
  useStudyQueue,
  type CardState,
  type Rating,
  type ScheduledCard,
} from '../api/study'
import { Page } from '../layout/Page'

const CONFLICT_NOTICE = 'That card changed on the server before your answer was saved, so your cards were reloaded.'
const DELETED_NOTICE = 'That card was deleted, so your cards were reloaded.'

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

export function StudyScreen() {
  // Each round is one fetched queue. Raising it fetches the first page again.
  const [round, setRound] = useState(0)
  const [position, setPosition] = useState(0)
  const [notice, setNotice] = useState<string | null>(null)
  const { data: queue, error } = useStudyQueue(round)
  const refreshStats = useRefreshStudyStats()

  function startRound() {
    setRound((n) => n + 1)
    setPosition(0)
  }

  // A new queue can hold cards that became due since the last one, so the
  // counts are fetched again with it. After an answer they already are.
  function reload() {
    startRound()
    refreshStats()
  }

  function next() {
    setNotice(null)
    if (queue && position + 1 < queue.length) setPosition(position + 1)
    else startRound()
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
    startRound()
  }

  const item = queue?.[position]

  return (
    <Page title="Study">
      <p>
        <Link to="/decks">← All decks</Link>
      </p>

      {notice && <p role="status">{notice}</p>}

      {!queue && !error && <p aria-busy="true">Loading cards…</p>}

      {error && (
        <div role="alert">
          <p>Couldn't load your cards: {errorMessage(error)}</p>
          <button type="button" onClick={reload}>
            Try again
          </button>
        </div>
      )}

      {queue?.length === 0 && (
        <div>
          <p>You're done for now. Nothing is due and there are no new cards left for today.</p>
          <button type="button" onClick={reload}>
            Check again
          </button>
        </div>
      )}

      {item && (
        // The key gives each card a fresh component, so "revealed" and errors
        // never carry over from the previous card.
        <StudyCard key={item.card.id} item={item} onAnswered={next} onOutdated={outdated} />
      )}
    </Page>
  )
}

type CardProps = {
  item: ScheduledCard
  onAnswered: () => void
  onOutdated: (notice: string) => void
}

function StudyCard({ item, onAnswered, onOutdated }: CardProps) {
  const answerCard = useAnswerCard()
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
      await answerCard.mutateAsync({ cardId: item.card.id, rating })
      onAnswered()
    } catch (err) {
      if (hasCode(err, 'CONFLICT')) return onOutdated(CONFLICT_NOTICE)
      if (hasCode(err, 'NOT_FOUND')) return onOutdated(DELETED_NOTICE)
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
      <h2 id="study-front" lang="ja">
        {item.card.front}
      </h2>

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
