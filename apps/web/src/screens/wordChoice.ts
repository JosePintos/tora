import type { Deck } from '../api/decks'
import type { Meaning, Word, WordForm } from '../api/dictionary'
import type { CardTexts } from './CardForm'
import { searchWords } from './cardSearch'
import type { WordKanji } from './kanjiChoice'

// The pure rules for choosing a word: what to search for, and what to put on the
// card.

// The dictionary entry that a card is made from, the front it was used with, and
// the kanji of that front with your choices.
export type WordLink = { entryId: string; front: string; kanji: WordKanji | null }

// searchText is what to send for what you typed, or null when there is nothing to
// search for. Romaji becomes kana, but only if all of it is romaji.
export function searchText(typed: string): string | null {
  const words = searchWords(typed)
  if (words.length === 0) return null
  return words.every(({ kana }) => kana !== null) ? words.map(({ kana }) => kana).join('') : typed
}

// firstMeaning is the place of the first one that fits the form. Some meanings
// belong to only one writing or reading of a word.
export function firstMeaning(meanings: Meaning[], { front, reading }: WordForm): number {
  const fits = ({ onlyFor }: Meaning) =>
    onlyFor.length === 0 || onlyFor.includes(front) || (reading !== null && onlyFor.includes(reading))
  return Math.max(meanings.findIndex(fits), 0)
}

export const glossText = ({ glosses }: Meaning) => glosses.join('; ')

// cardTexts fills a card: one line on the back for each meaning.
export function cardTexts({ front, reading }: WordForm, meanings: Meaning[]): CardTexts {
  return { front, reading: reading ?? '', back: meanings.map(glossText).join('\n') }
}

const LIST = new Intl.ListFormat('en')

// savedNews says which decks have a card for the word, or nothing. The names come
// from the deck list, which may not have loaded, or not have a new deck yet.
export function savedNews({ savedInDeckIds }: Word, decks: Deck[] = []): string | null {
  if (savedInDeckIds.length === 0) return null
  const names = savedInDeckIds.map((id) => decks.find((deck) => deck.id === id)?.name)
  const known = names.filter((name) => name !== undefined)
  return known.length < names.length ? 'You have this word.' : `You have this word, in ${LIST.format(known)}.`
}

// resultNews says how many words a search found, if it found any.
export function resultNews(entries: Word[], hasMore: boolean): string {
  if (hasMore) return `More than ${entries.length} words found. Type more of the word to see the others.`
  return entries.length === 1 ? '1 word found.' : `${entries.length} words found.`
}
