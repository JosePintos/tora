import { useEffect, useId, useRef } from 'react'
import { Button } from '../components/Button'
import { ignoreHeldEnter } from '../ignoreHeldEnter'
import styles from './LeaveDialog.module.css'

type Props = {
  // The change of page that waits for an answer. A new one is a new question.
  question: object
  // Whether the text is still at risk. A save can end while the dialog is open.
  unsaved: boolean
  onStay: () => void
  onLeave: () => void
}

// LeaveDialog opens as soon as it is on the page. The browser's own modal dialog
// keeps focus inside, makes the page behind it inert and handles Escape.
export function LeaveDialog({ question, unsaved, onStay, onLeave }: Props) {
  const dialogRef = useRef<HTMLDialogElement>(null)
  const answered = useRef(false)
  const titleId = useId()
  const textId = useId()

  // Again for each question: one can arrive before the answer to the last one has
  // taken this dialog off the page.
  useEffect(() => {
    answered.current = false
    // In development this runs twice, and opening an open dialog can fail.
    if (!dialogRef.current?.open) dialogRef.current?.showModal()
  }, [question])

  // Answers at once. The close event comes a little later, when there can already
  // be a new question, and that one isn't answered yet.
  function answer(onAnswer: () => void) {
    answered.current = true
    // Before it leaves the page, so the browser ends the modal state first.
    dialogRef.current?.close()
    onAnswer()
  }

  return (
    <dialog
      ref={dialogRef}
      className={styles.dialog}
      aria-labelledby={titleId}
      aria-describedby={textId}
      // Escape.
      onCancel={(event) => {
        event.preventDefault()
        answer(onStay)
      }}
      // Only for a browser that closes it without asking first.
      onClose={(event) => {
        if (!answered.current && !event.currentTarget.open) onStay()
      }}
      onKeyDown={ignoreHeldEnter}
    >
      <h2 id={titleId} className={styles.title}>
        Leave without saving?
      </h2>
      <p id={textId}>{unsaved ? 'Your changes to a story will be lost.' : 'Your changes are saved now.'}</p>
      {/* Stay is first, so the browser gives it focus. */}
      <div className={styles.actions}>
        <Button onClick={() => answer(onStay)}>Stay</Button>
        <Button variant="primary" onClick={() => answer(onLeave)}>
          Leave
        </Button>
      </div>
    </dialog>
  )
}
