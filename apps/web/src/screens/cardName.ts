import type { Card, Sides } from '../api/cards'

const MAX_LENGTH = 30

// cutText keeps a long text from filling a button label or a message.
export function cutText(text: string): string {
  const characters = [...text]
  return characters.length > MAX_LENGTH ? `${characters.slice(0, MAX_LENGTH).join('')}…` : text
}

// describe names a card in button labels. It has both sides, because two cards
// can share a front. A kanji card also has its word: 水 in 水曜日 (water).
export const describe = ({ front, back, inWord }: Sides & Partial<Pick<Card, 'inWord'>>): string =>
  `${cutText(front)}${inWord ? ` in ${cutText(inWord)}` : ''} (${cutText(back)})`
