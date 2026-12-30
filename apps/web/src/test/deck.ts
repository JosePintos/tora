import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { Card, CardInput } from '../api/cards'
import { mockApi, studyStats, type Operation, type Reply } from './api'
import { renderApp } from './app'

// Helpers for tests of the deck page.

export const cat: Card = { id: 'c1', front: '猫', back: 'cat', reading: null, sentence: null, inWord: null }
export const dog: Card = { id: 'c2', front: '犬', back: 'dog', reading: null, sentence: null, inWord: null }
export const bird: Card = { id: 'c3', front: '鳥', back: 'bird', reading: null, sentence: null, inWord: null }

// deckApi is a small server: it keeps the cards, and every change works. With
// `reply`, a test answers a change itself; undefined lets the server do it.
export function deckApi(cards: Card[], reply: (op: Operation) => Reply | Promise<Reply> | undefined = () => undefined) {
  const server = { cards, name: 'Animals', sent: [] as Operation[] }
  let added = 0
  server.sent = mockApi((op) => {
    if (op.name === 'Cards') return { data: { cards: server.cards } }
    if (op.name === 'Decks') {
      return { data: { decks: [{ id: 'd1', name: server.name, cardCount: server.cards.length }] } }
    }
    if (op.name === 'StudyStats') return studyStats(1)
    return reply(op) ?? change(op)
  })

  function change({ name, variables }: Operation): Reply {
    const input = variables.input as { cardId: string } & CardInput
    if (name === 'CreateCard') {
      const { front, back } = input
      const [reading, sentence] = [input.reading || null, input.sentence || null]
      const card = { id: `new-${++added}`, front, back, reading, sentence, inWord: null }
      server.cards = [...server.cards, card]
      return { data: { createCard: card } }
    }
    if (name === 'UpdateCard') {
      // Like the API: an optional text that is left out stays, and an empty one removes it.
      const stored = server.cards.find((c) => c.id === input.cardId)
      const reading = input.reading === undefined ? (stored?.reading ?? null) : input.reading || null
      const sentence = input.sentence === undefined ? (stored?.sentence ?? null) : input.sentence || null
      const inWord = stored?.inWord ?? null
      const card = { id: input.cardId, front: input.front, back: input.back, reading, sentence, inWord }
      server.cards = server.cards.map((c) => (c.id === card.id ? card : c))
      return { data: { updateCard: card } }
    }
    if (name === 'RenameDeck') {
      server.name = (variables.input as { name: string }).name
      return { data: { renameDeck: { id: 'd1', name: server.name, cardCount: server.cards.length } } }
    }
    server.cards = server.cards.filter((c) => c.id !== variables.cardId)
    return { data: { deleteCard: variables.cardId } }
  }
  return server
}

export const mutations = (sent: Operation[]) =>
  sent.filter((op) => !['Cards', 'Decks', 'StudyStats', 'SearchDictionary'].includes(op.name))

export async function openDeck(search = '') {
  const user = userEvent.setup()
  const app = renderApp(`/decks/d1${search}`)
  await screen.findByRole('heading', { name: 'Cards' })
  await screen.findByRole('heading', { name: 'Animals' })
  return { user, ...app, query: () => app.router.state.location.search }
}

// The New card form is above the list, and has the same labels as an edit form.
export const newFront = () => screen.getAllByLabelText('Front')[0]
export const newSentence = () => screen.getAllByLabelText('Sentence (optional)')[0]
export const newReading = () => screen.getAllByLabelText('Reading (optional)')[0]
export const newBack = () => screen.getAllByLabelText('Back')[0]
export const editFront = () => screen.getAllByLabelText('Front').at(-1)!
export const editSentence = () => screen.getAllByLabelText('Sentence (optional)').at(-1)!
export const editReading = () => screen.getAllByLabelText('Reading (optional)').at(-1)!
export const editBack = () => screen.getAllByLabelText('Back').at(-1)!

export const searchField = () => screen.getByRole('searchbox', { name: 'Search cards' })
export const button = (name: string | RegExp) => screen.getByRole('button', { name })
export const dialog = () => within(screen.getByRole('dialog', { name: 'Delete this card?' }))

// The success message has a copy for screen readers, right after the visible one.
// The word search has a status too, and so does the list, for its matches.
export const announcedNotice = () => screen.getAllByRole('status')[0]
export const notice = () => announcedNotice().previousElementSibling as HTMLElement
export const matchNews = () => screen.getAllByRole('status')[2]

// What each row shows: the front, or the text in its form.
export const fronts = () =>
  [...document.querySelectorAll('[data-card]')].map(
    (row) => row.querySelector('textarea')?.value ?? row.querySelector('[lang=ja]')?.textContent,
  )

export const manyCards = (length: number): Card[] =>
  Array.from({ length }, (_, index) => ({
    id: `m${index + 1}`,
    front: `カード${index + 1}`,
    back: `number ${index + 1}`,
    reading: null,
    sentence: null,
    inWord: null,
  }))
