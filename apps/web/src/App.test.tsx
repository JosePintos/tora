import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import App from './App'
import { apiError, deferred, mockApi, type Operation, type Reply } from './test/api'

const decks: Reply = { data: { decks: [{ id: 'd1', name: 'Kana', cardCount: 1 }] } }

const studyQueue: Reply = {
  data: {
    dueCards: { edges: [], pageInfo: { hasNextPage: false } },
    newCards: { edges: [{ node: { card: { id: 'c1', front: 'あ', back: 'a' }, schedule: { state: 'NEW' } } }] },
  },
}

function stats(dueNow: number, newLeftToday: number, reviewedToday: number): Reply {
  return {
    data: {
      studyStats: {
        dueNow,
        newLeftToday,
        reviewedToday,
        cardsByState: { new: 30, learning: 2, review: 5, relearning: 1 },
      },
    },
  }
}

function api(overrides: Partial<Record<string, Reply>> = {}): Operation[] {
  const replies: Record<string, Reply> = {
    Decks: decks,
    StudyQueue: studyQueue,
    StudyStats: stats(3, 17, 4),
    ...overrides,
  }
  return mockApi((op) => replies[op.name] ?? apiError('UNKNOWN', `unexpected ${op.name}`))
}

describe('App: navigating to and from the study screen', () => {
  beforeEach(() => {
    localStorage.setItem('tora.token', 'a-token')
  })

  it('opens the study screen from the deck list', async () => {
    const user = userEvent.setup()
    api()
    render(<App />)

    await user.click(await screen.findByRole('button', { name: 'Study now' }))

    expect(screen.getByRole('heading', { name: 'Study' })).toBeInTheDocument()
    expect(await screen.findByRole('heading', { name: 'あ' })).toBeInTheDocument()
  })

  it('returns to the deck list, fetching it fresh, when you go back', async () => {
    const user = userEvent.setup()
    const sent = api()
    render(<App />)
    await user.click(await screen.findByRole('button', { name: 'Study now' }))
    await screen.findByRole('heading', { name: 'あ' })

    await user.click(screen.getByRole('button', { name: '← All decks' }))

    expect(await screen.findByRole('button', { name: 'Kana' })).toBeInTheDocument()
    expect(sent.filter((op) => op.name === 'Decks')).toHaveLength(2)
  })

  it('signs you out with a notice when the session expires while studying', async () => {
    const user = userEvent.setup()
    api({ StudyQueue: apiError('UNAUTHENTICATED') })
    render(<App />)

    await user.click(await screen.findByRole('button', { name: 'Study now' }))

    expect(await screen.findByRole('status')).toHaveTextContent('Your session has expired. Please sign in again.')
    expect(screen.queryByRole('button', { name: 'Sign out' })).not.toBeInTheDocument()
    expect(localStorage.getItem('tora.token')).toBeNull()
  })
})

describe('App: study stats in the header', () => {
  beforeEach(() => {
    localStorage.setItem('tora.token', 'a-token')
  })

  const statsSent = (sent: Operation[]) => sent.filter((op) => op.name === 'StudyStats')

  it('shows the counts on the deck list', async () => {
    api()
    render(<App />)

    expect(await screen.findByText('Due now: 3')).toBeInTheDocument()
    expect(screen.getByText('New left today: 17')).toBeInTheDocument()
    expect(screen.getByText('Reviewed today: 4')).toBeInTheDocument()
    expect(screen.getByText('All cards: 30 new, 2 learning, 5 review, 1 relearning')).toBeInTheDocument()
  })

  it('does not ask for counts before you sign in', () => {
    localStorage.clear()
    const sent = api()
    render(<App />)

    expect(sent).toEqual([])
  })

  it('updates the counts after an answer, keeping the old ones until the new ones arrive', async () => {
    const user = userEvent.setup()
    const slow = deferred<Reply>()
    let answered = false
    mockApi((op) => {
      if (op.name === 'Decks') return decks
      if (op.name === 'StudyQueue') return studyQueue
      if (op.name === 'StudyStats') return answered ? slow.promise : stats(0, 17, 4)
      answered = true
      return { data: { answerCard: { cardId: 'c1' } } }
    })
    render(<App />)
    await user.click(await screen.findByRole('button', { name: 'Study now' }))

    await user.click(await screen.findByRole('button', { name: 'Show answer' }))
    await user.click(screen.getByRole('button', { name: 'Good' }))

    await waitFor(() => expect(answered).toBe(true))
    expect(screen.getByText('Reviewed today: 4')).toBeInTheDocument()
    slow.resolve(stats(0, 16, 5))
    expect(await screen.findByText('Reviewed today: 5')).toBeInTheDocument()
    expect(screen.getByText('New left today: 16')).toBeInTheDocument()
  })

  it('ignores an older response that arrives after a newer one', async () => {
    const user = userEvent.setup()
    const first = deferred<Reply>()
    let requests = 0
    mockApi((op) => {
      if (op.name === 'StudyStats') return requests++ === 0 ? first.promise : stats(1, 1, 1)
      return op.name === 'Decks' ? decks : studyQueue
    })
    render(<App />)
    await user.click(await screen.findByRole('button', { name: 'Study now' }))
    expect(await screen.findByText('Due now: 1')).toBeInTheDocument()

    first.resolve(stats(9, 9, 9))
    await first.promise
    await new Promise((resolve) => setTimeout(resolve))

    expect(screen.getByText('Due now: 1')).toBeInTheDocument()
  })

  it('fetches the counts again when you change screens', async () => {
    const user = userEvent.setup()
    const sent = api()
    render(<App />)
    await screen.findByText('Due now: 3')

    await user.click(screen.getByRole('button', { name: 'Study now' }))
    await waitFor(() => expect(statsSent(sent)).toHaveLength(2))
    await user.click(screen.getByRole('button', { name: '← All decks' }))
    await waitFor(() => expect(statsSent(sent)).toHaveLength(3))
  })

  it('shows an error without blocking the screen, and loads the counts when you try again', async () => {
    const user = userEvent.setup()
    let failing = true
    mockApi((op) => {
      if (op.name === 'Decks') return decks
      return failing ? apiError('INTERNAL_SERVER_ERROR', 'internal server error') : stats(3, 17, 4)
    })
    render(<App />)

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load your counts: internal server error")
    expect(await screen.findByRole('button', { name: 'Kana' })).toBeInTheDocument()

    failing = false
    await user.click(screen.getByRole('button', { name: 'Reload counts' }))
    expect(await screen.findByText('Due now: 3')).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('signs you out when the counts request finds an expired session', async () => {
    api({ StudyStats: apiError('UNAUTHENTICATED') })
    render(<App />)

    expect(await screen.findByRole('status')).toHaveTextContent('Your session has expired. Please sign in again.')
    expect(localStorage.getItem('tora.token')).toBeNull()
  })

  it('fetches the counts again after you add a card to a deck', async () => {
    const user = userEvent.setup()
    const sent = api({
      Cards: { data: { cards: [] } },
      CreateCard: { data: { createCard: { id: 'c9', front: '鳥', back: 'bird' } } },
    })
    render(<App />)
    await user.click(await screen.findByRole('button', { name: 'Kana' }))
    await user.type(await screen.findByLabelText('Front'), '鳥')
    await user.type(screen.getByLabelText('Back'), 'bird')
    const before = statsSent(sent).length

    await user.click(screen.getByRole('button', { name: 'Add card' }))

    await screen.findByRole('cell', { name: '鳥' })
    await waitFor(() => expect(statsSent(sent)).toHaveLength(before + 1))
  })
})
