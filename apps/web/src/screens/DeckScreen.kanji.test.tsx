import { act, createEvent, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import type { Card } from '../api/cards'
import type { Word, WordSearchResult } from '../api/dictionary'
import { deferred, type Operation, type Reply } from '../test/api'
import {
  announcedNotice,
  button,
  deckApi,
  editBack,
  editFront,
  editReading,
  mutations,
  newBack,
  newFront,
  newReading,
  notice,
  openDeck,
} from '../test/deck'

type Kanji = WordSearchResult['kanji'][number]
const SEKEN = [
  { kanji: '世', reading: 'せ' },
  { kanji: '間', reading: 'けん' },
]
const generation: Kanji = { literal: '世', meanings: ['generation', 'world'], status: 'NEW' }
const interval: Kanji = { literal: '間', meanings: ['interval', 'space'], status: 'NEW' }

function word(front: string, reading: string, parts: Word['forms'][number]['parts']): Word {
  return {
    id: `id of ${front}`,
    forms: [{ front, reading, common: true, notes: [], parts }],
    meanings: [{ wordTypes: [], notes: [], glosses: [`meaning of ${front}`], onlyFor: [] }],
    savedInDeckIds: [],
  }
}
const society = word('世間', 'せけん', SEKEN)

type Setup = {
  words?: Word[]
  kanji?: Kanji[]
  date?: string | null
  save?: (op: Operation) => Reply | Promise<Reply> | undefined
}

// Opens a deck, searches, and uses the first word found.
async function useWord({ words = [society], kanji = [generation, interval], date = '2026-12-28', save }: Setup = {}) {
  const server = deckApi([], (op) => {
    if (op.name !== 'SearchDictionary') return save?.(op)
    const found = { sourceDate: '2026-12-01', hasMore: false, kanjiSourceDate: date, kanji, entries: words }
    return { data: { searchDictionary: found } }
  })
  const app = await openDeck()
  await app.user.type(screen.getByRole('textbox', { name: 'Find a word' }), 'x{Enter}')
  const uses = await screen.findAllByRole('button', { name: 'Use this word' })
  await app.user.click(uses[0])
  const inputs = () => mutations(server.sent).map((op) => op.variables.input as Record<string, unknown>)
  return { ...app, uses, inputs }
}

const section = () => screen.queryByRole('region', { name: 'Kanji in this word' })
const row = (kanji: string) => within(screen.getByRole('group', { name: kanji }))
const box = (name: string) => screen.getByRole('textbox', { name })
const add = () => button(/^Add card/)
const sent = (kanji: string, reading: string, meaning: string) => ({
  kanji,
  readings: [reading],
  choice: 'LEARN',
  meaning,
})

// covers: spec 0010 AC-1, AC-11, AC-19
describe('the kanji of a word', () => {
  it('are filled in, and Enter right away saves everything', async () => {
    const { user, inputs } = await useWord()

    expect(row('世').getByRole('radio', { name: 'Learn' })).toBeChecked()
    expect(box('Reading of 世')).toHaveValue('せ')
    expect(box('Meaning of 世')).toHaveValue('generation; world')
    expect(box('Reading of 間')).toHaveValue('けん')
    // Next to the button, which has focus.
    expect(newBack().compareDocumentPosition(section()!)).toBe(Node.DOCUMENT_POSITION_FOLLOWING)
    expect(add()).toHaveFocus()
    await user.keyboard('{Enter}')

    await waitFor(() => expect(notice()).toHaveTextContent('Added 世間 with its kanji.'))
    await waitFor(() => expect(announcedNotice()).toHaveTextContent('Added 世間 with its kanji.'))
    expect(inputs()[0].kanji).toEqual([sent('世', 'せ', 'generation; world'), sent('間', 'けん', 'interval; space')])
    expect(section()).not.toBeInTheDocument()
  })

  it('credit their source', async () => {
    await useWord()

    const credit = within(section()!)
    expect(credit.getByText(/^Kanji:/)).toHaveTextContent('Kanji: KANJIDIC2 by EDRDG, CC BY-SA 4.0, 2026-12-28.')
    expect(credit.getByRole('link', { name: 'KANJIDIC2' })).toHaveAttribute(
      'href',
      'https://www.edrdg.org/wiki/KANJIDIC_Project.html',
    )
    expect(credit.getByRole('link', { name: 'CC BY-SA 4.0' })).toHaveAttribute(
      'href',
      'https://www.edrdg.org/edrdg/licence.html',
    )
  })

  it('go with your corrections', async () => {
    const { user, inputs } = await useWord()

    await user.clear(box('Reading of 世'))
    await user.clear(box('Meaning of 間'))
    await user.type(box('Meaning of 間'), 'between')
    await user.click(add())

    await waitFor(() => expect(inputs()).toHaveLength(1))
    expect(inputs()[0].kanji).toEqual([sent('世', '', 'generation; world'), sent('間', 'けん', 'between')])
  })

  it('have a box for each place of a kanji that is there twice', async () => {
    const parts = [
      { kanji: '日', reading: 'にち' },
      { kanji: '曜', reading: 'よう' },
      { kanji: '日', reading: 'び' },
    ]
    await useWord({ words: [word('日曜日', 'にちようび', parts)] })

    expect(box('Reading of 日, 1 of 2')).toHaveValue('にち')
    expect(box('Reading of 日, 2 of 2')).toHaveValue('び')
  })
})

// covers: spec 0010 AC-2, AC-3, AC-6, AC-11
describe('choosing what to do with a kanji', () => {
  it('sends the ones you know without a meaning, and says only what was added', async () => {
    const { user, inputs } = await useWord()

    for (const kanji of ['世', '間']) await user.click(row(kanji).getByRole('radio', { name: 'I know it' }))
    expect(screen.queryByRole('textbox', { name: /^Meaning of/ })).not.toBeInTheDocument()
    await user.click(add())

    await waitFor(() => expect(notice()).toHaveTextContent(/^Added 世間\.$/))
    expect(inputs()[0].kanji).toEqual([
      { kanji: '世', readings: ['せ'], choice: 'KNOWN' },
      { kanji: '間', readings: ['けん'], choice: 'KNOWN' },
    ])
  })

  it('says that the kanji came too when you learn at least one', async () => {
    const { user, inputs } = await useWord()

    await user.click(row('世').getByRole('radio', { name: 'I know it' }))
    await user.click(add())

    await waitFor(() => expect(notice()).toHaveTextContent('Added 世間 with its kanji.'))
    expect(inputs()[0].kanji).toEqual([
      { kanji: '世', readings: ['せ'], choice: 'KNOWN' },
      sent('間', 'けん', 'interval; space'),
    ])
  })

  it('says nothing about the kanji when you have them all', async () => {
    const { user } = await useWord({
      kanji: [
        { ...generation, status: 'HAS_CARD' },
        { ...interval, status: 'HAS_CARD' },
      ],
    })

    await user.click(add())

    await waitFor(() => expect(notice()).toHaveTextContent(/^Added 世間\.$/))
  })

  it('keeps your meaning when you change your mind twice', async () => {
    const { user } = await useWord()
    await user.type(box('Meaning of 世'), '!')

    await user.click(row('世').getByRole('radio', { name: 'I know it' }))
    expect(screen.queryByRole('textbox', { name: 'Meaning of 世' })).not.toBeInTheDocument()
    await user.click(row('世').getByRole('radio', { name: 'Learn' }))

    expect(box('Meaning of 世')).toHaveValue('generation; world!')
  })

  it('offers no choice for one you have, but its reading can change', async () => {
    const { user, inputs } = await useWord({ kanji: [{ ...generation, status: 'HAS_CARD' }, interval] })

    expect(row('世').getByText('You have it.')).toBeInTheDocument()
    expect(row('世').queryByRole('radio')).not.toBeInTheDocument()
    await user.type(box('Reading of 世'), 'い')
    await user.click(add())

    await waitFor(() => expect(inputs()).toHaveLength(1))
    expect(inputs()[0].kanji).toEqual([{ kanji: '世', readings: ['せい'] }, sent('間', 'けん', 'interval; space')])
  })

  it('can learn one you know after all', async () => {
    const { user, inputs } = await useWord({ kanji: [{ ...generation, status: 'KNOWN' }, interval] })
    expect(row('世').getByText('You know it.')).toBeInTheDocument()

    await user.click(row('世').getByRole('button', { name: 'Learn it after all' }))

    expect(box('Meaning of 世')).toHaveFocus()
    expect(row('世').getByRole('radio', { name: 'Learn' })).toBeChecked()
    await user.click(add())
    await waitFor(() => expect(inputs()).toHaveLength(1))
    expect(inputs()[0].kanji).toContainEqual(sent('世', 'せ', 'generation; world'))
  })

  it('cannot learn one you know if it has no meaning', async () => {
    await useWord({ kanji: [{ ...generation, status: 'KNOWN', meanings: [] }, interval] })

    expect(row('世').getByText('You know it.')).toBeInTheDocument()
    expect(row('世').queryByRole('button')).not.toBeInTheDocument()
    expect(box('Reading of 世')).toHaveValue('せ')
  })

  it('offers no card without a meaning', async () => {
    const { user, inputs } = await useWord({ kanji: [{ ...generation, meanings: [] }, interval] })

    expect(row('世').getByText('No meaning in the dictionary')).toBeInTheDocument()
    expect(row('世').queryByRole('radio')).not.toBeInTheDocument()
    await user.click(add())

    await waitFor(() => expect(inputs()).toHaveLength(1))
    expect(inputs()[0].kanji).toContainEqual({ kanji: '世', readings: ['せ'] })
  })

  it('needs a meaning to learn one', async () => {
    const { user, inputs } = await useWord()

    await user.clear(box('Meaning of 世'))
    await user.click(add())

    expect(box('Meaning of 世')).toBeInvalid()
    expect(inputs()).toEqual([])
  })
})

// covers: spec 0010 AC-4, AC-5, AC-15
describe('words without kanji to offer', () => {
  it('says that a word has no split, and saves it as before', async () => {
    const { user, inputs } = await useWord({ words: [word('今日', 'きょう', null)], kanji: [] })

    expect(screen.getByText(/can't be split/)).toHaveTextContent("今日 can't be split by its kanji.")
    await user.click(add())

    await waitFor(() => expect(inputs()).toHaveLength(1))
    expect(inputs()[0]).not.toHaveProperty('kanji')
  })

  it('sends the reading of a word that is one kanji, and shows nothing', async () => {
    const water: Kanji = { literal: '水', meanings: ['water'], status: 'NEW' }
    const { user, inputs } = await useWord({
      words: [word('水', 'みず', [{ kanji: '水', reading: 'みず' }])],
      kanji: [water],
    })

    expect(section()).not.toBeInTheDocument()
    await user.click(add())

    await waitFor(() => expect(notice()).toHaveTextContent(/^Added 水\.$/))
    expect(inputs()[0].kanji).toEqual([{ kanji: '水', readings: ['みず'] }])
  })

  it('says nothing while no kanji data is loaded', async () => {
    const { user, inputs } = await useWord({ words: [word('世間', 'せけん', null)], kanji: [], date: null })

    expect(section()).not.toBeInTheDocument()
    expect(screen.queryByText(/can't be split/)).not.toBeInTheDocument()
    await user.click(add())
    await waitFor(() => expect(inputs()).toHaveLength(1))
    expect(inputs()[0]).not.toHaveProperty('kanji')
  })
})

// covers: spec 0010 AC-7
describe('changing the word', () => {
  it('hides the kanji under another front, and brings your corrections back', async () => {
    const { user, inputs } = await useWord()
    await user.type(box('Reading of 世'), 'い')

    await user.type(newFront(), '!')
    expect(section()).not.toBeInTheDocument()
    await user.type(newFront(), '{Backspace}')
    expect(box('Reading of 世')).toHaveValue('せい')

    await user.type(newFront(), '!')
    await user.click(add())
    await waitFor(() => expect(inputs()).toHaveLength(1))
    expect(inputs()[0]).not.toHaveProperty('kanji')
  })

  it('forgets them once Front is empty', async () => {
    const { user } = await useWord()

    await user.clear(newFront())
    await user.type(newFront(), '世間')

    expect(section()).not.toBeInTheDocument()
  })

  it('forgets them with the link', async () => {
    const { user } = await useWord()

    await user.click(button('Remove link'))

    expect(newFront()).toHaveValue('世間')
    expect(section()).not.toBeInTheDocument()
  })

  it('brings back the earlier word with its kanji', async () => {
    const { user, uses } = await useWord({ words: [society, word('コーヒー', 'コーヒー', [])] })
    await user.type(box('Reading of 世'), 'い')
    await user.click(uses[1])
    expect(section()).not.toBeInTheDocument()

    await user.click(button('Undo'))

    expect(newFront()).toHaveValue('世間')
    expect(box('Reading of 世')).toHaveValue('せい')
  })

  it('can bring back corrections that the same word replaced', async () => {
    const { user, uses } = await useWord()
    await user.type(box('Reading of 世'), 'い')
    await user.click(uses[0])
    expect(box('Reading of 世')).toHaveValue('せ')

    await user.click(button('Undo'))

    expect(box('Reading of 世')).toHaveValue('せい')
  })
})

// covers: spec 0010 AC-8
describe('saving', () => {
  it('repeats a lost save with the same ID only with the same choices', async () => {
    const { user, inputs } = await useWord({
      save: () => {
        throw new Error('offline')
      },
    })
    const send = async (times: number) => {
      await user.click(add())
      await waitFor(() => expect(inputs()).toHaveLength(times))
      await screen.findByRole('alert')
    }

    await send(1)
    await send(2)
    await user.click(row('世').getByRole('radio', { name: 'I know it' }))
    await send(3)

    const [first, again, other] = inputs().map((input) => input.requestId)
    expect(again).toBe(first)
    expect(other).not.toBe(first)
  })

  it('changes nothing while it saves', async () => {
    const reply = deferred<Reply>()
    const { user, inputs } = await useWord({ save: () => reply.promise })
    await user.click(add())
    await waitFor(() => expect(inputs()).toHaveLength(1))

    await user.click(row('世').getByRole('radio', { name: 'I know it' }))
    await user.type(box('Reading of 世'), 'い')

    expect(row('世').getByRole('radio', { name: 'Learn' })).toBeChecked()
    expect(box('Reading of 世')).toHaveValue('せ')
    await act(async () => reply.resolve({ errors: [{ message: 'no', extensions: { code: 'BAD_USER_INPUT' } }] }))
    expect(box('Reading of 世')).toHaveValue('せ')
  })

  it('sends only with Ctrl+Enter from the boxes, and never while composing', async () => {
    const { user, inputs } = await useWord()
    const press = (element: HTMLElement, how: object) => {
      const event = createEvent.keyDown(element, { key: 'Enter', ...how })
      fireEvent(element, event)
      return event
    }

    // A browser would send the form with Enter in a radio button.
    expect(press(row('世').getByRole('radio', { name: 'Learn' }), {}).defaultPrevented).toBe(true)
    press(box('Reading of 世'), {})
    press(box('Reading of 世'), { ctrlKey: true, isComposing: true })
    press(box('Reading of 世'), { ctrlKey: true, keyCode: 229 })
    press(box('Reading of 世'), { ctrlKey: true, repeat: true })
    expect(inputs()).toEqual([])

    await user.type(box('Meaning of 世'), '{Control>}{Enter}{/Control}')
    await waitFor(() => expect(inputs()).toHaveLength(1))
  })
})

// covers: spec 0010 AC-12, AC-14
describe('a kanji card in the list', () => {
  const water: Card = { id: 'k1', front: '水', back: 'water', reading: 'すい', sentence: null, inWord: '水曜日' }

  it('shows its word, also in the names of its buttons', async () => {
    deckApi([water, { ...water, id: 'w1', inWord: null }])
    await openDeck()

    expect(screen.getAllByText(/^in/)).toHaveLength(1)
    expect(screen.getByText(/^in/)).toHaveTextContent('in 水曜日')
    expect(button('Edit 水 in 水曜日 (water)')).toBeInTheDocument()
    expect(button('Delete 水 in 水曜日 (water)')).toBeInTheDocument()
    expect(button('Edit 水 (water)')).toBeInTheDocument()
  })

  it('can be edited, except its front', async () => {
    const { sent } = deckApi([water])
    const { user } = await openDeck()

    await user.click(button('Edit 水 in 水曜日 (water)'))
    expect(editFront()).toHaveAttribute('readonly')
    expect(editFront()).toHaveAccessibleDescription(/^The front of a kanji card can't change/)
    expect(editReading()).toHaveFocus()
    expect(newReading()).not.toBe(editReading())
    await user.type(editBack(), '!')
    await user.click(button('Save'))

    await waitFor(() => expect(mutations(sent)).toHaveLength(1))
    expect(mutations(sent)[0].variables.input).toEqual({ cardId: 'k1', front: '水', back: 'water!' })
    expect(await screen.findByText(/^in/)).toHaveTextContent('in 水曜日')
  })
})
