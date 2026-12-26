import { useEffect, useId, useRef, useState } from 'react'
import type { Card } from '../api/cards'
import { errorMessage } from '../api/graphql'
import { Button } from '../components/Button'
import { CardText } from '../components/CardText'
import fields from '../components/Field.module.css'
import { ignoreHeldEnter } from '../ignoreHeldEnter'
import styles from './DeleteCardDialog.module.css'

type Props = {
  card: Card
  onDelete: () => Promise<void>
  // Called once the card is deleted and the dialog is closed.
  onDeleted: () => void
  // Called when it closes without deleting. The browser has already returned
  // focus to the button that opened it, if that is still there.
  onClosed: (dialog: HTMLDialogElement) => void
}

// DeleteCardDialog opens as soon as it is on the page. The browser's own modal
// dialog keeps focus inside, makes the page behind it inert and handles Escape.
export function DeleteCardDialog({ card, onDelete, onDeleted, onClosed }: Props) {
  const [deleting, setDeleting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const dialogRef = useRef<HTMLDialogElement>(null)
  const titleId = useId()
  const warningId = useId()

  useEffect(() => {
    // In development this runs twice, and opening an open dialog can fail.
    if (!dialogRef.current?.open) dialogRef.current?.showModal()
  }, [])

  async function confirm() {
    if (deleting) return
    setDeleting(true)
    setError(null)
    try {
      await onDelete()
    } catch (err) {
      setError(errorMessage(err))
      setDeleting(false)
      return
    }
    // Before it leaves the page, or the browser doesn't end the modal state in
    // order: focus first goes back to the page, then the list moves it on.
    dialogRef.current?.close()
    onDeleted()
  }

  return (
    <dialog
      ref={dialogRef}
      className={styles.dialog}
      aria-labelledby={titleId}
      aria-describedby={warningId}
      // Stays open until the reply. Browsers without closedby still ask with a
      // cancel event.
      closedby={deleting ? 'none' : 'closerequest'}
      onCancel={(event) => {
        if (deleting) event.preventDefault()
      }}
      onClose={(event) => onClosed(event.currentTarget)}
      onKeyDown={ignoreHeldEnter}
    >
      <h2 id={titleId} className={styles.title}>
        Delete this card?
      </h2>
      <div className={styles.card}>
        <div className={styles.front}>
          <CardText side="front" text={card.front} />
        </div>
        {card.reading && (
          <div className={styles.reading}>
            <CardText side="reading" text={card.reading} />
          </div>
        )}
        <div className={styles.back}>
          <CardText side="back" text={card.back} />
        </div>
      </div>
      <p id={warningId} className={styles.warning}>
        This also deletes its review history and can't be undone.
      </p>
      {error && (
        <p role="alert" className={fields.error}>
          Couldn't delete the card: {error}
        </p>
      )}
      {/* Cancel is first, so the browser gives it focus. */}
      <div className={styles.actions}>
        <Button
          aria-disabled={deleting}
          onClick={() => {
            if (!deleting) dialogRef.current?.close()
          }}
        >
          Cancel
        </Button>
        <Button variant="primary" aria-disabled={deleting} onClick={() => void confirm()}>
          {deleting ? 'Deleting…' : 'Delete'}
        </Button>
      </div>
    </dialog>
  )
}
