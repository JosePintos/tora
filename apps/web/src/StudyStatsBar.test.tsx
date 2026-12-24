import { QueryClientProvider } from '@tanstack/react-query'
import { act, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ReactNode } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { createQueryClient, refresh } from './api/queryClient'
import { studyStatsKey } from './api/study'
import { StudyStatsBar } from './StudyStatsBar'
import { apiError, deferred, mockApi, type Reply } from './test/api'

function stats(dueNow: number): Reply {
  return {
    data: {
      studyStats: {
        dueNow,
        newLeftToday: 0,
        reviewedToday: 0,
        cardsByState: { new: 0, learning: 0, review: 0, relearning: 0 },
      },
    },
  }
}

// renderBar returns a function that refreshes the counts, as an answer does.
function renderBar(beside?: ReactNode) {
  const client = createQueryClient()
  render(
    <QueryClientProvider client={client}>
      <StudyStatsBar />
      {beside}
    </QueryClientProvider>,
  )
  return () => act(() => void refresh(client, studyStatsKey))
}

describe('StudyStatsBar', () => {
  it('says it is loading until the first counts arrive', async () => {
    const pending = deferred<Reply>()
    mockApi(() => pending.promise)
    renderBar()

    expect(screen.getByText('Loading your counts…')).toBeInTheDocument()

    pending.resolve(stats(3))
    expect(await screen.findByText('Due now: 3')).toBeInTheDocument()
    expect(screen.queryByText('Loading your counts…')).not.toBeInTheDocument()
  })

  it('shows zeros, not an empty header, to a user with no cards', async () => {
    mockApi(() => stats(0))
    renderBar()

    const list = await screen.findByRole('list', { name: 'Study stats' })

    expect(within(list).getAllByRole('listitem').map((item) => item.textContent)).toEqual([
      'Due now: 0',
      'New left today: 0',
      'Reviewed today: 0',
      'All cards: 0 new, 0 learning, 0 review, 0 relearning',
    ])
  })

  it('replaces the counts with the error when a refresh fails, so you never trust old numbers', async () => {
    const replies = [stats(3), apiError('INTERNAL_SERVER_ERROR', 'internal server error')]
    mockApi(() => replies.shift()!)
    const refreshCounts = renderBar()
    await screen.findByText('Due now: 3')

    refreshCounts()

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load your counts: internal server error")
    expect(screen.queryByText('Due now: 3')).not.toBeInTheDocument()
  })

  it('recovers from an error on the next refresh, without pressing the button', async () => {
    const replies = [apiError('INTERNAL_SERVER_ERROR'), stats(2)]
    mockApi(() => replies.shift()!)
    const refreshCounts = renderBar()
    await screen.findByRole('alert')

    refreshCounts()

    expect(await screen.findByText('Due now: 2')).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('can be reloaded with the keyboard alone after an error', async () => {
    const user = userEvent.setup()
    const replies = [apiError('INTERNAL_SERVER_ERROR'), stats(1)]
    mockApi(() => replies.shift()!)
    renderBar()
    await screen.findByRole('alert')

    await user.tab()
    expect(screen.getByRole('button', { name: 'Reload counts' })).toHaveFocus()
    await user.keyboard('{Enter}')

    expect(await screen.findByText('Due now: 1')).toBeInTheDocument()
    // The button is gone: focus goes to the counts, not to the page.
    expect(screen.getByRole('list', { name: 'Study stats' })).toHaveFocus()
  })

  it('shows that it is reloading, sends one request for two clicks, and reports a second failure', async () => {
    const user = userEvent.setup()
    const pending = deferred<Reply>()
    const replies: (Reply | Promise<Reply>)[] = [apiError('INTERNAL_SERVER_ERROR', 'it broke'), pending.promise]
    const sent = mockApi(() => replies.shift()!)
    renderBar()
    await screen.findByRole('alert')

    await user.dblClick(screen.getByRole('button', { name: 'Reload counts' }))

    expect(screen.getByRole('status')).toHaveTextContent('Loading your counts…')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(sent).toHaveLength(2)

    pending.resolve(apiError('INTERNAL_SERVER_ERROR', 'it broke again'))
    expect(await screen.findByRole('alert')).toHaveTextContent('it broke again')
    expect(screen.getByRole('button', { name: 'Reload counts' })).toHaveFocus()
  })

  it('does not take focus if you moved on while it was reloading', async () => {
    const user = userEvent.setup()
    const pending = deferred<Reply>()
    const replies: (Reply | Promise<Reply>)[] = [apiError('INTERNAL_SERVER_ERROR'), pending.promise]
    mockApi(() => replies.shift()!)
    renderBar(<input aria-label="Name" />)
    await user.click(await screen.findByRole('button', { name: 'Reload counts' }))
    await user.click(screen.getByLabelText('Name'))

    pending.resolve(stats(1))
    await screen.findByText('Due now: 1')

    expect(screen.getByLabelText('Name')).toHaveFocus()
  })

  // covers: AC-10. After a failed first load, the query itself forgets the error.
  it('keeps the error and the button during a refresh you did not ask for', async () => {
    const pending = deferred<Reply>()
    const replies: (Reply | Promise<Reply>)[] = [apiError('INTERNAL_SERVER_ERROR', 'it broke'), pending.promise]
    const sent = mockApi(() => replies.shift()!)
    const refreshCounts = renderBar()
    await screen.findByRole('alert')

    refreshCounts()
    await vi.waitFor(() => expect(sent).toHaveLength(2))

    expect(screen.getByRole('alert')).toHaveTextContent('it broke')
    expect(screen.getByRole('button', { name: 'Reload counts' })).toBeInTheDocument()
    pending.resolve(stats(4))
    expect(await screen.findByText('Due now: 4')).toBeInTheDocument()
  })
})
