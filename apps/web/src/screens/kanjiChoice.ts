import type { CardKanjiInput, KanjiChoice } from '../api/generated/graphql'
import type { WordForm, WordSearchResult } from '../api/dictionary'

// The pure rules for the kanji of a word: what the form shows, and what it sends.

// What you can do with a kanji. 'choose' has the two choices. A kanji without an
// English meaning can't be learned, because its card would have no back.
export type KanjiState = 'choose' | 'has-card' | 'known' | 'no-meaning'

export type KanjiRow = {
  kanji: string
  // One for each time it is in the word, in order. An empty one means none.
  readings: string[]
  state: KanjiState
  // Counts only with the state 'choose'.
  choice: KanjiChoice
  meaning: string
}

export type WordKanji = {
  // Null when the word can't be split by its kanji.
  rows: KanjiRow[] | null
  // The version of the kanji data, for the credit.
  sourceDate: string
}

// 々 counts too, as in the API.
const HAS_KANJI = /\p{Script=Han}/u

type KanjiData = Pick<WordSearchResult, 'kanji' | 'kanjiSourceDate'>

// wordKanji is the kanji of a word as the form first shows them, or null when
// there is nothing to say about them.
export function wordKanji({ front, parts }: WordForm, { kanji, kanjiSourceDate }: KanjiData): WordKanji | null {
  if (kanjiSourceDate === null || !HAS_KANJI.test(front)) return null
  if (parts === null) return { rows: null, sourceDate: kanjiSourceDate }

  const rows = new Map<string, KanjiRow>()
  for (const part of parts) {
    const row = rows.get(part.kanji)
    if (row) {
      row.readings.push(part.reading)
      continue
    }
    const known = kanji.find(({ literal }) => literal === part.kanji)
    const meaning = known?.meanings.join('; ') ?? ''
    rows.set(part.kanji, {
      kanji: part.kanji,
      readings: [part.reading],
      state: stateOf(known?.status, meaning),
      choice: 'LEARN',
      meaning,
    })
  }
  return { rows: [...rows.values()], sourceDate: kanjiSourceDate }
}

function stateOf(status: KanjiData['kanji'][number]['status'] | undefined, meaning: string): KanjiState {
  if (status === 'HAS_CARD') return 'has-card'
  if (status === 'KNOWN') return 'known'
  return meaning === '' ? 'no-meaning' : 'choose'
}

// isOneKanji is true for a word like 水, which has no parts to learn first.
export const isOneKanji = (front: string): boolean => [...front].length === 1

// kanjiInput is what to send with the card. The kanji belong to the front that
// the word came with, so another front sends none.
export function kanjiInput(
  link: { front: string; kanji: WordKanji | null } | null,
  front: string,
  reading: string | undefined,
): CardKanjiInput[] | undefined {
  const rows = link && front.trim() === link.front && link.kanji?.rows
  if (!rows || rows.length === 0) return undefined
  // Its reading is the one of the word.
  if (isOneKanji(link.front)) return reading ? [{ kanji: rows[0].kanji, readings: [reading] }] : undefined
  return rows.map(({ kanji, readings, state, choice, meaning }) => {
    if (state !== 'choose') return { kanji, readings }
    return choice === 'LEARN' ? { kanji, readings, choice, meaning } : { kanji, readings, choice }
  })
}

// sameKanji compares what two saves send, or what two forms hold.
export const sameKanji = (a: unknown, b: unknown): boolean => JSON.stringify(a) === JSON.stringify(b)
