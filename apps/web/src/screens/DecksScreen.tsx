import { useId, useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import { useCreateDeck, useDecks } from '../api/decks'
import { errorMessage } from '../api/graphql'
import { Button } from '../components/Button'
import fields from '../components/Field.module.css'
import { Page } from '../layout/Page'
import styles from './DecksScreen.module.css'

export function DecksScreen() {
  const { data: decks, error, refetch } = useDecks()

  return (
    <Page title="Your decks">
      {!decks && !error && <p aria-busy="true">Loading decks…</p>}

      {error && (
        <div role="alert" className={styles.loadError}>
          <p className={fields.error}>
            {decks ? "Couldn't refresh your decks" : "Couldn't load your decks"}: {errorMessage(error)}
          </p>
          <Button onClick={() => void refetch()}>Try again</Button>
        </div>
      )}

      {decks?.length === 0 && <p>You have no decks yet. Create your first one below.</p>}

      {decks && decks.length > 0 && (
        // Safari drops the role of a list without markers.
        <ul role="list" className={styles.list}>
          {decks.map((deck) => (
            <li key={deck.id} className={styles.deck}>
              <Link to={`/decks/${deck.id}`}>{deck.name}</Link>{' '}
              <span>
                ({deck.cardCount} {deck.cardCount === 1 ? 'card' : 'cards'})
              </span>
            </li>
          ))}
        </ul>
      )}

      {decks && <NewDeckForm />}
    </Page>
  )
}

function NewDeckForm() {
  const createDeck = useCreateDeck()
  const [name, setName] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const nameId = useId()

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (submitting) return
    setSubmitting(true)
    setError(null)
    try {
      await createDeck.mutateAsync(name)
      setName('')
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <form className={styles.form} onSubmit={handleSubmit} aria-busy={submitting}>
      <h2 className={styles.title}>New deck</h2>
      <div className={fields.field}>
        <label htmlFor={nameId}>Name</label>
        <input id={nameId} required readOnly={submitting} value={name} onChange={(e) => setName(e.target.value)} />
      </div>
      {error && (
        <p role="alert" className={fields.error}>
          {error}
        </p>
      )}
      {/* Not disabled while it sends, so it keeps focus. */}
      <Button type="submit" variant="primary" aria-disabled={submitting}>
        {submitting ? 'Creating…' : 'Create deck'}
      </Button>
    </form>
  )
}
