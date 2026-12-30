import { useQuery, type QueryClient } from '@tanstack/react-query'
import { gql } from './generated'
import type { KanjiPageQuery, KanjiProgress, MyKanjiQuery } from './generated/graphql'
import { graphql, hasCode } from './graphql'
import { refresh } from './queryClient'

const KANJI_PAGE = gql(`
  query KanjiPage($kanji: String!) {
    kanjiPage(kanji: $kanji) {
      meanings
      onReadings
      kunReadings
      kanjiSourceDate
      progress
      kanjiCardId
      meaningStory
      readings {
        reading
        story
        words { cardId front reading back sounds }
      }
      otherWords { cardId front reading back sounds }
      hasMore
    }
  }
`)

const MY_KANJI = gql(`
  query MyKanji {
    myKanji {
      kanjiSourceDate
      kanji { kanji meaning wordCount progress }
    }
  }
`)

export type KanjiPage = KanjiPageQuery['kanjiPage']
export type KanjiReading = KanjiPage['readings'][number]
export type KanjiWord = KanjiPage['otherWords'][number]
export type MyKanji = MyKanjiQuery['myKanji']
export type ListedKanji = MyKanji['kanji'][number]
export type { KanjiProgress }

// The start of the key of the page of every kanji.
const kanjiKey = ['kanji'] as const
const myKanjiKey = ['myKanji'] as const

// isNotKanji is for an address with anything but one kanji.
export const isNotKanji = (err: unknown): boolean => hasCode(err, 'BAD_USER_INPUT')

export function useKanjiPage(kanji: string) {
  return useQuery({
    queryKey: [...kanjiKey, kanji],
    queryFn: async () => (await graphql(KANJI_PAGE, { kanji })).kanjiPage,
    // As for an unknown deck: asking again would only make the page flicker.
    refetchOnWindowFocus: (query) => !isNotKanji(query.state.error),
  })
}

export function useMyKanji() {
  return useQuery({
    queryKey: myKanjiKey,
    queryFn: async () => (await graphql(MY_KANJI)).myKanji,
  })
}

// forgetKanjiPages is for a story or a card that changed, or may have. Either can
// show on the page of any kanji and in the list, and cached data shows before it
// is refreshed.
export function forgetKanjiPages(client: QueryClient) {
  const cache = client.getQueryCache()
  for (const query of [...cache.findAll({ queryKey: kanjiKey }), ...cache.findAll({ queryKey: myKanjiKey })]) {
    // You can be on one of them by the time the reply arrives.
    if (query.isActive()) void refresh(client, query.queryKey)
    else client.removeQueries({ queryKey: query.queryKey, exact: true })
  }
}
