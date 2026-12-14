import { useEffect, useId, useState, type FormEvent } from 'react'
import { errorMessage, graphql, isUnauthenticated } from '../api/graphql'
import type { Card, Deck } from '../api/types'

const CARDS = `
  query Cards($deckId: ID!) {
    cards(deckId: $deckId) { id front back }
  }
`

const CREATE_CARD = `
  mutation CreateCard($input: CreateCardInput!) {
    createCard(input: $input) { id front back }
  }
`

type Load = { status: 'loading' } | { status: 'error'; message: string } | { status: 'ready'; cards: Card[] }

type Props = {
  deck: Pick<Deck, 'id' | 'name'>
  onBack: () => void
  onUnauthenticated: () => void
}

export function DeckScreen({ deck, onBack, onUnauthenticated }: Props) {
  const [load, setLoad] = useState<Load>({ status: 'loading' })
  const [reloads, setReloads] = useState(0)

  useEffect(() => {
    let cancelled = false
    graphql<{ cards: Card[] }>(CARDS, { deckId: deck.id }).then(
      (data) => {
        if (!cancelled) setLoad({ status: 'ready', cards: data.cards })
      },
      (err) => {
        if (cancelled) return
        if (isUnauthenticated(err)) onUnauthenticated()
        else setLoad({ status: 'error', message: errorMessage(err) })
      },
    )
    return () => {
      cancelled = true
    }
  }, [deck.id, reloads, onUnauthenticated])

  function retry() {
    setLoad({ status: 'loading' })
    setReloads((n) => n + 1)
  }

  function addCard(card: Card) {
    setLoad((current) => (current.status === 'ready' ? { ...current, cards: [...current.cards, card] } : current))
  }

  return (
    <main>
      <p>
        <button type="button" onClick={onBack}>
          ← All decks
        </button>
      </p>
      <h2>{deck.name}</h2>

      {load.status === 'loading' && <p aria-busy="true">Loading cards…</p>}

      {load.status === 'error' && (
        <div role="alert">
          <p>Couldn't load the cards: {load.message}</p>
          <button type="button" onClick={retry}>
            Try again
          </button>
        </div>
      )}

      {load.status === 'ready' && load.cards.length === 0 && <p>This deck has no cards yet. Add one below.</p>}

      {load.status === 'ready' && load.cards.length > 0 && (
        <table>
          <caption>
            {load.cards.length} {load.cards.length === 1 ? 'card' : 'cards'}
          </caption>
          <thead>
            <tr>
              <th scope="col">Front</th>
              <th scope="col">Back</th>
            </tr>
          </thead>
          <tbody>
            {load.cards.map((card) => (
              <tr key={card.id}>
                <td lang="ja">{card.front}</td>
                <td>{card.back}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}

      {load.status === 'ready' && (
        <NewCardForm deckId={deck.id} onCreated={addCard} onUnauthenticated={onUnauthenticated} />
      )}
    </main>
  )
}

type FormProps = {
  deckId: string
  onCreated: (card: Card) => void
  onUnauthenticated: () => void
}

function NewCardForm({ deckId, onCreated, onUnauthenticated }: FormProps) {
  const [front, setFront] = useState('')
  const [back, setBack] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const frontId = useId()
  const backId = useId()

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setSubmitting(true)
    setError(null)
    try {
      const data = await graphql<{ createCard: Card }>(CREATE_CARD, { input: { deckId, front, back } })
      onCreated(data.createCard)
      setFront('')
      setBack('')
    } catch (err) {
      if (isUnauthenticated(err)) return onUnauthenticated()
      setError(errorMessage(err))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <form onSubmit={handleSubmit} aria-busy={submitting}>
      <h3>New card</h3>
      <p>
        <label htmlFor={frontId}>Front</label>
        <br />
        <textarea id={frontId} lang="ja" required rows={2} value={front} onChange={(e) => setFront(e.target.value)} />
      </p>
      <p>
        <label htmlFor={backId}>Back</label>
        <br />
        <textarea id={backId} required rows={2} value={back} onChange={(e) => setBack(e.target.value)} />
      </p>
      {error && <p role="alert">{error}</p>}
      <button type="submit" disabled={submitting}>
        {submitting ? 'Adding…' : 'Add card'}
      </button>
    </form>
  )
}
