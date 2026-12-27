import {
  useId,
  useImperativeHandle,
  useRef,
  useState,
  type FormEvent,
  type KeyboardEvent,
  type ReactNode,
  type Ref,
} from 'react'
import type { Deck } from '../api/decks'
import { useWordSearch, type WordSearchResult } from '../api/dictionary'
import { errorMessage } from '../api/graphql'
import { Button } from '../components/Button'
import fields from '../components/Field.module.css'
import { ignoreHeldEnter } from '../ignoreHeldEnter'
import type { CardTexts } from './CardForm'
import { resultNews, searchText, type WordLink } from './wordChoice'
import { WordResult } from './WordResult'
import styles from './WordSearch.module.css'

export type WordSearchHandle = {
  focus: () => void
  // Empties the box and the results, ready for the next word.
  clear: () => void
}

type Props = {
  ref?: Ref<WordSearchHandle>
  // For the names of the decks that have a word. Undefined while they load.
  decks: Deck[] | undefined
  // While a card is being added, its form can't take another word.
  busy: boolean
  onSearch: () => void
  onUse: (texts: CardTexts, link: WordLink) => void
  // Called with what you typed, when the search can't fill the card.
  onAddByHand: (front: string) => void
}

// WordSearch finds a word in the dictionary, to fill the new card form with it.
export function WordSearch({ ref, decks, busy, onSearch, onUse, onAddByHand }: Props) {
  const [typed, setTyped] = useState('')
  // The search on the screen: what you typed then, and what was sent for it.
  const [asked, setAsked] = useState<{ typed: string; text: string } | null>(null)
  const search = useWordSearch(asked?.text ?? null)
  // The text that you searched for again. Not every request is your own search:
  // a change to a card refreshes the results, which then stay as they are.
  const [again, setAgain] = useState<string | null>(null)
  const sectionRef = useRef<HTMLDivElement>(null)
  const inputRef = useRef<HTMLInputElement>(null)
  const titleId = useId()
  const inputId = useId()
  const hintId = useId()

  useImperativeHandle(ref, () => ({
    focus: () => inputRef.current?.focus(),
    clear() {
      // Focus on a result would go away with it.
      if (sectionRef.current?.contains(document.activeElement)) inputRef.current?.focus()
      setTyped('')
      setAsked(null)
    },
  }))

  function handleSubmit(event: FormEvent) {
    event.preventDefault()
    const text = searchText(typed)
    if (text === null) return
    onSearch()
    setAsked({ typed: typed.trim(), text })
    // The same text keeps the same key, which alone would send nothing.
    if (text === asked?.text) void searchAgain(text)
  }

  async function searchAgain(text: string) {
    setAgain(text)
    await search.refetch()
    setAgain((current) => (current === text ? null : current))
  }

  function retry() {
    if (!asked) return
    onSearch()
    // The button goes away while it searches.
    inputRef.current?.focus()
    void searchAgain(asked.text)
  }

  function handleKey(event: KeyboardEvent) {
    if (event.key !== 'Enter') return
    // While a Japanese keyboard is composing, Enter confirms the word. Safari
    // reports that only with the old key code 229. A held Enter would send the
    // search again and again.
    if (event.repeat || event.nativeEvent.isComposing || event.keyCode === 229) event.preventDefault()
  }

  const searching = asked !== null && (search.isPending || again === asked.text)
  const results = searching ? undefined : search.data
  const error = searching ? null : search.error
  const cantFill = asked !== null && !searching && !results?.entries.length

  return (
    <div ref={sectionRef} className={styles.section}>
      <form role="search" aria-labelledby={titleId} onSubmit={handleSubmit}>
        <h2 id={titleId} className={styles.title}>
          <label htmlFor={inputId}>Find a word</label>
        </h2>
        <div className={`${fields.field} ${styles.box}`}>
          <input
            id={inputId}
            ref={inputRef}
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
        {searching ? 'Searching…' : results && !error && news(results)}
      </p>

      {error && (
        <div role="alert" className={styles.problem}>
          <p className={fields.error}>
            {results ? "Couldn't refresh the words" : "Couldn't search the dictionary"}: {errorMessage(error)}
          </p>
          <Button onClick={retry}>Try again</Button>
        </div>
      )}

      {cantFill && (
        <Button
          aria-disabled={busy}
          onClick={() => {
            if (!busy) onAddByHand(asked.typed)
          }}
        >
          Add it by hand
        </Button>
      )}

      {results && results.entries.length > 0 && (
        <>
          {/* Safari drops the role of a list without markers. */}
          {/* The key forgets your choices when you search for something else. */}
          <ul
            key={asked?.text}
            role="list"
            className={styles.results}
            aria-label="Words found"
            onKeyDown={ignoreHeldEnter}
          >
            {results.entries.map((word) => (
              <WordResult key={word.id} word={word} decks={decks} busy={busy} onUse={onUse} />
            ))}
          </ul>
          <Credit date={results.sourceDate} />
        </>
      )}
    </div>
  )
}

function news({ sourceDate, entries, hasMore }: WordSearchResult): ReactNode {
  // Otherwise it would seem that the word doesn't exist.
  if (sourceDate === null) return 'No dictionary is loaded yet. You can still add cards by hand.'
  if (entries.length > 0) return resultNews(entries, hasMore)
  return (
    <>
      No words found. Try the dictionary form, such as <span lang="ja">食べる</span> and not{' '}
      <span lang="ja">食べました</span>.
    </>
  )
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
