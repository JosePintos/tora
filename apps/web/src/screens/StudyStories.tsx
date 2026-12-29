import { useLayoutEffect, useRef, type Ref } from 'react'
import { Button } from '../components/Button'
import { ReadingName } from '../components/ReadingName'
import type { KanjiStory, SortedStories } from './sortStories'
import styles from './StudyStories.module.css'

type Props = {
  stories: SortedStories
  // Whether the stories of learned kanji show.
  open: boolean
  // The first of those stories.
  openedRef: Ref<HTMLDivElement>
  onToggle: () => void
}

// StudyStories is your stories under an answer, or nothing if there are none.
export function StudyStories({ stories: { word, visible, hidden }, open, openedRef, onToggle }: Props) {
  if (word === null && visible.length === 0 && hidden.length === 0) return null
  return (
    <section aria-label="Your stories" className={styles.stories}>
      {/* No language mark: stories usually mix two. */}
      {word !== null && <p className={styles.text}>{word}</p>}
      {visible.map((story) => (
        <Story key={storyId(story)} story={story} />
      ))}
      {hidden.length > 0 && (
        <div>
          {/* No aria-expanded: the name already says it. */}
          <Button keyHint="S" onClick={onToggle}>
            {open ? 'Hide kanji stories' : 'Show kanji stories'}
          </Button>
        </div>
      )}
      {open && hidden.map((story, index) => <Story key={storyId(story)} story={story} ref={index === 0 ? openedRef : null} />)}
    </section>
  )
}

const storyId = ({ kanji, reading }: KanjiStory) => `${kanji} ${reading?.reading ?? ''}`

function Story({ story: { kanji, reading, text }, ref }: { story: KanjiStory; ref?: Ref<HTMLDivElement> }) {
  return (
    <div ref={ref} className={styles.story}>
      <p className={styles.label}>
        <span lang="ja">{kanji}</span> {reading ? <ReadingName {...reading} /> : 'meaning'}
      </p>
      <p className={styles.text}>{text}</p>
    </div>
  )
}

type ErrorProps = {
  loading: boolean
  onRetry: () => void
  // The button had focus when it went away.
  onFocusLost: () => void
}

// StudyStoriesError stays while it tries again, so its button keeps focus. It is
// no alert: the live region of the card already says the same.
export function StudyStoriesError({ loading, onRetry, onFocusLost }: ErrorProps) {
  const retryRef = useRef<HTMLButtonElement>(null)
  const lost = useRef(onFocusLost)
  useLayoutEffect(() => {
    lost.current = onFocusLost
  })

  useLayoutEffect(() => {
    const button = retryRef.current
    // Runs just before the button leaves the page, while it still has focus.
    return () => {
      if (button !== null && document.activeElement === button) lost.current()
    }
  }, [])

  return (
    <div className={styles.error}>
      <p>Couldn't load your stories.</p>
      <Button
        ref={retryRef}
        aria-disabled={loading}
        onClick={() => {
          if (!loading) onRetry()
        }}
      >
        Try again
      </Button>
    </div>
  )
}
