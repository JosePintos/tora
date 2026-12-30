import { useId, type ReactNode } from 'react'
import { Link, useParams } from 'react-router'
import { isNotKanji, useKanjiPage, type KanjiPage, type KanjiProgress, type KanjiWord } from '../api/kanji'
import { ButtonLink } from '../components/ButtonLink'
import { CardText } from '../components/CardText'
import { Page } from '../layout/Page'
import { describe } from './cardName'
import { Credit } from './Credit'
import styles from './KanjiScreen.module.css'
import { LoadError } from './LoadError'
import { NOT_FOUND_TITLE, NotFoundMessage } from './NotFoundScreen'
import { countWords } from './wordCount'

const PROGRESS: Record<KanjiProgress, string> = {
  LEARNING: 'You are learning it.',
  LEARNED: 'You have learned it.',
  NO_CARD: 'You have no kanji card for it.',
}

export function KanjiScreen() {
  const { kanji = '' } = useParams()
  // The key starts over when you go straight from one kanji to another.
  return <Kanji key={kanji} kanji={kanji} />
}

function Kanji({ kanji }: { kanji: string }) {
  const { data, error, refetch } = useKanjiPage(kanji)

  // The same Page in both cases, so its h1 stays in place and keeps focus.
  if (isNotKanji(error)) {
    return (
      <Page title={NOT_FOUND_TITLE}>
        <NotFoundMessage />
      </Page>
    )
  }

  return (
    <Page title={kanji} heading={<CardText side="front" text={kanji} />}>
      <Link className={styles.back} to="/kanji">
        ← All your kanji
      </Link>

      {!data && !error && <p aria-busy="true">Loading…</p>}

      {error && (
        <LoadError
          title={data ? "Couldn't refresh this kanji" : "Couldn't load this kanji"}
          error={error}
          onRetry={() => void refetch()}
        />
      )}

      {data && (
        <>
          <About page={data} />
          <Words kanji={kanji} page={data} />
          {data.kanjiSourceDate && <Credit of="kanji" date={data.kanjiSourceDate} />}
        </>
      )}
    </Page>
  )
}

const hasWordsByReading = ({ readings }: KanjiPage): boolean => readings.some(({ words }) => words.length > 0)

const hasWords = (page: KanjiPage): boolean => page.otherWords.length > 0 || hasWordsByReading(page)

function About({ page }: { page: KanjiPage }) {
  const { meanings, onReadings, kunReadings, kanjiSourceDate, progress, kanjiCardId, meaningStory } = page
  return (
    <div className={styles.about}>
      {meanings.length > 0 && <p>{meanings.join('; ')}</p>}
      {meanings.length === 0 && kanjiSourceDate && <p>No meaning in the dictionary.</p>}
      {(onReadings.length > 0 || kunReadings.length > 0) && (
        <p className={styles.readings}>
          <Readings name="On" readings={onReadings} /> <Readings name="Kun" readings={kunReadings} />
        </p>
      )}
      <p>{PROGRESS[progress]}</p>
      <Story text={meaningStory} />
      {kanjiCardId && <ButtonLink to={`/cards/${kanjiCardId}/stories`}>Stories on its kanji card</ButtonLink>}
      {hasWordsByReading(page) && (
        <p className={styles.note}>
          To write the first story for a reading, use the Stories link of a word with that reading.
        </p>
      )}
    </div>
  )
}

function Readings({ name, readings }: { name: string; readings: string[] }) {
  if (readings.length === 0) return null
  return (
    <span>
      {name}: <span lang="ja">{readings.join('、')}</span>
    </span>
  )
}

// No language mark: stories usually mix two.
function Story({ text }: { text?: string | null }) {
  return text ? <p className={styles.story}>{text}</p> : null
}

function Words({ kanji, page }: { kanji: string; page: KanjiPage }) {
  const { readings, otherWords, hasMore, kanjiSourceDate } = page
  // Without kanji data, Tora doesn't know which words use a reading.
  const unused = kanjiSourceDate && `None of ${hasMore ? 'these' : 'your'} words use this reading.`
  return (
    <>
      {!hasWords(page) && <p>None of your words use it.</p>}
      {hasMore && (
        <p>
          These are your 200 newest words with <span lang="ja">{kanji}</span>. Older ones aren't shown.
        </p>
      )}
      {readings.map(({ reading, story, words }) => (
        <Group key={reading} title={<span lang="ja">{reading}</span>} words={words} reading={reading}>
          <Story text={story} />
          {words.length === 0 && unused && <p className={styles.note}>{unused}</p>}
        </Group>
      ))}
      {otherWords.length > 0 && (
        <Group title={kanjiSourceDate ? 'Other words' : 'Your words'} words={otherWords}>
          {kanjiSourceDate && (
            <p className={styles.note}>
              Tora can't tell how <span lang="ja">{kanji}</span> sounds in these.
            </p>
          )}
        </Group>
      )}
    </>
  )
}

type GroupProps = {
  title: ReactNode
  words: KanjiWord[]
  // The dictionary reading that these words share.
  reading?: string
  children: ReactNode
}

function Group({ title, words, reading, children }: GroupProps) {
  const titleId = useId()
  return (
    <section aria-labelledby={titleId} className={styles.group}>
      <div className={styles.groupHead}>
        <h2 id={titleId} className={styles.groupTitle}>
          {title}
        </h2>
        {words.length > 0 && <p className={styles.note}>{countWords(words.length)}</p>}
      </div>
      {children}
      {words.length > 0 && (
        // Safari drops the role of a list without markers.
        <ul role="list" className={styles.words}>
          {words.map((word) => (
            <Word key={word.cardId} word={word} changed={word.sounds.filter((sound) => sound !== reading)} />
          ))}
        </ul>
      )}
    </section>
  )
}

// `changed` is how the kanji sounds here, when that differs from the title.
function Word({ word: { cardId, front, reading, back }, changed }: { word: KanjiWord; changed: string[] }) {
  return (
    <li className={styles.word}>
      <div className={styles.sides}>
        <p>
          <span className={styles.front}>
            <CardText side="front" text={front} />
          </span>{' '}
          {reading && <CardText side="reading" text={reading} />}
          {changed.length > 0 && (
            <span className={styles.note}>
              {' · here '}
              <span lang="ja">{changed.join('、')}</span>
            </span>
          )}
        </p>
        <p className={styles.wordBack}>
          <CardText side="back" text={back} />
        </p>
      </div>
      <ButtonLink to={`/cards/${cardId}/stories`} aria-label={`Stories for ${describe({ front, back })}`}>
        Stories
      </ButtonLink>
    </li>
  )
}
