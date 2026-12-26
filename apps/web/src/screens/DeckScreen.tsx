import { useRef, useState } from 'react'
import { Link, useParams } from 'react-router'
import { isUnknownDeck, useCards, useCreateCard, type Card, type CardInput, type NewCard } from '../api/cards'
import { useDecks } from '../api/decks'
import { GraphQLError, errorMessage, hasCode } from '../api/graphql'
import { Button } from '../components/Button'
import fields from '../components/Field.module.css'
import { Page } from '../layout/Page'
import { newId } from '../newId'
import { useLatest } from '../useLatest'
import { CardForm } from './CardForm'
import { CardList } from './CardList'
import { cardKeys, matches } from './cardSearch'
import { DeckNotice, type Notice } from './DeckNotice'
import styles from './DeckScreen.module.css'
import { NOT_FOUND_TITLE, NotFoundMessage } from './NotFoundScreen'
import { RenameDeck } from './RenameDeck'
import { useSearchText } from './useSearchText'

export function DeckScreen() {
  const { deckId = '' } = useParams()
  // The key starts over when you go straight from one deck to another.
  return <Deck key={deckId} deckId={deckId} />
}

function Deck({ deckId }: { deckId: string }) {
  const cards = useCards(deckId)
  // No query returns one deck, so it comes from the list.
  const decks = useDecks()
  const deck = decks.data?.find((deck) => deck.id === deckId)
  const name = deck?.name
  const headingRef = useRef<HTMLHeadingElement>(null)
  const search = useSearchText()
  const latestWords = useLatest(search.words)
  const [notice, setNotice] = useState<Notice | null>(null)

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

  function added(card: Card) {
    // With the search as it is now, not when you pressed Add card.
    const found = matches(cardKeys(card), latestWords.current)
    setNotice({ action: 'Added', front: card.front, reason: found ? undefined : 'no-match' })
  }

  return (
    <Page title={name ?? 'Deck'} headingRef={headingRef}>
      <Link className={styles.back} to="/decks">
        ← All decks
      </Link>

      {deck && (
        <RenameDeck
          deck={deck}
          onAction={() => setNotice(null)}
          onRenamed={({ name }) => setNotice({ action: 'Renamed', name })}
        />
      )}

      <DeckNotice notice={notice} />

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
          <NewCardForm deckId={deckId} onSending={() => setNotice(null)} onAdded={added} />
          <CardList
            deckId={deckId}
            cards={cards.data}
            search={search}
            onNotice={setNotice}
            focusTitle={() => headingRef.current?.focus()}
          />
        </>
      )}
    </Page>
  )
}

function LoadError({ title, error, onRetry }: { title: string; error: Error; onRetry: () => void }) {
  return (
    <div role="alert" className={styles.loadError}>
      <p className={fields.error}>
        {title}: {errorMessage(error)}
      </p>
      <Button onClick={onRetry}>Try again</Button>
    </div>
  )
}

const EMPTY_CARD = { front: '', back: '', reading: null }
const SAFE_TO_REPEAT = "If this card was already saved, adding it again won't make a second one."

type NewCardFormProps = {
  deckId: string
  // Called when a card is sent, before its reply.
  onSending: () => void
  onAdded: (card: Card) => void
}

function NewCardForm({ deckId, onSending, onAdded }: NewCardFormProps) {
  const createCard = useCreateCard(deckId)
  // Every card sent without a success. A failed one may still have been saved,
  // with only its reply lost, so the same text goes with the same ID again. All
  // of them and not only the last, because you can go back to an earlier text.
  const unconfirmed = useRef<NewCard[]>([])

  async function create({ front, back, ...rest }: CardInput) {
    onSending()
    // An emptied box is the same new card as one you never touched. Told apart,
    // they would get two IDs, and could become two cards.
    const reading = rest.reading || undefined
    let attempt = unconfirmed.current.find(
      (card) => card.front === front && card.back === back && card.reading === reading,
    )
    if (!attempt) {
      attempt = { front, back, reading, requestId: newId() }
      unconfirmed.current.push(attempt)
    }
    let card: Card
    try {
      card = await createCard.mutateAsync(attempt)
    } catch (err) {
      if (!hasCode(err, 'NETWORK_ERROR')) throw err
      throw new GraphQLError(`${errorMessage(err)} ${SAFE_TO_REPEAT}`, 'NETWORK_ERROR')
    }
    unconfirmed.current = unconfirmed.current.filter((other) => other !== attempt)
    onAdded(card)
  }

  return (
    <CardForm
      title="New card"
      initial={EMPTY_CARD}
      submitLabel="Add card"
      submittingLabel="Adding…"
      primary
      onSubmit={create}
    />
  )
}
