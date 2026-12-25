import { useEffect, useEffectEvent, useRef, useState, type FocusEvent, type RefObject } from 'react'
import { useDecks } from '../api/decks'
import { errorMessage } from '../api/graphql'
import { useRefreshStudyStats, useStudyStats, type StudyStats } from '../api/study'
import { Button } from '../components/Button'
import { ButtonLink } from '../components/ButtonLink'
import { focusIsFree } from '../focusIsFree'
import { Page } from '../layout/Page'
import hidden from '../styles/visuallyHidden.module.css'
import { nextLook, outdated, todayView, type LoadedCounts, type TodayView } from './today'
import styles from './TodayScreen.module.css'

export function TodayScreen() {
  const { data: stats, dataUpdatedAt, error, status, refetch, isFetchedAfterMount } = useStudyStats()
  const decks = useDecks()
  const refreshStats = useRefreshStudyStats()

  // The last error, and whether you asked to load the counts again since. Kept
  // here because the query forgets: after a failed first load, fetching again
  // sets it back to "pending" and drops the error.
  const [failure, setFailure] = useState<Error | null>(null)
  const [retrying, setRetrying] = useState(false)
  // An object, so that setting the same time again still renders.
  const [clock, setClock] = useState(() => ({ now: Date.now() }))

  // An error from before you opened the page. Opening it loads the counts again,
  // so until that reply the page is loading: not failed, and without old counts.
  const oldError = error !== null && !isFetchedAfterMount

  // A reply arrived: counts clear the error, and a new error replaces the last
  // one. While a refresh is still running nothing changes.
  if (status !== 'pending' && !oldError && error !== failure) {
    setFailure(error)
    setRetrying(false)
  }

  // The clock only moves when it has to, so it can be older than the counts.
  const now = Math.max(clock.now, dataUpdatedAt)
  const counts: LoadedCounts | null = stats && !oldError ? { stats, loadedAt: dataUpdatedAt } : null
  const view = todayView(counts, decks.data ?? (decks.isFetchedAfterMount ? 'failed' : 'loading'), now)
  // Even over older counts: numbers that may be wrong are worse than none.
  const kind = failure ? 'failed' : view.kind

  // Reads the clock again, which renders the text again. Counts that a passed
  // time made wrong are loaded again, once.
  const refreshedFor = useRef(0)
  const look = useEffectEvent((at: number) => {
    setClock({ now: at })
    if (counts && refreshedFor.current !== counts.loadedAt && outdated(counts, at)) {
      refreshedFor.current = counts.loadedAt
      refreshStats()
    }
  })

  const lookAt = counts && kind !== 'failed' ? nextLook(counts, kind, now) : null
  useEffect(() => {
    if (lookAt === null) return
    // Never over a minute, also when the device's clock was turned back.
    const wait = Math.min(60_000, Math.max(0, lookAt - Date.now()))
    const tick = () => look(Date.now())
    const timer = setTimeout(tick, wait)
    return () => clearTimeout(timer)
    // `clock` too: a timer that fires a little early must be set again.
  }, [lookAt, clock])

  const messageRef = useRef<HTMLParagraphElement>(null)
  const keepFocus = useKeepFocus(messageRef, retrying, failure !== null)

  return (
    <Page title="Today">
      <div {...keepFocus}>
        {failure ? (
          <>
            {/* The alert is removed and comes back, so a second failure is announced. */}
            {retrying ? (
              <p key="retrying" role="status" className={styles.message} ref={messageRef} tabIndex={-1}>
                Loading your counts…
              </p>
            ) : (
              <p key="error" role="alert" className={styles.message} ref={messageRef} tabIndex={-1}>
                Couldn't load your counts: {errorMessage(failure)}
              </p>
            )}
            <div className={styles.actions}>
              {/* Not disabled while it loads, so it keeps focus. */}
              <Button
                aria-disabled={retrying}
                onClick={() => {
                  if (retrying) return
                  setRetrying(true)
                  void refetch()
                }}
              >
                Try again
              </Button>
              <ButtonLink to="/study">Study</ButtonLink>
            </div>
          </>
        ) : (
          <>
            <p className={styles.message} ref={messageRef} tabIndex={-1} aria-busy={kind === 'loading'}>
              {view.message}
            </p>
            {view.note && <p className={styles.note}>{view.note}</p>}
            {/* One link for every state, without a key: it stays the same element,
                so it keeps focus when "Add cards" turns into "Study". */}
            {view.action && (
              <div className={styles.actions}>
                <ButtonLink to={view.action.to} variant={view.action.primary ? 'primary' : 'plain'}>
                  {view.action.label}
                </ButtonLink>
              </div>
            )}
          </>
        )}
      </div>
      {!failure && stats && view.showNumbers && <Numbers stats={stats} />}
      <ReadyAnnouncement kind={kind} message={view.message} />
    </Page>
  )
}

function Numbers({ stats }: { stats: StudyStats }) {
  return (
    <dl className={styles.numbers}>
      <div>
        <dt>Due now</dt>
        <dd>{stats.dueNow}</dd>
      </div>
      <div>
        <dt>New left today</dt>
        <dd>{stats.newLeftToday}</dd>
      </div>
      <div>
        {/* Not "Reviewed": a card answered three times counts three times. */}
        <dt>Answers today</dt>
        <dd>{stats.reviewedToday}</dd>
      </div>
    </dl>
  )
}

// ReadyAnnouncement tells a screen reader that cards became ready while the page
// was open. It is always on the page: a live region that arrives with its text
// is often not read. The first load is not news, because you just opened it.
// When the number changes later it goes empty, so it never says an old number.
function ReadyAnnouncement({ kind, message }: { kind: TodayView['kind'] | 'failed'; message: string }) {
  const [last, setLast] = useState({ kind, message })
  const [announcement, setAnnouncement] = useState('')

  if (kind !== last.kind || message !== last.message) {
    setLast({ kind, message })
    const becameReady = kind === 'ready' && last.kind !== 'ready' && last.kind !== 'loading'
    setAnnouncement(becameReady ? message : '')
  }

  return (
    <p className={hidden.visuallyHidden} role="status">
      {announcement}
    </p>
  )
}

// useKeepFocus moves focus to the message when a render removed the element that
// had it, which would drop it to the top of the page. Spread the result on the
// element around everything that can go.
function useKeepFocus(messageRef: RefObject<HTMLElement | null>, retrying: boolean, failed: boolean) {
  const focused = useRef<Element | null>(null)
  const wasRetrying = useRef(false)

  // After every render, because any of them can remove something.
  useEffect(() => {
    const lost = focused.current !== null && !focused.current.isConnected
    // Some browsers don't focus a button that you click, so nothing is lost then.
    const recovered = wasRetrying.current && !failed
    wasRetrying.current = retrying
    if (lost) focused.current = null
    if ((lost || recovered) && focusIsFree(null)) messageRef.current?.focus()
  })

  return {
    onFocus: (event: FocusEvent) => void (focused.current = event.target),
    // Leaving the window blurs too, but the element stays the active one.
    onBlur: (event: FocusEvent) => {
      if (document.activeElement !== event.target) focused.current = null
    },
  }
}
