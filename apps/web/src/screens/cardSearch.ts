import { toHiragana } from 'wanakana'
import type { Card } from '../api/cards'

// The pure rules of the card search. Both the cards and what you typed become
// search keys, so different ways to write the same word compare as equal.

// One word of a search. `kana` is there when the word reads as romaji.
export type SearchWord = { typed: string; kana: string | null }

// searchKey makes text comparable. Only for comparing: it loses information.
export function searchKey(text: string): string {
  return (
    text
      // Joins full and half width: ﾈｺ and ネコ, ＣＡＴ and CAT.
      .normalize('NFKC')
      .toLowerCase()
      // Splits letters from their accents, removes the accents, and joins the
      // rest again. The marks that make が out of か are outside this range.
      .normalize('NFD')
      .replace(/[\u0300-\u036f]/g, '')
      .normalize('NFC')
      // Katakana to hiragana. The long vowel mark ー stays as it is.
      .replace(/[\u30a1-\u30f6\u30fd\u30fe]/g, (letter) => String.fromCharCode(letter.charCodeAt(0) - 0x60))
  )
}

// cardKeys is the search key of each text that a search covers. The only place
// that lists them.
export function cardKeys({ front, back, reading }: Pick<Card, 'front' | 'back' | 'reading'>): string[] {
  return (reading ? [front, back, reading] : [front, back]).map(searchKey)
}

// searchWords splits what you typed. Without any word, there is no search.
export function searchWords(typed: string): SearchWord[] {
  // Splitting comes after the key, which turns the wide Japanese space into a
  // normal one.
  return searchKey(typed)
    .split(/\s+/)
    .filter((word) => word !== '')
    .map((word) => ({ typed: word, kana: romajiToKana(word) }))
}

// romajiToKana is null for a word that isn't completely romaji, such as "cat",
// which would become かt.
function romajiToKana(word: string): string | null {
  // With at least one letter: "-" alone would become the long vowel mark ー.
  if (!/^['-]*[a-z][a-z'-]*$/.test(word)) return null
  const kana = toHiragana(word)
  return /[a-z]/.test(kana) ? null : kana
}

// matches is true when every word is in at least one of the card's keys, as
// typed or as kana.
export function matches(keys: string[], words: SearchWord[]): boolean {
  return words.every(({ typed, kana }) =>
    keys.some((key) => key.includes(typed) || (kana !== null && key.includes(kana))),
  )
}
