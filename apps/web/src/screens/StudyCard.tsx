import { useEffect, useMemo, useRef, useState, type KeyboardEvent } from 'react'
import { flushSync } from 'react-dom'
import { isUnknownCard, useStudyStories } from '../api/stories'
import type { CardState, Rating, ScheduledCard } from '../api/study'
import { Button } from '../components/Button'
import { CardText } from '../components/CardText'
import { InWord } from '../components/InWord'
import hiddenStyles from '../styles/visuallyHidden.module.css'
import { useAnnounced } from '../useAnnounced'
import { RATINGS } from './ratings'
import styles from './StudyCard.module.css'
import { StudyStories, StudyStoriesError } from './StudyStories'
import { sortStories, storiesNews } from './sortStories'

const STATE_LABEL: Record<CardState, string> = {
  NEW: 'New card',
  LEARNING: 'Learning',
  REVIEW: 'Review',
  RELEARNING: 'Relearning',
}

// A second press meant for Show answer must not rate the card.
const GUARD_MS = 300
const guardIsOver = (revealedAt: number) => performance.now() - revealedAt >= GUARD_MS

type Props = {
  // The round of the study queue that the card is from.
  round: number
  item: ScheduledCard
  saving: boolean
  // Why the last save failed.
  error: string | null
  onRate: (rating: Rating) => void
}

// StudyCard is one card. Give each its own `key`, so the answer starts hidden.
export function StudyCard({ round, item, saving, error, onRate }: Props) {
  const [revealed, setRevealed] = useState(false)
  // When the answer appeared, on a clock that never jumps.
  const revealedAt = useRef<number | null>(null)
  const showRef = useRef<HTMLButtonElement>(null)
  const answerRef = useRef<HTMLDivElement>(null)
  const actionsRef = useRef<HTMLDivElement>(null)

  const { data, error: storiesError, errorUpdateCount, isFetching, refetch } = useStudyStories(round, item.card.id)
  const stories = useMemo(() => data && sortStories(data), [data])
  // Not `isError`, which is false while it tries again. Rating a deleted card
  // already explains that it is gone.
  const storiesFailed = data === undefined && errorUpdateCount > 0 && !isUnknownCard(storiesError)
  // Whether the stories of learned kanji show.
  const [open, setOpen] = useState(false)
  const openedRef = useRef<HTMLDivElement>(null)

  // One object for each outcome. The count makes a second failure a new one.
  const news = useMemo(() => {
    if (!revealed) return null
    if (storiesFailed) return { text: "Couldn't load your stories.", failure: errorUpdateCount }
    const text = stories ? storiesNews(stories) : null
    return text === null ? null : { text }
  }, [revealed, storiesFailed, errorUpdateCount, stories])
  const announced = useAnnounced(news)

  // Keep keyboard and screen reader focus on the card: the button you used
  // disappears when it's replaced, which would drop focus to the page.
  //
  // Scrolling is our own: the browser would jump to the middle of a long answer,
  // and a new card would keep the scroll position of the last one.
  useEffect(() => {
    if (revealed) {
      revealedAt.current = performance.now()
      answerRef.current?.focus({ preventScroll: true })
      answerRef.current?.scrollIntoView({ block: 'nearest' })
    } else {
      showRef.current?.focus({ preventScroll: true })
      window.scrollTo(0, 0)
    }
  }, [revealed])

  // The only way to rate, for clicks and keys.
  function rate(rating: Rating) {
    if (saving || revealedAt.current === null) return
    if (guardIsOver(revealedAt.current)) onRate(rating)
  }

  // For the button and its key. Focus stays where it is.
  function toggleStories() {
    const bar = actionsRef.current
    if (!revealed || !stories?.hidden.length || !bar) return
    const before = bar.getBoundingClientRect().bottom
    flushSync(() => setOpen(!open))
    if (!open) {
      // The bar can cover the first story on a phone.
      openedRef.current?.scrollIntoView({ block: 'nearest' })
    } else if (getComputedStyle(bar).position === 'sticky') {
      // The page is shorter now. If you had scrolled past its new end, the browser
      // went up to the footer, and the rating buttons moved. Undo that.
      window.scrollBy(0, bar.getBoundingClientRect().bottom - before)
    }
  }

  // On the card and not on the document, so a single letter key works only while
  // focus is in here (WCAG 2.1.4). A click in the card brings focus back.
  function handleKey(event: KeyboardEvent) {
    // The browser presses a focused button again for each repeat of a held Enter.
    if (event.repeat && event.key === 'Enter') event.preventDefault()
    if (event.repeat || event.ctrlKey || event.altKey || event.metaKey) return
    if (event.key === ' ') {
      // The browser presses a focused button by itself. Doing it here too would act twice.
      if (revealed || (event.target as Element).closest('button')) return
      event.preventDefault() // no scrolling
      setRevealed(true)
      return
    }
    // Both, for Caps Lock.
    if (event.key === 's' || event.key === 'S') {
      toggleStories()
      return
    }
    const picked = RATINGS.find((_, index) => event.key === String(index + 1))
    if (picked) rate(picked.rating)
  }

  return (
    <section className={styles.card} aria-labelledby="study-front" tabIndex={-1} onKeyDown={handleKey}>
      <div className={styles.content}>
        <p className={styles.state}>{STATE_LABEL[item.schedule.state]}</p>
        <h2 id="study-front" className={styles.front}>
          <CardText side="front" text={item.card.front} />
          {item.card.inWord !== null && (
            <>
              {/* The space keeps the two apart when the heading is read as one text. */}{' '}
              <span className={styles.inWord}>
                <InWord word={item.card.inWord} />
              </span>
            </>
          )}
        </h2>
        {revealed && (
          <div ref={answerRef} className={styles.answer} tabIndex={-1}>
            {/* A block, or the back would follow on the same line. */}
            {item.card.reading && (
              <div>
                <CardText side="reading" text={item.card.reading} />
              </div>
            )}
            <CardText side="back" text={item.card.back} />
            {item.card.sentence && (
              <div className={styles.sentence}>
                <CardText side="sentence" text={item.card.sentence} />
              </div>
            )}
          </div>
        )}
        {/* Apart from the answer, which takes focus and is read out whole. */}
        {revealed && stories && (
          <StudyStories stories={stories} open={open} openedRef={openedRef} onToggle={toggleStories} />
        )}
        {revealed && storiesFailed && (
          <StudyStoriesError
            loading={isFetching}
            onRetry={() => void refetch()}
            onFocusLost={() => answerRef.current?.focus({ preventScroll: true })}
          />
        )}
        <p role="status" className={hiddenStyles.visuallyHidden}>
          {announced?.text}
        </p>
      </div>

      <div ref={actionsRef} className={styles.actions}>
        {!revealed && (
          <Button ref={showRef} variant="primary" keyHint="Space" onClick={() => setRevealed(true)}>
            Show answer
          </Button>
        )}
        {revealed && (
          <>
            {error && <p role="alert">Couldn't save your answer: {error}</p>}
            <p className={styles.question}>How well did you remember it?</p>
            <div className={styles.ratings} role="group" aria-label="Rate your recall" aria-busy={saving}>
              {RATINGS.map(({ rating, label }, index) => (
                // Not `disabled`, which can lose focus, and the keys with it.
                <Button key={rating} keyHint={String(index + 1)} aria-disabled={saving} onClick={() => rate(rating)}>
                  {label}
                </Button>
              ))}
            </div>
          </>
        )}
      </div>
    </section>
  )
}
