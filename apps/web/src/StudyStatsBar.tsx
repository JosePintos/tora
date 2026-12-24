import { useEffect, useRef, useState } from 'react'
import { errorMessage } from './api/graphql'
import { useStudyStats } from './api/study'

export function StudyStatsBar() {
  const { data: stats, error, status, refetch } = useStudyStats()
  // The last error, and whether you asked to load the counts again since. Kept
  // here because the query forgets: after a failed first load, fetching again
  // sets it back to "pending" and drops the error.
  const [failure, setFailure] = useState<Error | null>(null)
  const [retrying, setRetrying] = useState(false)
  const listRef = useRef<HTMLUListElement>(null)
  const wasRetrying = useRef(false)

  // A reply arrived: counts clear the error, and a new error replaces the last
  // one. While a refresh is still running nothing changes.
  if (status !== 'pending' && error !== failure) {
    setFailure(error)
    setRetrying(false)
  }

  // The reload button disappears when the counts arrive, which would drop focus
  // to the page. Move it to the counts, unless you already moved on.
  useEffect(() => {
    if (wasRetrying.current && !failure && document.activeElement === document.body) listRef.current?.focus()
    wasRetrying.current = retrying
  }, [retrying, failure])

  function retry() {
    if (retrying) return
    setRetrying(true)
    void refetch()
  }

  // Shown even over older counts: counts that may be wrong are worse than none.
  //
  // The button stays in place while it reloads, and is not disabled, so it keeps
  // focus. The alert is removed and comes back, so a second failure is announced.
  if (failure) {
    return (
      <div>
        {retrying ? (
          <p key="retrying" role="status">
            Loading your counts…
          </p>
        ) : (
          <p key="error" role="alert">
            Couldn't load your counts: {errorMessage(failure)}
          </p>
        )}
        <button type="button" aria-disabled={retrying} onClick={retry}>
          Reload counts
        </button>
      </div>
    )
  }

  if (!stats) return <p aria-busy="true">Loading your counts…</p>

  const { dueNow, newLeftToday, reviewedToday, cardsByState } = stats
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
