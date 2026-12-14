import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import App from './App'
import { apiError, mockApi, type Operation, type Reply } from './test/api'

const decks: Reply = { data: { decks: [{ id: 'd1', name: 'Kana', cardCount: 1 }] } }

const studyQueue: Reply = {
  data: {
    dueCards: { edges: [], pageInfo: { hasNextPage: false } },
    newCards: { edges: [{ node: { card: { id: 'c1', front: 'あ', back: 'a' }, schedule: { state: 'NEW' } } }] },
  },
}

function api(overrides: Partial<Record<string, Reply>> = {}): Operation[] {
  const replies: Record<string, Reply> = { Decks: decks, StudyQueue: studyQueue, ...overrides }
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
