import { useId, useRef, useState, type FormEvent } from 'react'
import { errorMessage, GraphQLError, hasCode } from '../api/graphql'
import { useSaveStory, type StorySubject } from '../api/stories'
import { Button } from '../components/Button'
import fields from '../components/Field.module.css'
import { focusIsFree } from '../focusIsFree'
import { SEND_KEYS, SEND_KEYS_TEXT, useSendKeys } from '../useSendKeys'
import styles from './StoryEditor.module.css'

const DELETED_ELSEWHERE =
  "This card was deleted, so your story can't be saved here. Copy any text you want to keep, then press Cancel."

type Props = {
  cardId: string
  subject: StorySubject
  // What the story is for, as in "Story for 紙 as かみ".
  name: string
  // The page holds the text, because it asks before you leave with a changed one.
  text: string
  onChange: (text: string) => void
  // Called when a save is sent, before its reply.
  onSending: () => void
  // Called with the story as it is stored now. `focusFree` tells whether you are
  // still here, so the page may move focus.
  onSaved: (story: string | null, focusFree: boolean) => void
  // `unsure` when an earlier save failed, and could still have been stored.
  onCancel: (unsure: boolean) => void
}

export function StoryEditor({ cardId, subject, name, text, onChange, onSending, onSaved, onCancel }: Props) {
  const saveStory = useSaveStory(cardId)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const formRef = useRef<HTMLFormElement>(null)
  const sendKeys = useSendKeys()
  const fieldId = useId()
  const hintId = useId()

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (saving) return
    onSending()
    setSaving(true)
    setError(null)
    let story: string | null
    try {
      story = await saveStory.mutateAsync({ subject, story: text })
    } catch (err) {
      setError(errorMessage(hasCode(err, 'NOT_FOUND') ? new GraphQLError(DELETED_ELSEWHERE, 'NOT_FOUND') : err))
      setSaving(false)
      return
    }
    // You left the page meanwhile.
    if (!formRef.current) return
    onSaved(story, focusIsFree(formRef.current))
  }

  return (
    <form
      ref={formRef}
      className={styles.form}
      aria-label={`Story for ${name}`}
      aria-busy={saving}
      onSubmit={save}
      {...sendKeys}
    >
      {/* Read only and not disabled while it saves: a disabled field or button
          can lose focus. */}
      <div className={fields.field}>
        <label htmlFor={fieldId}>Story for {name}</label>
        <textarea
          id={fieldId}
          aria-describedby={hintId}
          rows={3}
          autoFocus
          readOnly={saving}
          value={text}
          onChange={(e) => onChange(e.target.value)}
        />
        <p id={hintId} className={styles.hint}>
          At most 1,000 characters. Empty it to remove the story.
        </p>
      </div>
      {error && (
        <p role="alert" className={fields.error}>
          {error}
        </p>
      )}
      <div className={styles.actions}>
        <Button type="submit" keyHint={SEND_KEYS} keyHintText={SEND_KEYS_TEXT} aria-disabled={saving}>
          {saving ? 'Saving…' : 'Save'}
        </Button>
        <Button
          aria-disabled={saving}
          onClick={() => {
            if (!saving) onCancel(error !== null)
          }}
        >
          Cancel
        </Button>
      </div>
    </form>
  )
}
