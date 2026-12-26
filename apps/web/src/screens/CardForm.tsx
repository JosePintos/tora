import { useId, useRef, useState, type FormEvent, type KeyboardEvent } from 'react'
import { flushSync } from 'react-dom'
import type { Sides } from '../api/cards'
import { errorMessage } from '../api/graphql'
import { Button } from '../components/Button'
import fields from '../components/Field.module.css'
import { focusIsFree } from '../focusIsFree'
import styles from './CardForm.module.css'

// Both keys work everywhere. The hint shows the one people expect on the device.
const SEND_KEYS = 'Control+Enter Meta+Enter'
const isApple = /Mac OS X/.test(navigator.userAgent) // iPhones and iPads say it too
const SEND_KEYS_TEXT = isApple ? '⌘ Enter' : 'Ctrl+Enter'

type Props = {
  title: string
  // An edit form is inside the list, so its heading is one level lower.
  headingLevel?: 2 | 3
  initial: Sides
  submitLabel: string
  submittingLabel: string
  // For the one main action of the page.
  primary?: boolean
  autoFocus?: boolean
  // Sends the card to the API. If it rejects, the form shows the error and
  // keeps what you typed; if it resolves, the form goes back to `initial`.
  onSubmit: (sides: Sides) => Promise<void>
  onCancel?: () => void
}

export function CardForm({
  title,
  headingLevel = 2,
  initial,
  submitLabel,
  submittingLabel,
  primary = false,
  autoFocus,
  onSubmit,
  onCancel,
}: Props) {
  const [front, setFront] = useState(initial.front)
  const [back, setBack] = useState(initial.back)
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const formRef = useRef<HTMLFormElement>(null)
  const frontRef = useRef<HTMLTextAreaElement>(null)
  // The field where Enter went down to add a line, until you let go.
  const addingLines = useRef<EventTarget | null>(null)
  const frontId = useId()
  const backId = useId()
  const Heading = `h${headingLevel}` as const

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (submitting) return
    setSubmitting(true)
    setError(null)
    try {
      await onSubmit({ front, back })
    } catch (err) {
      setError(errorMessage(err))
      setSubmitting(false)
      return
    }
    // An edit form is gone by now, and the list has moved focus.
    if (!formRef.current) return
    const free = focusIsFree(formRef.current)
    flushSync(() => {
      setFront(initial.front)
      setBack(initial.back)
      setSubmitting(false)
    })
    if (free) frontRef.current?.focus()
  }

  // Enter alone adds a line, as in any text area.
  function handleKey(event: KeyboardEvent<HTMLTextAreaElement>) {
    if (event.key !== 'Enter' || !(event.ctrlKey || event.metaKey) || event.altKey) return
    event.preventDefault()
    // While a Japanese keyboard is composing, Enter confirms the word. Safari
    // reports that only with the old key code 229.
    if (event.repeat || event.nativeEvent.isComposing || event.keyCode === 229) return
    // Not our own handler, so the browser still checks for empty fields.
    event.currentTarget.form?.requestSubmit()
  }

  // A held Enter keeps adding lines only in the field where you pressed it. One
  // that pressed a button or sent the form would add them where focus goes next.
  function handleHeldEnter(event: KeyboardEvent<HTMLFormElement>) {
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
      onKeyDown={handleHeldEnter}
      onKeyUp={(e) => {
        if (e.key === 'Enter') addingLines.current = null
      }}
      aria-busy={submitting}
    >
      <Heading className={styles.title}>{title}</Heading>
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
          autoFocus={autoFocus}
          readOnly={submitting}
          value={front}
          onChange={(e) => setFront(e.target.value)}
          onKeyDown={handleKey}
        />
      </div>
      <div className={fields.field}>
        <label htmlFor={backId}>Back</label>
        <textarea
          id={backId}
          required
          rows={2}
          readOnly={submitting}
          value={back}
          onChange={(e) => setBack(e.target.value)}
          onKeyDown={handleKey}
        />
      </div>
      {error && (
        <p role="alert" className={fields.error}>
          {error}
        </p>
      )}
      <div className={styles.actions}>
        <Button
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
