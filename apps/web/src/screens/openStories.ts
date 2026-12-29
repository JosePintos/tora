import type { CardStories, KanjiStories, ReadingStory, StorySubject } from '../api/stories'

// The pure rules of the text boxes on the Stories page.

// A story whose text box is open.
export type OpenStory = {
  subject: StorySubject
  // The text it opened with, and the text in the box now.
  opened: string
  text: string
  // The rows it is in, as they were when it opened, and what was above each one.
  // They keep the box in its place if the page no longer has them.
  place: { kanji: KanjiStories; aboveKanji: string[]; reading?: ReadingStory; aboveReading: string[] } | null
}

export const storyKey = (subject: StorySubject): string =>
  subject === null ? 'word' : `${subject.kanji} ${subject.reading ?? ''}`

// isChanged compares without the spaces around the text, which aren't stored.
export const isChanged = ({ opened, text }: OpenStory): boolean => text.trim() !== opened.trim()

export function openStory(page: CardStories, subject: StorySubject): OpenStory {
  if (subject === null) return { subject, opened: page.wordStory ?? '', text: page.wordStory ?? '', place: null }
  const position = page.kanji.findIndex((row) => row.kanji === subject.kanji)
  const kanji = page.kanji[position]
  const readingPosition = kanji.readings.findIndex((row) => row.reading === subject.reading)
  const reading = readingPosition === -1 ? undefined : kanji.readings[readingPosition]
  const opened = (subject.reading === null ? kanji.meaningStory : reading?.story) ?? ''
  return {
    subject,
    opened,
    text: opened,
    place: {
      kanji,
      aboveKanji: page.kanji.slice(0, position).map((row) => row.kanji),
      reading,
      aboveReading: kanji.readings.slice(0, Math.max(readingPosition, 0)).map((row) => row.reading),
    },
  }
}

// withOpenStories is the kanji of the page, plus the ones that a box is open for
// and that the page no longer has. Without them, a refresh could remove the box
// and the text you typed.
export function withOpenStories(kanji: KanjiStories[], open: OpenStory[]): KanjiStories[] {
  let rows = kanji
  for (const { place } of open) {
    if (!place) continue
    const kanjiOf = (row: KanjiStories) => row.kanji
    // Without its stories: only the ones with an open box are still wanted.
    const lost = { ...place.kanji, meaningStory: null, readings: [] }
    rows = insert(rows, kanjiOf, lost, place.aboveKanji)
    const { reading, aboveReading } = place
    if (!reading) continue
    rows = rows.map((row) =>
      row.kanji === place.kanji.kanji
        ? { ...row, readings: insert(row.readings, (row) => row.reading, reading, aboveReading) }
        : row,
    )
  }
  return rows
}

// insert puts a row that is missing below the closest one that was above it.
function insert<Row>(rows: Row[], keyOf: (row: Row) => string, row: Row, above: string[]): Row[] {
  if (rows.some((other) => keyOf(other) === keyOf(row))) return rows
  const previous = rows.findLastIndex((other) => above.includes(keyOf(other)))
  return [...rows.slice(0, previous + 1), row, ...rows.slice(previous + 1)]
}
