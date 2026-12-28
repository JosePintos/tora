import { describe, expect, it } from 'vitest'
import type { WordForm } from '../api/dictionary'
import { isOneKanji, kanjiInput, wordKanji, type KanjiRow, type WordKanji } from './kanjiChoice'

type Part = { kanji: string; reading: string }
const form = (front: string, parts: Part[] | null): WordForm => ({ front, reading: 'x', common: true, notes: [], parts })
const data = {
  kanjiSourceDate: '2026-12-28',
  kanji: [
    { literal: '日', meanings: ['day', 'sun', 'Japan'], status: 'NEW' as const },
    { literal: '曜', meanings: ['weekday'], status: 'HAS_CARD' as const },
    { literal: '世', meanings: ['world'], status: 'KNOWN' as const },
    { literal: '乁', meanings: [], status: 'NEW' as const },
  ],
}

// covers: spec 0010 AC-1, AC-3, AC-4, AC-6, AC-15
describe('wordKanji', () => {
  it('has one row for a kanji that is there twice', () => {
    const parts = [
      { kanji: '日', reading: 'にち' },
      { kanji: '曜', reading: 'よう' },
      { kanji: '日', reading: 'び' },
    ]
    expect(wordKanji(form('日曜日', parts), data)).toEqual({
      sourceDate: '2026-12-28',
      rows: [
        { kanji: '日', readings: ['にち', 'び'], state: 'choose', choice: 'LEARN', meaning: 'day; sun; Japan' },
        { kanji: '曜', readings: ['よう'], state: 'has-card', choice: 'LEARN', meaning: 'weekday' },
      ],
    })
  })

  it.each([
    ['世', 'known'],
    ['乁', 'no-meaning'],
    ['曜', 'has-card'],
    // Not in the data at all.
    ['間', 'no-meaning'],
  ])('knows the state of %s', (kanji, state) => {
    expect(wordKanji(form(`${kanji}本`, [{ kanji, reading: 'x' }]), data)?.rows?.[0].state).toBe(state)
  })

  it('says when a word with kanji has no split', () => {
    expect(wordKanji(form('今日', null), data)).toEqual({ rows: null, sourceDate: '2026-12-28' })
  })

  it.each([
    ['a word without kanji', form('コーヒー', []), data],
    ['a word without kanji or split', form('ＣＤ', null), data],
    ['no kanji data', form('世間', null), { kanjiSourceDate: null, kanji: [] }],
  ])('has nothing to say about %s', (_name, word, found) => {
    expect(wordKanji(word, found)).toBeNull()
  })
})

// covers: spec 0010 AC-5
describe('isOneKanji', () => {
  it.each([
    ['水', true],
    // One character, though JavaScript counts two.
    ['𠮟', true],
    ['食べる', false],
    ['水曜日', false],
  ])('%s: %s', (front, expected) => {
    expect(isOneKanji(front)).toBe(expected)
  })
})

// covers: spec 0010 AC-2, AC-5, AC-6, AC-7, AC-10
describe('kanjiInput', () => {
  const row = (more: Partial<KanjiRow>): KanjiRow => ({
    kanji: '世',
    readings: ['せ'],
    state: 'choose',
    choice: 'LEARN',
    meaning: 'world',
    ...more,
  })
  const link = (front: string, rows: KanjiRow[] | null) => ({
    front,
    kanji: { rows, sourceDate: '2026-12-28' } satisfies WordKanji,
  })

  it.each([
    ['learn', {}, { choice: 'LEARN', meaning: 'world' }],
    ['known', { choice: 'KNOWN' as const }, { choice: 'KNOWN' }],
    ['a card already', { state: 'has-card' as const }, {}],
    ['known before', { state: 'known' as const }, {}],
    ['no meaning', { state: 'no-meaning' as const }, {}],
  ])('sends the readings, and a choice only where you have one: %s', (_name, more, sent) => {
    expect(kanjiInput(link('世間', [row(more)]), '世間', 'せけん')).toEqual([{ kanji: '世', readings: ['せ'], ...sent }])
  })

  it('sends only the reading of a word that is one kanji', () => {
    const water = link('水', [row({ kanji: '水', readings: ['みず'] })])
    expect(kanjiInput(water, ' 水 ', 'すい')).toEqual([{ kanji: '水', readings: ['すい'] }])
    expect(kanjiInput(water, '水', undefined)).toBeUndefined()
  })

  it.each([
    ['another front', link('世間', [row({})]), '世間!'],
    ['no split', link('今日', null), '今日'],
    ['no kanji', link('コーヒー', []), 'コーヒー'],
    ['no kanji data', { front: '世間', kanji: null }, '世間'],
    ['no word', null, '世間'],
  ])('sends nothing with %s', (_name, word, front) => {
    expect(kanjiInput(word, front, 'x')).toBeUndefined()
  })
})
