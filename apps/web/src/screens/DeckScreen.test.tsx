import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { Card } from '../api/cards'
import { apiError, count, deferred, mockApi, studyStats, type Operation, type Reply } from '../test/api'
import { renderApp } from '../test/app'

const cat = { id: 'c1', front: '猫', back: 'cat' }
const dog = { id: 'c2', front: '犬', back: 'dog' }
const bird = { id: 'c3', front: '鳥', back: 'bird' }

// The cards the fake server has. A reply that saves something changes them too,
// because the page asks for the list again after every save.
let stored: Card[]

// api serves the deck and its stored cards, and answers every save with `reply`.
function api(reply: (op: Operation) => Reply | Promise<Reply>): Operation[] {
  stored = [cat, dog]
  return mockApi((op) => {
    if (op.name === 'Cards') return { data: { cards: stored } }
    if (op.name === 'Decks') return { data: { decks: [{ id: 'd1', name: 'Animals', cardCount: stored.length }] } }
    if (op.name === 'StudyStats') return studyStats(1)
    return reply(op)
  })
}

function stores(cards: Card[], data: unknown): Reply {
  stored = cards
  return { data }
}

async function renderDeck() {
  const app = renderApp('/decks/d1')
  await screen.findByRole('cell', { name: '猫' })
  await screen.findByRole('heading', { name: 'Animals' })
  await screen.findByRole('link', { name: 'Study, 1 card ready' })
  return app
}

const EXPIRED = 'Your session has expired. Please sign in again.'
const comeBackToTheTab = () => window.dispatchEvent(new Event('visibilitychange'))

function answerConfirm(answer: boolean) {
  const confirm = vi.fn(() => answer)
  vi.stubGlobal('confirm', confirm)
  return confirm
}

const mutations = (sent: Operation[]) => sent.filter((op) => !['Cards', 'Decks', 'StudyStats'].includes(op.name))
// The New card form has the same two labels; the edit form comes first.
const editFront = () => screen.getAllByLabelText('Front')[0]

describe('DeckScreen', () => {
  // covers: spec 0003 AC-12
  it('keeps the line breaks you typed in the card list', async () => {
    api(() => ({}))
    stored = [cat, { id: 'c4', front: '食べる\nたべる', back: 'to eat\n  (ichidan)' }]
    await renderDeck()

    const [front, back] = within(screen.getAllByRole('row').at(-1)!).getAllByRole('cell')
    expect(front.textContent).toBe('食べる\nたべる')
    expect(back.textContent).toBe('to eat\n  (ichidan)')
  })

  it('adds a card and clears the form', async () => {
    const user = userEvent.setup()
    const sent = api(() => stores([cat, dog, bird], { createCard: bird }))
    await renderDeck()

    await user.type(screen.getByLabelText('Front'), '鳥')
    await user.type(screen.getByLabelText('Back'), 'bird')
    await user.click(screen.getByRole('button', { name: 'Add card' }))

    expect(await screen.findByRole('cell', { name: '鳥' })).toBeInTheDocument()
    await waitFor(() => expect(screen.getByLabelText('Front')).toHaveValue(''))
    expect(mutations(sent)).toEqual([
      { name: 'CreateCard', variables: { input: { deckId: 'd1', front: '鳥', back: 'bird' } } },
    ])
  })

  it('keeps what you typed when adding a card fails', async () => {
    const user = userEvent.setup()
    api(() => apiError('INTERNAL_SERVER_ERROR', 'Something broke.'))
    await renderDeck()

    await user.type(screen.getByLabelText('Front'), '鳥')
    await user.type(screen.getByLabelText('Back'), 'bird')
    await user.click(screen.getByRole('button', { name: 'Add card' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('Something broke.')
    expect(screen.getByLabelText('Front')).toHaveValue('鳥')
    expect(screen.getByLabelText('Back')).toHaveValue('bird')
  })

  describe('editing a card', () => {
    it('starts from the current text, saves it and shows the result', async () => {
      const user = userEvent.setup()
      const sent = api(() => stores([{ ...cat, front: '子猫' }, dog], { updateCard: { ...cat, front: '子猫' } }))
      await renderDeck()

      await user.click(screen.getByRole('button', { name: 'Edit 猫 (cat)' }))
      expect(editFront()).toHaveValue('猫')
      expect(editFront()).toHaveFocus()
      await user.clear(editFront())
      await user.type(editFront(), '子猫')
      await user.click(screen.getByRole('button', { name: 'Save' }))

      expect(await screen.findByRole('cell', { name: '子猫' })).toBeInTheDocument()
      expect(screen.queryByRole('cell', { name: '猫' })).not.toBeInTheDocument()
      expect(screen.getByRole('cell', { name: '犬' })).toBeInTheDocument()
      expect(screen.getByRole('button', { name: 'Edit 子猫 (cat)' })).toHaveFocus()
      expect(mutations(sent)).toEqual([
        { name: 'UpdateCard', variables: { input: { cardId: 'c1', front: '子猫', back: 'cat' } } },
      ])
    })

    it('changes nothing when you cancel', async () => {
      const user = userEvent.setup()
      const sent = api(() => ({}))
      await renderDeck()

      await user.click(screen.getByRole('button', { name: 'Edit 猫 (cat)' }))
      await user.type(editFront(), 'x')
      await user.click(screen.getByRole('button', { name: 'Cancel' }))

      expect(screen.getByRole('cell', { name: '猫' })).toBeInTheDocument()
      expect(mutations(sent)).toEqual([])
    })

    it('shows the error and keeps your text when saving fails', async () => {
      const user = userEvent.setup()
      api(() => apiError('BAD_USER_INPUT', 'card front cannot be empty'))
      await renderDeck()

      await user.click(screen.getByRole('button', { name: 'Edit 猫 (cat)' }))
      await user.type(editFront(), '!')
      await user.click(screen.getByRole('button', { name: 'Save' }))

      expect(await screen.findByRole('alert')).toHaveTextContent('card front cannot be empty')
      expect(editFront()).toHaveValue('猫!')
    })

    it('says the card was deleted elsewhere, keeps your text, and removes the row on Cancel', async () => {
      const user = userEvent.setup()
      api(() => {
        stored = [dog]
        return apiError('NOT_FOUND', 'card not found')
      })
      await renderDeck()

      await user.click(screen.getByRole('button', { name: 'Edit 猫 (cat)' }))
      await user.type(editFront(), '!')
      await user.click(screen.getByRole('button', { name: 'Save' }))

      expect(await screen.findByRole('alert')).toHaveTextContent('This card was deleted')
      expect(editFront()).toHaveValue('猫!')

      await user.click(screen.getByRole('button', { name: 'Cancel' }))

      await waitFor(() => expect(screen.queryByRole('cell', { name: '猫' })).not.toBeInTheDocument())
      expect(screen.getByText('1 card')).toBeInTheDocument()
      expect(screen.getByRole('heading', { name: 'Animals' })).toHaveFocus()
    })

    it('disables Save and Cancel while saving, so a double click cannot save twice', async () => {
      const user = userEvent.setup()
      const pending = deferred<Reply>()
      const sent = api(() => pending.promise)
      await renderDeck()

      await user.click(screen.getByRole('button', { name: 'Edit 猫 (cat)' }))
      await user.dblClick(screen.getByRole('button', { name: 'Save' }))

      expect(screen.getByRole('button', { name: 'Saving…' })).toBeDisabled()
      expect(screen.getByRole('button', { name: 'Cancel' })).toBeDisabled()
      expect(mutations(sent)).toHaveLength(1)

      pending.resolve({ data: { updateCard: cat } })
      expect(await screen.findByRole('button', { name: 'Edit 猫 (cat)' })).toBeEnabled()
    })

    it('reports an expired session', async () => {
      const user = userEvent.setup()
      api(() => apiError('UNAUTHENTICATED'))
      await renderDeck()

      await user.click(screen.getByRole('button', { name: 'Edit 猫 (cat)' }))
      await user.click(screen.getByRole('button', { name: 'Save' }))

      expect(await screen.findByRole('status')).toHaveTextContent(EXPIRED)
    })
  })

  // You click, then start typing elsewhere before the server answers.
  it.each([
    { action: 'delete', after: [dog], data: { deleteCard: 'c1' } },
    { action: 'edit', after: [{ ...cat, back: 'kitty' }, dog], data: { updateCard: { ...cat, back: 'kitty' } } },
  ])('does not steal focus when a slow $action finishes while you type', async ({ action, after, data }) => {
    const user = userEvent.setup()
    answerConfirm(true)
    const pending = deferred<Reply>()
    api(() => pending.promise)
    await renderDeck()
    if (action === 'delete') {
      await user.click(screen.getByRole('button', { name: 'Delete 猫 (cat)' }))
    } else {
      await user.click(screen.getByRole('button', { name: 'Edit 猫 (cat)' }))
      await user.click(screen.getByRole('button', { name: 'Save' }))
    }
    const newCardFront = screen.getAllByLabelText('Front').at(-1)!
    await user.type(newCardFront, '鳥')

    pending.resolve(stores(after, data))
    await waitFor(() => expect(screen.queryByRole('cell', { name: 'cat' })).not.toBeInTheDocument())
    if (action === 'edit') await screen.findByRole('cell', { name: 'kitty' })

    expect(newCardFront).toHaveFocus()
    expect(newCardFront).toHaveValue('鳥')
  })

  it('names buttons by both sides and cuts long text', async () => {
    api(() => ({}))
    stored = [
      { id: 'a', front: '橋', back: 'bridge' },
      { id: 'b', front: '橋', back: '長'.repeat(31) },
    ]
    renderApp('/decks/d1')

    expect(await screen.findByRole('button', { name: 'Edit 橋 (bridge)' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: `Edit 橋 (${'長'.repeat(30)}…)` })).toBeInTheDocument()
  })

  describe('deleting a card', () => {
    it('asks first, then removes the card', async () => {
      const user = userEvent.setup()
      const confirm = answerConfirm(true)
      const sent = api(() => stores([dog], { deleteCard: 'c1' }))
      await renderDeck()

      await user.click(screen.getByRole('button', { name: 'Delete 猫 (cat)' }))

      await waitFor(() => expect(screen.queryByRole('cell', { name: '猫' })).not.toBeInTheDocument())
      expect(screen.getByText('1 card')).toBeInTheDocument()
      expect(screen.getByRole('heading', { name: 'Animals' })).toHaveFocus()
      expect(confirm).toHaveBeenCalledWith(expect.stringContaining('review history'))
      expect(mutations(sent)).toEqual([{ name: 'DeleteCard', variables: { cardId: 'c1' } }])
    })

    it('sends nothing when you say no', async () => {
      const user = userEvent.setup()
      answerConfirm(false)
      const sent = api(() => ({}))
      await renderDeck()

      await user.click(screen.getByRole('button', { name: 'Delete 猫 (cat)' }))

      expect(screen.getByRole('cell', { name: '猫' })).toBeInTheDocument()
      expect(mutations(sent)).toEqual([])
    })

    it('disables the row while deleting, so a double click cannot delete twice', async () => {
      const user = userEvent.setup()
      answerConfirm(true)
      const pending = deferred<Reply>()
      api(() => pending.promise)
      await renderDeck()

      await user.click(screen.getByRole('button', { name: 'Delete 猫 (cat)' }))

      expect(screen.getByRole('button', { name: 'Delete 猫 (cat)' })).toBeDisabled()
      expect(screen.getByRole('button', { name: 'Edit 猫 (cat)' })).toBeDisabled()
    })

    it('removes the row when the card was already deleted elsewhere', async () => {
      const user = userEvent.setup()
      answerConfirm(true)
      api(() => {
        stored = [dog]
        return apiError('NOT_FOUND', 'card not found')
      })
      await renderDeck()

      await user.click(screen.getByRole('button', { name: 'Delete 猫 (cat)' }))

      await waitFor(() => expect(screen.queryByRole('cell', { name: '猫' })).not.toBeInTheDocument())
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    })

    it('asks you to sign in when the session has expired', async () => {
      const user = userEvent.setup()
      answerConfirm(true)
      api(() => apiError('UNAUTHENTICATED'))
      await renderDeck()

      await user.click(screen.getByRole('button', { name: 'Delete 猫 (cat)' }))

      expect(await screen.findByRole('status')).toHaveTextContent(EXPIRED)
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    })

    it('keeps the card and shows the error when deleting fails', async () => {
      const user = userEvent.setup()
      answerConfirm(true)
      api(() => apiError('INTERNAL_SERVER_ERROR', 'Something broke.'))
      await renderDeck()

      await user.click(screen.getByRole('button', { name: 'Delete 猫 (cat)' }))

      expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't delete the card: Something broke.")
      expect(screen.getByRole('cell', { name: '猫' })).toBeInTheDocument()
      expect(screen.getByRole('button', { name: 'Delete 猫 (cat)' })).toBeEnabled()
    })
  })

  // covers: AC-8
  describe('refreshing what a change makes out of date', () => {
    async function add(user: ReturnType<typeof userEvent.setup>) {
      await user.type(screen.getByLabelText('Front'), '鳥')
      await user.type(screen.getByLabelText('Back'), 'bird')
      await user.click(screen.getByRole('button', { name: 'Add card' }))
    }

    it.each([
      { change: 'adding a card', refreshed: true, reply: () => stores([cat, dog, bird], { createCard: bird }) },
      { change: 'deleting a card', refreshed: true, reply: () => stores([dog], { deleteCard: 'c1' }) },
      { change: 'finding a card already deleted', refreshed: true, reply: () => apiError('NOT_FOUND') },
      { change: 'a delete that fails', refreshed: false, reply: () => apiError('INTERNAL_SERVER_ERROR') },
    ])('after $change: $refreshed', async ({ change, refreshed, reply }) => {
      const user = userEvent.setup()
      answerConfirm(true)
      const sent = api(reply)
      await renderDeck()
      const names = ['Cards', 'Decks', 'StudyStats']
      const before = names.map((name) => count(sent, name))

      if (change === 'adding a card') await add(user)
      else await user.click(screen.getByRole('button', { name: 'Delete 猫 (cat)' }))
      await waitFor(() => expect(mutations(sent)).toHaveLength(1))
      await new Promise((resolve) => setTimeout(resolve, 20))

      expect(names.map((name) => count(sent, name))).toEqual(before.map((n) => (refreshed ? n + 1 : n)))
    })

    it('shows the right card count when you go back to the deck list', async () => {
      const user = userEvent.setup()
      api(() => stores([cat, dog, bird], { createCard: bird }))
      await renderDeck()
      await add(user)
      await screen.findByRole('cell', { name: '鳥' })

      await user.click(screen.getByRole('link', { name: '← All decks' }))

      expect(await screen.findByText(/\(3 cards\)/)).toBeInTheDocument()
    })

    it('does not let a first load that was already running hide the change', async () => {
      const user = userEvent.setup()
      const late = deferred<Reply>()
      let asked = 0
      let added = false
      mockApi((op) => {
        if (op.name === 'Cards') return { data: { cards: added ? [bird] : [] } }
        if (op.name === 'Decks') return { data: { decks: [] } }
        if (op.name === 'StudyStats') return asked++ === 0 ? late.promise : studyStats(1)
        added = true
        return { data: { createCard: bird } }
      })
      renderApp('/decks/d1')
      await screen.findByLabelText('Front')

      await add(user)
      expect(await screen.findByRole('link', { name: 'Study, 1 card ready' })).toBeInTheDocument()
      late.resolve(studyStats(9))
      await new Promise((resolve) => setTimeout(resolve, 20))

      expect(screen.getByRole('link', { name: 'Study, 1 card ready' })).toBeInTheDocument()
    })
  })

  // covers: AC-10
  it('keeps the cards when a refresh fails, and recovers with Try again', async () => {
    const user = userEvent.setup()
    let failing = false
    let cards = [cat]
    const sent = mockApi((op) => {
      if (op.name === 'Cards') return failing ? apiError('RATE_LIMITED', 'Slow down.') : { data: { cards } }
      if (op.name === 'Decks') return { data: { decks: [{ id: 'd1', name: 'Animals', cardCount: 1 }] } }
      return studyStats(1)
    })
    await renderDeck()

    failing = true
    comeBackToTheTab()

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't refresh the cards: Slow down.")
    expect(screen.getByRole('cell', { name: '猫' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Add card' })).toBeEnabled()
    expect(count(sent, 'Cards')).toBe(2) // RATE_LIMITED is not retried

    failing = false
    cards = [cat, dog]
    await user.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('cell', { name: '犬' })).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  // covers: AC-3
  describe('a deck you cannot open', () => {
    it.each(['NOT_FOUND', 'BAD_USER_INPUT'])('shows the not found page for %s', async (code) => {
      mockApi((op) => {
        if (op.name === 'Cards') return apiError(code, 'a reason')
        return op.name === 'Decks' ? { data: { decks: [] } } : studyStats(1)
      })
      renderApp('/decks/nope')

      expect(await screen.findByRole('heading', { level: 1, name: 'Page not found' })).toBeInTheDocument()
      expect(screen.getByRole('link', { name: 'Go to your decks' })).toHaveAttribute('href', '/decks')
      expect(screen.queryByText(/a reason/)).not.toBeInTheDocument()
      expect(document.title).toBe('Page not found · Tora')
    })
  })

  // covers: AC-3
  it('replaces cards already on screen when a refresh finds the deck gone, and does not ask again', async () => {
    let gone = false
    const sent = mockApi((op) => {
      if (op.name === 'Cards') return gone ? apiError('NOT_FOUND') : { data: { cards: [cat] } }
      if (op.name === 'Decks') return { data: { decks: [{ id: 'd1', name: 'Animals', cardCount: 1 }] } }
      return studyStats(1)
    })
    await renderDeck()

    gone = true
    comeBackToTheTab()

    expect(await screen.findByRole('heading', { level: 1, name: 'Page not found' })).toBeInTheDocument()
    expect(screen.queryByRole('cell', { name: '猫' })).not.toBeInTheDocument()

    // The counts do refresh, which shows that coming back was noticed.
    const stats = count(sent, 'StudyStats')
    comeBackToTheTab()
    await waitFor(() => expect(count(sent, 'StudyStats')).toBe(stats + 1))
    expect(count(sent, 'Cards')).toBe(2)
  })

  // covers: AC-10
  it('shows the cards even when the deck list, which has the name, fails', async () => {
    const user = userEvent.setup()
    let failing = true
    mockApi((op) => {
      if (op.name === 'Cards') return { data: { cards: [cat] } }
      if (op.name === 'StudyStats') return studyStats(1)
      return failing ? apiError('RATE_LIMITED', 'Slow down.') : { data: { decks: [{ id: 'd1', name: 'Animals', cardCount: 1 }] } }
    })
    renderApp('/decks/d1')

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load the deck's name: Slow down.")
    expect(screen.getByRole('heading', { level: 1, name: 'Deck' })).toBeInTheDocument()
    expect(await screen.findByRole('cell', { name: '猫' })).toBeInTheDocument()

    failing = false
    await user.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Animals' })).toBeInTheDocument()
  })

  // covers: AC-12
  describe('a refresh that drops the card you are editing', () => {
    it.each([
      { name: 'one of two cards', before: [cat, dog], after: [dog], caption: '1 card' },
      { name: 'the only card', before: [cat], after: [], caption: '0 cards' },
    ])('keeps the form and your text: $name', async ({ before, after, caption }) => {
      const user = userEvent.setup()
      api(() => apiError('NOT_FOUND'))
      stored = before
      await renderDeck()
      await user.click(screen.getByRole('button', { name: 'Edit 猫 (cat)' }))
      await user.type(editFront(), '!')

      stored = after
      comeBackToTheTab()

      expect(await screen.findByText(caption)).toBeInTheDocument()
      expect(editFront()).toHaveValue('猫!')
      expect(editFront()).toHaveFocus()

      await user.click(screen.getByRole('button', { name: 'Save' }))
      expect(await screen.findByRole('alert')).toHaveTextContent('This card was deleted')
      expect(editFront()).toHaveValue('猫!')

      await user.click(screen.getByRole('button', { name: 'Cancel' }))
      expect(screen.queryByRole('button', { name: 'Save' })).not.toBeInTheDocument()
      expect(screen.queryByRole('cell', { name: '猫' })).not.toBeInTheDocument()
      expect(screen.getByRole('heading', { name: 'Animals' })).toHaveFocus()
    })

    it('removes the row on Cancel without saving first, and refreshes what the deletion changed', async () => {
      const user = userEvent.setup()
      const sent = api(() => ({}))
      await renderDeck()
      await user.click(screen.getByRole('button', { name: 'Edit 猫 (cat)' }))
      stored = [dog]
      comeBackToTheTab()
      await screen.findByText('1 card')
      const names = ['Cards', 'Decks', 'StudyStats']
      const before = names.map((name) => count(sent, name))

      await user.click(screen.getByRole('button', { name: 'Cancel' }))

      expect(screen.queryByRole('button', { name: 'Save' })).not.toBeInTheDocument()
      expect(screen.queryByRole('cell', { name: '猫' })).not.toBeInTheDocument()
      expect(screen.getByRole('heading', { name: 'Animals' })).toHaveFocus()
      await waitFor(() => expect(names.map((name) => count(sent, name))).toEqual(before.map((n) => n + 1)))
      expect(mutations(sent)).toEqual([])
    })

    // What each row of the table shows: the front, or the text in its form.
    const fronts = () =>
      screen
        .getAllByRole('row')
        .slice(1)
        .map((row) => row.querySelector('textarea')?.value ?? row.querySelector('td')?.textContent)

    it('keeps the form at its place between the other cards', async () => {
      const user = userEvent.setup()
      api(() => ({}))
      stored = [cat, dog, bird]
      await renderDeck()
      await user.click(screen.getByRole('button', { name: 'Edit 犬 (dog)' }))

      stored = [cat, bird]
      comeBackToTheTab()

      await screen.findByText('2 cards')
      expect(fronts()).toEqual(['猫', '犬', '鳥'])
    })

    it('keeps the form above the next card when a card before it was deleted too', async () => {
      const user = userEvent.setup()
      api(() => ({}))
      stored = [cat, dog, bird]
      await renderDeck()
      await user.click(screen.getByRole('button', { name: 'Edit 犬 (dog)' }))

      stored = [bird]
      comeBackToTheTab()

      await screen.findByText('1 card')
      expect(fronts()).toEqual(['犬', '鳥'])
    })

    it('keeps the second form at its place when you close the first', async () => {
      const user = userEvent.setup()
      api(() => ({}))
      stored = [cat, dog, bird]
      await renderDeck()
      await user.click(screen.getByRole('button', { name: 'Edit 猫 (cat)' }))
      await user.click(screen.getByRole('button', { name: 'Edit 犬 (dog)' }))
      stored = [bird]
      comeBackToTheTab()
      await screen.findByText('1 card')
      expect(fronts()).toEqual(['猫', '犬', '鳥'])

      await user.click(screen.getAllByRole('button', { name: 'Cancel' })[0])

      expect(fronts()).toEqual(['犬', '鳥'])
    })
  })
})
