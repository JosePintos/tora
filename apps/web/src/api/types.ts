// Hand-written to match apps/api/internal/interfaces/graphql/schema/*.graphqls.
// Only the fields the screens query. If the schema grows, consider generating
// these with a GraphQL codegen tool instead.

export type Card = {
  id: string
  front: string
  back: string
}

export type Rating = 'AGAIN' | 'HARD' | 'GOOD' | 'EASY'

export type CardState = 'NEW' | 'LEARNING' | 'REVIEW' | 'RELEARNING'

// A card to study, with the user's schedule for it (dueCards / newCards edges).
export type ScheduledCard = {
  card: Card
  schedule: { state: CardState }
}

export type Deck = {
  id: string
  name: string
  cardCount: number
}

// Today's counts. A day is a UTC day, and reviewedToday counts every answer.
export type StudyStats = {
  dueNow: number
  newLeftToday: number
  reviewedToday: number
  cardsByState: { new: number; learning: number; review: number; relearning: number }
}
