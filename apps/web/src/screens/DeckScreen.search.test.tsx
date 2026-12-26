import { act, fireEvent, screen, waitFor } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { startSession } from '../api/session'
import { apiError, deferred, type Reply } from '../test/api'
import {
  bird,
  button,
  cat,
  deckApi,
  dialog,
  dog,
  editFront,
  fronts,
  manyCards,
  matchNews,
  newBack,
  newFront,
  notice,
  openDeck,
  searchField,
} from '../test/deck'

const pause = (ms: number) => act(() => new Promise((resolve) => setTimeout(resolve, ms)))
const NOT_SHOWN = "It isn't shown, because it doesn't match your search."
const neko = { id: 'c9', front: 'ネコ', back: 'cat' }

// covers: spec 0006 AC-7, AC-9
describe('searching', () => {
  it('finds a card by romaji, counts, and starts over with Clear search', async () => {
    deckApi([neko, dog])
    const { user } = await openDeck()
    expect(screen.queryByRole('button', { name: 'Clear search' })).not.toBeInTheDocument()

    await user.type(searchField(), 'neko')
    expect(fronts()).toEqual(['ネコ'])
    expect(screen.getByText('1 of 2 cards')).toBeInTheDocument()

    await user.click(button('Clear search'))
    expect(fronts()).toEqual(['犬', 'ネコ'])
    expect(searchField()).toHaveValue('')
    expect(searchField()).toHaveFocus()
  })

  it('says when nothing matches', async () => {
    deckApi([cat, dog])
    const { user } = await openDeck()

    await user.type(searchField(), 'zebra')

    expect(screen.getByText('No cards match your search.')).toBeInTheDocument()
    expect(fronts()).toEqual([])
    await waitFor(() => expect(matchNews()).toHaveTextContent('No cards match your search.'))
  })

  it('reads the number of matches only after you stop typing', async () => {
    const server = deckApi([cat, dog])
    const { user } = await openDeck('?q=cat')
    await pause(800)
    expect(matchNews()).toBeEmptyDOMElement()

    await user.clear(searchField())
    await user.type(searchField(), 'dog')
    expect(matchNews()).toBeEmptyDOMElement()
    await waitFor(() => expect(matchNews()).toHaveTextContent('1 of 2 cards'))

    // A card added later changes the count on the page, not what is read out.
    server.cards = [cat, dog]
    await user.type(newFront(), 'dog 2')
    await user.type(newBack(), 'dog')
    await user.click(button('Add card'))
    await screen.findByText('2 of 3 cards')
    expect(matchNews()).toHaveTextContent('1 of 2 cards')
  })

  it('ignores a search of only spaces', async () => {
    deckApi([cat, dog])
    const { user, query } = await openDeck()

    await user.type(searchField(), '  ')
    await pause(400)

    expect(screen.getByText('2 cards')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Clear search' })).not.toBeInTheDocument()
    expect(query()).toBe('')
  })
})

// covers: spec 0006 AC-10
describe('the search in the address', () => {
  it('fills the field when the page opens, and follows it without a new step for Back', async () => {
    deckApi([neko, dog])
    const { user, router, query } = await openDeck(`?q=${encodeURIComponent('ねこ')}`)
    expect(searchField()).toHaveValue('ねこ')
    expect(fronts()).toEqual(['ネコ'])

    await user.clear(searchField())
    await user.type(searchField(), 'dog')
    await waitFor(() => expect(query()).toBe('?q=dog'))

    expect(router.state.historyAction).toBe('REPLACE')
    expect(searchField()).toHaveFocus()
  })

  it('writes at once when the field loses focus', async () => {
    deckApi([cat])
    const { user, query } = await openDeck()

    await user.type(searchField(), 'cat')
    await user.tab()

    expect(query()).toBe('?q=cat')
  })

  it('is empty after Clear search, also right after you typed', async () => {
    deckApi([cat])
    const { user, query } = await openDeck()

    await user.type(searchField(), 'cat')
    await user.click(button('Clear search'))
    await pause(400)

    expect(searchField()).toHaveValue('')
    expect(query()).toBe('')
  })

  // The click takes focus from the field, which writes the search. The page
  // may not have drawn that yet when Clear search runs.
  it('is empty after a Clear search that comes before the next render', async () => {
    deckApi([cat])
    const { user, query } = await openDeck()
    await user.type(searchField(), 'cat')
    const clear = button('Clear search')

    act(() => {
      fireEvent.blur(searchField())
      fireEvent.click(clear)
    })
    await pause(400)

    expect(searchField()).toHaveValue('')
    expect(query()).toBe('')
  })

  it('does not write on the next page', async () => {
    deckApi([cat])
    const { user, router, address, query } = await openDeck()

    await user.type(searchField(), 'cat')
    await act(() => router.navigate('/decks'))
    await pause(400)

    expect(address()).toBe('/decks')
    expect(query()).toBe('')
  })

  it('comes back with the Back button, in one step', async () => {
    deckApi([cat, dog])
    const { user, router, address } = await openDeck()
    await act(() => router.navigate('/decks'))
    await act(() => router.navigate('/decks/d1'))
    await user.type(await screen.findByRole('searchbox'), 'cat')
    await user.tab()

    await act(() => router.navigate('/'))
    await act(() => router.navigate(-1))
    expect(await screen.findByRole('searchbox')).toHaveValue('cat')
    expect(fronts()).toEqual(['猫'])

    await act(() => router.navigate(-1))
    expect(address()).toBe('/decks')
  })

  it('does not follow you to another deck', async () => {
    deckApi([cat, dog])
    const { router } = await openDeck('?q=cat')

    await act(() => router.navigate('/decks/d2'))

    expect(await screen.findByRole('searchbox')).toHaveValue('')
    expect(fronts()).toEqual(['犬', '猫'])
  })

  it('keeps the search when the session expires', async () => {
    deckApi([cat, dog], () => apiError('UNAUTHENTICATED'))
    const { user } = await openDeck('?q=cat')
    await user.click(button('Delete 猫 (cat)'))
    await user.click(dialog().getByRole('button', { name: 'Delete' }))
    await screen.findByRole('heading', { name: 'Sign in' })

    act(() => startSession('another-token'))

    await screen.findByRole('heading', { name: 'Cards' })
    expect(searchField()).toHaveValue('cat')
  })

  it('is cleared with the last card, so the next one you add shows', async () => {
    deckApi([cat])
    const { user, query } = await openDeck('?q=cat')
    await user.click(button('Delete 猫 (cat)'))
    await user.click(dialog().getByRole('button', { name: 'Delete' }))
    await screen.findByText('This deck has no cards yet.')
    expect(notice()).toHaveTextContent('Deleted 猫.')

    await user.type(newFront(), '犬')
    await user.type(newBack(), 'dog')
    await user.click(button('Add card'))

    await waitFor(() => expect(fronts()).toEqual(['犬']))
    expect(notice()).toHaveTextContent('Added 犬.')
    expect(query()).toBe('')
  })

  it('reads at most 200 characters', async () => {
    deckApi([cat])
    await openDeck(`?q=${'a'.repeat(300)}`)

    expect(searchField()).toHaveValue('a'.repeat(200))
  })
})

// covers: spec 0006 AC-11
describe('a card that the search hides', () => {
  it('says why an added card is not shown', async () => {
    deckApi([cat])
    const { user } = await openDeck('?q=cat')

    await user.type(newFront(), '犬')
    await user.type(newBack(), 'dog')
    await user.click(button('Add card'))

    await waitFor(() => expect(notice()).toHaveTextContent(`Added 犬. ${NOT_SHOWN}`))
    expect(await screen.findByText('1 of 2 cards')).toBeInTheDocument()
    expect(fronts()).toEqual(['猫'])
    expect(searchField()).toHaveValue('cat')
  })

  it('judges an added card by the search as it is when the reply arrives', async () => {
    const reply = deferred<Reply>()
    deckApi([cat], () => reply.promise)
    const { user } = await openDeck()
    await user.type(newFront(), '犬')
    await user.type(newBack(), 'dog')
    await user.click(button('Add card'))
    await user.type(searchField(), 'cat')

    reply.resolve({ data: { createCard: dog } })

    await waitFor(() => expect(notice()).toHaveTextContent(`Added 犬. ${NOT_SHOWN}`))
  })

  it.each([
    { name: 'the next card', cards: [bird, { ...dog, back: 'animal' }, { ...cat, back: 'animal' }], next: 'Edit 犬 (animal)' },
    { name: 'the previous card', cards: [{ ...cat, back: 'animal' }, { ...dog, back: 'animal' }], next: 'Edit 犬 (animal)' },
  ])('moves focus to $name when a saved card leaves', async ({ cards, next }) => {
    deckApi(cards)
    const { user } = await openDeck('?q=animal')
    await user.click(button('Edit 猫 (animal)'))
    const back = screen.getAllByLabelText('Back')[1]
    await user.clear(back)
    await user.type(back, 'pet')
    await user.click(button('Save'))

    await waitFor(() => expect(notice()).toHaveTextContent(`Saved 猫. ${NOT_SHOWN}`))
    expect(fronts()).toEqual(['犬'])
    expect(button(next)).toHaveFocus()
  })

  it('moves focus to the title when no card is left', async () => {
    deckApi([cat, dog])
    const { user } = await openDeck('?q=cat')
    await user.click(button('Edit 猫 (cat)'))
    await user.clear(searchField())
    await user.type(searchField(), 'zebra')
    expect(editFront()).toHaveValue('猫')

    await user.click(button('Cancel'))

    expect(fronts()).toEqual([])
    expect(screen.getByRole('heading', { name: 'Animals' })).toHaveFocus()
  })

  it('judges a saved card by the search as it is when the reply arrives', async () => {
    const reply = deferred<Reply>()
    deckApi([cat, dog], () => reply.promise)
    const { user } = await openDeck('?q=cat')
    await user.click(button('Edit 猫 (cat)'))
    await user.click(button('Save'))
    await user.clear(searchField())
    await user.type(searchField(), 'dog')

    reply.resolve({ data: { updateCard: cat } })

    await waitFor(() => expect(notice()).toHaveTextContent(`Saved 猫. ${NOT_SHOWN}`))
    expect(searchField()).toHaveFocus()
  })

  it('keeps an open form and its text, whatever you search for', async () => {
    deckApi([cat, dog])
    const { user } = await openDeck()
    await user.click(button('Edit 猫 (cat)'))
    await user.type(editFront(), '!')

    await user.type(searchField(), 'dog')
    expect(fronts()).toEqual(['犬', '猫!'])
    expect(screen.getByText('1 of 2 cards')).toBeInTheDocument()

    await user.clear(searchField())
    await user.type(searchField(), 'zebra')
    expect(fronts()).toEqual(['猫!'])
    expect(screen.getByText('No cards match your search.')).toBeInTheDocument()
  })
})

// covers: spec 0006 AC-8, AC-12
describe('a long deck', () => {
  it('shows 50 cards, then 50 more with focus on the first new one', async () => {
    deckApi(manyCards(1000))
    const { user } = await openDeck()
    expect(screen.getByText('1,000 cards')).toBeInTheDocument()
    expect(screen.getByText('Showing 50 of 1,000')).toBeInTheDocument()
    expect(fronts()).toHaveLength(50)

    await user.click(button('Show 50 more'))
    expect(fronts()).toHaveLength(100)
    expect(button('Edit カード950 (number 950)')).toHaveFocus()

    // The oldest card, which was never shown.
    await user.type(searchField(), 'number 1')
    expect(fronts()).toHaveLength(50)
    await user.clear(searchField())
    await user.type(searchField(), 'カード1000')
    expect(fronts()).toEqual(['カード1000'])
  })

  it('moves focus into the form when the first new card is being edited', async () => {
    deckApi(manyCards(120))
    const { user } = await openDeck()
    await user.click(button('Show 50 more'))
    await user.click(button('Edit カード70 (number 70)'))
    // A new search starts at 50 again. The open form is the 51st match.
    await user.type(searchField(), 'number')
    expect(fronts()).toHaveLength(51)

    await user.click(button('Show 50 more'))

    expect(editFront()).toHaveValue('カード70')
    expect(editFront()).toHaveFocus()
  })

  it('offers only what is left', async () => {
    deckApi(manyCards(60))
    const { user } = await openDeck()

    await user.click(button('Show 10 more'))

    expect(fronts()).toHaveLength(60)
    expect(screen.queryByText(/^Showing/)).not.toBeInTheDocument()
  })

  it('shows an open form besides the 50 matches, and keeps its text', async () => {
    deckApi([...manyCards(120), cat])
    const { user } = await openDeck()
    await user.click(button('Edit 猫 (cat)'))
    await user.type(editFront(), '!')
    const kept = () => fronts().filter((front) => front === '猫!').length

    await user.type(searchField(), 'number')
    expect(fronts()).toHaveLength(51)
    expect(screen.getByText('Showing 50 of 120')).toBeInTheDocument()
    expect(kept()).toBe(1)

    await user.click(button('Show 50 more'))
    expect(fronts()).toHaveLength(101)
    expect(kept()).toBe(1)
  })

  it.each(['Save', 'Cancel'])('after %s, a card past the limit gives focus to the previous one', async (action) => {
    deckApi(manyCards(60))
    const { user } = await openDeck()
    await user.click(button('Show 10 more'))
    await user.click(button('Edit カード1 (number 1)'))
    // A new search starts at 50 again, and this one matches every card.
    await user.type(searchField(), 'number')
    expect(fronts()).toHaveLength(51)

    await user.click(button(action))

    await waitFor(() => expect(fronts()).toHaveLength(50))
    expect(button('Edit カード11 (number 11)')).toHaveFocus()
    if (action === 'Save') expect(notice()).toHaveTextContent('Saved カード1. It is further down the list.')
  })
})
