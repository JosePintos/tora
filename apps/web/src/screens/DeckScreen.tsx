import { useEffect, useId, useRef, useState, type FormEvent } from 'react'
import { Link, useParams } from 'react-router'
import {
  isUnknownDeck,
  useCards,
  useCreateCard,
  useDeleteCard,
  useDropCard,
  useUpdateCard,
  type Card,
  type Sides,
} from '../api/cards'
import { useDecks } from '../api/decks'
import { GraphQLError, errorMessage, hasCode } from '../api/graphql'
import { Page } from '../layout/Page'
import { NOT_FOUND_TITLE, NotFoundMessage } from './NotFoundScreen'

const DELETED_ELSEWHERE =
  "This card was deleted, so your changes can't be saved. Copy any text you want to keep, then press Cancel to remove the card from the list."

export function DeckScreen() {
  const { deckId = '' } = useParams()
  // The key starts over when you go straight from one deck to another.
  return <Deck key={deckId} deckId={deckId} />
}

function Deck({ deckId }: { deckId: string }) {
  const cards = useCards(deckId)
  // No query returns one deck, so its name comes from the list.
  const decks = useDecks()
  const name = decks.data?.find((deck) => deck.id === deckId)?.name
  const headingRef = useRef<HTMLHeadingElement>(null)

  // Even when cards from earlier are still in the cache. The same Page, so its
  // h1 stays in place and keeps focus.
  if (isUnknownDeck(cards.error)) {
    return (
      <Page title={NOT_FOUND_TITLE} headingRef={headingRef}>
        <NotFoundMessage />
      </Page>
    )
  }

  function retryCards() {
    void cards.refetch()
    if (decks.isError) void decks.refetch()
  }

  return (
    <Page title={name ?? 'Deck'} headingRef={headingRef}>
      <p>
        <Link to="/decks">← All decks</Link>
      </p>

      {/* When the cards failed too, their message is enough: its button loads both. */}
      {decks.error && name === undefined && !cards.error && (
        <LoadError
          title="Couldn't load the deck's name"
          error={decks.error}
          onRetry={() => void decks.refetch()}
        />
      )}

      {!cards.data && !cards.error && <p aria-busy="true">Loading cards…</p>}

      {cards.error && (
        <LoadError
          title={cards.data ? "Couldn't refresh the cards" : "Couldn't load the cards"}
          error={cards.error}
          onRetry={retryCards}
        />
      )}

      {cards.data && (
        <>
          {/* A row that goes away takes its focused button with it, which would
              drop focus to the page. */}
          <CardTable deckId={deckId} cards={cards.data} onRowGone={() => headingRef.current?.focus()} />
          <NewCardForm deckId={deckId} />
        </>
      )}
    </Page>
  )
}

function LoadError({ title, error, onRetry }: { title: string; error: Error; onRetry: () => void }) {
  return (
    <div role="alert">
      <p>
        {title}: {errorMessage(error)}
      </p>
      <button type="button" onClick={onRetry}>
        Try again
      </button>
    </div>
  )
}

// A card whose edit form is open, and the IDs of the rows above it. Not its row
// number, which goes wrong when a row above it disappears.
type OpenEdit = { card: Card; above: string[] }

const idsAbove = (rows: Card[], position: number) => rows.slice(0, position).map((row) => row.id)

// withOpenEdits is the API's list plus the cards you are editing that it no
// longer has, each below the closest row that was above it. Without them, a refresh that finds a card
// deleted would remove its form and the text you typed.
function withOpenEdits(cards: Card[], openEdits: OpenEdit[]): Card[] {
  const rows = [...cards]
  const missing = openEdits.filter(({ card }) => !cards.some((c) => c.id === card.id))
  // From the top down, so a form can follow another one.
  for (const { card, above } of missing.sort((a, b) => a.above.length - b.above.length)) {
    // -1, so the first row, when nothing above it is left.
    const previous = rows.findLastIndex((row) => above.includes(row.id))
    rows.splice(previous + 1, 0, card)
  }
  return rows
}

type TableProps = {
  deckId: string
  cards: Card[]
  onRowGone: () => void
}

function CardTable({ deckId, cards, onRowGone }: TableProps) {
  const [openEdits, setOpenEdits] = useState<OpenEdit[]>([])
  const [lastCards, setLastCards] = useState(cards)
  const rows = withOpenEdits(cards, openEdits)

  // The list changed around the open forms, so note where they are now.
  if (cards !== lastCards) {
    setLastCards(cards)
    setOpenEdits(
      openEdits.map(({ card }) => {
        const position = rows.findIndex((row) => row.id === card.id)
        return { card: rows[position], above: idsAbove(rows, position) }
      }),
    )
  }

  function setEditing(card: Card, editing: boolean) {
    const above = idsAbove(
      rows,
      rows.findIndex((row) => row.id === card.id),
    )
    setOpenEdits((edits) => {
      const others = edits.filter((edit) => edit.card.id !== card.id)
      return editing ? [...others, { card, above }] : others
    })
  }

  if (rows.length === 0) return <p>This deck has no cards yet. Add one below.</p>

  return (
    <table>
      <caption>
        {cards.length} {cards.length === 1 ? 'card' : 'cards'}
      </caption>
      <thead>
        <tr>
          <th scope="col">Front</th>
          <th scope="col">Back</th>
          <th scope="col">Actions</th>
        </tr>
      </thead>
      <tbody>
        {rows.map((card) => (
          <CardRow
            key={card.id}
            deckId={deckId}
            card={card}
            listed={cards.some((c) => c.id === card.id)}
            onEditing={(editing) => setEditing(card, editing)}
            onGone={onRowGone}
          />
        ))}
      </tbody>
    </table>
  )
}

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
  deckId: string
  card: Card
  // False when the API no longer returns this card, and only its open form keeps it here.
  listed: boolean
  onEditing: (editing: boolean) => void
  // Called when the row is gone and focus should move. Not called when you are
  // already busy somewhere else on the page.
  onGone: () => void
}

function CardRow({ deckId, card, listed, onEditing, onGone }: RowProps) {
  const updateCard = useUpdateCard(deckId)
  const deleteCard = useDeleteCard(deckId)
  const dropCard = useDropCard(deckId)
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
    onEditing(true)
  }

  async function save(sides: Sides) {
    try {
      await updateCard.mutateAsync({ cardId: card.id, ...sides })
      stopEditing()
    } catch (err) {
      if (!hasCode(err, 'NOT_FOUND')) throw err
      // Keep the form open, so the text you typed isn't lost with the card.
      setGone(true)
      throw new GraphQLError(DELETED_ELSEWHERE, 'NOT_FOUND')
    }
  }

  function stopEditing() {
    setEditing(false)
    onEditing(false)
  }

  function cancelEditing() {
    stopEditing()
    // The row was only here to keep your text.
    if (gone || !listed) {
      dropCard(card.id)
      onGone()
    }
  }

  async function handleDelete() {
    if (!window.confirm(`Delete ${describe(card)}? This also deletes its review history and can't be undone.`)) return
    setDeleting(true)
    setError(null)
    try {
      await deleteCard.mutateAsync(card.id)
      if (focusIsFree(rowRef.current)) onGone()
    } catch (err) {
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

function NewCardForm({ deckId }: { deckId: string }) {
  const createCard = useCreateCard(deckId)

  async function create(sides: Sides) {
    await createCard.mutateAsync(sides)
  }

  return (
    <CardForm
      title="New card"
      initial={EMPTY_SIDES}
      submitLabel="Add card"
      submittingLabel="Adding…"
      onSubmit={create}
    />
  )
}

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
}

function CardForm({
  title,
  initial,
  submitLabel,
  submittingLabel,
  autoFocus,
  onSubmit,
  onCancel,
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
      setError(errorMessage(err))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <form onSubmit={handleSubmit} aria-busy={submitting}>
      <h2>{title}</h2>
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
