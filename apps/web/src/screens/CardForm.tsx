import {
  useId,
  useImperativeHandle,
  useRef,
  useState,
  type FormEvent,
  type ReactNode,
  type Ref,
} from 'react'
import { flushSync } from 'react-dom'
import type { Card, CardInput } from '../api/cards'
import { errorMessage, hasCode } from '../api/graphql'
import { Button } from '../components/Button'
import fields from '../components/Field.module.css'
import { focusIsFree } from '../focusIsFree'
import { SEND_KEYS, SEND_KEYS_TEXT, useSendKeys } from '../useSendKeys'
import styles from './CardForm.module.css'

// The texts that a search or Undo replaces. An empty reading means none. The
// sentence isn't one of them: the dictionary doesn't know where you met the word.
export type CardTexts = { front: string; reading: string; back: string }

export type CardFormHandle = {
  // Replaces these texts, moves focus, and returns the ones it replaced.
  fill: (texts: CardTexts, focus: 'front' | 'submit') => CardTexts
  focusFront: () => void
}

type Props = {
  ref?: Ref<CardFormHandle>
  title: string
  // Shown below the title.
  note?: ReactNode
  // Shown between Back and the button, for the text that Front has now.
  belowBack?: (front: string) => ReactNode
  // Why Front can't change. Without it, it can.
  frontLocked?: string
  // Whether it has the Sentence box. A kanji card has no sentence.
  withSentence: boolean
  // An edit form is inside the list, so its heading is one level lower.
  headingLevel?: 2 | 3
  initial: Pick<Card, 'front' | 'back' | 'reading' | 'sentence'>
  submitLabel: string
  submittingLabel: string
  // For the one main action of the page.
  primary?: boolean
  autoFocus?: boolean
  // Sends the card to the API. If it rejects, the form shows the error and
  // keeps what you typed; if it resolves, the form goes back to `initial`.
  onSubmit: (input: CardInput) => Promise<void>
  // Called when you type in one of these fields, not when the form fills or
  // empties it.
  onEdit?: (texts: CardTexts) => void
  // Moves focus after a save, if you haven't moved it elsewhere. Without it,
  // focus goes to Front.
  focusAfterSave?: () => void
  onCancel?: () => void
}

// useOptionalText is the text of a box that you may leave empty. It decides when a
// save sends that text, so each box needs its own.
function useOptionalText(initial: string | null) {
  // As it was when the form opened. `initial` follows each refresh of the list.
  const [first] = useState(initial ?? '')
  const [text, setText] = useState(first)
  // A failed save may still have stored the text, with only its reply lost.
  const mayBeStored = useRef(false)
  // Only a text that you changed. Sending the old one could undo a change you
  // made on another device while this form was open.
  const toSend = () => (text !== first || mayBeStored.current ? text : undefined)
  return {
    text,
    setText,
    toSend,
    // Call it after a failed save, but not one that the API refused: it checks the
    // texts before it stores anything.
    saveUnsure() {
      if (toSend() !== undefined) mayBeStored.current = true
    },
    saved() {
      mayBeStored.current = false
      setText(first)
    },
  }
}

export function CardForm({
  ref,
  title,
  note,
  belowBack,
  frontLocked,
  withSentence,
  headingLevel = 2,
  initial,
  submitLabel,
  submittingLabel,
  primary = false,
  autoFocus,
  onSubmit,
  onEdit,
  focusAfterSave,
  onCancel,
}: Props) {
  const [front, setFront] = useState(initial.front)
  const [back, setBack] = useState(initial.back)
  const readingBox = useOptionalText(initial.reading)
  const reading = readingBox.text
  const sentenceBox = useOptionalText(initial.sentence)
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const formRef = useRef<HTMLFormElement>(null)
  const frontRef = useRef<HTMLTextAreaElement>(null)
  const submitRef = useRef<HTMLButtonElement>(null)
  const sendKeys = useSendKeys()
  const frontId = useId()
  const lockedId = useId()
  const sentenceId = useId()
  const sentenceHintId = useId()
  const readingId = useId()
  const readingHintId = useId()
  const backId = useId()
  const Heading = `h${headingLevel}` as const

  useImperativeHandle(ref, () => ({
    // Not through `initial`: the form goes back to that after a save, and sends
    // a reading only when it differs from it.
    fill(texts, focus) {
      setFront(texts.front)
      readingBox.setText(texts.reading)
      setBack(texts.back)
      setError(null)
      if (focus === 'front') frontRef.current?.focus()
      else submitRef.current?.focus()
      return { front, reading, back }
    },
    focusFront: () => frontRef.current?.focus(),
  }))

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (submitting) return
    setSubmitting(true)
    setError(null)
    try {
      await onSubmit({ front, back, reading: readingBox.toSend(), sentence: sentenceBox.toSend() })
    } catch (err) {
      if (!hasCode(err, 'BAD_USER_INPUT')) {
        readingBox.saveUnsure()
        sentenceBox.saveUnsure()
      }
      setError(errorMessage(err))
      setSubmitting(false)
      return
    }
    // An edit form is gone by now, and the list has moved focus.
    if (!formRef.current) return
    const free = focusIsFree(formRef.current)
    flushSync(() => {
      setFront(initial.front)
      readingBox.saved()
      sentenceBox.saved()
      setBack(initial.back)
      setSubmitting(false)
    })
    if (!free) return
    if (focusAfterSave) focusAfterSave()
    else frontRef.current?.focus()
  }

  return (
    <form
      ref={formRef}
      className={styles.form}
      onSubmit={handleSubmit}
      aria-busy={submitting}
      {...sendKeys}
    >
      <Heading className={styles.title}>{title}</Heading>
      {note}
      {/* Read only and not disabled while it saves: a disabled field or button
          can lose focus. */}
      <div className={fields.field}>
        <label htmlFor={frontId}>Front</label>
        <textarea
          id={frontId}
          ref={frontRef}
          lang="ja"
          required
          rows={2}
          aria-describedby={frontLocked && lockedId}
          autoFocus={autoFocus && !frontLocked}
          readOnly={submitting || frontLocked !== undefined}
          value={front}
          onChange={(e) => {
            setFront(e.target.value)
            onEdit?.({ front: e.target.value, reading, back })
          }}
        />
        {frontLocked && (
          <p id={lockedId} className={styles.hint}>
            {frontLocked}
          </p>
        )}
      </div>
      {withSentence && (
        <div className={fields.field}>
          <label htmlFor={sentenceId}>Sentence (optional)</label>
          {/* Without `onEdit`: typing here must not take Undo away. */}
          <textarea
            id={sentenceId}
            aria-describedby={sentenceHintId}
            lang="ja"
            rows={2}
            autoCapitalize="none"
            autoCorrect="off"
            spellCheck={false}
            readOnly={submitting}
            value={sentenceBox.text}
            onChange={(e) => sentenceBox.setText(e.target.value)}
          />
          <p id={sentenceHintId} className={styles.hint}>
            Where you met the word.
          </p>
        </div>
      )}
      {/* The API checks that it is kana, and its message shows below. */}
      <div className={fields.field}>
        <label htmlFor={readingId}>Reading (optional)</label>
        <textarea
          id={readingId}
          aria-describedby={readingHintId}
          lang="ja"
          rows={1}
          autoCapitalize="none"
          autoCorrect="off"
          spellCheck={false}
          autoFocus={autoFocus && frontLocked !== undefined}
          readOnly={submitting}
          value={reading}
          onChange={(e) => {
            readingBox.setText(e.target.value)
            onEdit?.({ front, reading: e.target.value, back })
          }}
        />
        <p id={readingHintId} className={styles.hint}>
          In kana, such as <span lang="ja">ねこ</span>.
        </p>
      </div>
      <div className={fields.field}>
        <label htmlFor={backId}>Back</label>
        <textarea
          id={backId}
          required
          rows={2}
          readOnly={submitting}
          value={back}
          onChange={(e) => {
            setBack(e.target.value)
            onEdit?.({ front, reading, back: e.target.value })
          }}
        />
      </div>
      {belowBack?.(front)}
      {error && (
        <p role="alert" className={fields.error}>
          {error}
        </p>
      )}
      <div className={styles.actions}>
        <Button
          ref={submitRef}
          type="submit"
          variant={primary ? 'primary' : 'plain'}
          keyHint={SEND_KEYS}
          keyHintText={SEND_KEYS_TEXT}
          aria-disabled={submitting}
        >
          {submitting ? submittingLabel : submitLabel}
        </Button>
        {onCancel && (
          <Button
            aria-disabled={submitting}
            onClick={() => {
              if (!submitting) onCancel()
            }}
          >
            Cancel
          </Button>
        )}
      </div>
    </form>
  )
}
