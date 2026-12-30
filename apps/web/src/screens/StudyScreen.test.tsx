import { act, fireEvent, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { CardState, ScheduledCard } from '../api/study'
import { apiError, count, deferred, mockApi, studyStats, studyStories, type Operation, type Reply } from '../test/api'
import { renderApp } from '../test/app'

function scheduled(id: string, state: CardState = 'NEW'): ScheduledCard {
  return { card: { id, front: `front ${id}`, back: `back ${id}`, reading: null, sentence: null, inWord: null }, schedule: { state } }
}

function queue(due: ScheduledCard[], fresh: ScheduledCard[], moreDue = false): Reply {
  return {
    data: {
      dueCards: { edges: due.map((node) => ({ node })), pageInfo: { hasNextPage: moreDue } },
      newCards: { edges: fresh.map((node) => ({ node })) },
    },
  }
}

// Time passes as usual, and a test can also move it forward.
beforeEach(() => void vi.useFakeTimers({ shouldAdvanceTime: true }))
afterEach(() => void vi.useRealTimers())

const setup = () => userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
const pass = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms))
const SECOND = 1000
const MINUTE = 60 * SECOND

// An answered card. The server's clock can be ahead of the browser's.
function saved(cardId: string, state: CardState, waitMs: number, serverAheadMs = 0): Reply {
  const lastReview = Date.now() + serverAheadMs
  return {
    data: {
      answerCard: {
        cardId,
        state,
        due: new Date(lastReview + waitMs).toISOString(),
        lastReview: new Date(lastReview).toISOString(),
      },
    },
  }
}

const answered = () => saved('x', 'REVIEW', 3 * 24 * 60 * MINUTE)
const nothingLeft = () => studyStats(0, 0, 0, 0, 0)

// api routes each operation to its own list of replies, used in order. The
// last reply repeats once a list runs out.
type Answer = Reply | Error | Promise<Reply> | (() => Reply)
type Replies = {
  queue: Answer[]
  answer?: Answer[]
  stats?: () => Reply | Promise<Reply>
  stories?: (cardId: string) => Reply | Promise<Reply>
}

function api(replies: Replies): Operation[] {
  let q = 0
  let a = 0
  return mockApi((op) => {
    if (op.name === 'StudyStats') return (replies.stats ?? nothingLeft)()
    if (op.name === 'StudyStories') return (replies.stories ?? (() => studyStories()))(String(op.variables.cardId))
    if (op.name === 'Decks') return { data: { decks: [] } }
    const list = op.name === 'StudyQueue' ? replies.queue : (replies.answer ?? [answered])
    const index = op.name === 'StudyQueue' ? q++ : a++
    const reply = list[Math.min(index, list.length - 1)]
    if (reply instanceof Error) throw reply
    return typeof reply === 'function' ? reply() : reply
  })
}

const renderStudy = () => renderApp('/study')

const EXPIRED = 'Your session has expired. Please sign in again.'

async function rate(user: ReturnType<typeof userEvent.setup>, label: string) {
  await user.click(screen.getByRole('button', { name: 'Show answer' }))
  await pass(300)
  await user.click(screen.getByRole('button', { name: label }))
}

// The visible message. The hidden live region can hold the same text.
const summary = (text: string | RegExp) => screen.findByText(text, { ignore: '[role=status]' })
const announced = () => screen.getAllByRole('status').at(-1)!.textContent

const queries = (sent: Operation[]) => sent.filter((op) => op.name === 'StudyQueue')

describe('StudyScreen', () => {
  describe('loading the queue', () => {
    it('shows a loading message, then the first card with its state', async () => {
      api({ queue: [queue([scheduled('a', 'REVIEW')], [])] })

      renderStudy()

      expect(screen.getByText('Loading cards…')).toBeInTheDocument()
      expect(await screen.findByRole('heading', { name: 'front a' })).toBeInTheDocument()
      expect(screen.getByText('Review')).toBeInTheDocument()
      expect(screen.queryByText('back a')).not.toBeInTheDocument()
    })

    it('asks for the first page only, with no cursor', async () => {
      const sent = api({ queue: [queue([scheduled('a')], [])] })

      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      expect(queries(sent)).toEqual([{ name: 'StudyQueue', variables: { first: 20 } }])
    })

    it('marks the card front as Japanese so screen readers pronounce it right', async () => {
      api({ queue: [queue([scheduled('a')], [])] })

      renderStudy()

      expect(await screen.findByText('front a')).toHaveAttribute('lang', 'ja')
    })

    // covers: spec 0007 AC-9
    it('shows the reading only with the answer, in an element of its own', async () => {
      const user = setup()
      const withReading = scheduled('a')
      withReading.card.reading = 'ねこ'
      api({ queue: [queue([withReading, scheduled('b')], [])] })
      renderStudy()

      await screen.findByRole('heading', { name: 'front a' })
      expect(document.body.innerHTML).not.toContain('ねこ')
      await user.click(screen.getByRole('button', { name: 'Show answer' }))

      const answer = document.activeElement!
      expect([...answer.children].map((line) => line.textContent)).toEqual(['ねこ', 'back a'])
      expect(screen.getByRole('heading', { name: 'front a' })).toBeInTheDocument()

      await pass(300)
      await user.click(screen.getByRole('button', { name: 'Good' }))
      await screen.findByRole('heading', { name: 'front b' })
      await user.click(screen.getByRole('button', { name: 'Show answer' }))
      expect([...document.activeElement!.children].map((line) => line.textContent)).toEqual(['back b'])
    })

    // covers: spec 0014 AC-9
    it('shows the sentence only with the answer, after the back and before the stories', async () => {
      const user = setup()
      const withSentence = scheduled('a')
      withSentence.card.sentence = '猫がいる。'
      api({
        queue: [queue([withSentence, scheduled('b')], [])],
        stories: (id) => studyStories(id === 'a' ? { wordStory: 'About a.' } : {}),
      })
      renderStudy()

      await screen.findByRole('heading', { name: 'front a' })
      expect(document.body.innerHTML).not.toContain('猫がいる。')
      await user.click(screen.getByRole('button', { name: 'Show answer' }))

      const answer = document.activeElement!
      expect([...answer.children].map((line) => line.textContent)).toEqual(['back a', '猫がいる。'])
      const stories = await screen.findByRole('region', { name: 'Your stories' })
      expect(answer.compareDocumentPosition(stories)).toBe(Node.DOCUMENT_POSITION_FOLLOWING)

      await pass(300)
      await user.click(screen.getByRole('button', { name: 'Good' }))
      await screen.findByRole('heading', { name: 'front b' })
      await user.click(screen.getByRole('button', { name: 'Show answer' }))
      expect([...document.activeElement!.children].map((line) => line.textContent)).toEqual(['back b'])
    })

    // covers: spec 0010 AC-12
    it('says which word a kanji is from, before the answer', async () => {
      const kanji = scheduled('a')
      api({ queue: [queue([], [{ ...kanji, card: { ...kanji.card, front: '間', inWord: '世間' } }])] })
      renderStudy()

      expect(await screen.findByRole('heading', { name: '間 in 世間' })).toBeInTheDocument()
      expect(screen.getByRole('button', { name: 'Show answer' })).toBeInTheDocument()
    })

    it('studies due cards before new cards', async () => {
      const user = setup()
      api({ queue: [queue([scheduled('due', 'REVIEW')], [scheduled('new')])] })
      renderStudy()

      expect(await screen.findByRole('heading', { name: 'front due' })).toBeInTheDocument()
      await rate(user, 'Good')

      expect(await screen.findByRole('heading', { name: 'front new' })).toBeInTheDocument()
      expect(screen.getByText('New card')).toBeInTheDocument()
    })

    it('leaves new cards out while more due cards wait on the next page', async () => {
      const user = setup()
      const sent = api({
        queue: [queue([scheduled('due1', 'REVIEW')], [scheduled('new')], true), queue([scheduled('due2', 'REVIEW')], [])],
      })
      renderStudy()
      await screen.findByRole('heading', { name: 'front due1' })

      await rate(user, 'Good')

      // The new card was not queued after due1, so the queue ran out and was fetched again.
      expect(await screen.findByRole('heading', { name: 'front due2' })).toBeInTheDocument()
      expect(queries(sent)).toHaveLength(2)
      expect(screen.queryByRole('heading', { name: 'front new' })).not.toBeInTheDocument()
    })

    it('says you are done when nothing is due and there are no new cards', async () => {
      api({ queue: [queue([], [])] })

      renderStudy()

      // The list is also empty once you reach the daily limit, so the text must
      // not claim that you have no new cards at all.
      expect(await summary(/no new cards left for today/)).toBeInTheDocument()
      expect(screen.queryByRole('button', { name: 'Show answer' })).not.toBeInTheDocument()
    })

    it('fetches the queue again when you check again after finishing', async () => {
      const user = setup()
      api({ queue: [queue([], []), queue([], [scheduled('later')])] })
      renderStudy()

      await user.click(await screen.findByRole('button', { name: 'Check again' }))

      expect(await screen.findByRole('heading', { name: 'front later' })).toBeInTheDocument()
    })

    it('shows the error and lets you try again when the queue fails to load', async () => {
      const user = setup()
      api({ queue: [apiError('INTERNAL_SERVER_ERROR', 'Something broke.'), queue([scheduled('a')], [])] })
      renderStudy()

      const alert = await screen.findByRole('alert')
      expect(alert).toHaveTextContent("Couldn't load your cards: Something broke.")

      await user.click(within(alert).getByRole('button', { name: 'Try again' }))

      expect(await screen.findByRole('heading', { name: 'front a' })).toBeInTheDocument()
    })

    it('explains that the server is unreachable when the request fails', async () => {
      api({ queue: [new Error('offline')] })

      renderStudy()

      // Reading retries once by itself, a second later.
      expect(await screen.findByRole('alert', {}, { timeout: 3000 })).toHaveTextContent(
        'Could not reach the server. Check your connection, or try again in a few minutes.',
      )
    })

    it('reports an expired session instead of showing an error', async () => {
      api({ queue: [apiError('UNAUTHENTICATED')] })

      renderStudy()

      expect(await screen.findByText(EXPIRED)).toHaveAttribute('role', 'status')
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    })
  })

  describe('revealing and rating a card', () => {
    it('reveals the back and the four ratings when you show the answer', async () => {
      const user = setup()
      api({ queue: [queue([scheduled('a')], [])] })
      renderStudy()

      await user.click(await screen.findByRole('button', { name: 'Show answer' }))

      expect(screen.getByText('back a')).toBeInTheDocument()
      const ratings = within(screen.getByRole('group', { name: 'Rate your recall' }))
      expect(ratings.getAllByRole('button')).toHaveLength(4)
      for (const name of ['Again', 'Hard', 'Good', 'Easy']) ratings.getByRole('button', { name })
      expect(screen.queryByRole('button', { name: 'Show answer' })).not.toBeInTheDocument()
    })

    it('sends the card id and the rating you picked', async () => {
      const user = setup()
      const sent = api({ queue: [queue([scheduled('a'), scheduled('b')], [])] })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await rate(user, 'Hard')

      await screen.findByRole('heading', { name: 'front b' })
      expect(sent.filter((op) => op.name === 'AnswerCard')).toEqual([
        { name: 'AnswerCard', variables: { input: { cardId: 'a', rating: 'HARD' } } },
      ])
    })

    it('shows the next card with its answer hidden again', async () => {
      const user = setup()
      api({ queue: [queue([scheduled('a'), scheduled('b')], [])] })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await rate(user, 'Easy')

      expect(await screen.findByRole('heading', { name: 'front b' })).toBeInTheDocument()
      expect(screen.getByRole('button', { name: 'Show answer' })).toBeInTheDocument()
      expect(screen.queryByText('back b')).not.toBeInTheDocument()
    })

    it('fetches the first page again after the last card in the queue', async () => {
      const user = setup()
      const sent = api({ queue: [queue([scheduled('a')], []), queue([], [])] })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await rate(user, 'Good')

      expect(await summary(/You're done for now/)).toBeInTheDocument()
      expect(queries(sent)).toEqual([
        { name: 'StudyQueue', variables: { first: 20 } },
        { name: 'StudyQueue', variables: { first: 20 } },
      ])
    })

    it('ignores every rating while the answer is saving, so a double click cannot answer twice', async () => {
      const user = setup()
      const saving = deferred<Reply>()
      const sent = api({ queue: [queue([scheduled('a'), scheduled('b')], [])], answer: [saving.promise] })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await rate(user, 'Good')

      const group = screen.getByRole('group', { name: 'Rate your recall' })
      expect(group).toHaveAttribute('aria-busy', 'true')
      for (const button of within(group).getAllByRole('button')) expect(button).toHaveAttribute('aria-disabled', 'true')
      await user.click(within(group).getByRole('button', { name: 'Good' }))
      expect(sent.filter((op) => op.name === 'AnswerCard')).toHaveLength(1)

      saving.resolve(answered())
      expect(await screen.findByRole('heading', { name: 'front b' })).toBeInTheDocument()
    })

    it('keeps the card and shows the error when saving fails, so you can rate it again', async () => {
      const user = setup()
      api({ queue: [queue([scheduled('a'), scheduled('b')], [])], answer: [new Error('offline'), answered] })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await rate(user, 'Good')

      expect(await screen.findByRole('alert')).toHaveTextContent(
        "Couldn't save your answer: Could not reach the server. Check your connection, or try again in a few minutes.",
      )
      expect(screen.getByRole('heading', { name: 'front a' })).toBeInTheDocument()
      const good = screen.getByRole('button', { name: 'Good' })
      expect(good).toHaveAttribute('aria-disabled', 'false')

      await user.click(good)

      expect(await screen.findByRole('heading', { name: 'front b' })).toBeInTheDocument()
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    })

    it('reports an expired session when saving an answer', async () => {
      const user = setup()
      api({ queue: [queue([scheduled('a')], [])], answer: [apiError('UNAUTHENTICATED')] })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await rate(user, 'Good')

      expect(await screen.findByText(EXPIRED)).toHaveAttribute('role', 'status')
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    })
  })

  describe('when the card changed on the server (CONFLICT)', () => {
    it('reloads the queue and explains why, instead of showing an error', async () => {
      const user = setup()
      const sent = api({
        queue: [queue([scheduled('a'), scheduled('b')], []), queue([scheduled('c')], [])],
        answer: [apiError('CONFLICT', 'Please reload.')],
      })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await rate(user, 'Good')

      expect(await screen.findByRole('heading', { name: 'front c' })).toBeInTheDocument()
      expect(screen.getByText(/^That card changed on the server/)).toHaveAttribute('role', 'status')
      expect(screen.queryByText('Please reload.')).not.toBeInTheDocument()
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
      expect(queries(sent)).toHaveLength(2)
    })

    it('puts the notice in a live region that was already there, before the new card takes focus', async () => {
      const user = setup()
      const reloading = deferred<Reply>()
      api({ queue: [queue([scheduled('a')], []), reloading.promise], answer: [apiError('CONFLICT')] })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })
      const regions = screen.getAllByRole('status')

      await rate(user, 'Good')

      const notice = await screen.findByText(/^That card changed on the server/)
      expect(screen.getByText('Loading cards…')).toBeInTheDocument()
      expect(regions).toContain(notice)

      reloading.resolve(queue([scheduled('b')], []))
      await screen.findByRole('heading', { name: 'front b' })
      expect(notice).toHaveTextContent(/^That card changed on the server/)
    })

    it('clears the notice once you answer the next card', async () => {
      const user = setup()
      api({
        queue: [queue([scheduled('a')], []), queue([scheduled('b'), scheduled('c')], [])],
        answer: [apiError('CONFLICT'), answered],
      })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })
      await rate(user, 'Good')
      await screen.findByRole('heading', { name: 'front b' })

      await rate(user, 'Good')

      expect(await screen.findByRole('heading', { name: 'front c' })).toBeInTheDocument()
      expect(screen.queryByText(/^That card changed/)).not.toBeInTheDocument()
    })
  })

  describe('when the card was deleted (NOT_FOUND)', () => {
    it('reloads the queue and explains why, instead of leaving you stuck on the card', async () => {
      const user = setup()
      const sent = api({
        queue: [queue([scheduled('a'), scheduled('b')], []), queue([scheduled('b')], [])],
        answer: [apiError('NOT_FOUND', 'card not found')],
      })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await rate(user, 'Good')

      expect(await screen.findByRole('heading', { name: 'front b' })).toBeInTheDocument()
      expect(screen.getByText(/^That card was deleted/)).toHaveAttribute('role', 'status')
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
      expect(queries(sent)).toHaveLength(2)
    })
  })

  describe('keyboard and focus', () => {
    it('puts focus on Show answer when a card appears', async () => {
      api({ queue: [queue([scheduled('a')], [])] })

      renderStudy()

      expect(await screen.findByRole('button', { name: 'Show answer' })).toHaveFocus()
    })

    it('moves focus to the answer when it is revealed, so focus is not dropped', async () => {
      const user = setup()
      api({ queue: [queue([scheduled('a')], [])] })
      renderStudy()

      await user.click(await screen.findByRole('button', { name: 'Show answer' }))

      expect(screen.getByText('back a').parentElement).toHaveFocus()
    })

    it('lets you study with the keyboard alone', async () => {
      const user = setup()
      const sent = api({ queue: [queue([scheduled('a'), scheduled('b')], [])] })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await user.keyboard('{Enter}') // Show answer has focus
      await pass(300)
      await user.tab() // first rating: Again
      await user.keyboard('{Enter}')

      expect(await screen.findByRole('heading', { name: 'front b' })).toBeInTheDocument()
      expect(sent.find((op) => op.name === 'AnswerCard')?.variables).toEqual({ input: { cardId: 'a', rating: 'AGAIN' } })
    })
  })

  // covers: spec 0005 AC-13
  it('links back to Today when nothing is left', async () => {
    const user = setup()
    api({ queue: [queue([], [])] })
    const { address } = renderStudy()

    await user.click(await screen.findByRole('link', { name: 'Back to Today' }))

    expect(await screen.findByRole('heading', { level: 1, name: 'Today' })).toBeInTheDocument()
    expect(address()).toBe('/')
  })

  // covers: AC-8
  describe('refreshing the counts', () => {
    // The first counts must be in, so that only refreshes are counted after.
    async function countsLoaded(sent: Operation[]) {
      await vi.waitFor(() => expect(count(sent, 'StudyStats')).toBe(1))
      return count(sent, 'StudyStats')
    }

    it('refreshes after a saved answer', async () => {
      const user = setup()
      const sent = api({ queue: [queue([scheduled('a'), scheduled('b')], [])] })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })
      const before = await countsLoaded(sent)

      await rate(user, 'Good')
      await screen.findByRole('heading', { name: 'front b' })

      await vi.waitFor(() => expect(count(sent, 'StudyStats')).toBe(before + 1))
    })

    it('refreshes when you check again, because more cards may be due by then', async () => {
      const user = setup()
      const sent = api({ queue: [queue([], []), queue([scheduled('a')], [])] })
      renderStudy()
      const before = await countsLoaded(sent)

      await user.click(await screen.findByRole('button', { name: 'Check again' }))
      await screen.findByRole('heading', { name: 'front a' })

      await vi.waitFor(() => expect(count(sent, 'StudyStats')).toBe(before + 1))
    })

    it.each(['CONFLICT', 'NOT_FOUND', 'INTERNAL_SERVER_ERROR'])('refreshes after an answer fails with %s', async (code) => {
      const user = setup()
      const sent = api({ queue: [queue([scheduled('a')], [])], answer: [apiError(code)] })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })
      const before = await countsLoaded(sent)

      await rate(user, 'Good')

      await vi.waitFor(() => expect(count(sent, 'StudyStats')).toBe(before + 1))
    })

    it('refreshes once, not twice, after the last answer of the queue', async () => {
      const user = setup()
      const sent = api({ queue: [queue([scheduled('a')], []), queue([], [])] })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })
      const before = await countsLoaded(sent)

      await rate(user, 'Good')
      await summary(/You're done for now/)
      await new Promise((resolve) => setTimeout(resolve, 20))

      expect(count(sent, 'StudyStats')).toBe(before + 1)
    })
  })

  // covers: AC-9
  describe('never repeating a save or reusing a queue', () => {
    it('sends an answer once while offline, shows the error, and sends nothing when you are back', async () => {
      const user = setup()
      const sent = api({ queue: [queue([scheduled('a')], [])], answer: [new Error('offline')] })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })
      vi.spyOn(navigator, 'onLine', 'get').mockReturnValue(false)
      window.dispatchEvent(new Event('offline'))

      await rate(user, 'Good')

      expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't save your answer")
      vi.restoreAllMocks()
      window.dispatchEvent(new Event('online'))
      // Longer than the delay before a retry.
      await new Promise((resolve) => setTimeout(resolve, 1200))
      expect(count(sent, 'AnswerCard')).toBe(1)
    })

    it('keeps the card and the revealed answer when you switch tabs and return', async () => {
      const user = setup()
      const sent = api({ queue: [queue([scheduled('a')], []), queue([scheduled('b')], [])] })
      renderStudy()
      await user.click(await screen.findByRole('button', { name: 'Show answer' }))
      const stats = count(sent, 'StudyStats')

      window.dispatchEvent(new Event('visibilitychange'))

      // The counts do refresh, which shows that coming back was noticed.
      await vi.waitFor(() => expect(count(sent, 'StudyStats')).toBe(stats + 1))
      expect(count(sent, 'StudyQueue')).toBe(1)
      expect(screen.getByRole('heading', { name: 'front a' })).toBeInTheDocument()
      expect(screen.getByText('back a')).toBeInTheDocument()
    })

    it('fetches a new queue when you come back, and never shows the old card', async () => {
      const user = setup()
      const second = deferred<Reply>()
      let queues = 0
      mockApi((op) => {
        if (op.name === 'StudyStats') return studyStats()
        if (op.name === 'StudyStories') return studyStories()
        if (op.name === 'Decks') return { data: { decks: [] } }
        return ++queues === 1 ? queue([scheduled('old')], []) : second.promise
      })
      renderStudy()
      await screen.findByRole('heading', { name: 'front old' })

      await user.click(screen.getByRole('link', { name: 'Decks' }))
      await screen.findByRole('heading', { name: 'Your decks' })
      await user.click(screen.getByRole('link', { name: 'Study' }))

      expect(await screen.findByText('Loading cards…')).toBeInTheDocument()
      expect(screen.queryByRole('heading', { name: 'front old' })).not.toBeInTheDocument()
      second.resolve(queue([scheduled('fresh')], []))
      expect(await screen.findByRole('heading', { name: 'front fresh' })).toBeInTheDocument()
    })
  })

  const front = (id: string) => screen.findByRole('heading', { name: `front ${id}` })
  const reveal = async (user: ReturnType<typeof setup>) => {
    await user.click(screen.getByRole('button', { name: 'Show answer' }))
    await pass(300)
  }

  // covers: spec 0003 AC-1, AC-2, AC-4, AC-11
  describe('keys', () => {
    it('finishes a session with only Space and the number keys', async () => {
      const user = setup()
      const sent = api({ queue: [queue([scheduled('a'), scheduled('b')], []), queue([], [])] })
      renderStudy()
      await front('a')

      await user.keyboard(' ')
      expect(screen.getByText('back a')).toBeInTheDocument()
      expect(count(sent, 'AnswerCard')).toBe(0)
      await pass(300)
      await user.keyboard('1')
      await front('b')
      await user.keyboard(' ')
      await pass(300)
      await user.keyboard('4')

      expect(await screen.findByRole('heading', { name: 'Session summary' })).toHaveFocus()
      expect(screen.getByText('2 answers')).toBeInTheDocument()
      expect(screen.getAllByRole('definition').map((d) => d.textContent)).toEqual(['1', '0', '0', '1'])
    })

    it('work only while focus is in the card, and a click there turns them on again', async () => {
      const user = setup()
      const sent = api({ queue: [queue([scheduled('a'), scheduled('b')], [])] })
      renderStudy()
      await front('a')
      await reveal(user)

      screen.getByRole('link', { name: 'Decks' }).focus()
      await user.keyboard('3')
      expect(count(sent, 'AnswerCard')).toBe(0)

      await user.click(screen.getByText('front a'))
      await user.keyboard('3')
      await front('b')
      expect(count(sent, 'AnswerCard')).toBe(1)
    })

    it('show the answer with Space from anywhere in the card, without scrolling', async () => {
      const user = setup()
      api({ queue: [queue([scheduled('a')], [])] })
      renderStudy()
      await front('a')
      await user.click(screen.getByText('front a'))

      // False means that the default action, scrolling, was prevented.
      expect(fireEvent.keyDown(document.activeElement!, { key: ' ' })).toBe(false)
      expect(screen.getByText('back a')).toBeInTheDocument()
      expect(fireEvent.keyDown(document.activeElement!, { key: ' ' })).toBe(true)
    })

    it('ignore a held key, a modifier, and any rating before the answer shows', async () => {
      const user = setup()
      const sent = api({ queue: [queue([scheduled('a')], [])] })
      renderStudy()
      await front('a')
      await user.keyboard('3')
      await reveal(user)

      const target = document.activeElement!
      fireEvent.keyDown(target, { key: '3', repeat: true })
      for (const modifier of ['ctrlKey', 'altKey', 'metaKey']) fireEvent.keyDown(target, { key: '3', [modifier]: true })

      await pass(20)
      expect(count(sent, 'AnswerCard')).toBe(0)
    })

    it('stop a held Enter from pressing the focused button again and again', async () => {
      const user = setup()
      api({ queue: [queue([scheduled('a')], [])] })
      renderStudy()
      await front('a')
      // jsdom doesn't click on a repeated keydown as browsers do, so this checks
      // that the default action is prevented: fireEvent then returns false.
      const enter = (name: string, repeat: boolean) =>
        fireEvent.keyDown(screen.getByRole('button', { name }), { key: 'Enter', repeat })

      expect(enter('Show answer', true)).toBe(false)
      expect(enter('Show answer', false)).toBe(true)
      await reveal(user)
      expect(enter('Good', true)).toBe(false)
      expect(enter('Good', false)).toBe(true)
    })

    it('ignore ratings for 300 ms after the answer appears, by key and by click', async () => {
      const user = setup()
      const sent = api({ queue: [queue([scheduled('a'), scheduled('b')], [])] })
      renderStudy()
      await front('a')
      // Without user-event, which lets time pass between steps.
      fireEvent.click(screen.getByRole('button', { name: 'Show answer' }))
      fireEvent.click(screen.getByRole('button', { name: 'Good' }))
      fireEvent.keyDown(document.activeElement!, { key: '3' })
      await pass(100)
      fireEvent.keyDown(document.activeElement!, { key: '3' })
      expect(count(sent, 'AnswerCard')).toBe(0)

      await pass(300)
      await user.keyboard('3')
      await front('b')
      expect(count(sent, 'AnswerCard')).toBe(1)
    })

    it('still work after a failed save, and the answer counts once', async () => {
      const user = setup()
      api({ queue: [queue([scheduled('a'), scheduled('b')], [])], answer: [new Error('offline'), answered] })
      renderStudy()
      await front('a')
      await reveal(user)
      await user.click(screen.getByRole('button', { name: 'Good' }))
      await screen.findByRole('alert')
      expect(screen.getByText(/^0 answered/)).toBeInTheDocument()

      await user.keyboard('3')

      await front('b')
      expect(screen.getByText(/^1 answered/)).toBeInTheDocument()
    })

    it('name the key on each button, without changing what the button is called', async () => {
      const user = setup()
      api({ queue: [queue([scheduled('a')], [])] })
      renderStudy()
      await front('a')
      expect(screen.getByRole('button', { name: 'Show answer' })).toHaveAttribute('aria-keyshortcuts', 'Space')

      await reveal(user)

      const ratings = within(screen.getByRole('group', { name: 'Rate your recall' })).getAllByRole('button')
      expect(ratings.map((button) => button.getAttribute('aria-keyshortcuts'))).toEqual(['1', '2', '3', '4'])
    })
  })

  describe('stories', () => {
    const SE = { reading: 'せ', sounds: ['せ'], story: 'Say it to the world.' }
    const KEN = { reading: 'けん', sounds: ['げん'], story: 'The ken between two gates.' }
    const kanji = (kanji: string, learned: boolean, readings = [SE], meaningStory: string | null = null) => ({
      kanji,
      learned,
      meaningStory,
      readings,
    })
    // 世 is learned and 間 isn't.
    const both = () =>
      studyStories({ wordStory: 'People between worlds.', kanji: [kanji('世', true), kanji('間', false, [KEN], 'A gate.')] })
    const onlyHidden = () => studyStories({ kanji: [kanji('世', true)] })

    const section = () => screen.queryByRole('region', { name: 'Your stories' })
    const lines = () => [...section()!.querySelectorAll('p')].map((line) => line.textContent)
    const show = () => screen.queryByRole('button', { name: 'Show kanji stories' })
    const hide = () => screen.queryByRole('button', { name: 'Hide kanji stories' })
    const retry = () => screen.queryByRole('button', { name: 'Try again' })
    const FAILED = "Couldn't load your stories."
    const errorLine = () => screen.queryByText(FAILED, { ignore: '[role=status]' })
    const said = (text: string) => screen.queryAllByRole('status').filter((status) => status.textContent === text)

    async function start(replies: Partial<Replies>) {
      const user = setup()
      const sent = api({ queue: [queue([scheduled('a'), scheduled('b')], [])], ...replies })
      renderStudy()
      await front('a')
      await pass(0)
      return { user, sent }
    }

    // covers: spec 0012 AC-1, AC-2, AC-3, AC-7
    it('show under the answer and never before it, the word first and learned kanji behind a button', async () => {
      const { user, sent } = await start({ stories: both })
      expect(sent.filter((op) => op.name === 'StudyStories')).toEqual([{ name: 'StudyStories', variables: { cardId: 'a' } }])
      await user.keyboard('s')
      await pass(SECOND)
      expect(document.body.innerHTML).not.toMatch(/stories|People|gate|Say it/i)

      await reveal(user)
      expect(lines()).toEqual([
        'People between worlds.',
        '間 meaning',
        'A gate.',
        '間 けん, here げん',
        'The ken between two gates.',
      ])
      // Not in what a screen reader reads out as the answer.
      expect(document.activeElement).not.toContainElement(section())
      // The S pressed too early did nothing.
      await user.click(show()!)
      expect(lines().slice(-2)).toEqual(['世 せ', 'Say it to the world.'])
      await user.click(hide()!)
      expect(lines()).toHaveLength(5)
      expect(show()).toHaveAttribute('aria-keyshortcuts', 'S')
      expect(show()).not.toHaveAttribute('aria-expanded')
    })

    // covers: spec 0012 AC-5
    it('leave no trace on a card without any', async () => {
      const empty = { reading: 'せ', sounds: ['せ'], story: null }
      const { user } = await start({ stories: () => studyStories({ kanji: [{ ...kanji('世', true), readings: [empty] }] } as never) })
      await reveal(user)
      await pass(SECOND)
      expect(section()).not.toBeInTheDocument()
      expect(screen.queryByRole('button', { name: /stories/ })).not.toBeInTheDocument()
      expect(document.body).not.toHaveTextContent(/stories/i)
    })

    // covers: spec 0012 AC-10, AC-11
    it('open and hide with S, and the ratings still work by key', async () => {
      const { user, sent } = await start({ stories: onlyHidden })
      await reveal(user)
      const answer = document.activeElement!

      fireEvent.keyDown(answer, { key: 's', repeat: true })
      for (const modifier of ['ctrlKey', 'altKey', 'metaKey']) fireEvent.keyDown(answer, { key: 's', [modifier]: true })
      screen.getByRole('link', { name: 'Decks' }).focus()
      await user.keyboard('s')
      expect(show()).toBeInTheDocument()

      await user.click(screen.getByText('back a'))
      await user.keyboard('s')
      expect(hide()).toBeInTheDocument()
      await user.keyboard('S') // Caps Lock
      expect(show()).toBeInTheDocument()

      await user.click(show()!)
      expect(hide()).toHaveFocus()
      await user.keyboard('3')
      await front('b')
      expect(count(sent, 'AnswerCard')).toBe(1)
      // Each card starts closed.
      await reveal(user)
      expect(show()).toBeInTheDocument()
    })

    // covers: spec 0012 AC-9
    it('are asked for the next card only after the answer is saved', async () => {
      const saving = deferred<Reply>()
      const { user, sent } = await start({ answer: [saving.promise] })
      await reveal(user)
      await user.keyboard('3')
      await pass(SECOND)
      expect(count(sent, 'StudyStories')).toBe(1)

      saving.resolve(answered())
      await front('b')
      await vi.waitFor(() => expect(count(sent, 'StudyStories')).toBe(2))
    })

    // covers: spec 0012 AC-8, AC-9
    it('are asked again when a new round starts with the same card', async () => {
      const replies = [onlyHidden(), studyStories({ kanji: [kanji('世', false)] })]
      const { user, sent } = await start({
        queue: [queue([scheduled('a')], [])],
        stories: () => replies.shift()!,
      })
      await reveal(user)
      expect(show()).toBeInTheDocument()
      await user.keyboard('1')
      await vi.waitFor(() => expect(count(sent, 'StudyStories')).toBe(2))
      await reveal(user)
      expect(lines()).toEqual(['世 せ', 'Say it to the world.'])
      expect(show()).not.toBeInTheDocument()
    })

    // covers: spec 0012 AC-12, AC-14
    it('appear when they arrive after the answer, but never on the next card', async () => {
      const late: Record<string, ReturnType<typeof deferred<Reply>>> = { a: deferred(), b: deferred() }
      const { user } = await start({ stories: (id) => late[id].promise })
      await reveal(user)
      expect(section()).not.toBeInTheDocument()
      expect(errorLine()).not.toBeInTheDocument()

      await user.keyboard('3')
      await front('b')
      await reveal(user)
      late.a.resolve(studyStories({ wordStory: 'About a.' }))
      await pass(SECOND)
      expect(section()).not.toBeInTheDocument()

      const focused = document.activeElement
      late.b.resolve(studyStories({ wordStory: 'About b.' }))
      expect(await screen.findByText('About b.')).toBeInTheDocument()
      expect(focused).toHaveFocus()
    })

    // covers: spec 0012 AC-14
    it('stay the same when you come back to the tab', async () => {
      const { user, sent } = await start({ stories: both })
      await reveal(user)
      window.dispatchEvent(new Event('visibilitychange'))
      await pass(SECOND)
      expect(count(sent, 'StudyStories')).toBe(1)
    })

    // covers: spec 0012 AC-11, AC-13
    it('can fail and be tried again by keyboard, and the keys keep working', async () => {
      const second = deferred<Reply>()
      const third = deferred<Reply>()
      const replies = [apiError('INTERNAL_SERVER_ERROR'), second.promise, third.promise]
      const { user, sent } = await start({ stories: () => replies.shift() ?? studyStories() })
      expect(document.body).not.toHaveTextContent(FAILED)
      await reveal(user)
      expect(errorLine()).toBeInTheDocument()
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
      await pass(500)
      expect(said(FAILED)).toHaveLength(1)

      await user.tab()
      expect(retry()).toHaveFocus()
      await user.keyboard('{Enter}')
      await pass(SECOND)
      expect(retry()).toHaveFocus()
      expect(retry()).toHaveAttribute('aria-disabled', 'true')
      await user.keyboard('{Enter}')
      expect(count(sent, 'StudyStories')).toBe(2)

      // The same text is said again: it goes away and comes back.
      second.resolve(apiError('INTERNAL_SERVER_ERROR'))
      await vi.waitFor(() => expect(said(FAILED)).toHaveLength(0))
      await pass(500)
      expect(said(FAILED)).toHaveLength(1)

      expect(retry()).toHaveFocus()
      await user.keyboard('{Enter}')
      third.resolve(onlyHidden())
      await vi.waitFor(() => expect(show()).toBeInTheDocument())
      expect(errorLine()).not.toBeInTheDocument()
      expect(screen.getByText('back a').parentElement).toHaveFocus()
      await pass(500)
      expect(said('Your kanji stories are hidden.')).toHaveLength(1)
      await user.keyboard('s')
      expect(hide()).toBeInTheDocument()
      await user.keyboard('3')
      await front('b')
    })

    // covers: spec 0012 AC-13
    it('do not hold up the rating when they fail, and the next card tries by itself', async () => {
      const { user } = await start({ stories: (id) => (id === 'a' ? apiError('INTERNAL_SERVER_ERROR') : both()) })
      await reveal(user)
      expect(errorLine()).toBeInTheDocument()
      await user.keyboard('3')
      await front('b')
      await reveal(user)
      expect(section()).toBeInTheDocument()
      expect(errorLine()).not.toBeInTheDocument()
    })

    // covers: spec 0012 AC-13
    it('give up on a request that hangs', async () => {
      const limit = new AbortController()
      const timeout = vi.spyOn(AbortSignal, 'timeout').mockReturnValue(limit.signal)
      try {
        const { user, sent } = await start({ stories: () => new Promise<Reply>(() => {}) })
        await reveal(user)
        expect(timeout).toHaveBeenCalledWith(30_000)
        expect(errorLine()).not.toBeInTheDocument()
        limit.abort()
        await vi.waitFor(() => expect(errorLine()).toBeInTheDocument())
        // Not repeated by itself.
        await pass(5 * SECOND)
        expect(count(sent, 'StudyStories')).toBe(1)
      } finally {
        timeout.mockRestore()
      }
    })

    // covers: spec 0012 AC-13
    it('say nothing about a card that was deleted', async () => {
      const { user } = await start({ stories: () => apiError('NOT_FOUND') })
      await reveal(user)
      await pass(SECOND)
      expect(document.body).not.toHaveTextContent(/stories/i)
      expect(retry()).not.toBeInTheDocument()
    })

    // covers: spec 0012 AC-1, AC-17
    it.each([
      ['visible ones', both, 'Stories below the answer.'],
      ['only hidden ones', onlyHidden, 'Your kanji stories are hidden.'],
    ])('tell a screen reader about %s, once the answer shows', async (_name, stories, text) => {
      const { user } = await start({ stories })
      await pass(SECOND)
      expect(said(text)).toHaveLength(0)
      await reveal(user)
      await pass(500)
      expect(said(text)).toHaveLength(1)
    })
  })

  // covers: spec 0003 AC-5, AC-6
  describe('progress and Finish', () => {
    it('shows the saved answers and how many cards are left', async () => {
      const user = setup()
      const slow = deferred<Reply>()
      const stats = [studyStats(5, 3), slow.promise]
      api({ queue: [queue([scheduled('a'), scheduled('b')], [])], stats: () => stats.shift()! })
      renderStudy()
      await screen.findByText('0 answered, 8 left')
      expect(screen.queryByRole('button', { name: 'Finish' })).not.toBeInTheDocument()

      await rate(user, 'Good')

      // The last number stays until the new one arrives.
      expect(await screen.findByText('1 answered, 8 left')).toBeInTheDocument()
      slow.resolve(studyStats(4, 3))
      expect(await screen.findByText('1 answered, 7 left')).toBeInTheDocument()
    })

    it('never shows fewer cards than the queue still has', async () => {
      api({ queue: [queue([scheduled('a'), scheduled('b')], [])], stats: () => studyStats(1) })
      renderStudy()

      expect(await screen.findByText('0 answered, 2 left')).toBeInTheDocument()
    })

    it('shows only the answers when the counts fail, even with older counts in the cache', async () => {
      const user = setup()
      const stats = [studyStats(5), apiError('INTERNAL_SERVER_ERROR')]
      api({ queue: [queue([scheduled('a'), scheduled('b')], [])], stats: () => stats.shift()! })
      renderStudy()
      await screen.findByText('0 answered, 5 left')

      await rate(user, 'Good')

      expect(await screen.findByText('1 answered')).toBeInTheDocument()
      await user.click(screen.getByRole('button', { name: 'Finish' }))
      expect(screen.getByText('Cards are still ready.')).toBeInTheDocument()
    })

    it('finishes, then continues the same session on the same card with its answer hidden', async () => {
      const user = setup()
      api({ queue: [queue([scheduled('a'), scheduled('b')], [])], stats: () => studyStats(1) })
      renderStudy()
      await front('a')
      await rate(user, 'Good')
      await front('b')
      await reveal(user)

      await user.click(screen.getByRole('button', { name: 'Finish' }))
      expect(screen.getByRole('heading', { name: 'Session summary' })).toHaveFocus()
      expect(screen.getByText('1 card is still ready.')).toBeInTheDocument()
      expect(screen.getByText('1 answer')).toBeInTheDocument()

      await user.click(screen.getByRole('button', { name: 'Keep studying' }))
      expect(await front('b')).toBeInTheDocument()
      expect(screen.queryByText('back b')).not.toBeInTheDocument()
      expect(screen.getByText('1 answered, 1 left')).toBeInTheDocument()
    })

    it('does nothing on Finish while an answer is saving', async () => {
      const user = setup()
      const saving = deferred<Reply>()
      api({
        queue: [queue([scheduled('a'), scheduled('b'), scheduled('c')], [])],
        answer: [answered, saving.promise],
      })
      renderStudy()
      await front('a')
      await rate(user, 'Good')
      await front('b')
      await rate(user, 'Good')

      await user.click(screen.getByRole('button', { name: 'Finish' }))
      expect(screen.getByRole('heading', { name: 'front b' })).toBeInTheDocument()

      saving.resolve(answered())
      await front('c')
    })

    it('counts a card whose time passed as ready, and gives minutes only for the others', async () => {
      const user = setup()
      let dueNow = 1
      api({
        queue: [queue([scheduled('a'), scheduled('b'), scheduled('c')], [])],
        answer: [() => saved('a', 'LEARNING', MINUTE), () => saved('b', 'LEARNING', 10 * MINUTE)],
        stats: () => studyStats(dueNow),
      })
      renderStudy()
      await front('a')
      await rate(user, 'Again')
      await front('b')
      await rate(user, 'Good')
      await front('c')
      await pass(2 * MINUTE)
      dueNow = 2 // a is ready again, and c still is

      await user.click(screen.getByRole('button', { name: 'Finish' }))

      expect(await screen.findByText('2 cards are still ready. Next card in about 8 minutes.')).toBeInTheDocument()
    })

    it('leaves the card you were on out of the waiting message, because it is ready', async () => {
      const user = setup()
      api({
        queue: [queue([scheduled('a')], []), queue([scheduled('a', 'LEARNING')], [])],
        answer: [() => saved('a', 'LEARNING', MINUTE)],
      })
      renderStudy()
      await front('a')
      await rate(user, 'Again')
      await screen.findByText('Learning')

      await user.click(screen.getByRole('button', { name: 'Finish' }))

      expect(screen.getByText('1 card is still ready.')).toBeInTheDocument()
    })

    it('counts the card as ready once its time passes after Finish, and announces nothing', async () => {
      const user = setup()
      let dueNow = 1
      api({
        queue: [queue([scheduled('a'), scheduled('b')], [])],
        answer: [() => saved('a', 'LEARNING', MINUTE)],
        stats: () => studyStats(dueNow),
      })
      renderStudy()
      await front('a')
      await rate(user, 'Again')
      await front('b')
      await user.click(screen.getByRole('button', { name: 'Finish' }))
      expect(screen.getByText('1 card is still ready. Next card in less than a minute.')).toBeInTheDocument()

      dueNow = 2
      await pass(MINUTE)

      expect(await screen.findByText('2 cards are still ready.')).toBeInTheDocument()
      expect(announced()).toBe('')
    })
  })

  // covers: spec 0003 AC-8, AC-9, AC-10, AC-14
  describe('the end of the queue', () => {
    it.each([0, 60 * MINUTE, -60 * MINUTE])('says when the card returns, with a clock %i ms apart', async (ahead) => {
      const user = setup()
      const sent = api({
        queue: [queue([scheduled('a')], []), queue([], []), queue([scheduled('a', 'LEARNING')], [])],
        answer: [() => saved('a', 'LEARNING', MINUTE, ahead)],
      })
      renderStudy()
      await front('a')
      await rate(user, 'Again')

      expect(await screen.findByText('Next card in less than a minute.')).toBeInTheDocument()
      expect(screen.queryByRole('button', { name: 'Continue' })).not.toBeInTheDocument()
      expect(announced()).toBe('The next card comes back soon.')
      const heading = screen.getByRole('heading', { name: 'Session summary' })
      expect(heading).toHaveFocus()

      await pass(MINUTE)

      expect(announced()).toBe('A card is ready.')
      expect(heading).toHaveFocus()
      expect(count(sent, 'StudyQueue')).toBe(2)
      await user.click(screen.getByRole('button', { name: 'Continue' }))
      await front('a')
      expect(screen.getByText('1 answered, 1 left')).toBeInTheDocument()
    })

    it('keeps the minutes current without announcing them', async () => {
      const user = setup()
      api({
        queue: [queue([scheduled('a')], []), queue([], [])],
        answer: [() => saved('a', 'LEARNING', 10 * MINUTE)],
      })
      renderStudy()
      await front('a')
      await rate(user, 'Good')
      await screen.findByText('Next card in about 10 minutes.')
      const before = announced()

      await pass(2 * MINUTE)

      expect(await screen.findByText('Next card in about 8 minutes.')).toBeInTheDocument()
      expect(announced()).toBe(before)
    })

    it('does not offer a card again when it is gone', async () => {
      const user = setup()
      api({
        queue: [queue([scheduled('a')], []), queue([], [])],
        answer: [() => saved('a', 'LEARNING', MINUTE)],
      })
      renderStudy()
      await front('a')
      await rate(user, 'Again')
      await screen.findByText(/^Next card/)
      await pass(MINUTE)

      await user.click(screen.getByRole('button', { name: 'Continue' }))

      await summary(/^You're done for now/)
      expect(screen.queryByRole('button', { name: 'Continue' })).not.toBeInTheDocument()
    })

    it('says that cards in learning come back, when this visit does not know when', async () => {
      api({ queue: [queue([], [])], stats: () => studyStats(0, 0, 0, 2, 0) })
      renderStudy()

      expect(await summary('Cards you are learning come back in a few minutes.')).toBeInTheDocument()
      expect(screen.getByRole('heading', { name: 'Nothing to study right now' })).not.toHaveFocus()
    })

    it('does not say you are done from counts older than your last answer', async () => {
      const user = setup()
      const slow = deferred<Reply>()
      const stats = [nothingLeft(), slow.promise]
      api({ queue: [queue([scheduled('a')], []), queue([], [])], stats: () => stats.shift()! })
      renderStudy()
      await front('a')
      await rate(user, 'Good')

      expect(await summary('Nothing is ready right now.')).toBeInTheDocument()
      expect(announced()).toBe('')

      slow.resolve(studyStats(0, 0, 0, 1, 0))
      expect(await summary('Cards you are learning come back in a few minutes.')).toBeInTheDocument()
    })

    it('settles when the counts arrive before the empty queue', async () => {
      const slow = deferred<Reply>()
      mockApi((op) => (op.name === 'StudyQueue' ? slow.promise : nothingLeft()))
      renderStudy()
      await pass(SECOND)
      slow.resolve(queue([], []))

      expect(await summary(/^You're done for now/)).toBeInTheDocument()
    })

    it('does not say you are done when a refresh of the counts fails', async () => {
      const user = setup()
      const stats = [nothingLeft(), apiError('INTERNAL_SERVER_ERROR')]
      api({ queue: [queue([scheduled('a')], []), queue([], [])], stats: () => stats.shift()! })
      renderStudy()
      await front('a')
      await rate(user, 'Good')

      await vi.waitFor(() => expect(announced()).toBe('Nothing is ready right now.'))
      expect(screen.queryByText(/You're done/)).not.toBeInTheDocument()
    })

    it('offers Continue when the counts know of a card the queue missed', async () => {
      api({ queue: [queue([], [])], stats: () => studyStats(1) })
      renderStudy()

      expect(await screen.findByRole('button', { name: 'Continue' })).toBeInTheDocument()
      expect(screen.getByRole('heading', { name: 'Cards to study' })).toBeInTheDocument()
    })

    it('leaves focus alone when you moved it while the queue was loading', async () => {
      const user = setup()
      const slow = deferred<Reply>()
      let queues = 0
      mockApi((op) => {
        if (op.name === 'StudyStats') return nothingLeft()
        if (op.name === 'AnswerCard') return answered()
        return ++queues === 1 ? queue([scheduled('a')], []) : slow.promise
      })
      renderStudy()
      await front('a')
      await rate(user, 'Good')
      await screen.findByText('Loading cards…')
      screen.getByRole('link', { name: 'Decks' }).focus()

      slow.resolve(queue([], []))

      await screen.findByRole('heading', { name: 'Session summary' })
      expect(screen.getByRole('link', { name: 'Decks' })).toHaveFocus()
    })

    it('notices that a card is ready when you return to a tab whose timer was held back', async () => {
      const user = setup()
      api({
        queue: [queue([scheduled('a')], []), queue([], [])],
        answer: [() => saved('a', 'LEARNING', 10 * MINUTE)],
      })
      renderStudy()
      await front('a')
      await rate(user, 'Good')
      await screen.findByText('Next card in about 10 minutes.')

      // Moves the clock without running any timer, as a hidden tab can.
      vi.setSystemTime(Date.now() + 11 * MINUTE)
      fireEvent(document, new Event('visibilitychange'))

      expect(screen.getByRole('button', { name: 'Continue' })).toBeInTheDocument()
      expect(announced()).toBe('A card is ready.')
    })
  })

  // covers: spec 0003 AC-9, AC-10, AC-11
  describe('the session numbers', () => {
    it('survive a queue that fails to load', async () => {
      const user = setup()
      api({
        queue: [queue([scheduled('a')], []), apiError('INTERNAL_SERVER_ERROR'), queue([scheduled('b')], [])],
      })
      renderStudy()
      await front('a')
      await rate(user, 'Good')

      await user.click(await screen.findByRole('button', { name: 'Try again' }))

      await front('b')
      expect(screen.getByText('1 answered, 1 left')).toBeInTheDocument()
    })

    it('start at zero again after you leave the page', async () => {
      const user = setup()
      api({ queue: [queue([scheduled('a'), scheduled('b')], [])] })
      renderStudy()
      await front('a')
      await rate(user, 'Good')
      await screen.findByText('1 answered, 1 left')

      await user.click(screen.getByRole('link', { name: 'Decks' }))
      await screen.findByRole('heading', { name: 'Your decks' })
      await user.click(screen.getByRole('link', { name: 'Study' }))

      expect(await screen.findByText('0 answered, 2 left')).toBeInTheDocument()
      expect(screen.queryByRole('button', { name: 'Finish' })).not.toBeInTheDocument()
    })

    it.each(['CONFLICT', 'NOT_FOUND'])('do not count an answer refused with %s', async (code) => {
      const user = setup()
      api({ queue: [queue([scheduled('a')], []), queue([scheduled('b')], [])], answer: [apiError(code)] })
      renderStudy()
      await front('a')

      await rate(user, 'Good')

      await front('b')
      expect(screen.getByText('0 answered, 1 left')).toBeInTheDocument()
    })

    it('stop waiting for a card that turns out to be deleted, and still say why', async () => {
      const user = setup()
      api({
        queue: [queue([scheduled('a')], []), queue([scheduled('a', 'LEARNING')], []), queue([], [])],
        answer: [() => saved('a', 'LEARNING', 10 * MINUTE), apiError('NOT_FOUND')],
      })
      renderStudy()
      await front('a')
      await rate(user, 'Good')
      await screen.findByText('Learning')

      await rate(user, 'Good')

      expect(await summary(/^You're done for now/)).toBeInTheDocument()
      expect(screen.getByText(/^That card was deleted/)).toBeInTheDocument()
      expect(screen.getByText('1 answer')).toBeInTheDocument()
    })
  })
})
