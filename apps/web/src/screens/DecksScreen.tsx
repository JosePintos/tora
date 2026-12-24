import { useId, useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import { useCreateDeck, useDecks } from '../api/decks'
import { errorMessage } from '../api/graphql'
import { Page } from '../layout/Page'

export function DecksScreen() {
  const { data: decks, error, refetch } = useDecks()

  return (
    <Page title="Your decks">
      <p>
        {/* One queue across all decks: a per deck filter is post MVP. */}
        <Link to="/study">Study now</Link>
      </p>

      {!decks && !error && <p aria-busy="true">Loading decks…</p>}

      {error && (
        <div role="alert">
          <p>
            {decks ? "Couldn't refresh your decks" : "Couldn't load your decks"}: {errorMessage(error)}
          </p>
          <button type="button" onClick={() => void refetch()}>
            Try again
          </button>
        </div>
      )}

      {decks?.length === 0 && <p>You have no decks yet. Create your first one below.</p>}

      {decks && decks.length > 0 && (
        <ul>
          {decks.map((deck) => (
            <li key={deck.id}>
              <Link to={`/decks/${deck.id}`}>{deck.name}</Link> ({deck.cardCount}{' '}
              {deck.cardCount === 1 ? 'card' : 'cards'})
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
    <form onSubmit={handleSubmit} aria-busy={submitting}>
      <h2>New deck</h2>
      <label htmlFor={nameId}>Name</label>{' '}
      <input id={nameId} required value={name} onChange={(e) => setName(e.target.value)} />{' '}
      <button type="submit" disabled={submitting}>
        {submitting ? 'Creating…' : 'Create deck'}
      </button>
      {error && <p role="alert">{error}</p>}
    </form>
  )
}
