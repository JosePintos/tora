import { createEvent, fireEvent, screen, waitFor } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { apiError, deferred, type Reply } from '../test/api'
import { bird, button, cat, deckApi, dialog, dog, editFront, fronts, mutations, notice, openDeck } from '../test/deck'

const inDialog = (name: string) => dialog().getByRole('button', { name })
const title = () => screen.getByRole('heading', { name: 'Animals' })

// covers: spec 0006 AC-14
describe('the dialog', () => {
  it('shows the card and the warning, and opens on Cancel, which sends nothing', async () => {
    const { sent } = deckApi([cat, dog])
    const { user } = await openDeck()

    await user.click(button('Delete 猫 (cat)'))

    expect(dialog().getByText('猫')).toBeInTheDocument()
    expect(dialog().getByText('cat')).toBeInTheDocument()
    expect(screen.getByRole('dialog')).toHaveAccessibleDescription(
      "This also deletes its review history and can't be undone.",
    )
    expect(inDialog('Cancel')).toHaveFocus()

    await user.click(inDialog('Cancel'))
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
    expect(button('Delete 猫 (cat)')).toHaveFocus()
    expect(mutations(sent)).toEqual([])
  })

  it('ignores a held Enter', async () => {
    deckApi([cat])
    const { user } = await openDeck()
    const heldEnterIsStopped = (element: HTMLElement) => {
      const press = createEvent.keyDown(element, { key: 'Enter', repeat: true })
      fireEvent(element, press)
      return press.defaultPrevented
    }

    expect(heldEnterIsStopped(button('Delete 猫 (cat)'))).toBe(true)
    await user.click(button('Delete 猫 (cat)'))
    expect(heldEnterIsStopped(inDialog('Cancel'))).toBe(true)
    expect(heldEnterIsStopped(inDialog('Delete'))).toBe(true)
  })

  // The same handler covers the whole list, which also holds the edit forms.
  it('lets a held Enter add lines in an edit form', async () => {
    deckApi([cat])
    const { user } = await openDeck()
    await user.click(button('Edit 猫 (cat)'))

    fireEvent.keyDown(editFront(), { key: 'Enter' })
    const press = createEvent.keyDown(editFront(), { key: 'Enter', repeat: true })
    fireEvent(editFront(), press)

    expect(press.defaultPrevented).toBe(false)
  })

  it('opens again when you press Delete before the browser reports the close', async () => {
    const { sent } = deckApi([cat])
    const { user } = await openDeck()
    await user.click(button('Delete 猫 (cat)'))

    // Not with user, which would wait: the close event comes after both.
    fireEvent.click(inDialog('Cancel'))
    fireEvent.click(button('Delete 猫 (cat)'))
    await new Promise((resolve) => setTimeout(resolve, 20))

    expect(inDialog('Cancel')).toHaveFocus()
    await user.click(inDialog('Delete'))
    await waitFor(() => expect(notice()).toHaveTextContent('Deleted 猫.'))
    expect(mutations(sent)).toHaveLength(1)
  })

  it('moves focus to the title when the card is gone by the time you cancel', async () => {
    const server = deckApi([cat, dog])
    const { user } = await openDeck()
    await user.click(button('Delete 猫 (cat)'))
    server.cards = [dog]
    window.dispatchEvent(new Event('visibilitychange'))
    await waitFor(() => expect(fronts()).toEqual(['犬']))

    await user.click(inDialog('Cancel'))

    await waitFor(() => expect(title()).toHaveFocus())
  })
})

// covers: spec 0006 AC-15
describe('while the card is being deleted', () => {
  it('stays open and sends one request', async () => {
    const reply = deferred<Reply>()
    const { sent } = deckApi([cat], () => reply.promise)
    const { user } = await openDeck()
    await user.click(button('Delete 猫 (cat)'))

    await user.dblClick(inDialog('Delete'))
    await user.click(inDialog('Cancel'))
    const escape = createEvent('cancel', screen.getByRole('dialog'), { cancelable: true })
    fireEvent(screen.getByRole('dialog'), escape)

    expect(escape.defaultPrevented).toBe(true)
    expect(screen.getByRole('dialog')).toHaveAttribute('closedby', 'none')
    expect(inDialog('Deleting…')).toHaveAttribute('aria-disabled', 'true')
    expect(mutations(sent)).toEqual([{ name: 'DeleteCard', variables: { cardId: 'c1' } }])
  })

  it('shows why it failed, and works on the second try', async () => {
    let failing = true
    deckApi([cat, dog], () => (failing ? apiError('INTERNAL_SERVER_ERROR', 'Something broke.') : undefined))
    const { user } = await openDeck()
    await user.click(button('Delete 猫 (cat)'))
    await user.click(inDialog('Delete'))
    expect(await dialog().findByRole('alert')).toHaveTextContent("Couldn't delete the card: Something broke.")
    expect(fronts()).toEqual(['犬', '猫'])

    failing = false
    await user.click(inDialog('Delete'))

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
    expect(fronts()).toEqual(['犬'])
  })

  it('counts a card already deleted elsewhere as deleted', async () => {
    const server = deckApi([cat, dog], () => {
      server.cards = [dog]
      return apiError('NOT_FOUND', 'card not found')
    })
    const { user } = await openDeck()
    await user.click(button('Delete 猫 (cat)'))
    await user.click(inDialog('Delete'))

    await waitFor(() => expect(notice()).toHaveTextContent('Deleted 猫.'))
    expect(fronts()).toEqual(['犬'])
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })
})

// covers: spec 0006 AC-16. The page shows 鳥, 犬, 猫.
describe('focus after a delete', () => {
  it.each([
    { which: 'the first', target: 'Delete 鳥 (bird)', next: 'Delete 犬 (dog)' },
    { which: 'the last', target: 'Delete 猫 (cat)', next: 'Delete 犬 (dog)' },
    { which: 'one above an open form', target: 'Delete 鳥 (bird)', next: 'Delete 猫 (cat)', edit: 'Edit 犬 (dog)' },
  ])('goes to the closest card: $which', async ({ target, next, edit }) => {
    deckApi([cat, dog, bird])
    const { user } = await openDeck()
    if (edit) await user.click(button(edit))

    await user.click(button(target))
    await user.click(inDialog('Delete'))

    await waitFor(() => expect(screen.queryByRole('button', { name: target })).not.toBeInTheDocument())
    expect(button(next)).toHaveFocus()
  })

  it('goes to the title after the only match, though other cards are left', async () => {
    deckApi([cat, dog])
    const { user } = await openDeck('?q=cat')
    await user.click(button('Delete 猫 (cat)'))
    await user.click(inDialog('Delete'))

    await waitFor(() => expect(fronts()).toEqual([]))
    expect(title()).toHaveFocus()
    expect(screen.getByText('0 of 1 card')).toBeInTheDocument()
  })

  it('goes to the title after the only card', async () => {
    deckApi([cat])
    const { user } = await openDeck()
    await user.click(button('Delete 猫 (cat)'))
    await user.click(inDialog('Delete'))

    await waitFor(() => expect(fronts()).toEqual([]))
    expect(title()).toHaveFocus()
  })
})
