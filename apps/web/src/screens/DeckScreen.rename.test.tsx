import { act, fireEvent, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { apiError, count, deferred, mockApi, studyStats, type Reply } from '../test/api'
import { renderApp } from '../test/app'
import { announcedNotice, button, cat, deckApi, mutations, newFront, notice, openDeck } from '../test/deck'

const field = () => screen.getByRole('textbox', { name: 'Deck name' })
const title = (name: string) => screen.findByRole('heading', { level: 1, name })
const renamed = (name: string): Reply => ({ data: { renameDeck: { id: 'd1', name, cardCount: 1 } } })

afterEach(() => vi.restoreAllMocks())

describe('renaming a deck', () => {
  it('starts from the current name, saves it and shows it everywhere', async () => {
    const { sent } = deckApi([cat])
    const { user } = await openDeck()

    await user.click(button('Rename deck'))
    expect(field()).toHaveFocus()
    expect(field()).toHaveValue('Animals')
    await user.clear(field())
    await user.type(field(), 'Pets{Enter}')

    expect(await title('Pets')).toBeInTheDocument()
    expect(document.title).toBe('Pets · Tora')
    expect(notice()).toHaveTextContent('Renamed the deck to Pets.')
    await waitFor(() => expect(announcedNotice()).toHaveTextContent('Renamed the deck to Pets.'))
    expect(button('Rename deck')).toHaveFocus()
    expect(mutations(sent)).toEqual([{ name: 'RenameDeck', variables: { input: { deckId: 'd1', name: 'Pets' } } }])
    await waitFor(() => expect(count(sent, 'Decks')).toBe(2))

    await user.click(screen.getByRole('link', { name: '← All decks' }))
    expect(await screen.findByRole('link', { name: 'Pets' })).toHaveAttribute('href', '/decks/d1')
  })

  it('changes nothing when you cancel, and starts again from the current name', async () => {
    const { sent } = deckApi([cat])
    const { user } = await openDeck()

    await user.click(button('Rename deck'))
    await user.type(field(), 'x')
    await user.click(button('Cancel'))

    expect(button('Rename deck')).toHaveFocus()
    expect(mutations(sent)).toEqual([])
    await user.click(button('Rename deck'))
    expect(field()).toHaveValue('Animals')
  })

  it.each([
    ['BAD_USER_INPUT', 'deck name cannot exceed 100 characters'],
    ['NOT_FOUND', 'deck not found'],
  ])('shows the error and keeps your text: %s', async (code, message) => {
    deckApi([cat], () => apiError(code, message))
    const { user } = await openDeck()

    await user.click(button('Rename deck'))
    await user.type(field(), '!')
    await user.click(button('Save'))

    expect(await screen.findByRole('alert')).toHaveTextContent(message)
    expect(field()).toHaveValue('Animals!')
    expect(button('Save')).toHaveFocus()
    expect(await title('Animals')).toBeInTheDocument()
  })

  it('locks the form while it saves, and does not steal focus if you moved on', async () => {
    const reply = deferred<Reply>()
    const { sent } = deckApi([cat], () => reply.promise)
    const { user } = await openDeck()

    await user.click(button('Rename deck'))
    await user.dblClick(button('Save'))
    expect(button('Saving…')).toHaveAttribute('aria-disabled', 'true')
    expect(field()).toHaveAttribute('readonly')
    await user.click(button('Cancel'))
    expect(field()).toBeInTheDocument()
    expect(mutations(sent)).toHaveLength(1)

    await user.type(newFront(), '鳥')
    reply.resolve(renamed('Pets'))

    expect(await title('Pets')).toBeInTheDocument()
    expect(newFront()).toHaveFocus()
    expect(newFront()).toHaveValue('鳥')
  })

  it('ignores a held Enter in the field and on the button', async () => {
    deckApi([cat])
    const { user } = await openDeck()

    // fireEvent returns false when the key's default action was prevented.
    expect(fireEvent.keyDown(button('Rename deck'), { key: 'Enter', repeat: true })).toBe(false)
    await user.click(button('Rename deck'))
    expect(fireEvent.keyDown(field(), { key: 'Enter', repeat: true })).toBe(false)
    expect(fireEvent.keyDown(field(), { key: 'Enter' })).toBe(true)
  })

  it('has no button while the name is unknown', async () => {
    mockApi((op) => {
      if (op.name === 'Cards') return { data: { cards: [cat] } }
      return op.name === 'Decks' ? apiError('RATE_LIMITED', 'Slow down.') : studyStats(1)
    })
    renderApp('/decks/d1')

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load the deck's name")
    expect(screen.queryByRole('button', { name: 'Rename deck' })).not.toBeInTheDocument()
  })

  it('works with only the keyboard', async () => {
    const { sent } = deckApi([cat])
    const { user } = await openDeck()

    button('Rename deck').focus()
    await user.keyboard('{Enter}')
    expect(field()).toHaveFocus()
    await user.tab()
    expect(button('Save')).toHaveFocus()
    await user.tab()
    expect(button('Cancel')).toHaveFocus()
    await user.keyboard('{Enter}')

    expect(button('Rename deck')).toHaveFocus()
    expect(mutations(sent)).toEqual([])
  })

  it('does not send an empty name', async () => {
    const { sent } = deckApi([cat])
    const { user } = await openDeck()

    await user.click(button('Rename deck'))
    await user.clear(field())
    await user.click(button('Save'))

    expect(field()).toBeInvalid()
    expect(mutations(sent)).toEqual([])
  })

  it('gives up after 30 seconds without a reply, and saves when you try again', async () => {
    const timer = new AbortController()
    const timeout = vi.spyOn(AbortSignal, 'timeout').mockReturnValue(timer.signal)
    let attempts = 0
    const { sent } = deckApi([cat], () => (++attempts === 1 ? deferred<Reply>().promise : undefined))
    const { user } = await openDeck()

    await user.click(button('Rename deck'))
    await user.clear(field())
    await user.type(field(), 'Pets{Enter}')
    expect(button('Saving…')).toBeInTheDocument()
    expect(timeout).toHaveBeenCalledWith(30_000)
    act(() => timer.abort())

    expect(await screen.findByRole('alert')).toHaveTextContent('Could not reach the server')
    expect(field()).toHaveValue('Pets')
    // It is never sent again by itself.
    expect(mutations(sent)).toHaveLength(1)

    timeout.mockReturnValue(new AbortController().signal)
    await user.click(button('Save'))

    expect(await title('Pets')).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(mutations(sent)).toHaveLength(2)
  })

  it('forgets an error once you cancel', async () => {
    deckApi([cat], () => apiError('BAD_USER_INPUT', 'deck name cannot be empty'))
    const { user } = await openDeck()

    await user.click(button('Rename deck'))
    await user.clear(field())
    await user.type(field(), ' {Enter}')
    await screen.findByRole('alert')
    await user.click(button('Cancel'))
    await user.click(button('Rename deck'))

    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(field()).toHaveValue('Animals')
  })

  it('shows the new name in the list when you leave before it saved', async () => {
    const reply = deferred<Reply>()
    let asked = 0
    mockApi((op) => {
      if (op.name === 'Cards') return { data: { cards: [cat] } }
      if (op.name === 'StudyStats') return studyStats(1)
      if (op.name === 'RenameDeck') return reply.promise
      // Only the first list arrives, so the new name can't come from a refresh.
      if (++asked > 1) return deferred<Reply>().promise
      const animals = { id: 'd1', name: 'Animals', cardCount: 1 }
      return { data: { decks: [animals, { id: 'd2', name: 'Plants', cardCount: 0 }] } }
    })
    const { user } = await openDeck()

    await user.click(button('Rename deck'))
    await user.click(button('Save'))
    await user.click(screen.getByRole('link', { name: '← All decks' }))
    expect(await screen.findByRole('link', { name: 'Animals' })).toBeInTheDocument()
    reply.resolve(renamed('Pets'))

    expect(await screen.findByRole('link', { name: 'Pets' })).toHaveAttribute('href', '/decks/d1')
    expect(screen.getByRole('link', { name: 'Plants' })).toHaveAttribute('href', '/decks/d2')
    expect(screen.queryByRole('link', { name: 'Animals' })).not.toBeInTheDocument()
  })

  it('cuts a long name in the message, which goes away at your next action', async () => {
    deckApi([cat])
    const { user } = await openDeck()

    await user.click(button('Rename deck'))
    await user.clear(field())
    await user.type(field(), `${'漢'.repeat(31)}{Enter}`)

    expect(await title('漢'.repeat(31))).toBeInTheDocument()
    expect(notice()).toHaveTextContent(`Renamed the deck to ${'漢'.repeat(30)}….`)
    await user.click(button('Rename deck'))
    expect(notice()).toBeEmptyDOMElement()
  })
})
