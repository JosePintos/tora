import { useEffect, useId, useState, type FormEvent } from 'react'
import { errorMessage, graphql, isUnauthenticated } from '../api/graphql'
import type { Deck } from '../api/types'

const DECKS = `
  query Decks {
    decks { id name cardCount }
  }
`

const CREATE_DECK = `
  mutation CreateDeck($input: CreateDeckInput!) {
    createDeck(input: $input) { id name cardCount }
  }
`

type Load = { status: 'loading' } | { status: 'error'; message: string } | { status: 'ready'; decks: Deck[] }

type Props = {
  onOpenDeck: (deck: Deck) => void
  onStudy: () => void
  onUnauthenticated: () => void
}

export function DecksScreen({ onOpenDeck, onStudy, onUnauthenticated }: Props) {
  const [load, setLoad] = useState<Load>({ status: 'loading' })
  const [reloads, setReloads] = useState(0)

  useEffect(() => {
    let cancelled = false
    graphql<{ decks: Deck[] }>(DECKS).then(
      (data) => {
        if (!cancelled) setLoad({ status: 'ready', decks: data.decks })
      },
      (err) => {
        if (cancelled) return
        if (isUnauthenticated(err)) onUnauthenticated()
        else setLoad({ status: 'error', message: errorMessage(err) })
      },
    )
    // Ignore a response that arrives after the screen is gone.
    return () => {
      cancelled = true
    }
  }, [reloads, onUnauthenticated])

  function retry() {
    setLoad({ status: 'loading' })
    setReloads((n) => n + 1)
  }

  function addDeck(deck: Deck) {
    setLoad((current) => (current.status === 'ready' ? { ...current, decks: [...current.decks, deck] } : current))
  }

  return (
    <main>
      <p>
        {/* One queue across all decks: a per deck filter is post MVP. */}
        <button type="button" onClick={onStudy}>
          Study now
        </button>
      </p>
      <h2>Your decks</h2>

      {load.status === 'loading' && <p aria-busy="true">Loading decks…</p>}

      {load.status === 'error' && (
        <div role="alert">
          <p>Couldn't load your decks: {load.message}</p>
          <button type="button" onClick={retry}>
            Try again
          </button>
        </div>
      )}

      {load.status === 'ready' && load.decks.length === 0 && <p>You have no decks yet. Create your first one below.</p>}

      {load.status === 'ready' && load.decks.length > 0 && (
        <ul>
          {load.decks.map((deck) => (
            <li key={deck.id}>
              <button type="button" onClick={() => onOpenDeck(deck)}>
                {deck.name}
              </button>{' '}
              ({deck.cardCount} {deck.cardCount === 1 ? 'card' : 'cards'})
            </li>
          ))}
        </ul>
      )}

      {load.status === 'ready' && <NewDeckForm onCreated={addDeck} onUnauthenticated={onUnauthenticated} />}
    </main>
  )
}

function NewDeckForm({ onCreated, onUnauthenticated }: { onCreated: (deck: Deck) => void; onUnauthenticated: () => void }) {
  const [name, setName] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const nameId = useId()

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setSubmitting(true)
    setError(null)
    try {
      const data = await graphql<{ createDeck: Deck }>(CREATE_DECK, { input: { name } })
      onCreated(data.createDeck)
      setName('')
    } catch (err) {
      if (isUnauthenticated(err)) return onUnauthenticated()
      setError(errorMessage(err))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <form onSubmit={handleSubmit} aria-busy={submitting}>
      <h3>New deck</h3>
      <label htmlFor={nameId}>Name</label>{' '}
      <input id={nameId} required value={name} onChange={(e) => setName(e.target.value)} />{' '}
      <button type="submit" disabled={submitting}>
        {submitting ? 'Creating…' : 'Create deck'}
      </button>
      {error && <p role="alert">{error}</p>}
    </form>
  )
}
