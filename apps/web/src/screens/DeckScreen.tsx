import { useEffect, useId, useRef, useState, type FormEvent } from 'react'
import { GraphQLError, errorMessage, graphql, isUnauthenticated } from '../api/graphql'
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

const UPDATE_CARD = `
  mutation UpdateCard($input: UpdateCardInput!) {
    updateCard(input: $input) { id front back }
  }
`

const DELETE_CARD = `
  mutation DeleteCard($cardId: ID!) {
    deleteCard(cardId: $cardId)
  }
`

const DELETED_ELSEWHERE =
  "This card was deleted, so your changes can't be saved. Copy any text you want to keep, then press Cancel to remove the card from the list."

type Load = { status: 'loading' } | { status: 'error'; message: string } | { status: 'ready'; cards: Card[] }

type Props = {
  deck: Pick<Deck, 'id' | 'name'>
  onBack: () => void
  // Called when a card was added or is gone, which changes the counts in the header.
  onCountsChanged: () => void
  onUnauthenticated: () => void
}

export function DeckScreen({ deck, onBack, onCountsChanged, onUnauthenticated }: Props) {
  const [load, setLoad] = useState<Load>({ status: 'loading' })
  const [reloads, setReloads] = useState(0)
  const headingRef = useRef<HTMLHeadingElement>(null)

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
    onCountsChanged()
  }

  function replaceCard(card: Card) {
    setLoad((current) =>
      current.status === 'ready'
        ? { ...current, cards: current.cards.map((c) => (c.id === card.id ? card : c)) }
        : current,
    )
  }

  function removeCard(id: string, moveFocus: boolean) {
    setLoad((current) =>
      current.status === 'ready' ? { ...current, cards: current.cards.filter((c) => c.id !== id) } : current,
    )
    onCountsChanged()
    // The button you pressed is gone with its row, which would drop focus to the page.
    if (moveFocus) headingRef.current?.focus()
  }

  return (
    <main>
      <p>
        <button type="button" onClick={onBack}>
          ← All decks
        </button>
      </p>
      <h2 ref={headingRef} tabIndex={-1}>
        {deck.name}
      </h2>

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
              <th scope="col">Actions</th>
            </tr>
          </thead>
          <tbody>
            {load.cards.map((card) => (
              <CardRow
                key={card.id}
                card={card}
                onUpdated={replaceCard}
                onDeleted={removeCard}
                onUnauthenticated={onUnauthenticated}
              />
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

const isNotFound = (err: unknown): boolean => err instanceof GraphQLError && err.code === 'NOT_FOUND'

// focusIsFree tells whether moving focus is safe after a request: it is still
// inside `within`, or nowhere. If you moved on to another field while waiting,
// taking focus away would lose what you type next.
function focusIsFree(within: Element | null): boolean {
  const active = document.activeElement
  return !active || active === document.body || (within?.contains(active) ?? false)
}

// describe names a card in button labels and the delete question. It has both
// sides, because two cards can share a front, and cuts long ones.
function describe({ front, back }: Card): string {
  const cut = (text: string) => {
    const characters = [...text]
    return characters.length > 30 ? `${characters.slice(0, 30).join('')}…` : text
  }
  return `${cut(front)} (${cut(back)})`
}

type RowProps = {
  card: Card
  onUpdated: (card: Card) => void
  // moveFocus is false when you are already busy somewhere else on the page.
  onDeleted: (id: string, moveFocus: boolean) => void
  onUnauthenticated: () => void
}

function CardRow({ card, onUpdated, onDeleted, onUnauthenticated }: RowProps) {
  const [editing, setEditing] = useState(false)
  const [deleting, setDeleting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  // Saving found out that the card no longer exists.
  const [gone, setGone] = useState(false)
  const rowRef = useRef<HTMLTableRowElement>(null)
  const editRef = useRef<HTMLButtonElement>(null)
  const wasEditing = useRef(false)

  // Closing the form brings the Edit button back: return focus to it, unless you
  // moved on while the card was being saved.
  useEffect(() => {
    if (wasEditing.current && !editing && focusIsFree(null)) editRef.current?.focus()
    wasEditing.current = editing
  }, [editing])

  function startEditing() {
    setError(null)
    setEditing(true)
  }

  async function save(sides: Sides) {
    try {
      const data = await graphql<{ updateCard: Card }>(UPDATE_CARD, { input: { cardId: card.id, ...sides } })
      onUpdated(data.updateCard)
      setEditing(false)
    } catch (err) {
      if (!isNotFound(err)) throw err
      // Keep the form open, so the text you typed isn't lost with the card.
      setGone(true)
      throw new GraphQLError(DELETED_ELSEWHERE, 'NOT_FOUND')
    }
  }

  function cancelEditing() {
    if (gone) onDeleted(card.id, true)
    else setEditing(false)
  }

  function removed() {
    onDeleted(card.id, focusIsFree(rowRef.current))
  }

  async function handleDelete() {
    if (!window.confirm(`Delete ${describe(card)}? This also deletes its review history and can't be undone.`)) return
    setDeleting(true)
    setError(null)
    try {
      await graphql(DELETE_CARD, { cardId: card.id })
      removed()
    } catch (err) {
      if (isUnauthenticated(err)) return onUnauthenticated()
      // Already deleted, for example in another tab: what you asked for is done.
      if (isNotFound(err)) return removed()
      setError(errorMessage(err))
      setDeleting(false)
    }
  }

  if (editing) {
    return (
      <tr>
        <td colSpan={3}>
          <CardForm
            title="Edit card"
            initial={card}
            submitLabel="Save"
            submittingLabel="Saving…"
            autoFocus
            onSubmit={save}
            onCancel={cancelEditing}
            onUnauthenticated={onUnauthenticated}
          />
        </td>
      </tr>
    )
  }

  return (
    <tr ref={rowRef} aria-busy={deleting}>
      <td lang="ja">{card.front}</td>
      <td>{card.back}</td>
      <td>
        <button
          type="button"
          ref={editRef}
          aria-label={`Edit ${describe(card)}`}
          disabled={deleting}
          onClick={startEditing}
        >
          Edit
        </button>{' '}
        <button type="button" aria-label={`Delete ${describe(card)}`} disabled={deleting} onClick={handleDelete}>
          {deleting ? 'Deleting…' : 'Delete'}
        </button>
        {error && <p role="alert">Couldn't delete the card: {error}</p>}
      </td>
    </tr>
  )
}

type NewCardProps = {
  deckId: string
  onCreated: (card: Card) => void
  onUnauthenticated: () => void
}

function NewCardForm({ deckId, onCreated, onUnauthenticated }: NewCardProps) {
  async function create(sides: Sides) {
    const data = await graphql<{ createCard: Card }>(CREATE_CARD, { input: { deckId, ...sides } })
    onCreated(data.createCard)
  }

  return (
    <CardForm
      title="New card"
      initial={EMPTY_SIDES}
      submitLabel="Add card"
      submittingLabel="Adding…"
      onSubmit={create}
      onUnauthenticated={onUnauthenticated}
    />
  )
}

type Sides = Pick<Card, 'front' | 'back'>

const EMPTY_SIDES: Sides = { front: '', back: '' }

type FormProps = {
  title: string
  initial: Sides
  submitLabel: string
  submittingLabel: string
  autoFocus?: boolean
  // Sends the card to the API. If it rejects, the form shows the error and
  // keeps what you typed; if it resolves, the form goes back to `initial`.
  onSubmit: (sides: Sides) => Promise<void>
  onCancel?: () => void
  onUnauthenticated: () => void
}

function CardForm({
  title,
  initial,
  submitLabel,
  submittingLabel,
  autoFocus,
  onSubmit,
  onCancel,
  onUnauthenticated,
}: FormProps) {
  const [front, setFront] = useState(initial.front)
  const [back, setBack] = useState(initial.back)
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const frontId = useId()
  const backId = useId()

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setSubmitting(true)
    setError(null)
    try {
      await onSubmit({ front, back })
      setFront(initial.front)
      setBack(initial.back)
    } catch (err) {
      if (isUnauthenticated(err)) return onUnauthenticated()
      setError(errorMessage(err))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <form onSubmit={handleSubmit} aria-busy={submitting}>
      <h3>{title}</h3>
      <p>
        <label htmlFor={frontId}>Front</label>
        <br />
        <textarea
          id={frontId}
          lang="ja"
          required
          rows={2}
          autoFocus={autoFocus}
          value={front}
          onChange={(e) => setFront(e.target.value)}
        />
      </p>
      <p>
        <label htmlFor={backId}>Back</label>
        <br />
        <textarea id={backId} required rows={2} value={back} onChange={(e) => setBack(e.target.value)} />
      </p>
      {error && <p role="alert">{error}</p>}
      <button type="submit" disabled={submitting}>
        {submitting ? submittingLabel : submitLabel}
      </button>
      {onCancel && (
        <>
          {' '}
          <button type="button" disabled={submitting} onClick={onCancel}>
            Cancel
          </button>
        </>
      )}
    </form>
  )
}
