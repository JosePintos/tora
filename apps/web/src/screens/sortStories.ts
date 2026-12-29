import type { StudyStories } from '../api/stories'

// One story of a kanji. Without a reading, it is about what the kanji means.
export type KanjiStory = {
  kanji: string
  reading: { reading: string; sounds: string[] } | null
  text: string
}

export type SortedStories = {
  // The word's own story. Null when there is none.
  word: string | null
  // Of kanji that you are still learning, in the order of the front.
  visible: KanjiStory[]
  // Of kanji that you have learned.
  hidden: KanjiStory[]
}

// sortStories picks the stories to show with an answer, and says which of them
// wait behind the button.
export function sortStories({ wordStory, kanji }: StudyStories): SortedStories {
  const sorted: SortedStories = { word: wordStory || null, visible: [], hidden: [] }
  for (const { kanji: literal, learned, meaningStory, readings } of kanji) {
    const stories = learned ? sorted.hidden : sorted.visible
    if (meaningStory) stories.push({ kanji: literal, reading: null, text: meaningStory })
    for (const { reading, sounds, story } of readings) {
      // One without sounds is another reading of a kanji card, not the one it asks for.
      if (story && sounds.length > 0) stories.push({ kanji: literal, reading: { reading, sounds }, text: story })
    }
  }
  return sorted
}

// storiesNews is what a screen reader is told once the answer shows.
export function storiesNews({ word, visible, hidden }: SortedStories): string | null {
  if (word !== null || visible.length > 0) return 'Stories below the answer.'
  return hidden.length > 0 ? 'Your kanji stories are hidden.' : null
}
