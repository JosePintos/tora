import { useMutation, useQuery, type QueryClient } from '@tanstack/react-query'
import { gql } from './generated'
import type { CardStoriesQuery, StudyStoriesQuery } from './generated/graphql'
import { eitherSignal, giveUp, graphql, hasCode } from './graphql'
import { forgetKanjiPages } from './kanji'
import { refresh } from './queryClient'

const CARD_STORIES = gql(`
  query CardStories($cardId: ID!) {
    cardStories(cardId: $cardId) {
      card { id deckId front back reading inWord }
      wordStory
      kanji {
        kanji
        meanings
        meaningStory
        readings { reading sounds story }
      }
      kanjiSourceDate
    }
  }
`)

// Only what Study shows, so it needs no dictionary data.
const STUDY_STORIES = gql(`
  query StudyStories($cardId: ID!) {
    cardStories(cardId: $cardId) {
      wordStory
      kanji {
        kanji
        learned
        meaningStory
        readings { reading sounds story }
      }
    }
  }
`)

const SAVE_WORD_STORY = gql(`
  mutation SaveWordStory($input: SaveWordStoryInput!) {
    saveWordStory(input: $input)
  }
`)

const SAVE_KANJI_STORY = gql(`
  mutation SaveKanjiStory($input: SaveKanjiStoryInput!) {
    saveKanjiStory(input: $input)
  }
`)

export type CardStories = CardStoriesQuery['cardStories']
export type StudyStories = StudyStoriesQuery['cardStories']
export type KanjiStories = CardStories['kanji'][number]
export type ReadingStory = KanjiStories['readings'][number]

// What a story is about: the word (null), or a kanji. Without a reading, it is
// about what the kanji means.
export type StorySubject = { kanji: string; reading: string | null } | null

// The start of the key of every page of stories.
const storiesKey = ['stories'] as const
const cardStoriesKey = (cardId: string) => [...storiesKey, cardId] as const

// isUnknownCard covers a card that doesn't exist, one that isn't yours (the API
// answers both the same) and an ID that isn't well formed.
export const isUnknownCard = (err: unknown): boolean => hasCode(err, 'NOT_FOUND') || hasCode(err, 'BAD_USER_INPUT')

export function useCardStories(cardId: string) {
  return useQuery({
    queryKey: cardStoriesKey(cardId),
    queryFn: async () => (await graphql(CARD_STORIES, { cardId })).cardStories,
    // As for an unknown deck: asking again would only make the page flicker.
    refetchOnWindowFocus: (query) => !isUnknownCard(query.state.error),
  })
}

// useStudyStories loads the stories of the card on screen. Like the study queue,
// the reply is never kept nor refreshed by itself.
//
// Call it when the front shows, not earlier: a kanji can become learned with the
// card before. The round is in the key because a new one can start with the same
// card. The key is not under storiesKey, so a save on the Stories page never
// refreshes a card that you are looking at.
export function useStudyStories(round: number, cardId: string) {
  return useQuery({
    queryKey: ['studyStories', round, cardId],
    queryFn: async ({ signal }) =>
      (await graphql(STUDY_STORIES, { cardId }, eitherSignal(signal, giveUp()))).cardStories,
    gcTime: 0,
    staleTime: Infinity,
    refetchOnWindowFocus: false,
    // It would double the time until you hear of a failure. There is a button.
    retry: false,
  })
}

// useSaveStory saves one story, and returns it as it is stored now. Null means
// that there is none.
export function useSaveStory(cardId: string) {
  return useMutation({
    mutationFn: async ({ subject, story }: { subject: StorySubject; story: string }): Promise<string | null> => {
      if (subject === null) {
        return (await graphql(SAVE_WORD_STORY, { input: { cardId, story } }, giveUp())).saveWordStory ?? null
      }
      return (await graphql(SAVE_KANJI_STORY, { input: { cardId, ...subject, story } }, giveUp())).saveKanjiStory ?? null
    },
    onSuccess: (story, { subject }, _result, { client }) => {
      client.setQueryData<CardStories>(cardStoriesKey(cardId), (page) => page && withStory(page, subject, story))
      void refresh(client, cardStoriesKey(cardId))
      forgetOtherPages(client, cardId)
      forgetKanjiPages(client)
    },
    onError: (err, _input, _result, { client }) => {
      // The API refused it, so nothing changed.
      if (hasCode(err, 'BAD_USER_INPUT')) return
      // The card may be gone, or the story may still have been saved, with only
      // its reply lost. The page finds out now, in case you leave and come back.
      void refresh(client, cardStoriesKey(cardId))
      forgetOtherPages(client, cardId)
      forgetKanjiPages(client)
    },
  })
}

// forgetCardStories is for a card that changed or is gone.
export function forgetCardStories(client: QueryClient, cardId: string) {
  client.removeQueries({ queryKey: cardStoriesKey(cardId), exact: true })
}

// A kanji story shows on the pages of other words too. Cached data shows before
// it is refreshed, so you could open a box with the old text there, and save it
// over the new story.
function forgetOtherPages(client: QueryClient, cardId: string) {
  for (const query of client.getQueryCache().findAll({ queryKey: storiesKey })) {
    if (query.queryKey[1] === cardId) continue
    // You can be on another page by the time the reply arrives.
    if (query.isActive()) void refresh(client, query.queryKey)
    else client.removeQueries({ queryKey: query.queryKey, exact: true })
  }
}

function withStory(page: CardStories, subject: StorySubject, story: string | null): CardStories {
  if (subject === null) return { ...page, wordStory: story }
  const kanji = page.kanji.map((row) => {
    if (row.kanji !== subject.kanji) return row
    if (subject.reading === null) return { ...row, meaningStory: story }
    const readings = row.readings
      .map((reading) => (reading.reading === subject.reading ? { ...reading, story } : reading))
      // One that the front doesn't use is there only because of its story.
      .filter((reading) => reading.sounds.length > 0 || reading.story !== null)
    return { ...row, readings }
  })
  return { ...page, kanji }
}
