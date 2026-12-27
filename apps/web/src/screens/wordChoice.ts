import type { Meaning, Word, WordForm } from '../api/dictionary'
import type { CardTexts } from './CardForm'
import { searchWords } from './cardSearch'

// The pure rules for choosing a word: what to search for, and what to put on the
// card.

// The dictionary entry that a card is made from, and the front it was used with.
export type WordLink = { entryId: string; front: string }

// searchText is what to send for what you typed, or null when there is nothing to
// search for. Romaji becomes kana, but only if all of it is romaji.
export function searchText(typed: string): string | null {
  const words = searchWords(typed)
  if (words.length === 0) return null
  return words.every(({ kana }) => kana !== null) ? words.map(({ kana }) => kana).join('') : typed
}

// firstMeaning is the first one that fits the form. Some meanings belong to only
// one writing or reading of a word.
export function firstMeaning(meanings: Meaning[], { front, reading }: WordForm): Meaning {
  const fits = ({ onlyFor }: Meaning) =>
    onlyFor.length === 0 || onlyFor.includes(front) || (reading !== null && onlyFor.includes(reading))
  return meanings.find(fits) ?? meanings[0]
}

const glossText = ({ glosses }: Meaning) => glosses.join('; ')

// cardTexts fills a card: one line on the back for each meaning.
export function cardTexts({ front, reading }: WordForm, meanings: Meaning[]): CardTexts {
  return { front, reading: reading ?? '', back: meanings.map(glossText).join('\n') }
}

// resultNews says how many words a search found.
export function resultNews(entries: Word[], hasMore: boolean): string {
  if (entries.length === 0) return 'No words found.'
  if (hasMore) return `More than ${entries.length} words found. Type more of the word to see the others.`
  return entries.length === 1 ? '1 word found.' : `${entries.length} words found.`
}
