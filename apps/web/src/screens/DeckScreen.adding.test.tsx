import { act, createEvent, fireEvent, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { apiError, deferred, mockApi, studyStats, type Reply } from '../test/api'
import {
  announcedNotice,
  button,
  cat,
  deckApi,
  dialog,
  dog,
  editFront,
  fronts,
  mutations,
  manyCards,
  newBack,
  newFront,
  notice,
  openDeck,
  searchField,
} from '../test/deck'

type User = Awaited<ReturnType<typeof openDeck>>['user']

async function type(user: User, front: string, back: string) {
  await user.clear(newFront())
  await user.type(newFront(), front)
  await user.clear(newBack())
  await user.type(newBack(), back)
}

const requestIds = (sent: Parameters<typeof mutations>[0]) =>
  mutations(sent).map((op) => (op.variables.input as { requestId: string }).requestId)

afterEach(() => vi.restoreAllMocks())

// covers: spec 0006 AC-1
describe('the page', () => {
  it('shows the form, the search, the count, and the newest card first', async () => {
    deckApi([cat, dog])
    await openDeck()

    const parts = [button('Add card'), searchField(), screen.getByText('2 cards'), button('Edit 犬 (dog)')]
    for (const [index, part] of parts.slice(1).entries()) {
      expect(parts[index].compareDocumentPosition(part)).toBe(Node.DOCUMENT_POSITION_FOLLOWING)
    }
    expect(fronts()).toEqual(['犬', '猫'])
  })

  it('shows no search in an empty deck', async () => {
    deckApi([])
    await openDeck()

    expect(screen.getByText('This deck has no cards yet.')).toBeInTheDocument()
    expect(screen.queryByRole('searchbox')).not.toBeInTheDocument()
  })
})

// covers: spec 0006 AC-2
describe('the keys', () => {
  it.each(['Control', 'Meta'])('%s+Enter sends the form from either field', async (key) => {
    const { sent } = deckApi([])
    const { user } = await openDeck()

    await type(user, '猫', 'cat')
    await user.keyboard(`{${key}>}{Enter}{/${key}}`)
    await waitFor(() => expect(fronts()).toEqual(['猫']))
    await user.type(newBack(), 'dog')
    await user.type(newFront(), '犬')
    await user.keyboard(`{${key}>}{Enter}{/${key}}`)

    await waitFor(() => expect(fronts()).toEqual(['犬', '猫']))
    expect(mutations(sent)).toHaveLength(2)
  })

  it('Enter alone adds a line', async () => {
    const { sent } = deckApi([])
    const { user } = await openDeck()

    await type(user, 'a{Enter}b', 'back')

    expect(newFront()).toHaveValue('a\nb')
    expect(mutations(sent)).toEqual([])
  })

  it.each([
    ['held down', { repeat: true }],
    ['composing', { isComposing: true }],
    ['composing in Safari', { keyCode: 229 }],
  ])('does nothing while %s', async (_name, how) => {
    const { sent } = deckApi([])
    const { user } = await openDeck()
    await type(user, '猫', 'cat')

    const press = createEvent.keyDown(newFront(), { key: 'Enter', ctrlKey: true, ...how })
    fireEvent(newFront(), press)

    expect(press.defaultPrevented).toBe(true)
    expect(mutations(sent)).toEqual([])
  })

  it('still asks for a missing side', async () => {
    const { sent } = deckApi([])
    const { user } = await openDeck()

    await user.type(newFront(), '猫')
    await user.keyboard('{Control>}{Enter}{/Control}')

    expect(mutations(sent)).toEqual([])
  })
})

// covers: spec 0006 AC-3, AC-4
describe('adding several cards', () => {
  it('returns to an empty Front after each one', async () => {
    deckApi([])
    const { user } = await openDeck()
    await user.click(newFront())

    for (const [front, back] of [
      ['猫', 'cat'],
      ['犬', 'dog'],
    ]) {
      await user.keyboard(front)
      await user.tab()
      await user.tab()
      await user.tab()
      await user.keyboard(`${back}{Control>}{Enter}{/Control}`)
      await waitFor(() => expect(newFront()).toHaveValue(''))
      expect(newBack()).toHaveValue('')
      expect(newFront()).toHaveFocus()
    }
    expect(fronts()).toEqual(['犬', '猫'])
  })

  it('locks the form while it sends, and ignores a second press', async () => {
    const reply = deferred<Reply>()
    const { sent } = deckApi([], () => reply.promise)
    const { user } = await openDeck()
    await type(user, '猫', 'cat')

    await user.keyboard('{Control>}{Enter}{/Control}')
    await user.keyboard('{Control>}{Enter}{/Control}')
    await user.click(button('Adding…'))
    await user.type(newFront(), 'x')

    expect(newFront()).toHaveValue('猫')
    expect(mutations(sent)).toHaveLength(1)
    reply.resolve({ data: { createCard: cat } })
    await waitFor(() => expect(newFront()).toHaveValue(''))
  })

  it('leaves focus where you moved it', async () => {
    const reply = deferred<Reply>()
    deckApi([dog], () => reply.promise)
    const { user } = await openDeck()
    await type(user, '猫', 'cat')
    await user.click(button('Add card'))
    await user.click(searchField())

    reply.resolve({ data: { createCard: cat } })

    await waitFor(() => expect(newFront()).toHaveValue(''))
    expect(searchField()).toHaveFocus()
  })
})

// covers: spec 0006 AC-5, AC-6
describe('a lost reply', () => {
  const ADVICE = "If this card was already saved, pressing Add card again now won't make a second one."

  it('sends the same ID with the same text, and another one with other text', async () => {
    let failing = true
    const { sent } = deckApi([], () => {
      if (failing) throw new Error('offline')
      return undefined
    })
    const { user } = await openDeck()

    await type(user, '猫', 'cat')
    await user.click(button('Add card'))
    expect(await screen.findByRole('alert')).toHaveTextContent(ADVICE)
    expect(newFront()).toHaveValue('猫')
    await user.click(button('Add card'))
    await screen.findByRole('alert')
    await type(user, '猫', 'a cat')
    await user.click(button('Add card'))
    await screen.findByRole('alert')
    // Back to the first text.
    failing = false
    await type(user, '猫', 'cat')
    await user.click(button('Add card'))
    await waitFor(() => expect(newFront()).toHaveValue(''))
    // The same text once more is a new card.
    await type(user, '猫', 'cat')
    await user.click(button('Add card'))
    await waitFor(() => expect(fronts()).toHaveLength(2))

    const [first, again, changed, back, fresh] = requestIds(sent)
    expect(again).toBe(first)
    expect(back).toBe(first)
    expect(new Set([first, changed, fresh]).size).toBe(3)
  })

  it('shows one card when the lost one is already in the list', async () => {
    let stored = [dog]
    let refresh: Promise<Reply> | undefined
    let sent = 0
    mockApi((op) => {
      if (op.name === 'Cards') return refresh ?? { data: { cards: stored } }
      if (op.name === 'Decks') return { data: { decks: [{ id: 'd1', name: 'Animals', cardCount: 1 }] } }
      if (op.name === 'StudyStats') return studyStats(1)
      if (++sent === 1) {
        // The API saves the card, but its reply is lost.
        stored = [dog, cat]
        throw new Error('offline')
      }
      // Hold the refresh, which would hide a card shown twice.
      refresh = deferred<Reply>().promise
      return { data: { createCard: cat } }
    })
    const { user } = await openDeck()
    await type(user, '猫', 'cat')
    await user.click(button('Add card'))
    await screen.findByRole('alert')
    window.dispatchEvent(new Event('visibilitychange'))
    await waitFor(() => expect(fronts()).toEqual(['猫', '犬']))

    await user.click(button('Add card'))

    await waitFor(() => expect(notice()).toHaveTextContent('Added 猫.'))
    expect(fronts()).toEqual(['猫', '犬'])
  })

  it('gives no such advice when the API refused the card', async () => {
    deckApi([], () => apiError('BAD_USER_INPUT', 'Too long.'))
    const { user } = await openDeck()

    await type(user, '猫', 'cat')
    await user.click(button('Add card'))

    expect((await screen.findByRole('alert')).textContent).toBe('Too long.')
  })

  // covers: spec 0006 AC-15 too
  it('gives up after 30 seconds, in both forms and in the dialog', async () => {
    const limits: { ms: number; stop: AbortController }[] = []
    vi.spyOn(AbortSignal, 'timeout').mockImplementation((ms) => {
      const stop = new AbortController()
      limits.push({ ms, stop })
      return stop.signal
    })
    deckApi([cat], () => deferred<Reply>().promise)
    const { user } = await openDeck()

    await type(user, '犬', 'dog')
    await user.click(button('Add card'))
    act(() => limits[0].stop.abort())
    expect(await screen.findByRole('alert')).toHaveTextContent(ADVICE)
    expect(newFront()).not.toHaveAttribute('readonly')

    await user.click(button('Delete 猫 (cat)'))
    await user.click(dialog().getByRole('button', { name: 'Delete' }))
    act(() => limits[1].stop.abort())
    expect(await dialog().findByRole('alert')).toHaveTextContent('Could not reach the server')
    expect(dialog().getByRole('button', { name: 'Delete' })).toHaveAttribute('aria-disabled', 'false')

    await user.click(dialog().getByRole('button', { name: 'Cancel' }))
    await user.click(button('Edit 猫 (cat)'))
    await user.type(editFront(), '!')
    await user.click(button('Save'))
    act(() => limits[2].stop.abort())
    expect(await screen.findByRole('button', { name: 'Save' })).toHaveAttribute('aria-disabled', 'false')
    expect(editFront()).toHaveValue('猫!')
    // Only a new card can end up in the deck twice.
    expect(screen.getAllByRole('alert').at(-1)).not.toHaveTextContent(ADVICE)

    expect(limits.map(({ ms }) => ms)).toEqual([30_000, 30_000, 30_000])
  })
})

// covers: spec 0006 AC-2
describe('a held Enter', () => {
  // True when the browser would add a line.
  const press = (on: Element, how: object = {}) => fireEvent.keyDown(on, { key: 'Enter', ...how })
  const held = { repeat: true }

  it('adds lines in the field where you pressed it', async () => {
    deckApi([])
    await openDeck()

    expect(press(newFront())).toBe(true)
    expect(press(newFront(), held)).toBe(true)
  })

  it('adds none in Front after it pressed Add card', async () => {
    deckApi([])
    await openDeck()
    // An earlier Enter in Front doesn't count.
    press(newFront())
    fireEvent.keyUp(newFront(), { key: 'Enter' })

    press(button('Add card'))

    expect(press(newFront(), held)).toBe(false)
  })

  it('adds none after Ctrl+Enter, when you let go of Ctrl first', async () => {
    deckApi([])
    await openDeck()

    press(newFront(), { ctrlKey: true })

    expect(press(newFront(), held)).toBe(false)
  })

  it('adds none in the edit form that it opened', async () => {
    deckApi([cat])
    const { user } = await openDeck()

    await user.click(button('Edit 猫 (cat)'))

    expect(press(editFront(), held)).toBe(false)
  })
})

// covers: spec 0006 AC-6
describe('repeating a card that was saved', () => {
  it('keeps its place in the list, also before the refresh', async () => {
    const server = deckApi([cat, dog], () => ({ data: { createCard: cat } }))
    const { user } = await openDeck()
    // No refresh works from here on, so the list is what the reply made of it.
    Object.defineProperty(server, 'cards', {
      get: () => {
        throw new Error('offline')
      },
    })

    await type(user, '猫', 'cat')
    await user.click(button('Add card'))

    await waitFor(() => expect(notice()).toHaveTextContent('Added 猫.'))
    expect(fronts()).toEqual(['犬', '猫'])
  })

  it('has a request ID on a page without HTTPS too', async () => {
    // Browsers leave randomUUID out there.
    vi.stubGlobal('crypto', { getRandomValues: crypto.getRandomValues.bind(crypto) })
    const server = deckApi([])
    const { user } = await openDeck()

    await type(user, '猫', 'cat')
    await user.click(button('Add card'))

    await waitFor(() => expect(notice()).toHaveTextContent('Added 猫.'))
    expect(requestIds(server.sent)[0]).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/)
  })
})

// covers: spec 0006 AC-17
describe('the success message', () => {
  it('names the card, stays while you type, and goes with your next action', async () => {
    deckApi([cat])
    const { user } = await openDeck()
    expect(notice()).toBeEmptyDOMElement()

    await type(user, '犬', 'dog')
    await user.click(button('Add card'))
    await waitFor(() => expect(notice()).toHaveTextContent('Added 犬.'))
    await user.type(newFront(), 'x')
    expect(notice()).toHaveTextContent('Added 犬.')

    await user.click(button('Edit 猫 (cat)'))
    expect(notice()).toBeEmptyDOMElement()
    await user.type(editFront(), '!')
    await user.click(button('Save'))
    await waitFor(() => expect(notice()).toHaveTextContent('Saved 猫!.'))

    await user.click(button('Delete 猫! (cat)'))
    expect(notice()).toBeEmptyDOMElement()
    await user.click(dialog().getByRole('button', { name: 'Delete' }))
    await waitFor(() => expect(notice()).toHaveTextContent('Deleted 猫!.'))

    await user.type(searchField(), 'z')
    expect(notice()).toBeEmptyDOMElement()
  })

  it('goes when you cancel an edit', async () => {
    deckApi([cat])
    const { user } = await openDeck()
    await user.click(button('Edit 猫 (cat)'))
    await type(user, '犬', 'dog')
    await user.click(button('Add card'))
    await waitFor(() => expect(notice()).toHaveTextContent('Added 犬.'))

    await user.click(button('Cancel'))

    expect(notice()).toBeEmptyDOMElement()
  })

  it('goes when you show more cards', async () => {
    deckApi(manyCards(60))
    const { user } = await openDeck()
    await type(user, '犬', 'dog')
    await user.click(button('Add card'))
    await waitFor(() => expect(notice()).toHaveTextContent('Added 犬.'))

    await user.click(await screen.findByRole('button', { name: 'Show 11 more' }))

    expect(notice()).toBeEmptyDOMElement()
  })

  it('is emptied in between, so the same card twice is read twice', async () => {
    deckApi([])
    const { user } = await openDeck()
    const texts: string[] = []
    new MutationObserver(() => texts.push(announcedNotice().textContent)).observe(announcedNotice(), {
      childList: true,
      subtree: true,
    })

    for (let cards = 1; cards <= 2; cards++) {
      await type(user, '猫', 'cat')
      await user.click(button('Add card'))
      await waitFor(() => expect(fronts()).toHaveLength(cards))
      await waitFor(() => expect(announcedNotice()).toHaveTextContent('Added 猫.'))
    }

    expect(texts).toEqual(['Added 猫.', '', 'Added 猫.'])
  })

  // Edge doesn't report a change made while the dialog closes, and Narrator can
  // skip one that comes with a move of focus.
  it.each(['add', 'delete'])('is announced only after focus has moved: %s', async (action) => {
    deckApi([cat, dog])
    const { user } = await openDeck()

    if (action === 'add') {
      await type(user, '鳥', 'bird')
      await user.click(button('Add card'))
    } else {
      await user.click(button('Delete 犬 (dog)'))
      await user.click(dialog().getByRole('button', { name: 'Delete' }))
    }

    const text = action === 'add' ? 'Added 鳥.' : 'Deleted 犬.'
    await waitFor(() => expect(notice()).toHaveTextContent(text))
    expect(action === 'add' ? newFront() : button('Delete 猫 (cat)')).toHaveFocus()
    expect(announcedNotice()).toBeEmptyDOMElement()
    await waitFor(() => expect(announcedNotice()).toHaveTextContent(text))
  })

  it('cuts a long front', async () => {
    deckApi([])
    const { user } = await openDeck()

    await type(user, '長'.repeat(31), 'long')
    await user.click(button('Add card'))

    await waitFor(() => expect(notice()).toHaveTextContent(`Added ${'長'.repeat(30)}….`))
  })
})
