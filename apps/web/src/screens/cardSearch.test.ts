import { describe, expect, it } from 'vitest'
import { matches, searchKey, searchWords } from './cardSearch'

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
