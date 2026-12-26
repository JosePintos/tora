import { describe, expect, it } from 'vitest'
import { cardKeys, matches, searchKey, searchWords } from './cardSearch'

const finds = (typed: string, ...sides: string[]) => matches(sides.map(searchKey), searchWords(typed))

// covers: spec 0006 AC-7
describe('different ways to write the same word', () => {
  it.each([
    ['ネコ', 'ねこ'],
    ['ねこ', 'ネコ'],
    ['ﾈｺ', 'ねこ'],
    ['ねこ', 'ﾈｺ'],
    ['ﾊﾞﾅﾅ', 'ばなな'],
    ['ばなな', 'ﾊﾞﾅﾅ'],
    ['ＣＡＴ', 'cat'],
    ['cat', 'ＣＡＴ'],
    ['cancion', 'canción'],
    ['canción', 'cancion'],
    ['ヴ', 'ゔ'],
    ['こーひー', 'コーヒー'],
    ['子猫', '子猫が好き'],
  ])('%s finds %s', (typed, side) => {
    expect(finds(typed, side)).toBe(true)
  })

  it.each([
    ['か', 'が'],
    ['が', 'か'],
    ['は', 'ぱ'],
    ['こうひい', 'コーヒー'],
  ])('%s does not find %s', (typed, side) => {
    expect(finds(typed, side)).toBe(false)
  })
})

// covers: spec 0006 AC-7
describe('romaji', () => {
  it.each([
    ['neko', 'ねこ'],
    ['NEKO', 'ネコ'],
    ['ｎｅｋｏ', 'ねこ'],
    ['kyou', 'きょう'],
    ['gakkou', 'がっこう'],
    ['hon', 'ほん'],
    ['ko-hi-', 'コーヒー'],
    ['toukyou', 'とうきょう'],
    ["kon'ya", 'こんや'],
    ['-hi-', 'コーヒー'],
    ['-', 'well-known'],
    ['take', 'take'],
    ['take', 'たけ'],
  ])('%s finds %s', (typed, side) => {
    expect(finds(typed, side)).toBe(true)
  })

  it.each([
    ['cat', 'かさ'],
    ['dog', 'どうぶつ'],
    ['nek', 'ねこ'],
    ['tokyo', 'とうきょう'],
    // Not romaji without a letter, or it would find every long vowel.
    ['-', 'コーヒー'],
  ])('%s does not find %s', (typed, side) => {
    expect(finds(typed, side)).toBe(false)
  })

  it('does not turn the text of a card into kana', () => {
    expect(finds('ねこ', 'neko')).toBe(false)
  })

  it('finds a kanji only by a reading that is on the card', () => {
    expect(finds('neko', '猫', 'cat')).toBe(false)
    expect(finds('neko', '猫', 'ねこ, cat')).toBe(true)
  })
})

// covers: spec 0007 AC-6
describe('the reading', () => {
  const finds = (typed: string, front: string, reading: string | null, back = 'cat') =>
    matches(cardKeys({ front, reading, back }), searchWords(typed))

  it.each(['neko', 'ねこ', 'ネコ', 'ﾈｺ', 'neko cat', '猫', 'cat'])('%s finds 猫 read as ねこ', (typed) => {
    expect(finds(typed, '猫', 'ねこ')).toBe(true)
  })

  it.each(['nichi', 'hi'])('%s finds one of two readings', (typed) => {
    expect(finds(typed, '日', 'にち、ひ', 'day')).toBe(true)
  })

  it.each(['ネコ', 'ﾈｺ'])('finds a reading stored as %s', (reading) => {
    expect(finds('neko', '猫', reading)).toBe(true)
    expect(finds('ねこ', '猫', reading)).toBe(true)
  })

  it('needs every word, also when the reading has one of them', () => {
    expect(finds('neko dog', '猫', 'ねこ')).toBe(false)
  })

  it('finds nothing by sound without one', () => {
    expect(finds('neko', '猫', null)).toBe(false)
    expect(cardKeys({ front: '猫', reading: null, back: 'cat' })).toEqual(['猫', 'cat'])
  })
})

// covers: spec 0006 AC-8
describe('several words', () => {
  it.each(['猫 cat', 'cat 猫', 'cat　猫', '  cat   猫 '])('finds them on different sides: "%s"', (typed) => {
    expect(finds(typed, '猫', 'cat')).toBe(true)
  })

  it('lets each word match as typed or as kana', () => {
    expect(finds('neko cat', 'ねこ', 'cat')).toBe(true)
  })

  it('needs every word', () => {
    expect(finds('猫 dog', '猫', 'cat')).toBe(false)
  })

  it.each(['', '   ', '　'])('is no search without a word: "%s"', (typed) => {
    expect(searchWords(typed)).toEqual([])
  })
})
