import { useId } from 'react'
import { Link } from 'react-router'
import { useMyKanji, type KanjiProgress, type ListedKanji } from '../api/kanji'
import { Page } from '../layout/Page'
import { Credit } from './Credit'
import { kanjiAddress } from './kanjiAddress'
import styles from './KanjiListScreen.module.css'
import { LoadError } from './LoadError'
import { countWords } from './wordCount'

const PARTS: { progress: KanjiProgress; title: string }[] = [
  { progress: 'LEARNING', title: 'Learning' },
  { progress: 'LEARNED', title: 'Learned' },
  { progress: 'NO_CARD', title: 'Without a card' },
]

export function KanjiListScreen() {
  const { data, error, refetch } = useMyKanji()

  return (
    <Page title="Your kanji">
      {!data && !error && <p aria-busy="true">Loading your kanji…</p>}

      {error && (
        <LoadError
          title={data ? "Couldn't refresh your kanji" : "Couldn't load your kanji"}
          error={error}
          onRetry={() => void refetch()}
        />
      )}

      {data?.kanji.length === 0 && (
        <>
          <p>You have no kanji yet. They come with the words you add.</p>
          <p>
            <Link to="/decks">Go to your decks</Link>
          </p>
        </>
      )}

      {data &&
        PARTS.map(({ progress, title }) => (
          <Part key={progress} title={title} kanji={data.kanji.filter((item) => item.progress === progress)} />
        ))}

      {data?.kanjiSourceDate && data.kanji.length > 0 && <Credit of="kanji" date={data.kanjiSourceDate} />}
    </Page>
  )
}

function Part({ title, kanji }: { title: string; kanji: ListedKanji[] }) {
  const titleId = useId()
  if (kanji.length === 0) return null
  return (
    <section aria-labelledby={titleId}>
      <h2 id={titleId} className={styles.title}>
        {title}
      </h2>
      {/* Safari drops the role of a list without markers. */}
      <ul role="list" className={styles.grid}>
        {kanji.map(({ kanji, meaning, wordCount }) => (
          <li key={kanji}>
            <Link className={styles.tile} to={kanjiAddress(kanji)}>
              <span lang="ja" className={styles.kanji}>
                {kanji}
              </span>{' '}
              {meaning && `${meaning}, `}
              {countWords(wordCount)}
            </Link>
          </li>
        ))}
      </ul>
    </section>
  )
}
