import { useMutation, useQuery, useQueryClient, type QueryClient } from '@tanstack/react-query'
import { decksKey } from './decks'
import { dictionaryKey } from './dictionary'
import { gql } from './generated'
import type { CardKanjiInput, CardsQuery } from './generated/graphql'
import { giveUp, graphql, hasCode } from './graphql'
import { forgetKanjiPages } from './kanji'
import { refresh } from './queryClient'
import { forgetCardStories } from './stories'
import { studyStatsKey } from './study'

const CARDS = gql(`
  query Cards($deckId: ID!) {
    cards(deckId: $deckId) { id front back reading sentence inWord }
  }
`)

const CREATE_CARD = gql(`
  mutation CreateCard($input: CreateCardInput!) {
    createCard(input: $input) { id front back reading sentence inWord }
  }
`)

const UPDATE_CARD = gql(`
  mutation UpdateCard($input: UpdateCardInput!) {
    updateCard(input: $input) { id front back reading sentence inWord }
  }
`)

const DELETE_CARD = gql(`
  mutation DeleteCard($cardId: ID!) {
    deleteCard(cardId: $cardId)
  }
`)

export type Card = CardsQuery['cards'][number]
export type Sides = Pick<Card, 'front' | 'back'>
// What a form sends. Without `reading` or `sentence`, a new card has none and an
// existing card keeps the one it has. An empty text removes it.
export type CardInput = Sides & { reading?: string; sentence?: string }
// Two requests with the same requestId create one card. dictionaryEntryId is the
// word it was made from, if it came from the dictionary, and kanji says what to do
// with the kanji of that word.
export type NewCard = CardInput & { requestId: string; dictionaryEntryId?: string; kanji?: CardKanjiInput[] }

const cardsKey = (deckId: string) => ['cards', deckId] as const

// isUnknownDeck covers a deck that doesn't exist, one that isn't yours (the API
// answers both the same) and an ID that isn't well formed.
export const isUnknownDeck = (err: unknown): boolean => hasCode(err, 'NOT_FOUND') || hasCode(err, 'BAD_USER_INPUT')

export function useCards(deckId: string) {
  return useQuery({
    queryKey: cardsKey(deckId),
    queryFn: async () => (await graphql(CARDS, { deckId })).cards,
    // Asking again for an unknown deck would swap "Page not found" for the
    // loading message each time you come back to the tab.
    refetchOnWindowFocus: (query) => !isUnknownDeck(query.state.error),
  })
}

export function useCreateCard(deckId: string) {
  return useMutation({
    mutationFn: async (card: NewCard) =>
      (await graphql(CREATE_CARD, { input: { deckId, ...card } }, giveUp())).createCard,
    onSuccess: (card, _input, _result, { client }) => {
      // A repeated request returns the card it made before, which keeps its place.
      writeCards(client, deckId, (cards) =>
        cards.some((c) => c.id === card.id) ? cards.map((c) => (c.id === card.id ? card : c)) : [...cards, card],
      )
      refreshAfterCardCountChange(client, deckId)
    },
    onError: forgetKanjiPagesIfUnsure,
  })
}

export function useUpdateCard(deckId: string) {
  return useMutation({
    mutationFn: async (input: { cardId: string } & CardInput) =>
      (await graphql(UPDATE_CARD, { input }, giveUp())).updateCard,
    onSuccess: (card, _input, _result, { client }) => {
      writeCards(client, deckId, (cards) => cards.map((c) => (c.id === card.id ? card : c)))
      void refresh(client, cardsKey(deckId))
      // Another front or reading has other kanji and readings.
      forgetCardStories(client, card.id)
      forgetKanjiPages(client)
      refreshWordSearch(client)
    },
    onError: forgetKanjiPagesIfUnsure,
  })
}

export function useDeleteCard(deckId: string) {
  return useMutation({
    mutationFn: async (cardId: string) => {
      try {
        await graphql(DELETE_CARD, { cardId }, giveUp())
      } catch (err) {
        // Already deleted, for example in another tab: what you asked for is done.
        if (!hasCode(err, 'NOT_FOUND')) throw err
      }
    },
    onSuccess: (_data, cardId, _result, { client }) => dropCard(client, deckId, cardId),
    onError: forgetKanjiPagesIfUnsure,
  })
}

// useDropCard takes a card that turned out to be deleted off the list.
export function useDropCard(deckId: string) {
  const client = useQueryClient()
  return (cardId: string) => dropCard(client, deckId, cardId)
}

function dropCard(client: QueryClient, deckId: string, cardId: string) {
  writeCards(client, deckId, (cards) => cards.filter((c) => c.id !== cardId))
  forgetCardStories(client, cardId)
  refreshAfterCardCountChange(client, deckId)
}

// A card added or gone also changes the deck's card count and the study counts.
// Not awaited by the callers: a form would stay busy until the refresh ends.
function refreshAfterCardCountChange(client: QueryClient, deckId: string) {
  void refresh(client, cardsKey(deckId), decksKey, studyStatsKey)
  forgetKanjiPages(client)
  refreshWordSearch(client)
}

// The change may have been made, with only its reply lost, unless the API refused
// it.
function forgetKanjiPagesIfUnsure(err: Error, _input: unknown, _result: unknown, { client }: { client: QueryClient }) {
  if (!hasCode(err, 'BAD_USER_INPUT')) forgetKanjiPages(client)
}

// The words on the screen say which decks have them. Not with `refresh`, which
// matches only a whole key.
function refreshWordSearch(client: QueryClient) {
  void client.invalidateQueries({ queryKey: dictionaryKey })
}

// Writes only into a list that is already cached.
function writeCards(client: QueryClient, deckId: string, change: (cards: Card[]) => Card[]) {
  client.setQueryData<Card[]>(cardsKey(deckId), (cards) => cards && change(cards))
}
