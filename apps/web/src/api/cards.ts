import { useMutation, useQuery, useQueryClient, type QueryClient } from '@tanstack/react-query'
import { decksKey } from './decks'
import { gql } from './generated'
import type { CardsQuery } from './generated/graphql'
import { graphql, hasCode } from './graphql'
import { refresh } from './queryClient'
import { studyStatsKey } from './study'

const CARDS = gql(`
  query Cards($deckId: ID!) {
    cards(deckId: $deckId) { id front back }
  }
`)

const CREATE_CARD = gql(`
  mutation CreateCard($input: CreateCardInput!) {
    createCard(input: $input) { id front back }
  }
`)

const UPDATE_CARD = gql(`
  mutation UpdateCard($input: UpdateCardInput!) {
    updateCard(input: $input) { id front back }
  }
`)

const DELETE_CARD = gql(`
  mutation DeleteCard($cardId: ID!) {
    deleteCard(cardId: $cardId)
  }
`)

export type Card = CardsQuery['cards'][number]
export type Sides = Pick<Card, 'front' | 'back'>
// Two requests with the same requestId create one card.
export type NewCard = Sides & { requestId: string }

// On a weak connection a request can hang for minutes, and would keep the form
// or the dialog locked. graphql() reports giving up as a NETWORK_ERROR.
const GIVE_UP_AFTER_MS = 30_000
const giveUp = () => AbortSignal.timeout(GIVE_UP_AFTER_MS)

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
  })
}

export function useUpdateCard(deckId: string) {
  return useMutation({
    mutationFn: async ({ cardId, front, back }: { cardId: string } & Sides) =>
      (await graphql(UPDATE_CARD, { input: { cardId, front, back } }, giveUp())).updateCard,
    onSuccess: (card, _input, _result, { client }) => {
      writeCards(client, deckId, (cards) => cards.map((c) => (c.id === card.id ? card : c)))
      void refresh(client, cardsKey(deckId))
    },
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
  })
}

// useDropCard takes a card that turned out to be deleted off the list.
export function useDropCard(deckId: string) {
  const client = useQueryClient()
  return (cardId: string) => dropCard(client, deckId, cardId)
}

function dropCard(client: QueryClient, deckId: string, cardId: string) {
  writeCards(client, deckId, (cards) => cards.filter((c) => c.id !== cardId))
  refreshAfterCardCountChange(client, deckId)
}

// A card added or gone also changes the deck's card count and the study counts.
// Not awaited by the callers: a form would stay busy until the refresh ends.
function refreshAfterCardCountChange(client: QueryClient, deckId: string) {
  void refresh(client, cardsKey(deckId), decksKey, studyStatsKey)
}

// Writes only into a list that is already cached.
function writeCards(client: QueryClient, deckId: string, change: (cards: Card[]) => Card[]) {
  client.setQueryData<Card[]>(cardsKey(deckId), (cards) => cards && change(cards))
}
