import { useRef, useState } from 'react'
import { Link, useParams } from 'react-router'
import { isUnknownDeck, useCards, useCreateCard, type Card } from '../api/cards'
import { useDecks } from '../api/decks'
import { errorMessage } from '../api/graphql'
import { Button } from '../components/Button'
import fields from '../components/Field.module.css'
import { Page } from '../layout/Page'
import { useLatest } from '../useLatest'
import { CardList } from './CardList'
import { cardKeys, matches } from './cardSearch'
import { DeckNotice, type Notice } from './DeckNotice'
import styles from './DeckScreen.module.css'
import { NewCardForm, type NewCardFormHandle } from './NewCardForm'
import { NOT_FOUND_TITLE, NotFoundMessage } from './NotFoundScreen'
import { RenameDeck } from './RenameDeck'
import { useSearchText } from './useSearchText'
import { WordSearch, type WordSearchHandle } from './WordSearch'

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
  const createCard = useCreateCard(deckId)
  const headingRef = useRef<HTMLHeadingElement>(null)
  const newCardRef = useRef<NewCardFormHandle>(null)
  const wordSearchRef = useRef<WordSearchHandle>(null)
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

  function added(card: Card, from: { search: boolean; withKanji: boolean }) {
    if (from.search) wordSearchRef.current?.clear()
    // With the search as it is now, not when you pressed Add card.
    const found = matches(cardKeys(card), latestWords.current)
    setNotice({ action: 'Added', front: card.front, withKanji: from.withKanji, reason: found ? undefined : 'no-match' })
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
          <WordSearch
            ref={wordSearchRef}
            decks={decks.data}
            busy={createCard.isPending}
            onSearch={() => setNotice(null)}
            onUse={(texts, link) => {
              setNotice(null)
              newCardRef.current?.use(texts, link)
            }}
            onAddByHand={(front) => {
              setNotice(null)
              newCardRef.current?.addByHand(front)
            }}
          />
          <NewCardForm
            ref={newCardRef}
            createCard={createCard}
            onSending={() => setNotice(null)}
            onAdded={added}
            focusSearch={() => wordSearchRef.current?.focus()}
          />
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
