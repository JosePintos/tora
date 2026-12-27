import { useId } from 'react'
import type { Word } from '../api/dictionary'
import { Button } from '../components/Button'
import { CardText } from '../components/CardText'
import type { CardTexts } from './CardForm'
import { cardTexts, firstMeaning, type WordLink } from './wordChoice'
import styles from './WordResult.module.css'

type Props = {
  word: Word
  busy: boolean
  onUse: (texts: CardTexts, link: WordLink) => void
}

// WordResult is one word that a search found, with the writing that the API
// suggests and the first meaning that fits it.
export function WordResult({ word, busy, onUse }: Props) {
  const headingId = useId()
  // Best first. The API never sends a word without one.
  const [form] = word.forms
  const meaning = firstMeaning(word.meanings, form)
  const details = [...meaning.wordTypes, ...meaning.notes].join(', ')

  function use() {
    if (busy) return
    onUse(cardTexts(form, [meaning]), { entryId: word.id, front: form.front })
  }

  return (
    <li className={styles.result}>
      <h3 id={headingId} className={styles.word}>
        <span className={styles.front}>
          <CardText side="front" text={form.front} />
        </span>{' '}
        {form.reading !== null && <CardText side="reading" text={form.reading} />}
      </h3>
      <p className={styles.meaning}>{meaning.glosses.join('; ')}</p>
      {details && <p className={styles.details}>{details}</p>}
      {/* The name is the same in every result, so the description tells them apart. */}
      <Button aria-describedby={headingId} aria-disabled={busy} onClick={use}>
        Use this word
      </Button>
    </li>
  )
}
