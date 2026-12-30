import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { gql } from './generated'
import type { AnswerCardMutation, Rating, StudyQueueQuery, StudyStatsQuery } from './generated/graphql'
import { graphql } from './graphql'
import { refresh } from './queryClient'

const STUDY_STATS = gql(`
  query StudyStats {
    studyStats {
      dueNow
      newLeftToday
      reviewedToday
      cardsByState { new learning review relearning }
      nextDueInSeconds
      newCardsResetInSeconds
    }
  }
`)

// Both lists in one request. Due reviews come first, then cards never studied.
// The two lists never overlap: a card is "new" only while it has no schedule.
const STUDY_QUEUE = gql(`
  query StudyQueue($first: Int!) {
    dueCards(first: $first) { edges { node { ...Study } } pageInfo { hasNextPage } }
    newCards(first: $first) { edges { node { ...Study } } }
  }
  fragment Study on ScheduledCard {
    card { id front back reading sentence inWord }
    schedule { state }
  }
`)

const ANSWER_CARD = gql(`
  mutation AnswerCard($input: AnswerCardInput!) {
    answerCard(input: $input) { cardId state due lastReview }
  }
`)

// A card to study, with your schedule for it.
export type ScheduledCard = StudyQueueQuery['dueCards']['edges'][number]['node']
export type CardState = ScheduledCard['schedule']['state']
export type StudyStats = StudyStatsQuery['studyStats']
export type AnsweredSchedule = AnswerCardMutation['answerCard']
export type { Rating }

// How many cards you can study now.
export const readyCards = ({ dueNow, newLeftToday }: StudyStats): number => dueNow + newLeftToday

// One loaded queue. `sentAt` is when the request left, on this device's clock:
// a card that was ready by then and isn't in `cards` won't come back.
export type StudyQueue = { cards: ScheduledCard[]; sentAt: number }

// The server's default page size (it allows up to 50). Any size works, because
// the queue is fetched again from the first page whenever it runs out.
const PAGE_SIZE = 20

export const studyStatsKey = ['studyStats'] as const

// Today's counts. A day is a UTC day, and reviewedToday counts every answer.
export function useStudyStats() {
  return useQuery({
    queryKey: studyStatsKey,
    queryFn: async () => (await graphql(STUDY_STATS)).studyStats,
  })
}

export function useRefreshStudyStats() {
  const client = useQueryClient()
  return () => void refresh(client, studyStatsKey)
}

// useStudyQueue loads the first page of cards for one round. It is never kept
// nor refreshed by itself: the cards must not change while you study them.
//
// Always the first page, never `after: endCursor`. The lists change as you
// study: answered cards leave them, and a card you answered "Again" becomes due
// again a minute later, ahead of any cursor you held.
export function useStudyQueue(round: number) {
  return useQuery({
    queryKey: ['studyQueue', round],
    // Passing the signal cancels the request when you leave the page. Without
    // it, coming back quickly would show that older reply.
    queryFn: async ({ signal }): Promise<StudyQueue> => {
      const sentAt = Date.now()
      return { cards: toCards(await graphql(STUDY_QUEUE, { first: PAGE_SIZE }, signal)), sentAt }
    },
    gcTime: 0,
    staleTime: Infinity,
    refetchOnWindowFocus: false,
  })
}

// A page is a window, not the whole list. While more due cards wait beyond this
// page, study only due cards: appending new ones here would put them ahead of
// the due cards on the next page.
function toCards({ dueCards, newCards }: StudyQueueQuery): ScheduledCard[] {
  const edges = dueCards.pageInfo.hasNextPage ? dueCards.edges : [...dueCards.edges, ...newCards.edges]
  return edges.map((edge) => edge.node)
}

export function useAnswerCard() {
  return useMutation({
    mutationFn: async (input: { cardId: string; rating: Rating }) => {
      const { answerCard: schedule } = await graphql(ANSWER_CARD, { input })
      return { schedule, repliedAt: Date.now() }
    },
    // After a failure too: the answer may have been saved and its reply lost.
    onSettled: (_data, _error, _input, _result, { client }) => void refresh(client, studyStatsKey),
  })
}
