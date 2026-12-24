import type { Rating } from '../api/study'

// In the order of the keys 1 to 4.
export const RATINGS: { rating: Rating; label: string }[] = [
  { rating: 'AGAIN', label: 'Again' },
  { rating: 'HARD', label: 'Hard' },
  { rating: 'GOOD', label: 'Good' },
  { rating: 'EASY', label: 'Easy' },
]
