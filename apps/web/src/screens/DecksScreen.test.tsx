import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { apiError, deferred, mockApi, type Reply } from '../test/api'
import { DecksScreen } from './DecksScreen'

function renderDecks() {
  const props = { onOpenDeck: vi.fn(), onStudy: vi.fn(), onUnauthenticated: vi.fn() }
  render(<DecksScreen {...props} />)
  return props
}

// Only the Study now entry point changed in this branch, so only it is tested here.
describe('DecksScreen: Study now', () => {
  it('starts a study session when you press Study now', async () => {
    const user = userEvent.setup()
    mockApi(() => ({ data: { decks: [{ id: 'd1', name: 'Kana', cardCount: 3 }] } }))
    const { onStudy, onOpenDeck } = renderDecks()
    await screen.findByRole('button', { name: 'Kana' })

    await user.click(screen.getByRole('button', { name: 'Study now' }))

    expect(onStudy).toHaveBeenCalledTimes(1)
    expect(onOpenDeck).not.toHaveBeenCalled()
  })

  it('offers Study now while the decks are still loading', () => {
    const pending = deferred<Reply>()
    mockApi(() => pending.promise)

    renderDecks()

    expect(screen.getByText('Loading decks…')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Study now' })).toBeEnabled()
  })

  it('offers Study now even when the decks failed to load', async () => {
    mockApi(() => apiError('INTERNAL_SERVER_ERROR', 'Something broke.'))

    renderDecks()

    expect(await screen.findByRole('alert')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Study now' })).toBeInTheDocument()
  })
})
