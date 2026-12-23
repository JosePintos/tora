import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { apiError, deferred, mockApi, type Operation, type Reply } from '../test/api'
import { DeckScreen } from './DeckScreen'

const cat = { id: 'c1', front: '猫', back: 'cat' }
const dog = { id: 'c2', front: '犬', back: 'dog' }

// api lists two cards and answers every other operation with `reply`.
function api(reply: (op: Operation) => Reply | Promise<Reply>): Operation[] {
  return mockApi((op) => (op.name === 'Cards' ? { data: { cards: [cat, dog] } } : reply(op)))
}

async function renderDeck() {
  const props = { onBack: vi.fn(), onCountsChanged: vi.fn(), onUnauthenticated: vi.fn() }
  render(<DeckScreen deck={{ id: 'd1', name: 'Animals' }} {...props} />)
  await screen.findByRole('cell', { name: '猫' })
  return props
}

function answerConfirm(answer: boolean) {
  const confirm = vi.fn(() => answer)
  vi.stubGlobal('confirm', confirm)
  return confirm
}

const mutations = (sent: Operation[]) => sent.filter((op) => op.name !== 'Cards')
// The New card form has the same two labels; the edit form comes first.
const editFront = () => screen.getAllByLabelText('Front')[0]

describe('DeckScreen', () => {
  it('adds a card and clears the form', async () => {
    const user = userEvent.setup()
    const sent = api(() => ({ data: { createCard: { id: 'c3', front: '鳥', back: 'bird' } } }))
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
      const sent = api(() => ({ data: { updateCard: { ...cat, front: '子猫' } } }))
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
      api(() => apiError('NOT_FOUND', 'card not found'))
      await renderDeck()

      await user.click(screen.getByRole('button', { name: 'Edit 猫 (cat)' }))
      await user.type(editFront(), '!')
      await user.click(screen.getByRole('button', { name: 'Save' }))

      expect(await screen.findByRole('alert')).toHaveTextContent('This card was deleted')
      expect(editFront()).toHaveValue('猫!')

      await user.click(screen.getByRole('button', { name: 'Cancel' }))

      expect(screen.queryByRole('cell', { name: '猫' })).not.toBeInTheDocument()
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
      const { onUnauthenticated } = await renderDeck()

      await user.click(screen.getByRole('button', { name: 'Edit 猫 (cat)' }))
      await user.click(screen.getByRole('button', { name: 'Save' }))

      await waitFor(() => expect(onUnauthenticated).toHaveBeenCalledTimes(1))
    })
  })

  // You click, then start typing elsewhere before the server answers.
  it.each([
    { action: 'delete', reply: { data: { deleteCard: 'c1' } } },
    { action: 'edit', reply: { data: { updateCard: { ...cat, back: 'kitty' } } } },
  ])('does not steal focus when a slow $action finishes while you type', async ({ action, reply }) => {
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

    pending.resolve(reply)
    await waitFor(() => expect(screen.queryByRole('cell', { name: 'cat' })).not.toBeInTheDocument())
    if (action === 'edit') await screen.findByRole('cell', { name: 'kitty' })

    expect(newCardFront).toHaveFocus()
    expect(newCardFront).toHaveValue('鳥')
  })

  it('names buttons by both sides and cuts long text', async () => {
    mockApi(() => ({
      data: {
        cards: [
          { id: 'a', front: '橋', back: 'bridge' },
          { id: 'b', front: '橋', back: '長'.repeat(31) },
        ],
      },
    }))
    render(
      <DeckScreen
        deck={{ id: 'd1', name: 'Animals' }}
        onBack={vi.fn()}
        onCountsChanged={vi.fn()}
        onUnauthenticated={vi.fn()}
      />,
    )

    expect(await screen.findByRole('button', { name: 'Edit 橋 (bridge)' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: `Edit 橋 (${'長'.repeat(30)}…)` })).toBeInTheDocument()
  })

  describe('deleting a card', () => {
    it('asks first, then removes the card', async () => {
      const user = userEvent.setup()
      const confirm = answerConfirm(true)
      const sent = api(() => ({ data: { deleteCard: 'c1' } }))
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
      api(() => apiError('NOT_FOUND', 'card not found'))
      await renderDeck()

      await user.click(screen.getByRole('button', { name: 'Delete 猫 (cat)' }))

      await waitFor(() => expect(screen.queryByRole('cell', { name: '猫' })).not.toBeInTheDocument())
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    })

    it('reports an expired session and keeps the card', async () => {
      const user = userEvent.setup()
      answerConfirm(true)
      api(() => apiError('UNAUTHENTICATED'))
      const { onUnauthenticated } = await renderDeck()

      await user.click(screen.getByRole('button', { name: 'Delete 猫 (cat)' }))

      await waitFor(() => expect(onUnauthenticated).toHaveBeenCalledTimes(1))
      expect(screen.getByRole('cell', { name: '猫' })).toBeInTheDocument()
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

  describe('telling the header that the counts changed', () => {
    it('reports an added card', async () => {
      const user = userEvent.setup()
      api(() => ({ data: { createCard: { id: 'c3', front: '鳥', back: 'bird' } } }))
      const { onCountsChanged } = await renderDeck()

      await user.type(screen.getByLabelText('Front'), '鳥')
      await user.type(screen.getByLabelText('Back'), 'bird')
      await user.click(screen.getByRole('button', { name: 'Add card' }))
      await screen.findByRole('cell', { name: '鳥' })

      expect(onCountsChanged).toHaveBeenCalledTimes(1)
    })

    it('reports a deleted card', async () => {
      const user = userEvent.setup()
      answerConfirm(true)
      api(() => ({ data: { deleteCard: 'c1' } }))
      const { onCountsChanged } = await renderDeck()

      await user.click(screen.getByRole('button', { name: 'Delete 猫 (cat)' }))
      await waitFor(() => expect(screen.queryByRole('cell', { name: '猫' })).not.toBeInTheDocument())

      expect(onCountsChanged).toHaveBeenCalledTimes(1)
    })

    it('reports a card that was already deleted elsewhere', async () => {
      const user = userEvent.setup()
      answerConfirm(true)
      api(() => apiError('NOT_FOUND', 'card not found'))
      const { onCountsChanged } = await renderDeck()

      await user.click(screen.getByRole('button', { name: 'Delete 猫 (cat)' }))
      await waitFor(() => expect(screen.queryByRole('cell', { name: '猫' })).not.toBeInTheDocument())

      expect(onCountsChanged).toHaveBeenCalledTimes(1)
    })

    it('reports nothing when a delete fails', async () => {
      const user = userEvent.setup()
      answerConfirm(true)
      api(() => apiError('INTERNAL_SERVER_ERROR'))
      const { onCountsChanged } = await renderDeck()

      await user.click(screen.getByRole('button', { name: 'Delete 猫 (cat)' }))
      await screen.findByRole('alert')

      expect(onCountsChanged).not.toHaveBeenCalled()
    })
  })
})
