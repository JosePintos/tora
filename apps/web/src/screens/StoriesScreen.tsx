import { useEffect, useRef, useState, type ReactNode } from 'react'
import { flushSync } from 'react-dom'
import { Link, useBlocker, useParams } from 'react-router'
import { getSession } from '../api/session'
import { isUnknownCard, useCardStories, type KanjiStories, type ReadingStory, type StorySubject } from '../api/stories'
import { Button } from '../components/Button'
import { CardText } from '../components/CardText'
import fields from '../components/Field.module.css'
import { InWord } from '../components/InWord'
import { ignoreHeldEnter } from '../ignoreHeldEnter'
import { Page } from '../layout/Page'
import hidden from '../styles/visuallyHidden.module.css'
import { useAnnounced } from '../useAnnounced'
import { cutText } from './cardName'
import { Credit } from './Credit'
import { LeaveDialog } from './LeaveDialog'
import { LoadError } from './LoadError'
import { NOT_FOUND_TITLE, NotFoundMessage } from './NotFoundScreen'
import { isChanged, openStory, storyKey, withOpenStories, type OpenStory } from './openStories'
import styles from './StoriesScreen.module.css'
import { StoryEditor } from './StoryEditor'

export function StoriesScreen() {
  const { cardId = '' } = useParams()
  // The key starts over when you go straight from one card to another.
  return <Stories key={cardId} cardId={cardId} />
}

function Stories({ cardId }: { cardId: string }) {
  const stories = useCardStories(cardId)
  const [open, setOpen] = useState<OpenStory[]>([])
  const [news, setNews] = useState<{ text: string } | null>(null)
  const announced = useAnnounced(news)
  const headingRef = useRef<HTMLHeadingElement>(null)
  const contentRef = useRef<HTMLDivElement>(null)
  const unsaved = open.some(isChanged)
  const blocker = useBlockLeaving(unsaved)

  const { data } = stories
  const gone = isUnknownCard(stories.error)

  // Never while a box is open, or your text would be lost. The same Page in both
  // cases, so its h1 stays in place and keeps focus.
  if (gone && open.length === 0) {
    return (
      <Page title={NOT_FOUND_TITLE} headingRef={headingRef}>
        <NotFoundMessage />
      </Page>
    )
  }

  function edit(subject: StorySubject) {
    if (!data) return
    setNews(null)
    const story = openStory(data, subject)
    setOpen((open) => [...open, story])
  }

  function change(key: string, text: string) {
    setOpen((open) => open.map((story) => (storyKey(story.subject) === key ? { ...story, text } : story)))
  }

  // close returns focus to the button of the story. When that is gone, it goes
  // to the heading of the kanji, or else to the title.
  function close(subject: StorySubject, news: { text: string } | null, moveFocus: boolean) {
    const key = storyKey(subject)
    flushSync(() => {
      setOpen((open) => open.filter((story) => storyKey(story.subject) !== key))
      setNews(news)
    })
    if (!moveFocus) return
    const find = (attribute: string, value: string) =>
      [...(contentRef.current?.querySelectorAll<HTMLElement>(`[${attribute}]`) ?? [])].find(
        (element) => element.getAttribute(attribute) === value,
      )
    const target = find('data-story', key) ?? (subject && find('data-kanji', subject.kanji)) ?? headingRef.current
    target?.focus()
  }

  function story(subject: StorySubject, text: string | null, name: string) {
    const editing = open.find((story) => storyKey(story.subject) === storyKey(subject))
    if (editing) {
      return (
        <StoryEditor
          cardId={cardId}
          subject={subject}
          name={name}
          text={editing.text}
          onChange={(text) => change(storyKey(subject), text)}
          onSending={() => setNews(null)}
          onSaved={(story, focusFree) => close(subject, { text: story === null ? 'Removed.' : 'Saved.' }, focusFree)}
          onCancel={(unsure) => {
            close(subject, null, true)
            if (unsure) void stories.refetch()
          }}
        />
      )
    }
    // A kanji that is here only for its open box: the API would refuse a new story.
    if (subject && !data?.kanji.some((row) => row.kanji === subject.kanji)) return null
    return (
      <div className={styles.story}>
        {/* No language mark: stories usually mix two. */}
        {text !== null && <p className={styles.text}>{text}</p>}
        <Button
          data-story={storyKey(subject)}
          aria-label={text === null ? `Write a story for ${name}` : `Edit the story for ${name}`}
          onClick={() => edit(subject)}
        >
          {text === null ? 'Write a story' : 'Edit'}
        </Button>
      </div>
    )
  }

  const card = data?.card
  const kanji = withOpenStories(data?.kanji ?? [], open)

  return (
    <Page
      title={card ? `Stories for ${cutText(card.front)}` : 'Stories'}
      heading={
        card && (
          <>
            Stories for <CardText side="front" text={card.front} />
          </>
        )
      }
      headingRef={headingRef}
    >
      <Link className={styles.back} to={card ? `/decks/${card.deckId}` : '/decks'}>
        {card ? '← Back to the deck' : '← All decks'}
      </Link>

      <p role="status" className={hidden.visuallyHidden}>
        {announced?.text}
      </p>

      {!data && !stories.error && <p aria-busy="true">Loading stories…</p>}

      {stories.error &&
        (gone ? (
          <p role="alert" className={fields.error}>
            This card was deleted. Copy any text you want to keep before you close its box.
          </p>
        ) : (
          <LoadError
            title={data ? "Couldn't refresh the stories" : "Couldn't load the stories"}
            error={stories.error}
            onRetry={() => void stories.refetch()}
          />
        ))}

      {data && card && (
        <div ref={contentRef} onKeyDown={ignoreHeldEnter}>
          <div className={styles.about}>
            {card.inWord !== null && (
              <p className={styles.inWord}>
                <InWord word={card.inWord} />
              </p>
            )}
            <p className={styles.sides}>
              {card.reading && (
                <>
                  <CardText side="reading" text={card.reading} /> ·{' '}
                </>
              )}
              <CardText side="back" text={card.back} />
            </p>
          </div>

          {/* A kanji card has no story of its own: it would be the one of the kanji. */}
          {card.inWord === null && (
            <section aria-labelledby="word-title" className={styles.section}>
              <h2 id="word-title" className={styles.sectionTitle}>
                The word
              </h2>
              {story(null, data.wordStory ?? null, `the word ${cutText(card.front)}`)}
            </section>
          )}

          {kanji.length > 0 && (
            <section aria-labelledby="kanji-title" className={styles.section}>
              <h2 id="kanji-title" className={styles.sectionTitle}>
                Its kanji
              </h2>
              <p className={styles.shared}>
                These stories are shared by all your words with the same kanji and reading.
              </p>
              {kanji.map((row) => (
                <Kanji key={row.kanji} row={row} story={story} />
              ))}
              {data.kanjiSourceDate && <Credit of="kanji" date={data.kanjiSourceDate} />}
            </section>
          )}
        </div>
      )}

      {blocker.state === 'blocked' && (
        <LeaveDialog question={blocker} unsaved={unsaved} onStay={blocker.reset} onLeave={blocker.proceed} />
      )}
    </Page>
  )
}

type KanjiProps = {
  row: KanjiStories
  story: (subject: StorySubject, text: string | null, name: string) => ReactNode
}

function Kanji({ row: { kanji, meanings, meaningStory, readings }, story }: KanjiProps) {
  const meaning = story({ kanji, reading: null }, meaningStory ?? null, `the meaning of ${kanji}`)
  return (
    <div className={styles.kanji}>
      <div className={styles.kanjiHead}>
        <h3 data-kanji={kanji} tabIndex={-1} lang="ja" className={styles.kanjiTitle}>
          {kanji}
        </h3>
        {meanings.length > 0 && <p>{meanings.join('; ')}</p>}
      </div>
      {meaning && (
        <div className={styles.row}>
          <p className={styles.label}>Meaning</p>
          {meaning}
        </div>
      )}
      {readings.map((row) => (
        <div key={row.reading} className={styles.row}>
          <p className={styles.label}>
            <ReadingName row={row} />
          </p>
          {story({ kanji, reading: row.reading }, row.story ?? null, `${kanji} as ${row.reading}`)}
        </div>
      ))}
    </div>
  )
}

// ReadingName is the dictionary's reading, and how it sounds in this word when
// that differs: かみ, here がみ.
function ReadingName({ row: { reading, sounds } }: { row: ReadingStory }) {
  const changed = sounds.filter((sound) => sound !== reading)
  return (
    <>
      <span lang="ja">{reading}</span>
      {changed.length > 0 && (
        <>
          , here <span lang="ja">{changed.join('、')}</span>
        </>
      )}
    </>
  )
}

// useBlockLeaving stops a change of page while text would be lost, until you
// choose. A reload or a closed tab gets the browser's own question.
function useBlockLeaving(unsaved: boolean) {
  useEffect(() => {
    if (!unsaved) return
    const ask = (event: BeforeUnloadEvent) => event.preventDefault()
    window.addEventListener('beforeunload', ask)
    return () => window.removeEventListener('beforeunload', ask)
  }, [unsaved])

  return useBlocker(
    ({ currentLocation, nextLocation }) =>
      unsaved &&
      currentLocation.pathname !== nextLocation.pathname &&
      // Signing out goes to Today, and is your own choice.
      getSession().token !== null,
  )
}
