import { describe, expect, it } from 'vitest'
import { cutText, describe as nameOf } from './cardName'

// covers: spec 0006 AC-17
describe('cutText', () => {
  it('keeps text of exactly 30 characters whole', () => {
    expect(cutText('長'.repeat(30))).toBe('長'.repeat(30))
  })

  it('cuts longer text and marks the cut', () => {
    expect(cutText('長'.repeat(31))).toBe(`${'長'.repeat(30)}…`)
  })

  // JavaScript counts this rare kanji as two, and half of one shows as a box.
  it('counts a rare kanji as one character, and never cuts it in half', () => {
    expect(cutText('𠮷'.repeat(30))).toBe('𠮷'.repeat(30))
    expect(cutText('𠮷'.repeat(31))).toBe(`${'𠮷'.repeat(30)}…`)
  })
})

describe('the name of a card in button labels', () => {
  it('cuts each side on its own', () => {
    expect(nameOf({ front: '長'.repeat(31), back: 'long' })).toBe(`${'長'.repeat(30)}… (long)`)
  })

  // covers: spec 0010 AC-12
  it('has the word of a kanji card', () => {
    expect(nameOf({ front: '水', back: 'water', inWord: '水曜日' })).toBe('水 in 水曜日 (water)')
    expect(nameOf({ front: '水', back: 'water', inWord: null })).toBe('水 (water)')
  })
})
