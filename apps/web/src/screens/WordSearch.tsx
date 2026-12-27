import { useId, useState, type FormEvent, type KeyboardEvent } from 'react'
import { useWordSearch, type WordSearchResult } from '../api/dictionary'
import { errorMessage } from '../api/graphql'
import { Button } from '../components/Button'
import fields from '../components/Field.module.css'
import { ignoreHeldEnter } from '../ignoreHeldEnter'
import type { CardTexts } from './CardForm'
import { resultNews, searchText, type WordLink } from './wordChoice'
import { WordResult } from './WordResult'
import styles from './WordSearch.module.css'

type Props = {
  // While a card is being added, its form can't take another word.
  busy: boolean
  onSearch: () => void
  onUse: (texts: CardTexts, link: WordLink) => void
}

// WordSearch finds a word in the dictionary, to fill the new card form with it.
export function WordSearch({ busy, onSearch, onUse }: Props) {
  const [typed, setTyped] = useState('')
  const [text, setText] = useState<string | null>(null)
  const search = useWordSearch(text)
  const titleId = useId()
  const inputId = useId()
  const hintId = useId()

  function handleSubmit(event: FormEvent) {
    event.preventDefault()
    const next = searchText(typed)
    if (next === null) return
    onSearch()
    // The same text keeps the same key, which alone would send nothing.
    if (next === text) void search.refetch()
    else setText(next)
  }

  function handleKey(event: KeyboardEvent) {
    if (event.key !== 'Enter') return
    // While a Japanese keyboard is composing, Enter confirms the word. Safari
    // reports that only with the old key code 229. A held Enter would send the
    // search again and again.
    if (event.repeat || event.nativeEvent.isComposing || event.keyCode === 229) event.preventDefault()
  }

  const results = search.isFetching || search.error ? undefined : search.data

  return (
    <div className={styles.section}>
      <form role="search" aria-labelledby={titleId} onSubmit={handleSubmit}>
        <h2 id={titleId} className={styles.title}>
          <label htmlFor={inputId}>Find a word</label>
        </h2>
        <div className={`${fields.field} ${styles.box}`}>
          <input
            id={inputId}
            aria-describedby={hintId}
            type="text"
            enterKeyHint="search"
            lang="ja"
            autoComplete="off"
            autoCapitalize="none"
            autoCorrect="off"
            spellCheck={false}
            value={typed}
            onChange={(e) => setTyped(e.target.value)}
            onKeyDown={handleKey}
          />
          <Button type="submit" onKeyDown={ignoreHeldEnter}>
            Find
          </Button>
        </div>
        <p id={hintId} className={styles.hint}>
          Kanji, kana or romaji, such as sekai.
        </p>
      </form>

      {/* On the page from the start, so a screen reader notices each change. */}
      <p role="status" className={styles.news}>
        {search.isFetching ? 'Searching…' : results && news(results)}
      </p>

      {search.error && !search.isFetching && (
        <p role="alert" className={fields.error}>
          Couldn't search the dictionary: {errorMessage(search.error)}
        </p>
      )}

      {results && results.entries.length > 0 && (
        <>
          {/* Safari drops the role of a list without markers. */}
          <ul role="list" className={styles.results} aria-label="Words found" onKeyDown={ignoreHeldEnter}>
            {results.entries.map((word) => (
              <WordResult key={word.id} word={word} busy={busy} onUse={onUse} />
            ))}
          </ul>
          <Credit date={results.sourceDate} />
        </>
      )}
    </div>
  )
}

function news({ sourceDate, entries, hasMore }: WordSearchResult): string {
  // Otherwise it would seem that the word doesn't exist.
  return sourceDate === null ? 'No dictionary is loaded yet.' : resultNews(entries, hasMore)
}

// The licence asks for this wherever words from the dictionary are shown.
function Credit({ date }: { date: string | null }) {
  return (
    <p className={styles.hint}>
      Data: <a href="https://www.edrdg.org/wiki/index.php/JMdict-EDICT_Dictionary_Project">JMdict</a> by EDRDG,{' '}
      <a href="https://www.edrdg.org/edrdg/licence.html">CC BY-SA 4.0</a>
      {date && `, ${date}`}.
    </p>
  )
}
