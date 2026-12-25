import { act, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { apiError, count, counts, deferred, mockApi, type Operation, type Reply } from '../test/api'
import { renderApp } from '../test/app'

// Time passes as usual, and a test can also move it forward.
beforeEach(() => void vi.useFakeTimers({ shouldAdvanceTime: true }))
afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllEnvs()
})

const setup = () => userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
// In steps, because React sets the page's next timer only when `act` ends.
async function pass(ms: number) {
  for (let left = ms; left > 0; left -= STEP) await act(() => vi.advanceTimersByTimeAsync(Math.min(left, STEP)))
}
const comeBackToTheTab = () => act(() => void window.dispatchEvent(new Event('visibilitychange')))
const SECOND = 1000
const STEP = 5 * SECOND
const MINUTE = 60 * SECOND
const DAY = 24 * 60 * MINUTE

const kana = { id: 'd1', name: 'Kana', cardCount: 0 }
const empty = { cardsByState: { new: 0, learning: 0, review: 0, relearning: 0 } }
const ready = (dueNow = 1) => counts({ dueNow })
const dueIn = (ms: number) => counts({ nextDueInSeconds: ms / SECOND })
const broken = (message = 'it broke') => apiError('INTERNAL_SERVER_ERROR', message)

// api answers StudyStats with each reply in turn, and repeats the last one.
type Answer = Reply | Promise<Reply>
function api(stats: Answer[], decks: Answer = { data: { decks: [kana] } }): Operation[] {
  let asked = 0
  return mockApi((op) => {
    if (op.name === 'StudyStats') return stats[Math.min(asked++, stats.length - 1)]
    return op.name === 'Decks' ? decks : { data: { cards: [] } }
  })
}

const asked = (sent: Operation[]) => count(sent, 'StudyStats')
const main = () => within(screen.getByRole('main'))
const action = (name: string) => main().findByRole('link', { name })
// The announcement can have the same words.
const message = (text: string) => screen.findByText(text, { selector: '[tabindex]' })
const numbers = () => [...document.querySelectorAll('dl > div')].map((row) => row.textContent)
// The hidden live region, which is always there. Try again adds one before it.
const announced = () => main().getAllByRole('status').at(-1)!.textContent

// covers: AC-1, AC-2, AC-3, AC-4, AC-5, AC-7
describe('TodayScreen: each state', () => {
  it('shows what is ready, one main action and the three numbers', async () => {
    api([counts({ dueNow: 12, newLeftToday: 8, reviewedToday: 31 })])
    renderApp('/')

    expect(screen.getByText('Loading your counts…')).toBeInTheDocument()
    expect(main().queryByRole('link')).not.toBeInTheDocument()

    expect(await screen.findByText('20 cards are ready.')).toBeInTheDocument()
    expect(await action('Study')).toHaveAttribute('href', '/study')
    expect(main().getAllByRole('link')).toHaveLength(1)
    expect(numbers()).toEqual(['Due now12', 'New left today8', 'Answers today31'])
    expect(announced()).toBe('') // the first load is not news
  })

  it.each([
    ['no decks', counts(empty), [], 'You have no decks yet.', 'Create your first deck', '/decks', 0],
    ['one empty deck', counts(empty), [kana], 'Kana has no cards yet.', 'Add cards to Kana', '/decks/d1', 0],
    ['a card soon', dueIn(8 * MINUTE), [kana], 'Next card in about 8 minutes.', 'Add cards', '/decks', 3],
    ['nothing soon', counts({}), [kana], "You're done for now.", 'Add cards', '/decks', 3],
  ])('%s', async (_, stats, decks, message, label, address, shown) => {
    api([stats], { data: { decks } })
    renderApp('/')

    expect(await screen.findByText(message)).toBeInTheDocument()
    expect(await action(label)).toHaveAttribute('href', address)
    expect(numbers()).toHaveLength(shown)
  })

  it('leads to the decks when you have no cards and the decks failed to load', async () => {
    api([counts(empty)], broken())
    renderApp('/')

    expect(await action('Go to your decks')).toHaveAttribute('href', '/decks')
  })

  it('keeps using the decks it has when loading them again fails', async () => {
    const decks: Reply[] = [{ data: { decks: [kana] } }, broken()]
    const sent = mockApi((op) => (op.name === 'Decks' ? decks.shift()! : counts(empty)))
    renderApp('/')
    await action('Add cards to Kana')

    comeBackToTheTab()
    await vi.waitFor(() => expect(count(sent, 'Decks')).toBe(2))
    await pass(100)

    expect(await action('Add cards to Kana')).toHaveAttribute('href', '/decks/d1')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('says how many new cards wait for tomorrow', async () => {
    api([counts({ cardsByState: { new: 30, learning: 0, review: 1, relearning: 0 } })])
    renderApp('/')

    expect(await screen.findByText(/^30 more new cards wait\. The daily limit resets /)).toBeInTheDocument()
  })

  it('ignores decks that fail while cards are ready', async () => {
    api([ready()], broken())
    renderApp('/')

    expect(await action('Study')).toBeInTheDocument()
    await pass(100)
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(screen.getByText('1 card is ready.')).toBeInTheDocument()
  })
})

// covers: AC-5, AC-6, AC-7, AC-14
describe('TodayScreen: as time passes', () => {
  it('counts the minutes down, then loads the counts once and says that a card is ready', async () => {
    const user = setup()
    const slow = deferred<Reply>()
    const sent = api([dueIn(2 * MINUTE), slow.promise])
    renderApp('/')
    await screen.findByText('Next card in about 2 minutes.')
    const link = await action('Add cards')
    act(() => link.focus())

    await pass(MINUTE)
    expect(screen.getByText('Next card in less than a minute.')).toBeInTheDocument()
    expect(asked(sent)).toBe(1)
    expect(announced()).toBe('') // never the minutes

    await pass(MINUTE)
    expect(asked(sent)).toBe(2)
    expect(screen.getByText('Next card in less than a minute.')).toBeInTheDocument()
    await pass(3 * MINUTE)
    expect(asked(sent)).toBe(2)

    slow.resolve(ready())
    // The same element, so focus on it survives.
    expect(await action('Study')).toBe(link)
    expect(link).toHaveFocus()
    expect(announced()).toBe('1 card is ready.')
    await user.keyboard('{Enter}')
    expect(await screen.findByRole('heading', { level: 1, name: 'Study' })).toBeInTheDocument()
  })

  it('goes from done to waiting when the next card comes within the hour, without a request', async () => {
    const sent = api([dueIn(61 * MINUTE)])
    renderApp('/')
    await screen.findByText(/^You're done for now\. Next card /)

    await pass(2 * MINUTE)

    expect(screen.getByText('Next card in about 59 minutes.')).toBeInTheDocument()
    expect(asked(sent)).toBe(1)
  })

  it('says that cards are ready when it opened on older counts', async () => {
    const user = setup()
    const slow = deferred<Reply>()
    const sent = api([dueIn(8 * MINUTE), slow.promise])
    renderApp('/decks')
    await main().findByRole('link', { name: 'Kana' })
    await vi.waitFor(() => expect(asked(sent)).toBe(1))
    await user.click(screen.getByRole('link', { name: 'Today' }))
    expect(await screen.findByText('Next card in about 8 minutes.')).toBeInTheDocument()

    slow.resolve(ready())

    expect(await message('1 card is ready.')).toBeInTheDocument()
    expect(announced()).toBe('1 card is ready.')
  })

  it('asks for nothing by itself while the next card is 60 days away', async () => {
    const sent = api([dueIn(60 * DAY)])
    renderApp('/')
    await screen.findByText("You're done for now. Next card in 60 days.")

    await pass(60 * MINUTE)

    expect(asked(sent)).toBe(1)
  })

  it('turns "tomorrow" into a time within a minute of midnight, without a request', async () => {
    vi.stubEnv('TZ', 'Europe/Madrid')
    vi.setSystemTime(new Date(2026, 2, 10, 23, 58, 30))
    const sent = api([dueIn(9 * 60 * MINUTE)])
    renderApp('/')
    await screen.findByText("You're done for now. Next card tomorrow.")

    await pass(2.5 * MINUTE)

    expect(screen.getByText(/^You're done for now\. Next card at /)).toBeInTheDocument()
    expect(asked(sent)).toBe(1)
  })

  it('loads the counts when the daily limit resets', async () => {
    const held = { cardsByState: { new: 5, learning: 0, review: 1, relearning: 0 } }
    const sent = api([counts({ ...held, newCardsResetInSeconds: 90 }), counts({ ...held, newLeftToday: 5 })])
    renderApp('/')
    await screen.findByText(/^5 more new cards wait\./)

    await pass(91 * SECOND)

    expect(await message('5 cards are ready.')).toBeInTheDocument()
    expect(asked(sent)).toBe(2)
    expect(announced()).toBe('5 cards are ready.')
  })

  it('drops the announcement when the number changes, so it never disagrees with the page', async () => {
    const sent = api([dueIn(MINUTE), ready(1), ready(5)])
    renderApp('/')
    await screen.findByText('Next card in less than a minute.')
    await pass(MINUTE)
    await message('1 card is ready.')
    expect(announced()).toBe('1 card is ready.')

    comeBackToTheTab()

    expect(await message('5 cards are ready.')).toBeInTheDocument()
    expect(announced()).toBe('')
    expect(asked(sent)).toBe(3)
  })

  it('moves focus to the reason when the refresh fails, then tells when cards are ready', async () => {
    api([dueIn(MINUTE), broken(), ready(2)])
    renderApp('/')
    const link = await action('Add cards')
    act(() => link.focus())

    await pass(MINUTE)
    expect(await screen.findByRole('alert')).toHaveFocus()

    comeBackToTheTab()
    expect(await message('2 cards are ready.')).toHaveFocus()
    expect(announced()).toBe('2 cards are ready.')
  })
})

// covers: AC-9
describe('TodayScreen: failures', () => {
  it('shows the reason, Try again and Study when the first load fails', async () => {
    api([broken()])
    renderApp('/')

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load your counts: it broke")
    expect(await action('Study')).toHaveAttribute('href', '/study')
    expect(numbers()).toEqual([])
    expect(document.body).toHaveFocus()
  })

  it('replaces the counts with the error when a refresh fails, so you never trust old numbers', async () => {
    api([ready(3), broken()])
    renderApp('/')
    await screen.findByText('3 cards are ready.')

    comeBackToTheTab()

    expect(await screen.findByRole('alert')).toBeInTheDocument()
    expect(screen.queryByText('3 cards are ready.')).not.toBeInTheDocument()
    expect(numbers()).toEqual([])
  })

  // With counts in the cache, the query keeps its error while it loads again.
  it('can be tried again after a later failure, with one request for two presses', async () => {
    const user = setup()
    const slow = deferred<Reply>()
    const sent = api([ready(3), broken(), slow.promise])
    renderApp('/')
    await screen.findByText('3 cards are ready.')
    comeBackToTheTab()
    await screen.findByRole('alert')

    await user.dblClick(screen.getByRole('button', { name: 'Try again' }))

    expect(main().getAllByRole('status')[0]).toHaveTextContent('Loading your counts…')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(numbers()).toEqual([])
    expect(asked(sent)).toBe(3)

    slow.resolve(ready(2))
    expect(await message('2 cards are ready.')).toHaveFocus()
    expect(screen.queryByRole('button', { name: 'Try again' })).not.toBeInTheDocument()
  })

  it('moves focus to the message when a refresh works while you are on Try again', async () => {
    api([ready(3), broken(), ready(2)])
    renderApp('/')
    await screen.findByText('3 cards are ready.')
    comeBackToTheTab()
    const retry = await screen.findByRole('button', { name: 'Try again' })
    act(() => retry.focus())

    comeBackToTheTab()

    expect(await message('2 cards are ready.')).toHaveFocus()
  })

  it.each([
    ['the new counts', ready(2), '2 cards are ready.'],
    ['the new error', broken('it broke again'), "Couldn't load your counts: it broke again"],
  ])('hides an error from before you opened the page, then shows %s', async (_, reply, text) => {
    const user = setup()
    const slow = deferred<Reply>()
    const sent = api([ready(3), broken(), slow.promise])
    renderApp('/decks')
    await screen.findByRole('link', { name: 'Study, 3 cards ready' })
    comeBackToTheTab()
    // The header drops its number when the refresh failed.
    await screen.findByRole('link', { name: 'Study' })

    await user.click(screen.getByRole('link', { name: 'Today' }))

    expect(await message('Loading your counts…')).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(numbers()).toEqual([])
    expect(asked(sent)).toBe(3)

    slow.resolve(reply)
    expect(await message(text)).toBeInTheDocument()
    expect(announced()).toBe('')
  })

  it('can be tried again with the keyboard alone', async () => {
    const user = setup()
    api([broken(), ready()])
    renderApp('/')
    await screen.findByRole('alert')

    act(() => screen.getByRole('main').focus())
    await user.tab()
    expect(screen.getByRole('button', { name: 'Try again' })).toHaveFocus()
    await user.keyboard('{Enter}')

    expect(await message('1 card is ready.')).toHaveFocus()
  })

  it('shows that it is loading, sends one request for two presses, and reports a second failure', async () => {
    const user = setup()
    const slow = deferred<Reply>()
    const sent = api([broken(), slow.promise])
    renderApp('/')
    await screen.findByRole('alert')

    await user.dblClick(screen.getByRole('button', { name: 'Try again' }))

    expect(main().getAllByRole('status')[0]).toHaveTextContent('Loading your counts…')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Try again' })).toHaveAttribute('aria-disabled', 'true')
    expect(await action('Study')).toBeInTheDocument()
    expect(asked(sent)).toBe(2)

    slow.resolve(broken('it broke again'))
    expect(await screen.findByRole('alert')).toHaveTextContent('it broke again')
    expect(screen.getByRole('button', { name: 'Try again' })).toHaveFocus()
  })

  it('does not take focus if you moved on while it was loading', async () => {
    const user = setup()
    const slow = deferred<Reply>()
    api([broken(), slow.promise])
    renderApp('/')
    await user.click(await screen.findByRole('button', { name: 'Try again' }))
    act(() => screen.getByRole('link', { name: 'Decks' }).focus())

    slow.resolve(ready())
    await message('1 card is ready.')

    expect(screen.getByRole('link', { name: 'Decks' })).toHaveFocus()
  })

  // After a failed first load, the query itself forgets the error.
  it('keeps the error during a refresh you did not ask for, and recovers by itself', async () => {
    const slow = deferred<Reply>()
    const sent = api([broken(), slow.promise])
    renderApp('/')
    await screen.findByRole('alert')

    comeBackToTheTab()
    await vi.waitFor(() => expect(asked(sent)).toBe(2))
    expect(screen.getByRole('alert')).toHaveTextContent('it broke')

    slow.resolve(ready())
    expect(await message('1 card is ready.')).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(document.body).toHaveFocus()
  })
})

// covers: AC-10
it('TodayScreen: loads the counts again when you come back to the tab', async () => {
  api([ready(3), ready(5)])
  renderApp('/')
  await screen.findByText('3 cards are ready.')

  comeBackToTheTab()

  expect(await message('5 cards are ready.')).toBeInTheDocument()
  expect(announced()).toBe('') // it was ready before too
})
