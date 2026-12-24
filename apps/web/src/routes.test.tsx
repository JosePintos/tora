import { act, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { createMemoryRouter } from 'react-router'
import { RouterProvider } from 'react-router/dom'
import { describe, expect, it, vi } from 'vitest'
import { routes } from './routes'
import { apiError, count, deferred, mockApi, studyStats, type Operation, type Reply } from './test/api'
import { renderApp } from './test/app'

const EXPIRED = 'Your session has expired. Please sign in again.'
const decks = (...names: string[]): Reply => ({
  data: { decks: names.map((name, i) => ({ id: `d${i + 1}`, name, cardCount: 1 })) },
})
const queue: Reply = {
  data: {
    dueCards: { edges: [], pageInfo: { hasNextPage: false } },
    newCards: { edges: [{ node: { card: { id: 'c1', front: 'あ', back: 'a' }, schedule: { state: 'NEW' } } }] },
  },
}

function api(overrides: Record<string, () => Reply | Promise<Reply>> = {}): Operation[] {
  const replies: Record<string, () => Reply | Promise<Reply>> = {
    Decks: () => decks('Kana'),
    Cards: () => ({ data: { cards: [] } }),
    StudyQueue: () => queue,
    StudyStats: () => studyStats(3, 17, 4),
    Login: () => ({ data: { login: { token: 'new-token' } } }),
    ...overrides,
  }
  return mockApi((op) => replies[op.name]?.() ?? apiError('UNKNOWN', `unexpected ${op.name}`))
}

const title = (name: string) => screen.findByRole('heading', { level: 1, name })

async function signIn(user: ReturnType<typeof userEvent.setup>) {
  await user.type(screen.getByLabelText('Username'), 'alice')
  await user.type(screen.getByLabelText('Password'), 'a-password')
  await user.click(screen.getByRole('button', { name: 'Sign in' }))
}

// What other tabs receive when one of them signs in or out.
function otherTabStores(token: string | null) {
  if (token === null) localStorage.removeItem('tora.token')
  else localStorage.setItem('tora.token', token)
  act(() => void window.dispatchEvent(new StorageEvent('storage', { key: 'tora.token', newValue: token })))
}

// covers: AC-1, AC-3, AC-4
describe('addresses', () => {
  it.each([
    ['/decks', 'Your decks'],
    ['/decks/d1', 'Kana'],
    ['/study', 'Study'],
    ['/nowhere', 'Page not found'],
    ['/decks/d1/more', 'Page not found'],
  ])('%s opens "%s", with its title and one h1', async (address, heading) => {
    api()
    renderApp(address)

    expect(await title(heading)).toBeInTheDocument()
    expect(document.title).toBe(`${heading} · Tora`)
    expect(screen.getAllByRole('heading', { level: 1 })).toHaveLength(1)
    expect(screen.getByRole('button', { name: 'Sign out' })).toBeInTheDocument()
  })

  it('/ leads to the decks without adding a step to the history', async () => {
    api()
    const { address, router } = renderApp('/')

    await title('Your decks')

    expect(address()).toBe('/decks')
    expect(router.state.historyAction).toBe('REPLACE')
  })

  it('follows links, and goes back and forward', async () => {
    const user = userEvent.setup()
    api()
    const { router, address } = renderApp('/decks')

    await user.click(await screen.findByRole('link', { name: 'Kana' }))
    await title('Kana')
    expect(address()).toBe('/decks/d1')

    await act(() => router.navigate(-1))
    await title('Your decks')
    await act(() => router.navigate(1))
    await title('Kana')
  })

  it('Tora on the deck list adds no step, so back leaves the list at once', async () => {
    const user = userEvent.setup()
    api()
    const { router, address } = renderApp('/study')
    await user.click(await screen.findByRole('link', { name: 'Decks' }))
    await title('Your decks')

    await user.click(screen.getByRole('link', { name: 'Tora' }))
    expect(address()).toBe('/decks')

    await act(() => router.navigate(-1))
    expect(address()).toBe('/study')
  })

  it.each([
    ['/decks', ['Decks']],
    ['/decks/d1', []],
    ['/study', ['Study']],
  ])('on %s the header marks %j as the current page', async (address, marked) => {
    api()
    renderApp(address)

    const links = within(await screen.findByRole('banner')).getAllByRole('link')

    expect(links.filter((link) => link.getAttribute('aria-current')).map((link) => link.textContent)).toEqual(marked)
  })

  it('skips to the content without changing the address', async () => {
    const user = userEvent.setup()
    api()
    const { router } = renderApp('/study')
    await screen.findByRole('button', { name: 'Show answer' })

    await user.click(screen.getByRole('link', { name: 'Skip to content' }))

    expect(screen.getByRole('main')).toHaveFocus()
    expect(router.state.location.hash).toBe('')
  })

  it('shows an error page instead of a blank one when rendering fails', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => {})
    const Broken = () => {
      throw new Error('a bug')
    }
    const broken = [{ ...routes[0], children: [{ index: true as const, element: <Broken /> }] }] as typeof routes
    api()
    render(<RouterProvider router={createMemoryRouter(broken)} />)
    otherTabStores('a-token')

    expect(await title('Something went wrong')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Reload' })).toBeInTheDocument()
    vi.restoreAllMocks()
  })
})

// covers: AC-6
describe('focus', () => {
  it('stays where it is on the first page, then moves to the h1 of each page you open', async () => {
    const user = userEvent.setup()
    api()
    renderApp('/', { strict: true })
    await screen.findByRole('link', { name: 'Kana' })
    expect(document.body).toHaveFocus()

    await user.click(screen.getByRole('link', { name: 'Kana' }))
    await waitFor(() => expect(screen.getByRole('heading', { level: 1 })).toHaveFocus())

    await user.click(screen.getByRole('link', { name: 'Decks' }))
    expect(await title('Your decks')).toHaveFocus()
  })

  it('goes to Show answer on the study page once a card arrives', async () => {
    const user = userEvent.setup()
    const slow = deferred<Reply>()
    api({ StudyQueue: () => slow.promise })
    renderApp('/decks')
    await user.click(await screen.findByRole('link', { name: 'Study now' }))
    expect(await title('Study')).toHaveFocus()

    slow.resolve(queue)

    expect(await screen.findByRole('button', { name: 'Show answer' })).toHaveFocus()
  })

  it('keeps focus on the h1 when the deck turns out not to exist', async () => {
    const user = userEvent.setup()
    const slow = deferred<Reply>()
    api({ Cards: () => slow.promise })
    renderApp('/decks')
    await user.click(await screen.findByRole('link', { name: 'Kana' }))
    await title('Kana')

    slow.resolve(apiError('NOT_FOUND'))

    expect(await title('Page not found')).toHaveFocus()
  })
})

// covers: AC-5, AC-11
describe('the session', () => {
  it('asks for nothing before you sign in, and names the page after the form', async () => {
    const user = userEvent.setup()
    const sent = api()
    renderApp('/study', { token: null })

    expect(await title('Sign in')).toBeInTheDocument()
    expect(document.title).toBe('Sign in · Tora')
    expect(sent).toEqual([])

    await user.click(screen.getByRole('button', { name: 'Create an account' }))
    expect(await title('Create an account')).toBeInTheDocument()
    expect(document.title).toBe('Create an account · Tora')
  })

  it('brings you back to the same page after it expired', async () => {
    const user = userEvent.setup()
    let expired = true
    api({ Cards: () => (expired ? apiError('UNAUTHENTICATED') : { data: { cards: [] } }) })
    const { address } = renderApp('/decks/d1')

    expect(await screen.findByRole('status')).toHaveTextContent(EXPIRED)
    expect(localStorage.getItem('tora.token')).toBeNull()
    expect(address()).toBe('/decks/d1')

    expired = false
    await signIn(user)
    expect(await title('Kana')).toHaveFocus()
    expect(address()).toBe('/decks/d1')
  })

  it('leads to the decks after you signed out yourself, with no notice', async () => {
    const user = userEvent.setup()
    api()
    const { address } = renderApp('/decks/d1')
    await title('Kana')

    await user.click(screen.getByRole('button', { name: 'Sign out' }))
    expect(await title('Sign in')).toHaveFocus()
    expect(screen.queryByRole('status')).not.toBeInTheDocument()

    await signIn(user)
    await title('Your decks')
    expect(address()).toBe('/decks')
  })

  it('says a wrong password is wrong, not that the session expired', async () => {
    const user = userEvent.setup()
    api({ Login: () => apiError('UNAUTHENTICATED', 'invalid username or password') })
    renderApp('/decks', { token: null })

    await signIn(user)

    expect(await screen.findByRole('alert')).toHaveTextContent('invalid username or password')
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
  })

  it("never shows the previous user's decks, even when their reply is late", async () => {
    const user = userEvent.setup()
    const late = deferred<Reply>()
    const forB = deferred<Reply>()
    const replies = [decks('Deck of A'), late.promise, forB.promise]
    api({ Decks: () => replies.shift()! })
    renderApp('/decks')
    await screen.findByRole('link', { name: 'Deck of A' })
    window.dispatchEvent(new Event('visibilitychange')) // A's second request starts

    await user.click(screen.getByRole('button', { name: 'Sign out' }))
    await signIn(user)
    await title('Your decks')
    late.resolve(decks('Deck of A'))
    await new Promise((resolve) => setTimeout(resolve, 20))
    expect(screen.queryByText('Deck of A')).not.toBeInTheDocument()

    forB.resolve(decks('Deck of B'))
    expect(await screen.findByRole('link', { name: 'Deck of B' })).toBeInTheDocument()
    expect(screen.queryByText('Deck of A')).not.toBeInTheDocument()
  })

  it('follows another tab that signs out or changes account, without a notice', async () => {
    let name = 'Deck of A'
    api({ Decks: () => decks(name) })
    renderApp('/decks')
    await screen.findByRole('link', { name: 'Deck of A' })

    name = 'Deck of B'
    otherTabStores('token-of-b')
    expect(screen.queryByText('Deck of A')).not.toBeInTheDocument()
    expect(await screen.findByRole('link', { name: 'Deck of B' })).toBeInTheDocument()

    otherTabStores(null)
    expect(await title('Sign in')).toBeInTheDocument()
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
  })
})

// covers: AC-7, AC-8
describe('returning to a page', () => {
  it('shows the last decks at once, then the new ones', async () => {
    const user = userEvent.setup()
    const slow = deferred<Reply>()
    const replies = [decks('Kana'), slow.promise]
    api({ Decks: () => replies.shift() ?? slow.promise })
    renderApp('/decks')
    await user.click(await screen.findByRole('link', { name: 'Study now' }))
    await title('Study')

    await user.click(screen.getByRole('link', { name: 'Decks' }))
    await title('Your decks')

    expect(screen.getByRole('link', { name: 'Kana' })).toBeInTheDocument()
    slow.resolve(decks('Kana', 'Verbs'))
    expect(await screen.findByRole('link', { name: 'Verbs' })).toBeInTheDocument()
  })

  it('refreshes the counts on each page change, keeping the old ones meanwhile', async () => {
    const user = userEvent.setup()
    const slow = deferred<Reply>()
    const replies = [studyStats(3), slow.promise]
    const sent = api({ StudyStats: () => replies.shift()! })
    renderApp('/')
    await screen.findByText('Due now: 3')
    expect(count(sent, 'StudyStats')).toBe(1)

    await user.click(await screen.findByRole('link', { name: 'Kana' }))
    await waitFor(() => expect(count(sent, 'StudyStats')).toBe(2))

    expect(screen.getByText('Due now: 3')).toBeInTheDocument()
    slow.resolve(studyStats(5))
    expect(await screen.findByText('Due now: 5')).toBeInTheDocument()
  })

  it('asks for the counts once when you enter Study and once when you leave it', async () => {
    const user = userEvent.setup()
    const sent = api()
    renderApp('/decks')
    await screen.findByText('Due now: 3')

    await user.click(screen.getByRole('link', { name: 'Study now' }))
    await screen.findByText('0 answered, 20 left')
    expect(count(sent, 'StudyStats')).toBe(2)

    await user.click(screen.getByRole('link', { name: 'Decks' }))
    await screen.findByText('Due now: 3')
    await new Promise((resolve) => setTimeout(resolve, 20))
    expect(count(sent, 'StudyStats')).toBe(3)
  })

  // covers: spec 0003 AC-15
  it('shows the counts in the header of every page except Study', async () => {
    const user = userEvent.setup()
    api()
    renderApp('/study')
    await screen.findByText('0 answered, 20 left')
    expect(screen.queryByRole('list', { name: 'Study stats' })).not.toBeInTheDocument()

    await user.click(screen.getByRole('link', { name: 'Decks' }))
    expect(await screen.findByRole('list', { name: 'Study stats' })).toBeInTheDocument()
  })
})
