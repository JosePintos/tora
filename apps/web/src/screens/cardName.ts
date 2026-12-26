import type { Sides } from '../api/cards'

const MAX_LENGTH = 30

// cutText keeps a long side from filling a button label or a message.
export function cutText(text: string): string {
  const characters = [...text]
  return characters.length > MAX_LENGTH ? `${characters.slice(0, MAX_LENGTH).join('')}…` : text
}

// describe names a card in button labels. It has both sides, because two cards
// can share a front.
export const describe = ({ front, back }: Sides): string => `${cutText(front)} (${cutText(back)})`
