import { useId, useRef } from 'react'
import { flushSync } from 'react-dom'
import { Button } from '../components/Button'
import { CardText } from '../components/CardText'
import choices from '../components/Choice.module.css'
import fields from '../components/Field.module.css'
import { Credit } from './Credit'
import type { KanjiRow, WordKanji } from './kanjiChoice'
import styles from './KanjiChoices.module.css'

type Props = {
  // The word that the kanji are in.
  front: string
  kanji: WordKanji
  // While the card is being saved, nothing here changes.
  busy: boolean
  onChange: (kanji: WordKanji) => void
}

// KanjiChoices is the part of the new card form for the kanji of a word. The form
// handles the keys.
export function KanjiChoices({ front, kanji, busy, onChange }: Props) {
  const titleId = useId()
  const { rows, sourceDate } = kanji

  if (rows === null) {
    return (
      <p className={styles.news}>
        <CardText side="front" text={front} /> can't be split by its kanji.
      </p>
    )
  }

  const change = (changed: KanjiRow) => {
    if (!busy) onChange({ ...kanji, rows: rows.map((row) => (row.kanji === changed.kanji ? changed : row)) })
  }
  return (
    <section aria-labelledby={titleId}>
      <h3 id={titleId} className={styles.title}>
        Kanji in this word
      </h3>
      {rows.map((row) => (
        <Row key={row.kanji} row={row} busy={busy} onChange={change} />
      ))}
      <Credit of="kanji" date={sourceDate} />
    </section>
  )
}

function Row({ row, busy, onChange }: { row: KanjiRow; busy: boolean; onChange: (row: KanjiRow) => void }) {
  const { kanji, readings, state, choice, meaning } = row
  const meaningRef = useRef<HTMLTextAreaElement>(null)
  const id = useId()
  const name = <span lang="ja">{kanji}</span>

  function learnAfterAll() {
    if (busy) return
    flushSync(() => onChange({ ...row, state: 'choose', choice: 'LEARN' }))
    // The button is gone, so focus goes on to what it showed.
    meaningRef.current?.focus()
  }

  return (
    <fieldset className={styles.row}>
      <legend className={styles.kanji}>
        <CardText side="front" text={kanji} />
      </legend>
      {readings.map((reading, index) => (
        <div key={index} className={fields.field}>
          <label htmlFor={`${id}-reading-${index}`}>
            Reading of {name}
            {readings.length > 1 && `, ${index + 1} of ${readings.length}`}
          </label>
          <textarea
            id={`${id}-reading-${index}`}
            lang="ja"
            rows={1}
            autoCapitalize="none"
            autoCorrect="off"
            spellCheck={false}
            readOnly={busy}
            value={reading}
            onChange={(e) => onChange({ ...row, readings: readings.with(index, e.target.value) })}
          />
        </div>
      ))}

      {state === 'has-card' && <p className={styles.news}>You have it.</p>}
      {state === 'no-meaning' && <p className={styles.news}>No meaning in the dictionary</p>}
      {state === 'known' && (
        <div className={styles.known}>
          <p className={styles.news}>You know it.</p>
          {/* Without a meaning, its card would have no back. */}
          {meaning !== '' && (
            <Button aria-disabled={busy} onClick={learnAfterAll}>
              Learn it after all
            </Button>
          )}
        </div>
      )}
      {state === 'choose' && (
        <>
          <div className={styles.choices}>
            {(['LEARN', 'KNOWN'] as const).map((option) => (
              <label key={option} className={choices.choice}>
                <input
                  type="radio"
                  name={`${id}-choice`}
                  aria-disabled={busy}
                  checked={choice === option}
                  onChange={() => onChange({ ...row, choice: option })}
                />
                {option === 'LEARN' ? 'Learn' : 'I know it'}
              </label>
            ))}
          </div>
          {choice === 'LEARN' && (
            <div className={fields.field}>
              <label htmlFor={`${id}-meaning`}>Meaning of {name}</label>
              <textarea
                id={`${id}-meaning`}
                ref={meaningRef}
                required
                rows={1}
                readOnly={busy}
                value={meaning}
                onChange={(e) => onChange({ ...row, meaning: e.target.value })}
              />
            </div>
          )}
        </>
      )}
    </fieldset>
  )
}
