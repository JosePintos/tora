import { act, createEvent, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import type { Word, WordSearchResult } from '../api/dictionary'
import { apiError, count, deferred, type Operation, type Reply } from '../test/api'
import { button, deckApi, fronts, mutations, newBack, newFront, newReading, openDeck } from '../test/deck'

const society: Word = {
  id: '1373970',
  forms: [
    { front: '世間', reading: 'せけん', common: true, notes: [] },
    { front: 'せけん', reading: null, common: true, notes: [] },
  ],
  meanings: [{ wordTypes: ['noun'], notes: ['formal'], glosses: ['world', 'society'], onlyFor: [] }],
}
const coffee: Word = {
  id: '1049180',
  forms: [{ front: 'コーヒー', reading: null, common: true, notes: [] }],
  meanings: [{ wordTypes: ['noun'], notes: [], glosses: ['coffee'], onlyFor: [] }],
}

function found(entries: Word[], more: Partial<WordSearchResult> = {}): Reply {
  return { data: { searchDictionary: { sourceDate: '2026-12-01', hasMore: false, entries, ...more } } }
}

type Answer = (op: Operation) => Reply | Promise<Reply> | undefined

// Searches get `search`, and every other change works unless `change` answers it.
const dictionaryApi = (search: Answer, change: Answer = () => undefined) =>
  deckApi([], (op) => (op.name === 'SearchDictionary' ? search(op) : change(op)))

const box = () => screen.getByRole('textbox', { name: 'Find a word' })
const news = () => screen.getAllByRole('status')[1]
const searches = (sent: Operation[]) =>
  sent.filter((op) => op.name === 'SearchDictionary').map((op) => op.variables.text)
const inputs = (sent: Operation[]) => mutations(sent).map((op) => op.variables.input as Record<string, unknown>)

async function find(user: Awaited<ReturnType<typeof openDeck>>['user'], text: string) {
  await user.clear(box())
  await user.type(box(), `${text}{Enter}`)
}

// covers: spec 0008 AC-1, AC-2
describe('searching', () => {
  it('is above the new card form', async () => {
    dictionaryApi(() => found([]))
    await openDeck()

    expect(box().compareDocumentPosition(newFront())).toBe(Node.DOCUMENT_POSITION_FOLLOWING)
  })

  it('sends one search for Enter and one for the button, with romaji as kana', async () => {
    const { sent } = dictionaryApi(() => found([society]))
    const { user } = await openDeck()

    await find(user, 'seken')
    await user.clear(box())
    await user.type(box(), '世間')
    await user.click(button('Find'))

    await waitFor(() => expect(searches(sent)).toEqual(['せけん', '世間']))
  })

  it('sends the same text again when you ask again', async () => {
    const { sent } = dictionaryApi(() => found([society]))
    const { user } = await openDeck()

    await find(user, '世間')
    await screen.findByText('1 word found.')
    await user.type(box(), '{Enter}')

    await waitFor(() => expect(count(sent, 'SearchDictionary')).toBe(2))
    expect(await screen.findByText('1 word found.')).toBeInTheDocument()
  })

  it('sends nothing for an empty box', async () => {
    const { sent } = dictionaryApi(() => found([]))
    const { user } = await openDeck()

    await user.type(box(), '  {Enter}')

    expect(searches(sent)).toEqual([])
  })

  it.each([
    ['held down', { repeat: true }],
    ['composing', { isComposing: true }],
    ['composing in Safari', { keyCode: 229 }],
  ])('stops Enter while %s', async (_name, how) => {
    dictionaryApi(() => found([]))
    await openDeck()

    const press = createEvent.keyDown(box(), { key: 'Enter', ...how })
    fireEvent(box(), press)

    // The browser sends a form with one input on the press itself.
    expect(press.defaultPrevented).toBe(true)
  })
})

// covers: spec 0008 AC-4, AC-7, AC-18
describe('the results', () => {
  it('shows the suggested writing, the first meaning and the credit', async () => {
    dictionaryApi(() => found([society, coffee]))
    const { user } = await openDeck()

    await find(user, 'せけん')

    expect(await screen.findByText('2 words found.')).toBe(news())
    const [first, second] = within(screen.getByRole('list', { name: 'Words found' })).getAllByRole('listitem')
    expect(within(first).getByRole('heading', { level: 3 })).toHaveTextContent('世間 せけん')
    expect(first).toHaveTextContent('world; society')
    expect(first).toHaveTextContent('noun, formal')
    expect(within(second).getByRole('button', { name: 'Use this word' })).toHaveAccessibleDescription('コーヒー')

    expect(screen.getByRole('link', { name: 'JMdict' })).toHaveAttribute(
      'href',
      'https://www.edrdg.org/wiki/index.php/JMdict-EDICT_Dictionary_Project',
    )
    expect(screen.getByRole('link', { name: 'CC BY-SA 4.0' })).toHaveAttribute(
      'href',
      'https://www.edrdg.org/edrdg/licence.html',
    )
    expect(screen.getByText(/^Data:/)).toHaveTextContent('2026-12-01')
  })

  it('says when there are more words', async () => {
    dictionaryApi(() => found([society], { hasMore: true }))
    const { user } = await openDeck()

    await find(user, 'せ')

    expect(await screen.findByText(/^More than 1 words found\. Type more/)).toBe(news())
  })

  it('never shows a late reply to an earlier search', async () => {
    const late = deferred<Reply>()
    dictionaryApi((op) => (op.variables.text === 'せけん' ? late.promise : found([coffee])))
    const { user } = await openDeck()

    await find(user, 'せけん')
    expect(news()).toHaveTextContent('Searching…')
    await find(user, 'コーヒー')
    await screen.findByText('1 word found.')
    await act(async () => late.resolve(found([society, society])))

    expect(news()).toHaveTextContent('1 word found.')
    expect(screen.queryByText('世間')).not.toBeInTheDocument()
  })

  it('tells nothing found from no dictionary, without the credit', async () => {
    dictionaryApi((op) => found([], op.variables.text === 'い' ? { sourceDate: null } : {}))
    const { user } = await openDeck()

    await find(user, 'あ')
    expect(await screen.findByText('No words found.')).toBe(news())
    await find(user, 'い')
    expect(await screen.findByText('No dictionary is loaded yet.')).toBe(news())
    expect(screen.queryByText(/^Data:/)).not.toBeInTheDocument()
  })

  it('shows why a search failed, and sends it only once', async () => {
    const { sent } = dictionaryApi(() => {
      throw new Error('offline')
    })
    const { user } = await openDeck()

    await find(user, 'あ')

    expect(await screen.findByRole('alert')).toHaveTextContent(/Couldn't search the dictionary: Could not reach/)
    expect(count(sent, 'SearchDictionary')).toBe(1)
    expect(news()).toBeEmptyDOMElement()
  })
})

// covers: spec 0008 AC-11, AC-13, AC-15
describe('using a word', () => {
  async function useWord(change?: Answer) {
    const server = dictionaryApi(() => found([society, coffee]), change)
    const app = await openDeck()
    await find(app.user, 'せけん')
    const [use, useCoffee] = await screen.findAllByRole('button', { name: 'Use this word' })
    await app.user.click(use)
    return { ...app, server, useCoffee }
  }
  const linkedTo = () => screen.queryByText(/^From the dictionary:/)

  it('fills the form, links it, and saves only when you add the card', async () => {
    const { user, server } = await useWord()

    expect(newFront()).toHaveValue('世間')
    expect(newReading()).toHaveValue('せけん')
    expect(newBack()).toHaveValue('world; society')
    expect(linkedTo()).toHaveTextContent('From the dictionary: 世間')
    expect(button(/^Add card/)).toHaveFocus()
    expect(mutations(server.sent)).toEqual([])

    await user.keyboard('{Enter}')

    await waitFor(() => expect(fronts()).toEqual(['世間']))
    expect(inputs(server.sent)).toEqual([
      {
        deckId: 'd1',
        front: '世間',
        reading: 'せけん',
        back: 'world; society',
        dictionaryEntryId: '1373970',
        requestId: expect.any(String),
      },
    ])
    expect(newFront()).toHaveValue('')
    expect(newReading()).toHaveValue('')
    expect(linkedTo()).not.toBeInTheDocument()
  })

  it('one long press of Enter fills the form but adds nothing', async () => {
    await useWord()

    const held = createEvent.keyDown(button(/^Add card/), { key: 'Enter', repeat: true })
    fireEvent(button(/^Add card/), held)

    expect(held.defaultPrevented).toBe(true)
  })

  it('replaces an earlier word, also its reading', async () => {
    const { user, server, useCoffee } = await useWord()

    await user.click(useCoffee)
    expect(newReading()).toHaveValue('')
    await user.click(button(/^Add card/))

    await waitFor(() => expect(fronts()).toEqual(['コーヒー']))
    expect(inputs(server.sent)[0]).toMatchObject({ front: 'コーヒー', dictionaryEntryId: '1049180' })
    expect(inputs(server.sent)[0]).not.toHaveProperty('reading')
  })

  it('keeps the link when you edit the texts, and drops it when you empty Front', async () => {
    const { user, server } = await useWord()

    await user.type(newFront(), '!')
    expect(linkedTo()).toBeInTheDocument()
    await user.clear(newFront())
    expect(linkedTo()).not.toBeInTheDocument()

    await user.type(newFront(), '猫')
    await user.click(button(/^Add card/))
    await waitFor(() => expect(fronts()).toEqual(['猫']))
    expect(inputs(server.sent)[0]).not.toHaveProperty('dictionaryEntryId')
  })

  it('keeps the text and the link when the API refuses the word', async () => {
    const { user } = await useWord(() => apiError('BAD_USER_INPUT', 'this word is no longer in the dictionary'))

    await user.click(button(/^Add card/))

    expect(await screen.findByRole('alert')).toHaveTextContent('this word is no longer in the dictionary')
    expect(newFront()).toHaveValue('世間')
    expect(linkedTo()).toBeInTheDocument()
  })

  it('repeats a lost card with the same ID, but not without its link', async () => {
    const { user, server } = await useWord(() => {
      throw new Error('offline')
    })
    const add = async (times: number) => {
      await user.click(button(/^Add card/))
      await waitFor(() => expect(mutations(server.sent)).toHaveLength(times))
      await screen.findByRole('alert')
    }

    await add(1)
    await add(2)
    await user.clear(newFront())
    await user.type(newFront(), '世間')
    await add(3)

    const [first, again, unlinked] = inputs(server.sent).map((input) => input.requestId)
    expect(again).toBe(first)
    expect(unlinked).not.toBe(first)
  })

  it('takes no other word while a card is being added', async () => {
    const reply = deferred<Reply>()
    const { user, useCoffee } = await useWord(() => reply.promise)

    await user.click(button(/^Add card/))
    expect(useCoffee).toHaveAttribute('aria-disabled', 'true')
    await user.click(useCoffee)

    expect(newFront()).toHaveValue('世間')
    await act(async () => reply.resolve(apiError('BAD_USER_INPUT')))
    expect(useCoffee).toHaveAttribute('aria-disabled', 'false')
  })
})
