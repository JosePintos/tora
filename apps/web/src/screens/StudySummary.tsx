import { useEffect, useRef } from 'react'
import { Link } from 'react-router'
import { Button } from '../components/Button'
import { focusIsFree } from '../focusIsFree'
import { RATINGS } from './ratings'
import { answerCount, type Session } from './studySession'
import styles from './StudySummary.module.css'

type Props = {
  heading: string
  text: string
  session: Session
  // Null while there is nothing to do but wait.
  action: { label: string; primary: boolean; onClick: () => void } | null
  // Whether this replaces something you used, which took focus with it.
  takeFocus: boolean
}

// StudySummary shows when you finish, or when nothing is ready.
export function StudySummary({ heading, text, session, action, takeFocus }: Props) {
  const headingRef = useRef<HTMLHeadingElement>(null)
  const answers = answerCount(session)

  // Only when it appears: `takeFocus` doesn't change while it shows.
  useEffect(() => {
    if (takeFocus && focusIsFree(null)) headingRef.current?.focus()
  }, [takeFocus])

  return (
    <div>
      <h2 ref={headingRef} tabIndex={-1}>
        {heading}
      </h2>
      <p>{text}</p>
      {answers > 0 && (
        <>
          <p>{answers === 1 ? '1 answer' : `${answers} answers`}</p>
          <dl className={styles.tally}>
            {RATINGS.map(({ rating, label }) => (
              <div key={rating}>
                <dt>{label}</dt>
                <dd>{session.tally[rating]}</dd>
              </div>
            ))}
          </dl>
        </>
      )}
      {/* Keeps its height while empty, so nothing moves when the button appears. */}
      <div className={styles.action}>
        {action && (
          <Button variant={action.primary ? 'primary' : 'plain'} onClick={action.onClick}>
            {action.label}
          </Button>
        )}
      </div>
      <p>
        <Link to="/decks">Your decks</Link>
      </p>
    </div>
  )
}
