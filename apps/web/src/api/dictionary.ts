import { useQuery } from '@tanstack/react-query'
import { gql } from './generated'
import type { SearchDictionaryQuery } from './generated/graphql'
import { giveUp, graphql } from './graphql'

const SEARCH_DICTIONARY = gql(`
  query SearchDictionary($text: String!) {
    searchDictionary(text: $text) {
      sourceDate
      hasMore
      entries {
        id
        forms { front reading common notes }
        meanings { wordTypes notes glosses onlyFor }
      }
    }
  }
`)

export type WordSearchResult = SearchDictionaryQuery['searchDictionary']
export type Word = WordSearchResult['entries'][number]
export type WordForm = Word['forms'][number]
export type Meaning = Word['meanings'][number]

// useWordSearch looks a text up in the dictionary. Null means that you haven't
// searched yet. The text is in the key, so a late reply to an earlier search
// never replaces the results of a newer one.
export function useWordSearch(text: string | null) {
  return useQuery({
    queryKey: ['dictionary', text],
    queryFn: async () => (await graphql(SEARCH_DICTIONARY, { text: text ?? '' }, giveUp())).searchDictionary,
    enabled: text !== null,
    // One press sends one search. The default sends a failed one twice, and
    // again each time you come back to the tab.
    retry: false,
    refetchOnWindowFocus: false,
  })
}
