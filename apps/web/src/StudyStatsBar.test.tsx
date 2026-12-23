import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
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

describe('StudyStatsBar', () => {
  it('says it is loading until the first counts arrive', async () => {
    const pending = deferred<Reply>()
    mockApi(() => pending.promise)
    render(<StudyStatsBar version={0} onUnauthenticated={vi.fn()} />)

    expect(screen.getByText('Loading your counts…')).toBeInTheDocument()

    pending.resolve(stats(3))
    expect(await screen.findByText('Due now: 3')).toBeInTheDocument()
    expect(screen.queryByText('Loading your counts…')).not.toBeInTheDocument()
  })

  it('shows zeros, not an empty header, to a user with no cards', async () => {
    mockApi(() => stats(0))
    render(<StudyStatsBar version={0} onUnauthenticated={vi.fn()} />)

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
    const { rerender } = render(<StudyStatsBar version={0} onUnauthenticated={vi.fn()} />)
    await screen.findByText('Due now: 3')

    rerender(<StudyStatsBar version={1} onUnauthenticated={vi.fn()} />)

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load your counts: internal server error")
    expect(screen.queryByText('Due now: 3')).not.toBeInTheDocument()
  })

  it('recovers from an error on the next refresh, without pressing the button', async () => {
    const replies = [apiError('INTERNAL_SERVER_ERROR'), stats(2)]
    mockApi(() => replies.shift()!)
    const onUnauthenticated = vi.fn()
    const { rerender } = render(<StudyStatsBar version={0} onUnauthenticated={onUnauthenticated} />)
    await screen.findByRole('alert')

    rerender(<StudyStatsBar version={1} onUnauthenticated={onUnauthenticated} />)

    expect(await screen.findByText('Due now: 2')).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('can be reloaded with the keyboard alone after an error', async () => {
    const user = userEvent.setup()
    const replies = [apiError('INTERNAL_SERVER_ERROR'), stats(1)]
    mockApi(() => replies.shift()!)
    render(<StudyStatsBar version={0} onUnauthenticated={vi.fn()} />)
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
    render(<StudyStatsBar version={0} onUnauthenticated={vi.fn()} />)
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
    render(
      <>
        <StudyStatsBar version={0} onUnauthenticated={vi.fn()} />
        <input aria-label="Name" />
      </>,
    )
    await user.click(await screen.findByRole('button', { name: 'Reload counts' }))
    await user.click(screen.getByLabelText('Name'))

    pending.resolve(stats(1))
    await screen.findByText('Due now: 1')

    expect(screen.getByLabelText('Name')).toHaveFocus()
  })

  it('does not report an expired session after you signed out', async () => {
    const pending = deferred<Reply>()
    mockApi(() => pending.promise)
    const onUnauthenticated = vi.fn()
    const { unmount } = render(<StudyStatsBar version={0} onUnauthenticated={onUnauthenticated} />)

    unmount()
    pending.resolve(apiError('UNAUTHENTICATED'))
    await new Promise((resolve) => setTimeout(resolve))

    expect(onUnauthenticated).not.toHaveBeenCalled()
  })
})
