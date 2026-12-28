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
import { flushSync } from 'react-dom'
import type { Card, CardInput } from '../api/cards'
import { errorMessage, hasCode } from '../api/graphql'
import { Button } from '../components/Button'
import fields from '../components/Field.module.css'
import { focusIsFree } from '../focusIsFree'
import { ignoreHeldEnter } from '../ignoreHeldEnter'
import styles from './CardForm.module.css'

// Both keys work everywhere. The hint shows the one people expect on the device.
const SEND_KEYS = 'Control+Enter Meta+Enter'
const isApple = /Mac OS X/.test(navigator.userAgent) // iPhones and iPads say it too
const SEND_KEYS_TEXT = isApple ? '⌘ Enter' : 'Ctrl+Enter'

// The texts in the boxes. An empty reading means none.
export type CardTexts = { front: string; reading: string; back: string }

export type CardFormHandle = {
  // Replaces all three texts, moves focus, and returns the texts it replaced.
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
  // An edit form is inside the list, so its heading is one level lower.
  headingLevel?: 2 | 3
  initial: Pick<Card, 'front' | 'back' | 'reading'>
  submitLabel: string
  submittingLabel: string
  // For the one main action of the page.
  primary?: boolean
  autoFocus?: boolean
  // Sends the card to the API. If it rejects, the form shows the error and
  // keeps what you typed; if it resolves, the form goes back to `initial`.
  onSubmit: (input: CardInput) => Promise<void>
  // Called when you type in a field, not when the form fills or empties it.
  onEdit?: (texts: CardTexts) => void
  // Moves focus after a save, if you haven't moved it elsewhere. Without it,
  // focus goes to Front.
  focusAfterSave?: () => void
  onCancel?: () => void
}

export function CardForm({
  ref,
  title,
  note,
  belowBack,
  frontLocked,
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
  // As it was when the form opened. `initial` follows each refresh of the list.
  const [firstReading] = useState(initial.reading ?? '')
  const [reading, setReading] = useState(firstReading)
  // A failed save may still have stored the reading, with only its reply lost.
  // Not one that the API refused: it checks the texts before it stores anything.
  const mayBeStored = useRef(false)
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const formRef = useRef<HTMLFormElement>(null)
  const frontRef = useRef<HTMLTextAreaElement>(null)
  const submitRef = useRef<HTMLButtonElement>(null)
  // The field where Enter went down to add a line, until you let go.
  const addingLines = useRef<EventTarget | null>(null)
  const frontId = useId()
  const lockedId = useId()
  const readingId = useId()
  const readingHintId = useId()
  const backId = useId()
  const Heading = `h${headingLevel}` as const

  useImperativeHandle(ref, () => ({
    // Not through `initial`: the form goes back to that after a save, and sends
    // a reading only when it differs from it.
    fill(texts, focus) {
      setFront(texts.front)
      setReading(texts.reading)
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
    // Only a reading that you changed. Sending the old one could undo a change
    // you made on another device while this form was open.
    const sendsReading = reading !== firstReading || mayBeStored.current
    try {
      await onSubmit(sendsReading ? { front, back, reading } : { front, back })
    } catch (err) {
      if (sendsReading && !hasCode(err, 'BAD_USER_INPUT')) mayBeStored.current = true
      setError(errorMessage(err))
      setSubmitting(false)
      return
    }
    // An edit form is gone by now, and the list has moved focus.
    if (!formRef.current) return
    mayBeStored.current = false
    const free = focusIsFree(formRef.current)
    flushSync(() => {
      setFront(initial.front)
      setReading(firstReading)
      setBack(initial.back)
      setSubmitting(false)
    })
    if (!free) return
    if (focusAfterSave) focusAfterSave()
    else frontRef.current?.focus()
  }

  // Enter alone adds a line, as in any text area. In a radio button it would send
  // the form, so there it does nothing.
  function handleSendKeys(event: KeyboardEvent<HTMLFormElement>) {
    const inField = event.target instanceof HTMLTextAreaElement || event.target instanceof HTMLInputElement
    if (event.key !== 'Enter' || !inField) return
    if (!(event.ctrlKey || event.metaKey) || event.altKey) {
      if (event.target instanceof HTMLInputElement) event.preventDefault()
      return
    }
    event.preventDefault()
    // While a Japanese keyboard is composing, Enter confirms the word. Safari
    // reports that only with the old key code 229.
    if (event.repeat || event.nativeEvent.isComposing || event.keyCode === 229) return
    // Not our own handler, so the browser still checks for empty fields.
    event.currentTarget.requestSubmit()
  }

  // A held Enter keeps adding lines only in the field where you pressed it. One
  // that pressed a button or sent the form would add them where focus goes next.
  function handleHeldEnter(event: KeyboardEvent<HTMLFormElement>) {
    // Nor can it press a button here that got focus from the one you pressed.
    ignoreHeldEnter(event)
    if (event.key !== 'Enter') return
    if (!event.repeat) {
      addingLines.current = event.ctrlKey || event.metaKey ? null : event.target
    } else if (event.target instanceof HTMLTextAreaElement && event.target !== addingLines.current) {
      event.preventDefault()
    }
  }

  return (
    <form
      ref={formRef}
      className={styles.form}
      onSubmit={handleSubmit}
      onKeyDown={(event) => {
        handleSendKeys(event)
        handleHeldEnter(event)
      }}
      onKeyUp={(e) => {
        if (e.key === 'Enter') addingLines.current = null
      }}
      aria-busy={submitting}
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
            setReading(e.target.value)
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
