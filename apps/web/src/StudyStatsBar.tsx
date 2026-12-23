import { useEffect, useRef, useState } from 'react'
import { errorMessage, graphql, isUnauthenticated } from './api/graphql'
import type { StudyStats } from './api/types'

const STUDY_STATS = `
  query StudyStats {
    studyStats {
      dueNow
      newLeftToday
      reviewedToday
      cardsByState { new learning review relearning }
    }
  }
`

// 'retrying' is loading again after an error, because you asked for it.
type Load =
  | { status: 'loading' }
  | { status: 'error'; message: string }
  | { status: 'retrying' }
  | { status: 'ready'; stats: StudyStats }

type Props = {
  // A new number fetches the counts again.
  version: number
  onUnauthenticated: () => void
}

export function StudyStatsBar({ version, onUnauthenticated }: Props) {
  const [load, setLoad] = useState<Load>({ status: 'loading' })
  const [retries, setRetries] = useState(0)
  const listRef = useRef<HTMLUListElement>(null)
  const previousStatus = useRef(load.status)

  // While new counts load, the old ones stay on screen, so the header doesn't
  // flicker after every answer. If loading fails they are replaced by the
  // error: counts that may be wrong are worse than none.
  useEffect(() => {
    let cancelled = false
    graphql<{ studyStats: StudyStats }>(STUDY_STATS).then(
      (data) => {
        if (!cancelled) setLoad({ status: 'ready', stats: data.studyStats })
      },
      (err) => {
        if (cancelled) return
        if (isUnauthenticated(err)) onUnauthenticated()
        else setLoad({ status: 'error', message: errorMessage(err) })
      },
    )
    // Two quick answers send two requests. Ignore the first one's response, so
    // it can't replace newer counts if it arrives last.
    return () => {
      cancelled = true
    }
  }, [version, retries, onUnauthenticated])

  // The reload button disappears when the counts arrive, which would drop focus
  // to the page. Move it to the counts, unless you already moved on.
  useEffect(() => {
    const retried = previousStatus.current === 'retrying' && load.status === 'ready'
    previousStatus.current = load.status
    if (retried && document.activeElement === document.body) listRef.current?.focus()
  }, [load.status])

  function retry() {
    if (load.status === 'retrying') return
    setLoad({ status: 'retrying' })
    setRetries((n) => n + 1)
  }

  if (load.status === 'loading') return <p aria-busy="true">Loading your counts…</p>

  // The button stays in place while it reloads, and is not disabled, so it keeps
  // focus. The alert is removed and comes back, so a second failure is announced.
  if (load.status === 'error' || load.status === 'retrying') {
    return (
      <div>
        {load.status === 'error' ? (
          <p key="error" role="alert">
            Couldn't load your counts: {load.message}
          </p>
        ) : (
          <p key="retrying" role="status">
            Loading your counts…
          </p>
        )}
        <button type="button" aria-disabled={load.status === 'retrying'} onClick={retry}>
          Reload counts
        </button>
      </div>
    )
  }

  const { dueNow, newLeftToday, reviewedToday, cardsByState } = load.stats
  return (
    <ul aria-label="Study stats" ref={listRef} tabIndex={-1}>
      <li>Due now: {dueNow}</li>
      <li>New left today: {newLeftToday}</li>
      <li>Reviewed today: {reviewedToday}</li>
      <li>
        All cards: {cardsByState.new} new, {cardsByState.learning} learning, {cardsByState.review} review,{' '}
        {cardsByState.relearning} relearning
      </li>
    </ul>
  )
}
