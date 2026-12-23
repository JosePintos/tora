import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { CardState, ScheduledCard } from '../api/types'
import { apiError, deferred, mockApi, type Operation, type Reply } from '../test/api'
import { StudyScreen } from './StudyScreen'

function scheduled(id: string, state: CardState = 'NEW'): ScheduledCard {
  return { card: { id, front: `front ${id}`, back: `back ${id}` }, schedule: { state } }
}

function queue(due: ScheduledCard[], fresh: ScheduledCard[], moreDue = false): Reply {
  return {
    data: {
      dueCards: { edges: due.map((node) => ({ node })), pageInfo: { hasNextPage: moreDue } },
      newCards: { edges: fresh.map((node) => ({ node })) },
    },
  }
}

const answered: Reply = { data: { answerCard: { cardId: 'x' } } }

// api routes each operation to its own list of replies, used in order. The
// last reply repeats once a list runs out.
function api(replies: { queue: (Reply | Error)[]; answer?: (Reply | Error | Promise<Reply>)[] }): Operation[] {
  let q = 0
  let a = 0
  return mockApi((op) => {
    const list = op.name === 'StudyQueue' ? replies.queue : (replies.answer ?? [answered])
    const index = op.name === 'StudyQueue' ? q++ : a++
    const reply = list[Math.min(index, list.length - 1)]
    if (reply instanceof Error) throw reply
    return reply
  })
}

function renderStudy() {
  const props = { onBack: vi.fn(), onCountsChanged: vi.fn(), onUnauthenticated: vi.fn() }
  render(<StudyScreen {...props} />)
  return props
}

async function rate(user: ReturnType<typeof userEvent.setup>, label: string) {
  await user.click(screen.getByRole('button', { name: 'Show answer' }))
  await user.click(screen.getByRole('button', { name: label }))
}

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

      expect(await screen.findByRole('heading', { name: 'front a' })).toHaveAttribute('lang', 'ja')
    })

    it('studies due cards before new cards', async () => {
      const user = userEvent.setup()
      api({ queue: [queue([scheduled('due', 'REVIEW')], [scheduled('new')])] })
      renderStudy()

      expect(await screen.findByRole('heading', { name: 'front due' })).toBeInTheDocument()
      await rate(user, 'Good')

      expect(await screen.findByRole('heading', { name: 'front new' })).toBeInTheDocument()
      expect(screen.getByText('New card')).toBeInTheDocument()
    })

    it('leaves new cards out while more due cards wait on the next page', async () => {
      const user = userEvent.setup()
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
      expect(await screen.findByText(/no new cards left for today/)).toBeInTheDocument()
      expect(screen.queryByRole('button', { name: 'Show answer' })).not.toBeInTheDocument()
    })

    it('fetches the queue again when you check again after finishing', async () => {
      const user = userEvent.setup()
      api({ queue: [queue([], []), queue([], [scheduled('later')])] })
      renderStudy()

      await user.click(await screen.findByRole('button', { name: 'Check again' }))

      expect(await screen.findByRole('heading', { name: 'front later' })).toBeInTheDocument()
    })

    it('shows the error and lets you try again when the queue fails to load', async () => {
      const user = userEvent.setup()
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

      expect(await screen.findByRole('alert')).toHaveTextContent('Could not reach the server. Is the API running?')
    })

    it('reports an expired session instead of showing an error', async () => {
      api({ queue: [apiError('UNAUTHENTICATED')] })

      const { onUnauthenticated } = renderStudy()

      await vi.waitFor(() => expect(onUnauthenticated).toHaveBeenCalledTimes(1))
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    })
  })

  describe('revealing and rating a card', () => {
    it('reveals the back and the four ratings when you show the answer', async () => {
      const user = userEvent.setup()
      api({ queue: [queue([scheduled('a')], [])] })
      renderStudy()

      await user.click(await screen.findByRole('button', { name: 'Show answer' }))

      expect(screen.getByText('back a')).toBeInTheDocument()
      const ratings = within(screen.getByRole('group', { name: 'Rate your recall' })).getAllByRole('button')
      expect(ratings.map((b) => b.textContent)).toEqual(['Again', 'Hard', 'Good', 'Easy'])
      expect(screen.queryByRole('button', { name: 'Show answer' })).not.toBeInTheDocument()
    })

    it('sends the card id and the rating you picked', async () => {
      const user = userEvent.setup()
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
      const user = userEvent.setup()
      api({ queue: [queue([scheduled('a'), scheduled('b')], [])] })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await rate(user, 'Easy')

      expect(await screen.findByRole('heading', { name: 'front b' })).toBeInTheDocument()
      expect(screen.getByRole('button', { name: 'Show answer' })).toBeInTheDocument()
      expect(screen.queryByText('back b')).not.toBeInTheDocument()
    })

    it('fetches the first page again after the last card in the queue', async () => {
      const user = userEvent.setup()
      const sent = api({ queue: [queue([scheduled('a')], []), queue([], [])] })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await rate(user, 'Good')

      expect(await screen.findByText(/You're done for now/)).toBeInTheDocument()
      expect(queries(sent)).toEqual([
        { name: 'StudyQueue', variables: { first: 20 } },
        { name: 'StudyQueue', variables: { first: 20 } },
      ])
    })

    it('disables every rating while the answer is saving, so a double click cannot answer twice', async () => {
      const user = userEvent.setup()
      const saving = deferred<Reply>()
      const sent = api({ queue: [queue([scheduled('a'), scheduled('b')], [])], answer: [saving.promise] })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await rate(user, 'Good')

      const group = screen.getByRole('group', { name: 'Rate your recall' })
      expect(group).toHaveAttribute('aria-busy', 'true')
      for (const button of within(group).getAllByRole('button')) expect(button).toBeDisabled()
      await user.click(within(group).getByRole('button', { name: 'Good' }))
      expect(sent.filter((op) => op.name === 'AnswerCard')).toHaveLength(1)

      saving.resolve(answered)
      expect(await screen.findByRole('heading', { name: 'front b' })).toBeInTheDocument()
    })

    it('keeps the card and shows the error when saving fails, so you can rate it again', async () => {
      const user = userEvent.setup()
      api({ queue: [queue([scheduled('a'), scheduled('b')], [])], answer: [new Error('offline'), answered] })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await rate(user, 'Good')

      expect(await screen.findByRole('alert')).toHaveTextContent(
        "Couldn't save your answer: Could not reach the server. Is the API running?",
      )
      expect(screen.getByRole('heading', { name: 'front a' })).toBeInTheDocument()
      const good = screen.getByRole('button', { name: 'Good' })
      expect(good).toBeEnabled()

      await user.click(good)

      expect(await screen.findByRole('heading', { name: 'front b' })).toBeInTheDocument()
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    })

    it('reports an expired session when saving an answer', async () => {
      const user = userEvent.setup()
      api({ queue: [queue([scheduled('a')], [])], answer: [apiError('UNAUTHENTICATED')] })
      const { onUnauthenticated } = renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await rate(user, 'Good')

      await vi.waitFor(() => expect(onUnauthenticated).toHaveBeenCalledTimes(1))
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    })
  })

  describe('when the card changed on the server (CONFLICT)', () => {
    it('reloads the queue and explains why, instead of showing an error', async () => {
      const user = userEvent.setup()
      const sent = api({
        queue: [queue([scheduled('a'), scheduled('b')], []), queue([scheduled('c')], [])],
        answer: [apiError('CONFLICT', 'Please reload.')],
      })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await rate(user, 'Good')

      expect(await screen.findByRole('heading', { name: 'front c' })).toBeInTheDocument()
      expect(screen.getByRole('status')).toHaveTextContent('That card changed on the server')
      expect(screen.queryByText('Please reload.')).not.toBeInTheDocument()
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
      expect(queries(sent)).toHaveLength(2)
    })

    it('clears the notice once you answer the next card', async () => {
      const user = userEvent.setup()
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
      expect(screen.queryByRole('status')).not.toBeInTheDocument()
    })
  })

  describe('when the card was deleted (NOT_FOUND)', () => {
    it('reloads the queue and explains why, instead of leaving you stuck on the card', async () => {
      const user = userEvent.setup()
      const sent = api({
        queue: [queue([scheduled('a'), scheduled('b')], []), queue([scheduled('b')], [])],
        answer: [apiError('NOT_FOUND', 'card not found')],
      })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await rate(user, 'Good')

      expect(await screen.findByRole('heading', { name: 'front b' })).toBeInTheDocument()
      expect(screen.getByRole('status')).toHaveTextContent('That card was deleted')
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
      const user = userEvent.setup()
      api({ queue: [queue([scheduled('a')], [])] })
      renderStudy()

      await user.click(await screen.findByRole('button', { name: 'Show answer' }))

      expect(screen.getByText('back a').parentElement).toHaveFocus()
    })

    it('lets you study with the keyboard alone', async () => {
      const user = userEvent.setup()
      const sent = api({ queue: [queue([scheduled('a'), scheduled('b')], [])] })
      renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await user.keyboard('{Enter}') // Show answer has focus
      await user.tab() // first rating: Again
      await user.keyboard('{Enter}')

      expect(await screen.findByRole('heading', { name: 'front b' })).toBeInTheDocument()
      expect(sent.find((op) => op.name === 'AnswerCard')?.variables).toEqual({ input: { cardId: 'a', rating: 'AGAIN' } })
    })
  })

  it('goes back to all decks', async () => {
    const user = userEvent.setup()
    api({ queue: [queue([], [])] })
    const { onBack } = renderStudy()

    await user.click(screen.getByRole('button', { name: '← All decks' }))

    expect(onBack).toHaveBeenCalledTimes(1)
  })

  describe('telling the header that the counts changed', () => {
    it('reports each saved answer', async () => {
      const user = userEvent.setup()
      api({ queue: [queue([scheduled('a'), scheduled('b')], [])] })
      const { onCountsChanged } = renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await rate(user, 'Good')
      await screen.findByRole('heading', { name: 'front b' })

      expect(onCountsChanged).toHaveBeenCalledTimes(1)
    })

    it('reports a reload of the queue, because more cards may be due by then', async () => {
      const user = userEvent.setup()
      api({ queue: [queue([], []), queue([scheduled('a')], [])] })
      const { onCountsChanged } = renderStudy()

      await user.click(await screen.findByRole('button', { name: 'Check again' }))
      await screen.findByRole('heading', { name: 'front a' })

      expect(onCountsChanged).toHaveBeenCalledTimes(1)
    })

    it('reports nothing when the answer was not saved', async () => {
      const user = userEvent.setup()
      api({ queue: [queue([scheduled('a')], [])], answer: [apiError('INTERNAL_SERVER_ERROR')] })
      const { onCountsChanged } = renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await rate(user, 'Good')
      await screen.findByRole('alert')

      expect(onCountsChanged).not.toHaveBeenCalled()
    })

    it.each(['CONFLICT', 'NOT_FOUND'])('reports a card that changed elsewhere (%s)', async (code) => {
      const user = userEvent.setup()
      api({ queue: [queue([scheduled('a')], []), queue([scheduled('b')], [])], answer: [apiError(code)] })
      const { onCountsChanged } = renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await rate(user, 'Good')
      await screen.findByRole('heading', { name: 'front b' })

      expect(onCountsChanged).toHaveBeenCalledTimes(1)
    })

    it('reports the last answer of the queue once, not twice', async () => {
      const user = userEvent.setup()
      api({ queue: [queue([scheduled('a')], []), queue([], [])] })
      const { onCountsChanged } = renderStudy()
      await screen.findByRole('heading', { name: 'front a' })

      await rate(user, 'Good')
      await screen.findByText(/You're done for now/)

      expect(onCountsChanged).toHaveBeenCalledTimes(1)
    })
  })
})
