import { useEffect, useEffectEvent, useState } from 'react'
import { errorMessage, hasCode } from '../api/graphql'
import {
  readyCards,
  useAnswerCard,
  useRefreshStudyStats,
  useStudyQueue,
  useStudyStats,
  type Rating,
} from '../api/study'
import { Button } from '../components/Button'
import { Page } from '../layout/Page'
import hidden from '../styles/visuallyHidden.module.css'
import { StudyCard } from './StudyCard'
import styles from './StudyScreen.module.css'
import {
  EMPTY_SESSION,
  answerCount,
  comingBackAfter,
  emptyQueueMessage,
  forgetCard,
  nextTextChange,
  recordAnswer,
  waitingText,
  type Counts,
} from './studySession'
import { StudySummary } from './StudySummary'

const CONFLICT_NOTICE = 'That card changed on the server before your answer was saved, so your cards were reloaded.'
const DELETED_NOTICE = 'That card was deleted, so your cards were reloaded.'

export function StudyScreen() {
  // Each round is one fetched queue. Raising it fetches the first page again.
  const [round, setRound] = useState(0)
  const [roundStartedAt, setRoundStartedAt] = useState(() => Date.now())
  const [position, setPosition] = useState(0)
  const [session, setSession] = useState(EMPTY_SESSION)
  const [finished, setFinished] = useState(false)
  const [saving, setSaving] = useState(false)
  const [saveError, setSaveError] = useState<string | null>(null)
  const [notice, setNotice] = useState<string | null>(null)
  // An object, so that setting the same time again still renders.
  const [clock, setClock] = useState(() => ({ now: Date.now() }))

  const { data: queue, error, dataUpdatedAt: queueLoadedAt } = useStudyQueue(round)
  const stats = useStudyStats()
  const answerCard = useAnswerCard()
  const refreshStats = useRefreshStudyStats()

  const item = queue?.cards[position]
  const answers = answerCount(session)
  // The clock only moves when it has to, so it can be older than what loaded since.
  const now = Math.max(clock.now, roundStartedAt, queueLoadedAt)

  // The cards still in the queue are ready for sure, even if the counts are older.
  // After a failed refresh, the old counts are worse than none.
  const ready = stats.data && !stats.isError ? readyCards(stats.data) : undefined
  const left = queue && ready !== undefined ? Math.max(ready, queue.cards.length - position) : undefined

  function startRound(startedAt: number) {
    setRound((n) => n + 1)
    setRoundStartedAt(startedAt)
    setPosition(0)
  }

  // A new queue can hold cards that became due since the last one, so the
  // counts are fetched again with it. After an answer they already are.
  function reload() {
    startRound(Date.now())
    refreshStats()
  }

  function finish() {
    if (saving) return
    setSaveError(null)
    setNotice(null)
    setClock({ now: Date.now() })
    setFinished(true)
    // A waiting card can be ready by now, and the last counts don't have it.
    refreshStats()
  }

  async function answer(rating: Rating) {
    if (saving || !queue || !item) return
    const cardId = item.card.id
    setSaving(true)
    setSaveError(null)
    try {
      const { schedule, repliedAt } = await answerCard.mutateAsync({ cardId, rating })
      setSession((s) => recordAnswer(s, rating, schedule, repliedAt))
      setNotice(null)
      if (position + 1 < queue.cards.length) setPosition(position + 1)
      else startRound(repliedAt)
    } catch (err) {
      // The card on screen is out of date, so rating it again can't work. Reload
      // the queue and say why, in our own words: the server's message asks you to
      // reload, which we just did.
      if (hasCode(err, 'NOT_FOUND')) {
        // Deleted, for example in another tab.
        setSession((s) => forgetCard(s, cardId))
        setNotice(DELETED_NOTICE)
        startRound(Date.now())
      } else if (hasCode(err, 'CONFLICT')) {
        // Another answer to the same card was saved while the server was handling
        // this one (two requests overlapping on the server), so the card's
        // schedule has moved on.
        //
        // CONFLICT does NOT catch a stale screen: answerCard sends no version of
        // what you saw, so answering a card that another tab already answered
        // minutes ago succeeds and is logged as a second review. The same happens
        // if you retry after a save whose response was lost.
        setNotice(CONFLICT_NOTICE)
        startRound(Date.now())
      } else {
        // Anything else (network, server error): keep the card so you can retry.
        setSaveError(errorMessage(err))
      }
    } finally {
      setSaving(false)
    }
  }

  // Only what arrived since the round began says something about this empty queue.
  function currentCounts(): Counts {
    if (stats.isError) return stats.errorUpdatedAt >= roundStartedAt ? 'failed' : 'loading'
    if (!stats.data || stats.dataUpdatedAt < roundStartedAt) return 'loading'
    const { cardsByState } = stats.data
    return { ready: readyCards(stats.data), learning: cardsByState.learning + cardsByState.relearning }
  }

  // When the waiting cards that the summary talks about are ready. A card that
  // was ready when an empty queue was requested is gone: it was deleted, or
  // answered in another tab. Offering it would lead back to the same empty queue.
  let times: number[] = []
  if (!error && finished) times = comingBackAfter(session, now, item?.card.id)
  else if (!error && queue && !item) times = comingBackAfter(session, queue.sentAt)

  const moveClock = useEffectEvent(() => {
    const at = Date.now()
    setClock({ now: at })
    // The summary moves this card from the minutes to the number still ready.
    if (finished && times.some((time) => time <= at)) refreshStats()
  })

  const nextTick = nextTextChange(times, now)
  useEffect(() => {
    if (nextTick === null) return
    const tick = () => moveClock()
    const timer = setTimeout(tick, Math.max(0, nextTick - Date.now()))
    // Browsers slow timers down in a hidden tab.
    document.addEventListener('visibilitychange', tick)
    return () => {
      clearTimeout(timer)
      document.removeEventListener('visibilitychange', tick)
    }
    // `clock` too: a timer that fires a little early must be set again.
  }, [nextTick, clock])

  // The summary replaced a card, or a button you pressed. "Loading cards…" often
  // shows in between, so the previous view doesn't tell.
  const takeFocus = finished || round > 0

  const emptyMessage = !error && !finished && queue && !item ? emptyQueueMessage(times, currentCounts(), now) : null

  function view() {
    if (error) {
      return (
        <div role="alert">
          <p>Couldn't load your cards: {errorMessage(error)}</p>
          <Button onClick={reload}>Try again</Button>
        </div>
      )
    }

    if (finished) {
      const stillReady =
        left === undefined
          ? 'Cards are still ready.'
          : left === 1
            ? '1 card is still ready.'
            : `${left} cards are still ready.`
      return (
        <StudySummary
          heading="Session summary"
          text={times.length > 0 ? `${stillReady} ${waitingText(times, now)}` : stillReady}
          session={session}
          action={{ label: 'Keep studying', primary: true, onClick: () => setFinished(false) }}
          takeFocus={takeFocus}
        />
      )
    }

    if (!queue) return <p aria-busy="true">Loading cards…</p>

    if (item) {
      return (
        <>
          <div className={styles.progress}>
            <p>{left === undefined ? `${answers} answered` : `${answers} answered, ${left} left`}</p>
            {answers > 0 && (
              <Button aria-disabled={saving} onClick={finish}>
                Finish
              </Button>
            )}
          </div>
          {/* A new round can start with the same card, so the ID alone is not enough. */}
          <StudyCard
            key={`${round} ${item.card.id}`}
            round={round}
            item={item}
            saving={saving}
            error={saveError}
            onRate={(rating) => void answer(rating)}
          />
        </>
      )
    }

    if (!emptyMessage) return null
    const nothingYet = emptyMessage.kind === 'ready' ? 'Cards to study' : 'Nothing to study right now'
    const actions = {
      ready: { label: 'Continue', primary: true, onClick: reload },
      waiting: null,
      nothing: { label: 'Check again', primary: false, onClick: reload },
    }
    return (
      <StudySummary
        heading={answers > 0 ? 'Session summary' : nothingYet}
        text={emptyMessage.text}
        session={session}
        action={actions[emptyMessage.kind]}
        takeFocus={takeFocus}
      />
    )
  }
  return (
    <Page title="Study" compact>
      {/* Both live regions are always on the page: one that arrives with its text is often not read. */}
      <p className={styles.notice} role="status">
        {!error && notice}
      </p>
      {view()}
      <p className={hidden.visuallyHidden} role="status">
        {emptyMessage?.announcement}
      </p>
    </Page>
  )
}
