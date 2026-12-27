import { describe, expect, it } from 'vitest'
import type { Meaning } from '../api/dictionary'
import { cardTexts, firstMeaning, resultNews, searchText } from './wordChoice'

const meaning = (gloss: string, onlyFor: string[] = []): Meaning => ({
  wordTypes: ['noun'],
  notes: [],
  glosses: [gloss, `${gloss} 2`],
  onlyFor,
})
const form = (front: string, reading: string | null) => ({ front, reading, common: true, notes: [] })

// covers: spec 0008 AC-2
describe('searchText', () => {
  it.each([
    ['sekai', 'せかい'],
    ['Sekai', 'せかい'],
    ['ｓｅｋａｉ', 'せかい'],
    [' taberu ', 'たべる'],
    ['ohayou gozaimasu', 'おはようございます'],
    ['ohayou　gozaimasu', 'おはようございます'],
    ['CD', 'CD'],
    ['食べる', '食べる'],
    ['タベル', 'タベル'],
    // Not all of it is romaji, so it goes as you typed it.
    ['Tシャツ', 'Tシャツ'],
  ])('sends %j as %j', (typed, sent) => {
    expect(searchText(typed)).toBe(sent)
  })

  it.each(['', '  ', '　'])('has nothing to send for %j', (typed) => {
    expect(searchText(typed)).toBeNull()
  })
})

// covers: spec 0008 AC-8
describe('firstMeaning', () => {
  const all = meaning('all')
  const onlyAsu = meaning('near future', ['あす'])

  it.each([
    ['fits every form', [all, onlyAsu], form('明日', 'あす'), all],
    ['fits by the reading', [onlyAsu, all], form('明日', 'あす'), onlyAsu],
    ['fits by the front', [onlyAsu, all], form('あす', null), onlyAsu],
    ['skips one for another reading', [onlyAsu, all], form('明日', 'あした'), all],
    ['falls back to the first when none fits', [onlyAsu], form('明日', 'あした'), onlyAsu],
  ])('%s', (_name, meanings, chosen, expected) => {
    expect(firstMeaning(meanings, chosen)).toBe(expected)
  })
})

// covers: spec 0008 AC-11
it('fills the card with one line for each meaning', () => {
  expect(cardTexts(form('世間', 'せけん'), [meaning('world'), meaning('people')])).toEqual({
    front: '世間',
    reading: 'せけん',
    back: 'world; world 2\npeople; people 2',
  })
  expect(cardTexts(form('コーヒー', null), [meaning('coffee')]).reading).toBe('')
})

// covers: spec 0008 AC-4
it('says how many words were found', () => {
  const words = (length: number) => Array.from({ length }, () => ({ id: '1', forms: [], meanings: [] }))
  expect(resultNews(words(0), false)).toBe('No words found.')
  expect(resultNews(words(1), false)).toBe('1 word found.')
  expect(resultNews(words(20), false)).toBe('20 words found.')
  expect(resultNews(words(20), true)).toBe('More than 20 words found. Type more of the word to see the others.')
})
