import { useId, useRef, useState } from 'react'
import { flushSync } from 'react-dom'
import type { Deck } from '../api/decks'
import type { Meaning, Word, WordForm, WordSearchResult } from '../api/dictionary'
import { Button } from '../components/Button'
import { CardText } from '../components/CardText'
import choices from '../components/Choice.module.css'
import fields from '../components/Field.module.css'
import type { CardTexts } from './CardForm'
import { wordKanji } from './kanjiChoice'
import { cardTexts, firstMeaning, glossText, savedNews, type WordLink } from './wordChoice'
import styles from './WordResult.module.css'

const FIRST_MEANINGS = 5

type Props = {
  word: Word
  // The search that found it, which has the kanji of all its words.
  found: WordSearchResult
  decks: Deck[] | undefined
  busy: boolean
  onUse: (texts: CardTexts, link: WordLink) => void
}

// WordResult is one word that a search found. You choose how to write it, and
// which of its meanings go on the card.
export function WordResult({ word, found, decks, busy, onUse }: Props) {
  const { forms, meanings } = word
  // Best first. The API never sends a word without one.
  const [suggested] = forms
  const [chosen, setChosen] = useState(0)
  // Only the suggested writing sets the first tick. After that, the ticks are yours.
  const [ticked, setTicked] = useState<ReadonlySet<number>>(() => new Set([firstMeaning(meanings, suggested)]))
  // Never hide a ticked meaning.
  const [shown, setShown] = useState(() => Math.max(FIRST_MEANINGS, ...[...ticked].map((index) => index + 1)))
  const [needsMeaning, setNeedsMeaning] = useState(false)
  const meaningsRef = useRef<HTMLFieldSetElement>(null)
  const id = useId()
  const headingId = `${id}-word`
  const saved = savedNews(word, decks)

  function tick(index: number, on: boolean) {
    const next = new Set(ticked)
    if (on) next.add(index)
    else next.delete(index)
    setTicked(next)
    setNeedsMeaning(false)
  }

  function showAll() {
    const next = shown
    flushSync(() => setShown(meanings.length))
    // The button is gone, so focus goes on to what it showed.
    meaningsRef.current?.querySelectorAll('input')[next]?.focus()
  }

  function use() {
    if (busy) return
    // In the order of the dictionary, not the order of your ticks.
    const picked = meanings.filter((_, index) => ticked.has(index))
    if (picked.length === 0) {
      setNeedsMeaning(true)
      return
    }
    // A new version of the dictionary can have fewer forms.
    const form = forms[chosen] ?? suggested
    onUse(cardTexts(form, picked), { entryId: word.id, front: form.front, kanji: wordKanji(form, found) })
  }

  return (
    <li className={styles.result}>
      <h3 id={headingId} className={styles.word}>
        <FormText form={suggested} />
      </h3>
      {saved && <p className={styles.saved}>{saved}</p>}

      {forms.length > 1 ? (
        <fieldset className={styles.group} aria-labelledby={`${id}-writing ${headingId}`}>
          <legend id={`${id}-writing`}>Writing</legend>
          <div className={styles.forms}>
            {forms.map((form, index) => (
              <label key={index} className={choices.choice}>
                <input
                  type="radio"
                  name={`${id}-form`}
                  checked={form === (forms[chosen] ?? suggested)}
                  onChange={() => setChosen(index)}
                />
                <span>
                  <FormText form={form} />
                  <Details parts={form.notes} />
                </span>
              </label>
            ))}
          </div>
        </fieldset>
      ) : (
        <Details parts={suggested.notes} />
      )}

      <fieldset ref={meaningsRef} className={styles.group} aria-labelledby={`${id}-meanings ${headingId}`}>
        <legend id={`${id}-meanings`}>Meanings</legend>
        {meanings.slice(0, shown).map((meaning, index) => (
          <label key={index} className={choices.choice}>
            <input type="checkbox" checked={ticked.has(index)} onChange={(e) => tick(index, e.target.checked)} />
            <span>
              {glossText(meaning)}
              <MeaningDetails meaning={meaning} />
            </span>
          </label>
        ))}
        {meanings.length > shown && <Button onClick={showAll}>Show {meanings.length - shown} more</Button>}
      </fieldset>

      {needsMeaning && (
        <p role="alert" className={fields.error}>
          Tick at least one meaning.
        </p>
      )}
      {/* The name is the same in every result, so the description tells them apart. */}
      <Button aria-describedby={headingId} aria-disabled={busy} onClick={use}>
        Use this word
      </Button>
    </li>
  )
}

function FormText({ form }: { form: WordForm }) {
  return (
    <>
      <span className={styles.front}>
        <CardText side="front" text={form.front} />
      </span>{' '}
      {form.reading !== null && <CardText side="reading" text={form.reading} />}
    </>
  )
}

function MeaningDetails({ meaning: { wordTypes, notes, onlyFor } }: { meaning: Meaning }) {
  return (
    <>
      <Details parts={[...wordTypes, ...notes]} />
      {onlyFor.length > 0 && (
        <>
          {' '}
          <span className={styles.details}>
            only for <span lang="ja">{onlyFor.join('、')}</span>
          </span>
        </>
      )}
    </>
  )
}

function Details({ parts }: { parts: string[] }) {
  if (parts.length === 0) return null
  return (
    <>
      {/* The space keeps the words apart when the label is read as one text. */}
      {' '}
      <span className={styles.details}>{parts.join(', ')}</span>
    </>
  )
}
