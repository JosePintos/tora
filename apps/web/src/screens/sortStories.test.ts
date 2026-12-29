import { describe, expect, it } from 'vitest'
import type { StudyStories } from '../api/stories'
import { sortStories, storiesNews } from './sortStories'

const reading = (reading: string, sounds: string[], story: string | null) => ({ reading, sounds, story })
const card = (kanji: StudyStories['kanji'], wordStory: string | null = null): StudyStories => ({ wordStory, kanji })

describe('sortStories', () => {
  // covers: spec 0012 AC-2, AC-3, AC-7
  it('keeps the order of the front, and the meaning before the readings', () => {
    const sorted = sortStories(
      card(
        [
          { kanji: '手', learned: false, meaningStory: 'a hand', readings: [reading('て', ['て'], 'tea')] },
          { kanji: '世', learned: true, meaningStory: 'the world', readings: [reading('せ', ['せ'], 'say')] },
          { kanji: '紙', learned: false, meaningStory: null, readings: [reading('かみ', ['がみ'], 'a god')] },
        ],
        'a letter',
      ),
    )
    expect(sorted).toEqual({
      word: 'a letter',
      visible: [
        { kanji: '手', reading: null, text: 'a hand' },
        { kanji: '手', reading: { reading: 'て', sounds: ['て'] }, text: 'tea' },
        { kanji: '紙', reading: { reading: 'かみ', sounds: ['がみ'] }, text: 'a god' },
      ],
      hidden: [
        { kanji: '世', reading: null, text: 'the world' },
        { kanji: '世', reading: { reading: 'せ', sounds: ['せ'] }, text: 'say' },
      ],
    })
  })

  // covers: spec 0012 AC-4
  it('leaves out the other readings of a kanji card', () => {
    const own = reading('けん', ['けん'], 'world')
    const other = reading('かん', [], 'time')
    const texts = (readings: StudyStories['kanji'][number]['readings']) =>
      sortStories(card([{ kanji: '間', learned: false, meaningStory: 'a gate', readings }])).visible.map(({ text }) => text)

    expect(texts([own, other])).toEqual(['a gate', 'world'])
    // Without kanji data, no reading has sounds.
    expect(texts([other])).toEqual(['a gate'])
  })

  // covers: spec 0012 AC-5, AC-7
  it.each([
    ['a card without kanji', card([])],
    [
      'kanji without stories, learned or not',
      card([
        { kanji: '世', learned: true, meaningStory: null, readings: [reading('せ', ['せ'], null)] },
        { kanji: '間', learned: false, meaningStory: null, readings: [reading('けん', ['けん'], null)] },
      ]),
    ],
    ['empty stories', card([{ kanji: '世', learned: true, meaningStory: '', readings: [reading('せ', ['せ'], '')] }], '')],
  ])('finds nothing to show for %s', (_name, stories) => {
    expect(sortStories(stories)).toEqual({ word: null, visible: [], hidden: [] })
  })
})

// covers: spec 0012 AC-5, AC-17
describe('storiesNews', () => {
  const story = { kanji: '世', reading: null, text: 'the world' }
  it.each([
    ['nothing', { word: null, visible: [], hidden: [] }, null],
    ['a word story', { word: 'x', visible: [], hidden: [story] }, 'Stories below the answer.'],
    ['a visible kanji story', { word: null, visible: [story], hidden: [] }, 'Stories below the answer.'],
    ['only hidden ones', { word: null, visible: [], hidden: [story] }, 'Your kanji stories are hidden.'],
  ])('for %s', (_name, sorted, text) => expect(storiesNews(sorted)).toBe(text))
})
