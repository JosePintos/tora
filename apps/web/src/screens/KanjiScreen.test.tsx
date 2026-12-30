import { act, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import type { Card } from '../api/cards'
import type { KanjiPage, KanjiWord, ListedKanji } from '../api/kanji'
import type { CardStories } from '../api/stories'
import { apiError, count, deferred, mockApi, studyStats, type Operation, type Reply } from '../test/api'
import { renderApp } from '../test/app'

const word = (cardId: string, front: string, reading: string | null, back: string, ...sounds: string[]): KanjiWord => ({
  cardId,
  front,
  reading,
  back,
  sounds,
})
const human = word('human', '人間', 'にんげん', 'human being', 'げん')
const society = word('society', '世間', 'せけん', 'society', 'けん')
const time = word('time', '時間', 'じかん', 'time', 'かん')

// The page of 間 with two readings, and nothing of your own but the words.
const interval = (more: Partial<KanjiPage> = {}): KanjiPage => ({
  meanings: ['interval', 'space'],
  onReadings: ['カン', 'ケン'],
  kunReadings: ['あいだ', 'ま'],
  kanjiSourceDate: '2026-12-28',
  progress: 'NO_CARD',
  kanjiCardId: null,
  meaningStory: null,
  readings: [
    { reading: 'けん', story: null, words: [human, society] },
    { reading: 'かん', story: null, words: [time] },
  ],
  otherWords: [],
  hasMore: false,
  ...more,
})
const noWords = { readings: [], otherWords: [] }

const card: Card = { id: 'society', front: '世間', back: 'society', reading: 'せけん', sentence: null, inWord: null }
const kanjiCard: Card = { id: 'k', front: '間', back: 'interval', reading: 'けん', sentence: null, inWord: '世間' }
const stories: CardStories = {
  card: { ...card, deckId: 'd1' },
  wordStory: null,
  kanji: [{ kanji: '間', meanings: ['interval'], meaningStory: null, readings: [{ reading: 'けん', sounds: ['けん'], story: null }] }],
  kanjiSourceDate: null,
}

// A small server. A test changes `page` and `list`, or answers a request itself.
function kanjiApi(page: KanjiPage = interval(), reply: (op: Operation) => Reply | Promise<Reply> | undefined = () => undefined) {
  const item: ListedKanji = { kanji: '間', meaning: 'interval', wordCount: 3, progress: 'NO_CARD' }
  const server = { page, list: [item], sent: [] as Operation[] }
  server.sent = mockApi((op) => {
    const own = reply(op)
    if (own) return own
    switch (op.name) {
      case 'KanjiPage':
        return { data: { kanjiPage: server.page } }
      case 'MyKanji':
        return { data: { myKanji: { kanjiSourceDate: '2026-12-28', kanji: server.list } } }
      case 'CardStories':
        return { data: { cardStories: stories } }
      case 'SaveKanjiStory':
        return { data: { saveKanjiStory: (op.variables.input as { story: string }).story } }
      case 'Cards':
        return { data: { cards: [card, kanjiCard] } }
      case 'CreateCard':
        return { data: { createCard: { ...card, id: 'new' } } }
      case 'UpdateCard':
        return { data: { updateCard: card } }
      case 'DeleteCard':
        return { data: { deleteCard: op.variables.cardId } }
      case 'Decks':
        return { data: { decks: [{ id: 'd1', name: 'Animals', cardCount: 2 }] } }
      default:
        return studyStats()
    }
  })
  return server
}

async function open(address = '/kanji/間') {
  const user = userEvent.setup()
  const app = renderApp(address)
  await waitFor(() => expect(document.querySelector('[aria-busy=true]')).not.toBeInTheDocument())
  const go = (to: string) => act(() => app.router.navigate(to))
  return { user, go, ...app }
}

const group = (name: string) => within(screen.getByRole('region', { name }))
const text = (element: HTMLElement) => element.textContent
const link = (name: string) => screen.queryByRole('link', { name })
const refetch = () => act(() => void document.dispatchEvent(new Event('visibilitychange', { bubbles: true })))
const HINT = 'To write the first story for a reading, use the Stories link of a word with that reading.'

// covers: spec 0013 AC-1, AC-3, AC-5, AC-6, AC-7, AC-16
describe('the page of a kanji', () => {
  it('has its meanings and readings, and your words by reading', async () => {
    const server = kanjiApi()
    await open()

    expect(server.sent.find((op) => op.name === 'KanjiPage')?.variables).toEqual({ kanji: '間' })
    expect(document.title).toBe('間 · Tora')
    expect(within(screen.getByRole('heading', { level: 1, name: '間' })).getByText('間')).toHaveAttribute('lang', 'ja')
    expect(link('← All your kanji')).toHaveAttribute('href', '/kanji')
    expect(screen.getByText('interval; space')).toBeVisible()
    expect(screen.getByText('カン、ケン')).toHaveAttribute('lang', 'ja')
    expect(screen.getByText('カン、ケン').closest('p')).toHaveTextContent('On: カン、ケン Kun: あいだ、ま')
    expect(screen.getAllByRole('heading', { level: 2 }).map(text)).toEqual(['けん', 'かん'])
    expect(screen.getByText(/^Kanji:/)).toHaveTextContent('Kanji: KANJIDIC2 by EDRDG, CC BY-SA 4.0, 2026-12-28.')

    expect(group('けん').getByText('2 words')).toBeVisible()
    const rows = group('けん').getAllByRole('listitem')
    expect(rows).toHaveLength(2)
    expect(rows[0]).toHaveTextContent('人間 にんげん · here げんhuman beingStories')
    // The same sound as the title needs no note.
    expect(rows[1]).toHaveTextContent('世間 せけんsocietyStories')
    expect(group('かん').getByText('1 word')).toBeVisible()
    expect(link('Stories for 時間 (time)')).toHaveAttribute('href', '/cards/time/stories')
  })

  it('has your stories as text, also for a reading that no word uses', async () => {
    kanjiApi(
      interval({
        meaningStory: 'A gate.\n<b>Sun</b>',
        readings: [
          { reading: 'けん', story: 'Ken', words: [society] },
          { reading: 'ま', story: 'A room.', words: [] },
        ],
      }),
    )
    await open()

    expect(screen.getByText(/<b>Sun<\/b>/).textContent).toBe('A gate.\n<b>Sun</b>')
    expect(group('けん').getByText('Ken')).toBeVisible()
    expect(group('ま').getByText('A room.')).toBeVisible()
    expect(group('ま').getByText('None of your words use this reading.')).toBeVisible()
    expect(group('ま').queryByRole('list')).not.toBeInTheDocument()
    expect(screen.queryByText('None of your words use it.')).not.toBeInTheDocument()
  })

  it('has the words that Tora can not split in a last group', async () => {
    kanjiApi(interval({ otherWords: [word('x', '間に合う', null, 'to be in time')] }))
    await open()

    expect(screen.getAllByRole('heading', { level: 2 }).map(text)).toEqual(['けん', 'かん', 'Other words'])
    expect(group('Other words').getByText(/^Tora can't tell how/)).toHaveTextContent("Tora can't tell how 間 sounds in these.")
    expect(group('Other words').getByRole('listitem')).toHaveTextContent('間に合う to be in timeStories')
  })

  it('names only the sounds that differ from the reading', async () => {
    const people = word('people', '人々', 'ひとびと', 'people', 'ひと', 'びと')
    const several = word('several', '一人一人', 'ひとりひとり', 'one by one', 'り', 'びと')
    kanjiApi(interval({ readings: [{ reading: 'ひと', story: null, words: [people, several] }] }))
    await open('/kanji/人')
    const rows = group('ひと').getAllByRole('listitem')
    expect(rows[0]).toHaveTextContent('人々 ひとびと · here びとpeople')
    expect(rows[1]).toHaveTextContent('一人一人 ひとりひとり · here り、びとone by one')
  })

  // covers: spec 0013 AC-2
  it('has a row for each card of a word that is in two decks', async () => {
    kanjiApi(interval({ readings: [{ reading: 'けん', story: null, words: [society, { ...society, cardId: 'copy' }] }] }))
    await open()
    expect(group('けん').getByText('2 words')).toBeVisible()
    expect(group('けん').getAllByRole('link').map((row) => row.getAttribute('href'))).toEqual([
      '/cards/society/stories',
      '/cards/copy/stories',
    ])
  })

  it('shows nothing of the last kanji while the next one loads', async () => {
    const late = deferred<Reply>()
    kanjiApi(interval(), (op) => (op.variables.kanji === '人' ? late.promise : undefined))
    const { go } = await open()
    await go('/kanji/人')

    expect(screen.getByRole('heading', { level: 1, name: '人' })).toHaveFocus()
    expect(screen.getByText('Loading…')).toBeVisible()
    expect(screen.queryByText('interval; space')).not.toBeInTheDocument()
    await act(async () => late.resolve({ data: { kanjiPage: interval({ ...noWords, meanings: ['person'] }) } }))
    expect(await screen.findByText('person')).toBeVisible()
  })

  it('works without kanji data', async () => {
    const readings = [{ reading: 'けん', story: 'Ken', words: [] }]
    kanjiApi(interval({ meanings: [], onReadings: [], kunReadings: [], kanjiSourceDate: null, readings, otherWords: [society] }))
    await open()

    expect(group('Your words').getByRole('listitem')).toHaveTextContent('世間')
    expect(group('けん').getByText('Ken')).toBeVisible()
    for (const missing of [/can't tell/, /^None of/, /No meaning/, /^On:/, /^Kanji:/]) {
      expect(screen.queryByText(missing)).not.toBeInTheDocument()
    }
  })

  it('says when the dictionary has no meaning, and leaves out an empty kind of reading', async () => {
    kanjiApi(interval({ meanings: [], kunReadings: [] }))
    await open()
    expect(screen.getByText('No meaning in the dictionary.')).toBeVisible()
    expect(screen.getByText('カン、ケン').closest('p')).toHaveTextContent(/^On: カン、ケン$/)
  })
})

// covers: spec 0013 AC-8
describe('your progress with a kanji', () => {
  it.each([
    ['LEARNING', 'You are learning it.', 'k'],
    ['LEARNED', 'You have learned it.', 'k'],
    ['LEARNED', 'You have learned it.', null],
    ['NO_CARD', 'You have no kanji card for it.', null],
  ] as const)('%s says "%s", with the kanji card %s', async (progress, line, kanjiCardId) => {
    kanjiApi(interval({ progress, kanjiCardId }))
    await open()

    expect(screen.getByText(line)).toBeVisible()
    const toCard = link('Stories on its kanji card')
    if (kanjiCardId) expect(toCard).toHaveAttribute('href', '/cards/k/stories')
    else expect(toCard).not.toBeInTheDocument()
    expect(screen.getByText(HINT)).toBeVisible()
  })

  it.each([null, 'k'])('has no hint without words, with the kanji card %s', async (kanjiCardId) => {
    kanjiApi(interval({ ...noWords, kanjiCardId }))
    await open()
    expect(screen.queryByText(HINT)).not.toBeInTheDocument()
  })

  it.each([
    ['with a story that no word uses', { readings: [{ reading: 'けん', story: 'A sword.', words: [] }] }],
    ['with no readings', { readings: [] }],
    ['without kanji data', { readings: [], kanjiSourceDate: null }],
  ])('has no hint when no word has a known reading, %s', async (_, more) => {
    kanjiApi(interval({ ...more, otherWords: [time] }))
    await open()
    expect(screen.getByRole('link', { name: /^Stories for 時間/ })).toBeVisible()
    expect(screen.queryByText(HINT)).not.toBeInTheDocument()
  })
})

// covers: spec 0013 AC-9, AC-10
describe('an odd page', () => {
  it('says that none of your words use the kanji', async () => {
    kanjiApi(interval(noWords))
    await open()
    expect(screen.getByText('None of your words use it.')).toBeVisible()
    expect(screen.getByText('interval; space')).toBeVisible()
  })

  it('is not found for anything but one kanji, and does not ask again', async () => {
    const server = kanjiApi(interval(), (op) => (op.name === 'KanjiPage' ? apiError('BAD_USER_INPUT') : undefined))
    await open('/kanji/abc')
    expect(screen.getByRole('heading', { level: 1, name: 'Page not found' })).toBeVisible()
    expect(document.title).toBe('Page not found · Tora')

    refetch()
    await waitFor(() => expect(count(server.sent, 'StudyStats')).toBeGreaterThan(1))
    expect(count(server.sent, 'KanjiPage')).toBe(1)
  })

  it('says that older words are missing', async () => {
    kanjiApi(interval({ hasMore: true, readings: [{ reading: 'ま', story: 'A room.', words: [] }], otherWords: [society] }))
    await open()
    expect(screen.getByText(/^These are your 200 newest/)).toHaveTextContent(
      "These are your 200 newest words with 間. Older ones aren't shown.",
    )
    // An older word may use it.
    expect(group('ま').getByText('None of these words use this reading.')).toBeVisible()
  })

  it('shows an error, and tries again', async () => {
    let down = true
    kanjiApi(interval(), (op) => (down && op.name === 'KanjiPage' ? apiError('INTERNAL_SERVER_ERROR') : undefined))
    const { user } = await open()
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load this kanji")
    expect(screen.getByRole('heading', { level: 1, name: '間' })).toBeVisible()

    down = false
    await user.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByText('interval; space')).toBeVisible()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })
})

describe('a failed refresh', () => {
  it.each([
    ['/kanji/間', 'KanjiPage', "Couldn't refresh this kanji", 'Stories for 世間 (society)'],
    ['/kanji', 'MyKanji', "Couldn't refresh your kanji", '間 interval, 3 words'],
  ])('on %s keeps what you had, and tries again', async (address, name, title, kept) => {
    let down = false
    kanjiApi(interval(), (op) => (down && op.name === name ? apiError('INTERNAL_SERVER_ERROR') : undefined))
    const { user } = await open(address)
    down = true
    refetch()
    expect(await screen.findByRole('alert')).toHaveTextContent(title)
    expect(link(kept)).toBeVisible()

    down = false
    await user.click(screen.getByRole('button', { name: 'Try again' }))
    await waitFor(() => expect(screen.queryByRole('alert')).not.toBeInTheDocument())
    expect(link(kept)).toBeVisible()
  })
})

// covers: spec 0013 AC-14
describe('the ways in', () => {
  it('are the title of a kanji on a Stories page, and its card in a deck', async () => {
    kanjiApi()
    const { user, go, address } = await open('/cards/society/stories')
    const title = screen.getByRole('heading', { level: 3, name: '間' })
    expect(within(title).getByRole('link', { name: '間' })).toHaveAttribute('href', '/kanji/%E9%96%93')

    await go('/decks/d1')
    await user.click(await screen.findByRole('link', { name: 'Kanji page for 間 in 世間 (interval)' }))
    expect(decodeURIComponent(address())).toBe('/kanji/間')
    expect(await screen.findByRole('heading', { level: 1, name: '間' })).toHaveFocus()

    await go('/decks/d1')
    await screen.findByRole('link', { name: 'Stories for 世間 (society)' })
    // Not on the row of a word.
    expect(screen.getAllByRole('link', { name: /^Kanji page for/ })).toHaveLength(1)
  })
})

// covers: spec 0013 AC-19
describe('after a change, the old page never shows', () => {
  type Change = (user: ReturnType<typeof userEvent.setup>) => Promise<void>
  const press = (user: ReturnType<typeof userEvent.setup>, name: string) =>
    screen.findByRole('button', { name }).then((button) => user.click(button))

  const saveStory: Change = async (user) => {
    await press(user, 'Write a story for 間 as けん')
    await user.type(screen.getByRole('textbox'), 'Ken')
    await press(user, 'Save')
  }
  const addCard: Change = async (user) => {
    await user.type(await screen.findByLabelText('Front'), '世間')
    await user.type(screen.getByLabelText('Back'), 'x')
    await press(user, 'Add card')
  }
  const changeCard: Change = async (user) => {
    await press(user, 'Edit 世間 (society)')
    await press(user, 'Save')
  }
  const deleteCard: Change = async (user) => {
    await press(user, 'Delete 世間 (society)')
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Delete' }))
  }
  const CHANGES = [
    ['a saved story', '/cards/society/stories', 'SaveKanjiStory', saveStory],
    ['a new card', '/decks/d1', 'CreateCard', addCard],
    ['a changed card', '/decks/d1', 'UpdateCard', changeCard],
    ['a deleted card', '/decks/d1', 'DeleteCard', deleteCard],
  ] as const
  const lost = () => {
    throw new TypeError('Failed to fetch')
  }

  // Opens both pages, makes the change, and goes back to the page while its reply waits.
  async function changeAndReturn(address: string, name: string, change: Change, reply?: () => Reply) {
    const late = deferred<Reply>()
    let changed = false
    const server = kanjiApi(interval(), (op) => {
      if (op.name === name) {
        changed = true
        return reply?.()
      }
      return changed && ['KanjiPage', 'MyKanji'].includes(op.name) ? late.promise : undefined
    })
    const { user, go } = await open('/kanji')
    await go('/kanji/間')
    await screen.findByText('interval; space')
    await go(address)
    await change(user)
    await waitFor(() => expect(count(server.sent, name)).toBe(1))
    await act(() => new Promise((resolve) => setTimeout(resolve)))
    await go('/kanji/間')
    // A story that wasn't saved is still in its box, so the page asks first.
    const leave = screen.queryByRole('button', { name: 'Leave' })
    if (leave) await user.click(leave)
    return go
  }

  for (const [how, reply] of [
    ['', undefined],
    [', with its reply lost', lost],
  ] as const) {
    it.each(CHANGES)(`for %s${how}`, async (_name, address, name, change) => {
      const go = await changeAndReturn(address, name, change, reply)

      expect(screen.getByText('Loading…')).toBeVisible()
      expect(screen.queryByText('interval; space')).not.toBeInTheDocument()
      await go('/kanji')
      expect(screen.getByText('Loading your kanji…')).toBeVisible()
      expect(link('間 interval, 3 words')).not.toBeInTheDocument()
    })
  }

  it.each(CHANGES.filter(([, , name]) => name !== 'CreateCard'))(
    'for %s, when the card turns out to be deleted elsewhere',
    async (_name, address, name, change) => {
      await changeAndReturn(address, name, change, () => apiError('NOT_FOUND'))
      expect(screen.getByText('Loading…')).toBeVisible()
      expect(screen.queryByText('interval; space')).not.toBeInTheDocument()
    },
  )

  it.each(CHANGES)('but %s that the API refused changes nothing', async (_name, address, name, change) => {
    await changeAndReturn(address, name, change, () => apiError('BAD_USER_INPUT'))
    expect(screen.getByText('interval; space')).toBeVisible()
  })

  it('and a page that is open when the reply arrives is refreshed', async () => {
    const saving = deferred<Reply>()
    const server = kanjiApi(interval(), (op) => (op.name === 'DeleteCard' ? saving.promise : undefined))
    const { user, go } = await open('/decks/d1')
    await deleteCard(user)
    await go('/kanji/間')
    expect(await screen.findByText('2 words')).toBeVisible()

    server.page = interval({ readings: [{ reading: 'けん', story: null, words: [human] }] })
    await act(async () => saving.resolve({ data: { deleteCard: 'society' } }))
    await waitFor(() => expect(screen.queryByText('2 words')).not.toBeInTheDocument())
    expect(link('Stories for 世間 (society)')).not.toBeInTheDocument()
  })

  it('and so is the list', async () => {
    const saving = deferred<Reply>()
    const server = kanjiApi(interval(), (op) => (op.name === 'DeleteCard' ? saving.promise : undefined))
    const { user, go } = await open('/decks/d1')
    await deleteCard(user)
    await go('/kanji')
    expect(await screen.findByRole('link', { name: '間 interval, 3 words' })).toBeVisible()

    server.list = [{ ...server.list[0], wordCount: 2 }]
    await act(async () => saving.resolve({ data: { deleteCard: 'society' } }))
    expect(await screen.findByRole('link', { name: '間 interval, 2 words' })).toBeVisible()
  })
})
