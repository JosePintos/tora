import { describe, expect, it } from 'vitest'
import type { CardStories, KanjiStories } from '../api/stories'
import { isChanged, openStory, storyKey, withOpenStories } from './openStories'

const reading = (reading: string, story: string | null = null) => ({ reading, sounds: [reading], story })
const kanji = (kanji: string, meaningStory: string | null, ...readings: KanjiStories['readings']): KanjiStories => ({
  kanji,
  meanings: [],
  meaningStory,
  readings,
})

// 日曜日: 日 has two readings here.
const sun = kanji('日', 'A window.', reading('にち', 'Niche.'), reading('ひ'))
const weekday = kanji('曜', null, reading('よう'))
const page = (rows = [sun, weekday], wordStory: string | null = null) => ({ wordStory, kanji: rows }) as CardStories

// The rows as text: 日[にち ひ] 曜[よう].
const outline = (rows: KanjiStories[]) =>
  rows.map((row) => `${row.kanji}[${row.readings.map((r) => r.reading).join(' ')}]`).join(' ')

// covers: spec 0011 AC-1
describe('storyKey', () => {
  it('is different for the word, a meaning and each reading', () => {
    const subjects = [
      null,
      { kanji: '日', reading: null },
      { kanji: '日', reading: 'にち' },
      { kanji: '日', reading: 'ひ' },
      { kanji: '曜', reading: null },
    ]
    expect(new Set(subjects.map(storyKey)).size).toBe(subjects.length)
  })
})

// covers: spec 0011 AC-1, AC-10
describe('openStory', () => {
  it.each([
    ['the word', null, 'Sunday.'],
    ['a meaning', { kanji: '日', reading: null }, 'A window.'],
    ['a reading', { kanji: '日', reading: 'にち' }, 'Niche.'],
    ['a reading without a story', { kanji: '日', reading: 'ひ' }, ''],
    ['a meaning without a story', { kanji: '曜', reading: null }, ''],
  ])('starts from the stored text of %s', (_name, subject, text) => {
    const open = openStory(page(undefined, 'Sunday.'), subject)
    expect(open).toMatchObject({ subject, opened: text, text })
    expect(isChanged(open)).toBe(false)
  })
})

// covers: spec 0011 AC-14
describe('isChanged', () => {
  const open = { ...openStory(page(), null), opened: 'a\nb' }
  it.each([
    ['the same text', 'a\nb', false],
    ['spaces around it, which are not stored', '\u3000a\nb \n', false],
    ['another line break inside', 'a\n\nb', true],
    ['an emptied text', '', true],
  ])('%s', (_name, text, changed) => {
    expect(isChanged({ ...open, text })).toBe(changed)
  })
})

// covers: spec 0011 AC-11
describe('withOpenStories', () => {
  const open = (kanji: string, reading: string | null) => openStory(page(), { kanji, reading })

  it('changes nothing while the page still has every open story', () => {
    const rows = [sun, weekday]
    const all = [openStory(page(), null), open('日', null), open('日', 'ひ'), open('曜', 'よう')]
    expect(withOpenStories(rows, all)).toEqual(rows)
  })

  it.each([
    ['the first', 'にち', '日[にち ひ] 曜[よう]', [kanji('日', null, reading('ひ')), weekday]],
    ['the last', 'ひ', '日[にち ひ] 曜[よう]', [kanji('日', null, reading('にち')), weekday]],
  ])('puts back %s reading of a kanji in its place', (_name, lost, want, rows) => {
    expect(outline(withOpenStories(rows, [open('日', lost)]))).toBe(want)
  })

  it.each([
    ['the first', '日', '日[] 曜[よう]', [weekday]],
    ['the last', '曜', '日[にち ひ] 曜[]', [sun]],
  ])('puts back %s kanji in its place, with only its open story', (_name, lost, want, rows) => {
    expect(outline(withOpenStories(rows, [open(lost, null)]))).toBe(want)
  })

  it('puts back two readings of a lost kanji in their order, whichever you opened first', () => {
    for (const both of [
      [open('日', 'にち'), open('日', 'ひ')],
      [open('日', 'ひ'), open('日', 'にち')],
    ]) {
      expect(outline(withOpenStories([], both))).toBe('日[にち ひ]')
    }
  })

  it('keeps the new data of what the page still has', () => {
    const fresh = kanji('日', 'A newer story.', reading('にち', 'Newer too.'))
    const [row] = withOpenStories([fresh], [open('日', 'ひ')])
    expect(row.meaningStory).toBe('A newer story.')
    expect(row.readings[0].story).toBe('Newer too.')
  })
})
