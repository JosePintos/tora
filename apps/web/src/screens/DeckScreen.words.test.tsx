import { act, createEvent, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { Card } from '../api/cards'
import type { Word, WordSearchResult } from '../api/dictionary'
import { apiError, count, deferred, type Operation, type Reply } from '../test/api'
import {
  button,
  cat,
  deckApi,
  dialog,
  editFront,
  fronts,
  mutations,
  newBack,
  newFront,
  newReading,
  newSentence,
  openDeck,
} from '../test/deck'

const society: Word = {
  id: '1373970',
  forms: [
    { front: '世間', reading: 'せけん', common: true, notes: [], parts: null },
    { front: 'せけん', reading: null, common: true, notes: [], parts: null },
  ],
  meanings: [{ wordTypes: ['noun'], notes: ['formal'], glosses: ['world', 'society'], onlyFor: [] }],
  savedInDeckIds: [],
}
const coffee: Word = {
  id: '1049180',
  forms: [{ front: 'コーヒー', reading: null, common: true, notes: [], parts: null }],
  meanings: [{ wordTypes: ['noun'], notes: [], glosses: ['coffee'], onlyFor: [] }],
  savedInDeckIds: [],
}

function found(entries: Word[], more: Partial<WordSearchResult> = {}): Reply {
  return { data: { searchDictionary: { sourceDate: '2026-12-01', hasMore: false, kanjiSourceDate: null, kanji: [], entries, ...more } } }
}

type Answer = (op: Operation) => Reply | Promise<Reply> | undefined

// Searches get `search`, and every other change works unless `change` answers it.
const dictionaryApi = (search: Answer, change: Answer = () => undefined, cards: Card[] = []) =>
  deckApi(cards, (op) => (op.name === 'SearchDictionary' ? search(op) : change(op)))

const box = () => screen.getByRole('textbox', { name: 'Find a word' })
const news = () => screen.getAllByRole('status')[1]
const searches = (sent: Operation[]) =>
  sent.filter((op) => op.name === 'SearchDictionary').map((op) => op.variables.text)
const inputs = (sent: Operation[]) => mutations(sent).map((op) => op.variables.input as Record<string, unknown>)

type User = Awaited<ReturnType<typeof openDeck>>['user']

async function find(user: User, text: string) {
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

  it('sends nothing more when you come back to the tab', async () => {
    const { sent } = dictionaryApi(() => found([society]))
    const { user } = await openDeck()
    await find(user, 'せけん')
    await screen.findByText('1 word found.')
    const before = count(sent, 'Cards')

    act(() => void window.dispatchEvent(new Event('visibilitychange')))

    // The cards do load again, so the event worked.
    await waitFor(() => expect(count(sent, 'Cards')).toBe(before + 1))
    expect(count(sent, 'SearchDictionary')).toBe(1)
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
      'https://www.edrdg.org/wiki/JMdict-EDICT_Dictionary_Project.html',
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

  it('says the count again for another search with the same count', async () => {
    const replies = [deferred<Reply>(), deferred<Reply>(), deferred<Reply>()]
    let sent = 0
    dictionaryApi(() => replies[sent++].promise)
    const { user } = await openDeck()

    for (const [index, text] of ['せけん', 'コーヒー', 'せけん'].entries()) {
      await find(user, text)
      // The text must change in between, also for a word you looked up before.
      expect(news()).toHaveTextContent('Searching…')
      replies[index].resolve(found([society]))
      await waitFor(() => expect(news()).toHaveTextContent('1 word found.'))
    }
  })
})

// covers: spec 0008 AC-5, AC-6
describe('a search that finds nothing', () => {
  it.each([
    ['nothing found', {}, 'No words found. Try the dictionary form, such as 食べる and not 食べました.'],
    ['no dictionary', { sourceDate: null }, 'No dictionary is loaded yet. You can still add cards by hand.'],
  ])('says so: %s, without the credit', async (_name, more, message) => {
    dictionaryApi(() => found([], more))
    const { user } = await openDeck()

    await find(user, 'あ')

    await waitFor(() => expect(news()).toHaveTextContent(message))
    expect(button('Add it by hand')).toBeInTheDocument()
    expect(screen.queryByText(/^Data:/)).not.toBeInTheDocument()
  })

  it('puts what you typed in Front, and returns to the search after adding it', async () => {
    const { sent } = dictionaryApi(() => found([]))
    const { user } = await openDeck()
    await find(user, ' tabemashita ')
    // Changed since, but not searched for.
    await user.type(box(), 'x')

    await user.click(await screen.findByRole('button', { name: 'Add it by hand' }))
    expect(newFront()).toHaveValue('tabemashita')
    expect(newFront()).toHaveFocus()

    await user.type(newBack(), 'ate')
    await user.click(button(/^Add card/))
    await waitFor(() => expect(box()).toHaveFocus())
    expect(box()).toHaveValue('')
    expect(screen.queryByRole('button', { name: 'Add it by hand' })).not.toBeInTheDocument()
    expect(inputs(sent)[0]).not.toHaveProperty('dictionaryEntryId')
  })

  it('shows why it failed, sends it once, and tries again when you ask', async () => {
    let failing = true
    const { sent } = dictionaryApi(() => {
      if (failing) throw new Error('offline')
      return found([society])
    })
    const { user } = await openDeck()

    await find(user, 'あ')

    expect(await screen.findByRole('alert')).toHaveTextContent(/Couldn't search the dictionary: Could not reach/)
    expect(count(sent, 'SearchDictionary')).toBe(1)
    expect(news()).toBeEmptyDOMElement()
    expect(button('Add it by hand')).toBeInTheDocument()

    failing = false
    await user.click(button('Try again'))
    expect(await screen.findByText('1 word found.')).toBe(news())
    expect(box()).toHaveFocus()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(searches(sent)).toEqual(['あ', 'あ'])
  })

  it('gives up after 30 seconds, and can try again', async () => {
    const limits: { ms: number; stop: AbortController }[] = []
    vi.spyOn(AbortSignal, 'timeout').mockImplementation((ms) => {
      const stop = new AbortController()
      limits.push({ ms, stop })
      return stop.signal
    })
    dictionaryApi(() => deferred<Reply>().promise)
    const { user } = await openDeck()

    await find(user, 'あ')
    await waitFor(() => expect(limits.map(({ ms }) => ms)).toEqual([30_000]))
    act(() => limits[0].stop.abort())

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't search the dictionary")
    expect(button('Try again')).toBeInTheDocument()
  })
})

// covers: spec 0008 AC-8, AC-9, AC-11
describe('choosing', () => {
  const day: Word = {
    id: '1584660',
    forms: [
      { front: '明日', reading: 'あした', common: true, notes: [], parts: null },
      { front: '明日', reading: 'あす', common: true, notes: ['formal reading'], parts: null },
    ],
    meanings: [
      { wordTypes: ['noun'], notes: [], glosses: ['near future'], onlyFor: ['あす'] },
      ...['tomorrow', 'three', 'four', 'five', 'six', 'seven'].map((gloss) => ({
        wordTypes: ['noun'],
        notes: [],
        glosses: [gloss],
        onlyFor: [],
      })),
    ],
    savedInDeckIds: [],
  }
  async function findDay() {
    const server = dictionaryApi(() => found([day, coffee]))
    const app = await openDeck()
    await find(app.user, '明日')
    const [result, other] = await waitFor(() =>
      within(screen.getByRole('list', { name: 'Words found' })).getAllByRole('listitem'),
    )
    return { ...app, server, result: within(result), other: within(other) }
  }
  const meaning = (result: ReturnType<typeof within>, name: RegExp) => result.getByRole('checkbox', { name })

  it('suggests a writing and ticks the first meaning that fits it', async () => {
    const { result, other } = await findDay()

    const [first, second] = within(result.getByRole('group', { name: 'Writing 明日 あした' })).getAllByRole('radio')
    expect(first).toBeChecked()
    expect(second).toHaveAccessibleName('明日 あす formal reading')
    expect(meaning(result, /^near future noun only for あす$/)).not.toBeChecked()
    expect(meaning(result, /^tomorrow/)).toBeChecked()
    // Nothing to choose from.
    expect(other.queryByRole('radio')).not.toBeInTheDocument()
  })

  it('fills the card with what you choose, in the order of the dictionary', async () => {
    const { user, result } = await findDay()

    await user.click(meaning(result, /^three/))
    await user.click(meaning(result, /^near future/))
    await user.click(result.getByRole('radio', { name: /あす/ }))
    // Another writing keeps your ticks.
    expect(meaning(result, /^tomorrow/)).toBeChecked()
    await user.click(meaning(result, /^tomorrow/))
    await user.click(result.getByRole('button', { name: 'Use this word' }))

    expect(newFront()).toHaveValue('明日')
    expect(newReading()).toHaveValue('あす')
    expect(newBack()).toHaveValue('near future\nthree')
  })

  it('fills nothing without a meaning, and says why', async () => {
    const { user, result } = await findDay()

    await user.click(meaning(result, /^tomorrow/))
    await user.click(result.getByRole('button', { name: 'Use this word' }))

    expect(result.getByRole('alert')).toHaveTextContent('Tick at least one meaning.')
    expect(newFront()).toHaveValue('')
    await user.click(meaning(result, /^three/))
    expect(result.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('shows five meanings, and the rest when you ask', async () => {
    const { user, result } = await findDay()
    expect(result.getAllByRole('checkbox')).toHaveLength(5)

    await user.click(result.getByRole('button', { name: 'Show 2 more' }))

    expect(result.getAllByRole('checkbox')).toHaveLength(7)
    expect(meaning(result, /^six/)).toHaveFocus()
    expect(result.queryByRole('button', { name: /^Show/ })).not.toBeInTheDocument()
  })

  it('shows more than five when the ticked one comes later', async () => {
    const elsewhere = Array.from({ length: 6 }, (_, index) => ({
      wordTypes: ['noun'],
      notes: [],
      glosses: [`only あす ${index}`],
      onlyFor: ['あす'],
    }))
    const [, tomorrow, three] = day.meanings
    dictionaryApi(() => found([{ ...day, meanings: [...elsewhere, tomorrow, three] }]))
    const { user } = await openDeck()

    await find(user, '明日')

    expect(await screen.findByRole('checkbox', { name: /^tomorrow/ })).toBeChecked()
    expect(screen.getAllByRole('checkbox', { checked: true })).toHaveLength(1)
    expect(button('Show 1 more')).toBeInTheDocument()
  })

  it('forgets your choices when you search for something else', async () => {
    const { user, result } = await findDay()
    await user.click(result.getByRole('radio', { name: /あす/ }))
    await user.click(meaning(result, /^three/))

    await find(user, 'あした')

    await waitFor(() => expect(screen.getByRole('radio', { name: '明日 あした' })).toBeChecked())
    expect(screen.getByRole('checkbox', { name: /^three/ })).not.toBeChecked()
  })
})

// covers: spec 0008 AC-10
describe('words you already have', () => {
  it('names the decks, or none if a name is not known', async () => {
    dictionaryApi(() =>
      found([
        { ...society, savedInDeckIds: ['d1'] },
        { ...coffee, savedInDeckIds: ['d1', 'new'] },
        { ...coffee, id: '3' },
      ]),
    )
    const { user } = await openDeck()

    await find(user, 'せけん')

    const [first, second, third] = await waitFor(() =>
      within(screen.getByRole('list', { name: 'Words found' })).getAllByRole('listitem'),
    )
    expect(first).toHaveTextContent('You have this word, in Animals.')
    expect(second).toHaveTextContent('You have this word.')
    expect(third).not.toHaveTextContent('You have this word')
  })

  it('is up to date after you add a card by hand, and keeps your choices', async () => {
    let saved: string[] = []
    const { sent } = dictionaryApi(() => found([{ ...society, savedInDeckIds: saved }]))
    const { user } = await openDeck()
    await find(user, 'せけん')
    const [, kana] = await screen.findAllByRole('radio')
    await user.click(kana)

    saved = ['d1']
    await user.type(newFront(), '世間')
    await user.type(newBack(), 'world')
    await user.click(button(/^Add card/))

    expect(await screen.findByText('You have this word, in Animals.')).toBeInTheDocument()
    expect(screen.getAllByRole('radio')[1]).toBeChecked()
    expect(newFront()).toHaveFocus()
    expect(box()).toHaveValue('せけん')
    expect(count(sent, 'SearchDictionary')).toBe(2)
  })

  it.each([
    [
      'edit',
      async (user: User) => {
        await user.click(button('Edit 猫 (cat)'))
        await user.type(editFront(), '!')
        await user.click(button('Save'))
      },
    ],
    [
      'delete',
      async (user: User) => {
        await user.click(button('Delete 猫 (cat)'))
        await user.click(dialog().getByRole('button', { name: 'Delete' }))
      },
    ],
  ])('is up to date after you %s a card', async (_name, change) => {
    let saved = ['d1']
    dictionaryApi(() => found([{ ...society, savedInDeckIds: saved }]), undefined, [cat])
    const { user } = await openDeck()
    await find(user, 'せけん')
    await screen.findByText('You have this word, in Animals.')

    saved = []
    await change(user)

    await waitFor(() => expect(screen.queryByText(/^You have this word/)).not.toBeInTheDocument())
    expect(button('Use this word')).toBeInTheDocument()
  })

  it('keeps the results when only their refresh fails', async () => {
    let failing = false
    dictionaryApi(() => {
      if (failing) throw new Error('offline')
      return found([society])
    })
    const { user } = await openDeck()
    await find(user, 'せけん')
    await screen.findByText('1 word found.')

    failing = true
    await user.type(newFront(), '猫')
    await user.type(newBack(), 'cat')
    await user.click(button(/^Add card/))

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't refresh the words")
    expect(button('Use this word')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Add it by hand' })).not.toBeInTheDocument()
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
    // Ready for the next word.
    expect(box()).toHaveValue('')
    expect(box()).toHaveFocus()
    expect(news()).toBeEmptyDOMElement()
    expect(screen.queryByRole('list', { name: 'Words found' })).not.toBeInTheDocument()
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
    await waitFor(() => expect(useCoffee).toHaveAttribute('aria-disabled', 'false'))
  })

  it('keeps the form as it is while a card is being added', async () => {
    const reply = deferred<Reply>()
    const server = dictionaryApi(
      (op) => found(op.variables.text === 'ない' ? [] : [society, coffee]),
      () => reply.promise,
    )
    const { user } = await openDeck()
    await find(user, 'せけん')
    const [use, useCoffee] = await screen.findAllByRole('button', { name: 'Use this word' })
    await user.click(use)
    await user.click(useCoffee)
    await find(user, 'ない')
    await screen.findByRole('button', { name: 'Add it by hand' })
    await user.click(button(/^Add card/))
    await waitFor(() => expect(mutations(server.sent)).toHaveLength(1))

    for (const name of ['Undo', 'Remove link', 'Add it by hand']) {
      expect(button(name)).toHaveAttribute('aria-disabled', 'true')
      await user.click(button(name))
      expect(newFront()).toHaveValue('コーヒー')
      expect(linkedTo()).toHaveTextContent('コーヒー')
    }
    await act(async () => reply.resolve(apiError('BAD_USER_INPUT')))
  })

  // covers: spec 0008 AC-14
  it('leaves focus where you moved it, and still empties the search', async () => {
    const reply = deferred<Reply>()
    const { user } = await useWord(() => reply.promise)
    await user.click(button(/^Add card/))
    screen.getByRole('link', { name: '← All decks' }).focus()

    await act(async () =>
      reply.resolve({ data: { createCard: { id: 'n1', front: '世間', back: 'world', reading: 'せけん', sentence: null, inWord: null } } }),
    )

    expect(screen.getByRole('link', { name: '← All decks' })).toHaveFocus()
    expect(box()).toHaveValue('')
  })

  it('is a card typed by hand once you remove the link', async () => {
    const { user, server } = await useWord()

    await user.click(button('Remove link'))
    expect(linkedTo()).not.toBeInTheDocument()
    expect(newFront()).toHaveFocus()
    expect(newFront()).toHaveValue('世間')
    await user.click(button(/^Add card/))

    await waitFor(() => expect(newFront()).toHaveValue(''))
    expect(newFront()).toHaveFocus()
    expect(box()).toHaveValue('せけん')
    expect(inputs(server.sent)[0]).not.toHaveProperty('dictionaryEntryId')
  })

  it('sends a lost card with a new ID once you remove the link', async () => {
    const { user, server } = await useWord(() => {
      throw new Error('offline')
    })
    await user.click(button(/^Add card/))
    await screen.findByRole('alert')
    await user.click(button('Remove link'))
    await user.click(button(/^Add card/))
    await waitFor(() => expect(mutations(server.sent)).toHaveLength(2))

    const [linked, unlinked] = inputs(server.sent)
    expect(unlinked.requestId).not.toBe(linked.requestId)
    expect(unlinked).not.toHaveProperty('dictionaryEntryId')
  })
})

// covers: spec 0008 AC-12, AC-13
describe('undo', () => {
  const undo = () => screen.queryByRole('button', { name: 'Undo' })
  const texts = () => [newFront(), newReading(), newBack()].map((field) => (field as HTMLTextAreaElement).value)
  async function open() {
    const server = dictionaryApi((op) => found(op.variables.text === 'ない' ? [] : [society, coffee]))
    const app = await openDeck()
    const use = async (index: number) => app.user.click((await screen.findAllByRole('button', { name: 'Use this word' }))[index])
    return { ...app, server, use }
  }

  it('brings back what you typed, also after a double click', async () => {
    const { user, use } = await open()
    await user.type(newFront(), '猫')
    await user.type(newReading(), 'ねこ')
    await user.type(newBack(), 'cat')
    await find(user, 'せけん')

    await use(0)
    await use(0)
    expect(texts()).toEqual(['世間', 'せけん', 'world; society'])
    await user.click(undo()!)

    expect(texts()).toEqual(['猫', 'ねこ', 'cat'])
    expect(screen.queryByText(/^From the dictionary:/)).not.toBeInTheDocument()
    expect(undo()).not.toBeInTheDocument()
    expect(newFront()).toHaveFocus()
  })

  // covers: spec 0014 AC-2, AC-4
  it('leaves your sentence alone, and typing one keeps Undo', async () => {
    const { user, use, server } = await open()
    await user.type(newFront(), '猫')
    await user.type(newSentence(), '世間は')
    await find(user, 'せけん')

    await use(0)
    expect(newSentence()).toHaveValue('世間は')
    await user.type(newSentence(), '狭い。')
    await user.click(undo()!)
    expect(texts()).toEqual(['猫', '', ''])
    expect(newSentence()).toHaveValue('世間は狭い。')

    await find(user, 'ない')
    await user.click(await screen.findByRole('button', { name: 'Add it by hand' }))
    expect(newSentence()).toHaveValue('世間は狭い。')

    await find(user, 'せけん')
    await use(0)
    await user.click(button(/^Add card/))
    await waitFor(() => expect(newSentence()).toHaveValue(''))
    expect(inputs(server.sent)[0]).toMatchObject({ front: '世間', sentence: '世間は狭い。', dictionaryEntryId: '1373970' })
  })

  it('brings back the word before, with its link', async () => {
    const { user, use, server } = await open()
    await find(user, 'せけん')
    await use(0)
    // The form was empty, so there is nothing to bring back.
    expect(undo()).not.toBeInTheDocument()

    await use(1)
    await user.click(undo()!)
    expect(screen.getByText(/^From the dictionary:/)).toHaveTextContent('世間')
    await user.click(button(/^Add card/))

    await waitFor(() => expect(box()).toHaveFocus())
    expect(inputs(server.sent)[0]).toMatchObject({ front: '世間', reading: 'せけん', dictionaryEntryId: '1373970' })
  })

  it('brings back a word that Add it by hand replaced', async () => {
    const { user, use } = await open()
    await find(user, 'せけん')
    await use(0)
    await find(user, 'ない')
    await user.click(await screen.findByRole('button', { name: 'Add it by hand' }))
    expect(texts()).toEqual(['ない', '', ''])
    expect(screen.queryByText(/^From the dictionary:/)).not.toBeInTheDocument()

    await user.click(undo()!)

    expect(texts()).toEqual(['世間', 'せけん', 'world; society'])
    expect(screen.getByText(/^From the dictionary:/)).toHaveTextContent('世間')
  })

  it.each([
    ['edit Reading', newReading],
    ['edit Back', newBack],
  ])('goes away when you %s', async (_name, field) => {
    const { user, use } = await open()
    await user.type(newBack(), 'cat')
    await find(user, 'せけん')
    await use(0)
    expect(undo()).toBeInTheDocument()

    await user.type(field(), 'x')

    expect(undo()).not.toBeInTheDocument()
    expect(screen.getByText(/^From the dictionary:/)).toBeInTheDocument()
  })
})
