import { readyCards, useStudyStats } from '../api/study'
import hidden from '../styles/visuallyHidden.module.css'

// ReadyCount goes inside the Study link: "Study (12)". It shows nothing when the
// number is zero, unknown or may be wrong. Today is the page that explains.
export function ReadyCount() {
  const { data: stats, isError } = useStudyStats()
  const ready = stats && !isError ? readyCards(stats) : 0
  if (ready === 0) return null

  return (
    <>
      <span aria-hidden="true"> ({ready})</span>
      <span className={hidden.visuallyHidden}>, {ready === 1 ? '1 card ready' : `${ready} cards ready`}</span>
    </>
  )
}
