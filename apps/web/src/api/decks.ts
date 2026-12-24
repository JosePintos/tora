import { useMutation, useQuery, type QueryClient } from '@tanstack/react-query'
import { gql } from './generated'
import type { DecksQuery } from './generated/graphql'
import { graphql } from './graphql'
import { refresh } from './queryClient'

const DECKS = gql(`
  query Decks {
    decks { id name cardCount }
  }
`)

const CREATE_DECK = gql(`
  mutation CreateDeck($input: CreateDeckInput!) {
    createDeck(input: $input) { id name cardCount }
  }
`)

export type Deck = DecksQuery['decks'][number]

export const decksKey = ['decks'] as const

export function useDecks() {
  return useQuery({
    queryKey: decksKey,
    queryFn: async () => (await graphql(DECKS)).decks,
  })
}

export function useCreateDeck() {
  return useMutation({
    mutationFn: async (name: string) => (await graphql(CREATE_DECK, { input: { name } })).createDeck,
    onSuccess: (deck, _name, _result, { client }) => {
      addDeck(client, deck)
      // Not returned: the form would stay busy until the refresh ends.
      void refresh(client, decksKey)
    },
  })
}

// Writes only into a list that is already cached. A refresh can bring the new
// deck before the save's own reply, so it replaces instead of adding twice.
function addDeck(client: QueryClient, deck: Deck) {
  client.setQueryData<Deck[]>(decksKey, (decks) => decks && [...decks.filter((d) => d.id !== deck.id), deck])
}
