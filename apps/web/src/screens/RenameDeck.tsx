import { useId, useRef, useState, type FormEvent, type KeyboardEvent } from 'react'
import { flushSync } from 'react-dom'
import { useRenameDeck, type Deck } from '../api/decks'
import { errorMessage } from '../api/graphql'
import { Button } from '../components/Button'
import fields from '../components/Field.module.css'
import { focusIsFree } from '../focusIsFree'
import styles from './RenameDeck.module.css'

type Props = {
  deck: Deck
  // Called when the form opens or closes, and when a name is sent, before its
  // reply.
  onAction: () => void
  // Called with the deck as the API saved it.
  onRenamed: (deck: Deck) => void
}

// RenameDeck is a button that turns into a form, and back.
export function RenameDeck({ deck, onAction, onRenamed }: Props) {
  const renameDeck = useRenameDeck()
  const [editing, setEditing] = useState(false)
  const [name, setName] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const areaRef = useRef<HTMLDivElement>(null)
  const buttonRef = useRef<HTMLButtonElement>(null)
  const nameId = useId()

  function open() {
    onAction()
    setName(deck.name)
    setError(null)
    setEditing(true)
  }

  // Returns focus to the button, unless you moved on while it saved.
  function close(alsoUpdate: () => void) {
    const free = focusIsFree(areaRef.current)
    flushSync(() => {
      setEditing(false)
      setSubmitting(false)
      alsoUpdate()
    })
    if (free) buttonRef.current?.focus()
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (submitting) return
    onAction()
    setSubmitting(true)
    setError(null)
    let renamed: Deck
    try {
      renamed = await renameDeck.mutateAsync({ deckId: deck.id, name })
    } catch (err) {
      setError(errorMessage(err))
      setSubmitting(false)
      return
    }
    // You may have left the page while it saved.
    if (areaRef.current) close(() => onRenamed(renamed))
  }

  // Focus moves from the button to the field and back, so a held Enter would
  // open the form, save it, and open it again.
  function ignoreRepeatedEnter(event: KeyboardEvent) {
    if (event.key === 'Enter' && event.repeat) event.preventDefault()
  }

  return (
    <div ref={areaRef} className={styles.area} onKeyDown={ignoreRepeatedEnter}>
      {editing ? (
        <form className={styles.form} aria-label="Rename deck" onSubmit={handleSubmit} aria-busy={submitting}>
          <div className={fields.field}>
            <label htmlFor={nameId}>Deck name</label>
            <input
              id={nameId}
              required
              autoFocus
              autoComplete="off"
              readOnly={submitting}
              value={name}
              onChange={(e) => setName(e.target.value)}
            />
          </div>
          {error && (
            <p role="alert" className={fields.error}>
              {error}
            </p>
          )}
          {/* Not disabled while it saves, so they keep focus. */}
          <div className={styles.actions}>
            <Button type="submit" aria-disabled={submitting}>
              {submitting ? 'Saving…' : 'Save'}
            </Button>
            <Button
              aria-disabled={submitting}
              onClick={() => {
                if (!submitting) close(onAction)
              }}
            >
              Cancel
            </Button>
          </div>
        </form>
      ) : (
        <Button ref={buttonRef} onClick={open}>
          Rename deck
        </Button>
      )}
    </div>
  )
}
