import { act, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { createMemoryRouter } from 'react-router'
import { RouterProvider } from 'react-router/dom'
import { describe, expect, it, vi } from 'vitest'
import { routes } from './routes'
import { apiError, count, deferred, mockApi, studyStats, studyStories, type Operation, type Reply } from './test/api'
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
    StudyStories: () => studyStories(),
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

const study = (name: string | RegExp) => within(screen.getByRole('banner')).findByRole('link', { name })

// covers: AC-1, AC-3, AC-4, and spec 0005 AC-1, AC-11
describe('addresses', () => {
  it.each([
    ['/', 'Today'],
    ['/decks', 'Your decks'],
    ['/decks/d1', 'Kana'],
    ['/study', 'Study'],
    ['/about', 'About'],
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

  // covers: spec 0008 AC-18, spec 0010 AC-19
  it.each(['/', '/decks', '/decks/d1', '/study', '/nowhere'])('%s leads to About, which credits EDRDG', async (address) => {
    const user = userEvent.setup()
    api()
    renderApp(address)

    await user.click(within(screen.getByRole('contentinfo')).getByRole('link', { name: 'About' }))
    expect(await title('About')).toHaveFocus()

    const page = screen.getByRole('main')
    expect(page).toHaveTextContent(
      "Tora uses the JMdict and KANJIDIC2 dictionary files. They are the property of the Electronic Dictionary Research and Development Group (EDRDG), and are used in conformance with the Group's licence.",
    )
    const link = (name: string) => within(page).getByRole('link', { name })
    expect(link('JMdict')).toHaveAttribute(
      'href',
      'https://www.edrdg.org/wiki/JMdict-EDICT_Dictionary_Project.html',
    )
    expect(link('KANJIDIC2')).toHaveAttribute('href', 'https://www.edrdg.org/wiki/KANJIDIC_Project.html')
    expect(link('licence')).toHaveAttribute('href', 'https://www.edrdg.org/edrdg/licence.html')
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

  it('Tora on Today adds no step, so back leaves Today at once', async () => {
    const user = userEvent.setup()
    api()
    const { router, address } = renderApp('/study')
    await user.click(await screen.findByRole('link', { name: 'Today' }))
    await title('Today')

    await user.click(screen.getByRole('link', { name: 'Tora' }))
    expect(address()).toBe('/')

    await act(() => router.navigate(-1))
    expect(address()).toBe('/study')
  })

  it.each([
    ['/', ['Today']],
    ['/decks', ['Decks']],
    ['/decks/d1', []],
    ['/kanji', ['Kanji']],
    ['/kanji/間', []],
    ['/study', ['Study']],
  ])('on %s the header marks %j as the current page', async (address, marked) => {
    api()
    renderApp(address)

    const links = within(await screen.findByRole('banner')).getAllByRole('link')

    expect(links.filter((link) => link.getAttribute('aria-current')).map((link) => link.textContent)).toEqual(marked)
  })

  // covers: spec 0013 AC-14
  it('has Kanji between Decks and Study in the header', async () => {
    api()
    renderApp('/study')
    const nav = await screen.findByRole('navigation', { name: 'Main' })
    const links = within(nav).getAllByRole('link')
    expect(links.map((link) => link.getAttribute('href'))).toEqual(['/', '/decks', '/kanji', '/study'])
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
    await screen.findByText('20 cards are ready.')
    expect(document.body).toHaveFocus()

    await user.click(screen.getByRole('link', { name: 'Decks' }))
    expect(await title('Your decks')).toHaveFocus()

    await user.click(await screen.findByRole('link', { name: 'Kana' }))
    await waitFor(() => expect(screen.getByRole('heading', { level: 1 })).toHaveFocus())

    await user.click(screen.getByRole('link', { name: 'Today' }))
    expect(await title('Today')).toHaveFocus()
  })

  it('goes to Show answer on the study page once a card arrives', async () => {
    const user = userEvent.setup()
    const slow = deferred<Reply>()
    api({ StudyQueue: () => slow.promise })
    renderApp('/decks')
    await user.click(await study(/^Study/))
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
  it.each(['/', '/study'])('asks for nothing before you sign in at %s, and names the page after the form', async (address) => {
    const user = userEvent.setup()
    const sent = api()
    renderApp(address, { token: null })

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

    expect(await screen.findByText(EXPIRED)).toHaveRole('status')
    // Focus lands on the heading, so a screen reader reads the reason with it.
    const heading = screen.getByRole('heading', { name: 'Sign in' })
    expect(heading).toHaveFocus()
    expect(heading).toHaveAccessibleDescription(EXPIRED)
    expect(localStorage.getItem('tora.token')).toBeNull()
    expect(address()).toBe('/decks/d1')

    expired = false
    await signIn(user)
    expect(await title('Kana')).toHaveFocus()
    expect(address()).toBe('/decks/d1')
  })

  it('leads to Today after you signed out yourself, with no notice', async () => {
    const user = userEvent.setup()
    api()
    const { address } = renderApp('/decks/d1')
    await title('Kana')

    await user.click(screen.getByRole('button', { name: 'Sign out' }))
    expect(await title('Sign in')).toHaveFocus()
    expect(screen.queryByRole('status')).not.toBeInTheDocument()

    await signIn(user)
    expect(await title('Today')).toHaveFocus()
    expect(address()).toBe('/')
  })

  it('says a wrong password is wrong, not that the session expired', async () => {
    const user = userEvent.setup()
    api({ Login: () => apiError('UNAUTHENTICATED', 'invalid username or password') })
    renderApp('/decks', { token: null })

    await signIn(user)

    expect(await screen.findByRole('alert')).toHaveTextContent('Wrong username or password. Check both and try again.')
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
    await title('Today')
    await user.click(screen.getByRole('link', { name: 'Decks' }))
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
    await screen.findByRole('link', { name: 'Kana' })
    await user.click(await study(/^Study/))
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
    renderApp('/decks')
    await study('Study, 3 cards ready')
    expect(count(sent, 'StudyStats')).toBe(1)

    await user.click(await screen.findByRole('link', { name: 'Kana' }))
    await waitFor(() => expect(count(sent, 'StudyStats')).toBe(2))

    expect(await study('Study, 3 cards ready')).toBeInTheDocument()
    slow.resolve(studyStats(5))
    expect(await study('Study, 5 cards ready')).toBeInTheDocument()
  })

  // covers: spec 0005 AC-1, AC-10
  it('asks for the counts once on each step between Decks, Today and Study', async () => {
    const user = userEvent.setup()
    const sent = api()
    renderApp('/decks')
    await study('Study, 20 cards ready')

    const steps = [
      ['Today', 'Today'],
      ['Study', 'Study'],
      ['Today', 'Today'],
      ['Decks', 'Your decks'],
    ]
    for (const [i, [link, heading]] of steps.entries()) {
      await user.click(within(screen.getByRole('banner')).getByRole('link', { name: link }))
      expect(await title(heading)).toBeInTheDocument()
      await new Promise((resolve) => setTimeout(resolve, 20))
      expect(count(sent, 'StudyStats'), `after opening ${link}`).toBe(i + 2)
    }
  })
})

// covers: spec 0005 AC-11, AC-12
describe('the ready number in the header', () => {
  it.each([
    ['/decks', 'Study (12)'],
    ['/decks/d1', 'Study (12)'],
    ['/nowhere', 'Study (12)'],
    ['/', 'Study'],
    ['/study', 'Study'],
  ])('on %s it shows "%s"', async (address, text) => {
    api({ StudyStats: () => studyStats(5, 7) })
    renderApp(address)
    await new Promise((resolve) => setTimeout(resolve, 50))

    const seen = (await study(/^Study/)).cloneNode(true) as HTMLElement
    seen.querySelector(':scope > :not([aria-hidden])')?.remove()
    expect(seen).toHaveTextContent(new RegExp(`^${text.replace(/[()]/g, '\\$&')}$`))
  })

  it('is read as words', async () => {
    api({ StudyStats: () => studyStats(1) })
    renderApp('/decks')

    expect(await study('Study, 1 card ready')).toBeInTheDocument()
  })

  it('is left out while it loads and when it is zero', async () => {
    const slow = deferred<Reply>()
    const sent = api({ StudyStats: () => slow.promise })
    renderApp('/decks')
    expect(await study('Study')).toBeInTheDocument()

    slow.resolve(studyStats(0))
    await screen.findByRole('link', { name: 'Kana' })
    expect(count(sent, 'StudyStats')).toBe(1)
    expect(await study('Study')).toBeInTheDocument()
  })

  it('goes away without an error when a refresh fails, and comes back', async () => {
    const replies = [studyStats(3), apiError('INTERNAL_SERVER_ERROR'), studyStats(4)]
    api({ StudyStats: () => replies.shift()! })
    renderApp('/decks')
    await study('Study, 3 cards ready')

    act(() => void window.dispatchEvent(new Event('visibilitychange')))
    expect(await study('Study')).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()

    act(() => void window.dispatchEvent(new Event('visibilitychange')))
    expect(await study('Study, 4 cards ready')).toBeInTheDocument()
  })
})
