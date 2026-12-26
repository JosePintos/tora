import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { apiError, count, deferred, mockApi, studyStats, type Operation, type Reply } from '../test/api'
import { renderApp } from '../test/app'

const kana = { id: 'd1', name: 'Kana', cardCount: 3 }
const verbs = { id: 'd2', name: 'Verbs', cardCount: 0 }
const list = (...decks: unknown[]): Reply => ({ data: { decks } })

// api answers `Decks` with each reply in turn, and repeats the last one.
function api(decks: (Reply | Promise<Reply> | Error)[], other: (op: Operation) => Reply | Promise<Reply> = () => ({})) {
  let asked = 0
  return mockApi((op) => {
    if (op.name === 'StudyStats') return studyStats()
    if (op.name !== 'Decks') return other(op)
    const reply = decks[Math.min(asked++, decks.length - 1)]
    if (reply instanceof Error) throw reply
    return reply
  })
}

const comeBackToTheTab = () => window.dispatchEvent(new Event('visibilitychange'))

describe('DecksScreen: loading', () => {
  it('says that the decks are loading', () => {
    api([deferred<Reply>().promise])

    renderApp('/decks')

    expect(screen.getByText('Loading decks…')).toBeInTheDocument()
  })

  it('says why the decks failed to load', async () => {
    api([apiError('INTERNAL_SERVER_ERROR', 'Something broke.')])

    renderApp('/decks')

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load your decks: Something broke.")
  })

  // covers: spec 0005 AC-13. Today and the header lead to Study.
  it('has no Study now', async () => {
    api([list(kana)])

    renderApp('/decks')

    await screen.findByRole('link', { name: 'Kana' })
    expect(screen.queryByRole('link', { name: 'Study now' })).not.toBeInTheDocument()
  })
})

describe('DecksScreen: creating a deck', () => {
  it('shows the new deck at once, before the refresh ends, and clears the form', async () => {
    const user = userEvent.setup()
    const sent = api([list(kana), deferred<Reply>().promise], () => ({ data: { createDeck: verbs } }))
    renderApp('/decks')
    await screen.findByRole('link', { name: 'Kana' })

    await user.type(screen.getByLabelText('Name'), 'Verbs')
    await user.click(screen.getByRole('button', { name: 'Create deck' }))

    expect(await screen.findByRole('link', { name: 'Verbs' })).toHaveAttribute('href', '/decks/d2')
    expect(screen.getByLabelText('Name')).toHaveValue('')
    expect(screen.getByRole('button', { name: 'Create deck' })).toHaveAttribute('aria-disabled', 'false')
    await waitFor(() => expect(count(sent, 'Decks')).toBe(2))
  })

  it('creates one deck when you submit again while it sends', async () => {
    const user = userEvent.setup()
    const reply = deferred<Reply>()
    const sent = api([list(kana), list(kana, verbs)], () => reply.promise)
    renderApp('/decks')
    await screen.findByRole('link', { name: 'Kana' })

    await user.type(screen.getByLabelText('Name'), 'Verbs')
    await user.dblClick(screen.getByRole('button', { name: 'Create deck' }))
    // The button stays clickable, so that it keeps focus. Only the guard stops a repeat.
    expect(screen.getByRole('button', { name: 'Creating…' })).toHaveAttribute('aria-disabled', 'true')
    expect(screen.getByLabelText('Name')).toHaveAttribute('readonly')
    await user.type(screen.getByLabelText('Name'), '{Enter}')

    reply.resolve({ data: { createDeck: verbs } })
    expect(await screen.findByRole('link', { name: 'Verbs' })).toBeInTheDocument()
    expect(count(sent, 'CreateDeck')).toBe(1)
  })
})

// covers: AC-7, AC-10
describe('DecksScreen: refreshing', () => {
  it('updates the list when you come back to the tab', async () => {
    api([list(kana), list(kana, verbs)])
    renderApp('/decks')
    await screen.findByRole('link', { name: 'Kana' })

    comeBackToTheTab()

    expect(await screen.findByRole('link', { name: 'Verbs' })).toBeInTheDocument()
  })

  it('keeps the list when a refresh fails, and recovers with Try again', async () => {
    const user = userEvent.setup()
    const sent = api([list(kana), apiError('RATE_LIMITED', 'Slow down.'), list(kana, verbs)])
    renderApp('/decks')
    await screen.findByRole('link', { name: 'Kana' })

    comeBackToTheTab()

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't refresh your decks: Slow down.")
    expect(screen.getByRole('link', { name: 'Kana' })).toBeInTheDocument()
    expect(count(sent, 'Decks')).toBe(2) // RATE_LIMITED is not retried

    await user.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('link', { name: 'Verbs' })).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('retries once by itself when the server is unreachable', async () => {
    const sent = api([new Error('offline')])
    renderApp('/decks')

    expect(await screen.findByRole('alert', {}, { timeout: 3000 })).toHaveTextContent('Could not reach the server')
    expect(count(sent, 'Decks')).toBe(2)
  })
})
