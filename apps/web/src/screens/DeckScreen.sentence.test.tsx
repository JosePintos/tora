import { screen, waitFor } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import type { Card } from '../api/cards'
import { apiError, deferred, type Operation, type Reply } from '../test/api'
import {
  button,
  cat,
  deckApi,
  dialog,
  dog,
  editBack,
  editFront,
  editReading,
  editSentence,
  fronts,
  mutations,
  newBack,
  newFront,
  newReading,
  newSentence,
  notice,
  openDeck,
  searchField,
} from '../test/deck'

type User = Awaited<ReturnType<typeof openDeck>>['user']

const SLEEPS = '猫が寝ている。'
const sleepy: Card = { ...cat, sentence: SLEEPS }
const inputs = (sent: Operation[]) => mutations(sent).map((op) => op.variables.input as Record<string, string>)

// An empty text clears the box.
async function fill(user: User, box: HTMLElement, text: string) {
  await user.clear(box)
  if (text) await user.type(box, text)
}

async function add(user: User, front: string, sentence: string, back: string) {
  await fill(user, newFront(), front)
  await fill(user, newSentence(), sentence)
  await fill(user, newBack(), back)
  await user.click(button('Add card'))
}

// covers: spec 0014 AC-1
describe('the Sentence box', () => {
  it('is between Front and Reading, optional, and says what it is for', async () => {
    deckApi([])
    const { user } = await openDeck()

    await user.click(newFront())
    for (const box of [newSentence(), newReading(), newBack()]) {
      await user.tab()
      expect(box).toHaveFocus()
    }

    expect(newSentence()).toHaveAccessibleName('Sentence (optional)')
    expect(newSentence()).toHaveAccessibleDescription('Where you met the word.')
    expect(newSentence()).not.toBeRequired()
    expect(newSentence()).toHaveAttribute('lang', 'ja')
  })

  it('sends with Ctrl+Enter, and Enter alone adds a line', async () => {
    const { sent } = deckApi([])
    const { user } = await openDeck()
    await user.type(newFront(), '猫')
    await user.type(newBack(), 'cat')

    await user.type(newSentence(), '猫がいる。{Enter}A cat.')
    expect(newSentence()).toHaveValue('猫がいる。\nA cat.')
    expect(mutations(sent)).toEqual([])
    await user.keyboard('{Control>}{Enter}{/Control}')

    await waitFor(() => expect(inputs(sent)).toMatchObject([{ front: '猫', sentence: '猫がいる。\nA cat.', back: 'cat' }]))
  })

  it('is in the same place in the edit form of a word', async () => {
    deckApi([sleepy])
    const { user } = await openDeck()

    await user.click(button('Edit 猫 (cat)'))
    await user.click(editFront())

    for (const box of [editSentence(), editReading(), editBack()]) {
      await user.tab()
      expect(box).toHaveFocus()
    }
    expect(editSentence()).toHaveAccessibleDescription('Where you met the word.')
  })

  it('is locked while the card saves', async () => {
    const reply = deferred<Reply>()
    deckApi([sleepy], () => reply.promise)
    const { user } = await openDeck()
    await user.click(button('Edit 猫 (cat)'))
    await fill(user, editSentence(), '猫がいる。')
    await user.click(button('Save'))

    await user.type(editSentence(), 'x')

    expect(editSentence()).toHaveValue('猫がいる。')
    reply.resolve({ data: { updateCard: { ...cat, sentence: '猫がいる。' } } })
    await waitFor(() => expect(notice()).toHaveTextContent('Saved 猫.'))
  })

  // covers: spec 0014 AC-6
  it('is not in the edit form of a kanji card', async () => {
    deckApi([{ ...cat, inWord: '子猫' }])
    const { user } = await openDeck()

    await user.click(button('Edit 猫 in 子猫 (cat)'))

    // Only the one of the new card form.
    expect(screen.getAllByLabelText('Reading (optional)')).toHaveLength(2)
    expect(screen.getAllByLabelText('Sentence (optional)')).toHaveLength(1)
  })
})

describe('adding a card', () => {
  // covers: spec 0014 AC-2
  it('sends the sentence, and empties all four boxes', async () => {
    const server = deckApi([])
    const { user } = await openDeck()
    await user.type(newReading(), 'ねこ')

    await add(user, '猫', SLEEPS, 'cat')

    await waitFor(() => expect(newFront()).toHaveValue(''))
    for (const box of [newSentence(), newReading(), newBack()]) expect(box).toHaveValue('')
    expect(server.cards).toMatchObject([{ front: '猫', sentence: SLEEPS, reading: 'ねこ', back: 'cat' }])
  })

  it('leaves out an empty sentence', async () => {
    const { sent } = deckApi([])
    const { user } = await openDeck()

    await add(user, '猫', '', 'cat')

    await waitFor(() => expect(inputs(sent)).toHaveLength(1))
    expect(inputs(sent)[0]).not.toHaveProperty('sentence')
  })

  // covers: spec 0014 AC-5
  it('shows why the API refused a sentence, and keeps what you typed', async () => {
    deckApi([], () => apiError('BAD_USER_INPUT', 'card sentence cannot exceed 1000 characters'))
    const { user } = await openDeck()

    await add(user, '猫', SLEEPS, 'cat')

    expect(await screen.findByRole('alert')).toHaveTextContent('card sentence cannot exceed 1000 characters')
    expect(newFront()).toHaveValue('猫')
    expect(newSentence()).toHaveValue(SLEEPS)
    expect(newBack()).toHaveValue('cat')
  })

  // covers: spec 0014 AC-12
  it('repeats the ID after a lost reply only with the same sentence', async () => {
    const { sent } = deckApi([], () => {
      throw new Error('offline')
    })
    const { user } = await openDeck()

    // The first one never had a sentence. The last two have an emptied box, and one
    // with only spaces (a normal one and a wide Japanese one).
    for (const [index, sentence] of ['', 'いる。', 'いる。', '寝る。', '', ' 　'].entries()) {
      await add(user, '猫', sentence, 'cat')
      await waitFor(() => expect(inputs(sent)).toHaveLength(index + 1))
      await screen.findByRole('button', { name: 'Add card' })
    }

    const [none, first, same, other, emptied, spaces] = inputs(sent).map((input) => input.requestId)
    expect(same).toBe(first)
    expect(emptied).toBe(none)
    expect(spaces).toBe(none)
    expect(inputs(sent)[5]).not.toHaveProperty('sentence')
    expect(new Set([none, first, other]).size).toBe(3)
  })
})

describe('editing a card', () => {
  // covers: spec 0014 AC-3
  it('starts from the sentence, and changes or removes it', async () => {
    const { sent } = deckApi([sleepy])
    const { user } = await openDeck()

    for (const [before, after] of [
      [SLEEPS, '猫がいる。'],
      ['猫がいる。', ''],
      ['', SLEEPS],
    ]) {
      await user.click(button('Edit 猫 (cat)'))
      expect(editSentence()).toHaveValue(before)
      await fill(user, editSentence(), after)
      await user.click(button('Save'))
      await waitFor(() => expect(screen.queryByRole('button', { name: 'Save' })).not.toBeInTheDocument())
    }

    const card = { cardId: 'c1', front: '猫', back: 'cat' }
    expect(inputs(sent)).toEqual([
      { ...card, sentence: '猫がいる。' },
      { ...card, sentence: '' },
      { ...card, sentence: SLEEPS },
    ])
  })

  // covers: spec 0014 AC-10
  it('leaves out a sentence you did not touch, also when a refresh brings one', async () => {
    const server = deckApi([cat])
    const { user } = await openDeck()
    await user.click(button('Edit 猫 (cat)'))

    // Added on another device. The second card shows that the refresh is in.
    server.cards = [sleepy, dog]
    window.dispatchEvent(new Event('visibilitychange'))
    await waitFor(() => expect(fronts()).toHaveLength(2))
    await fill(user, editBack(), 'a cat')
    await user.click(button('Save'))

    await waitFor(() => expect(notice()).toHaveTextContent('Saved 猫.'))
    expect(inputs(server.sent)).toEqual([{ cardId: 'c1', front: '猫', back: 'a cat' }])
    expect(server.cards[0].sentence).toBe(SLEEPS)
  })

  // covers: spec 0014 AC-10. Each text remembers its own failed save. Sending the
  // other one too could erase what another device added.
  it.each([
    { changed: 'reading', box: editReading, text: 'ねこ' },
    { changed: 'sentence', box: editSentence, text: SLEEPS },
  ])('sends only the $changed again after its save failed', async ({ changed, box, text }) => {
    let failing = true
    const { sent } = deckApi([cat], () => {
      if (failing) throw new Error('offline')
      return undefined
    })
    const { user } = await openDeck()
    await user.click(button('Edit 猫 (cat)'))
    await fill(user, box(), text)
    await user.click(button('Save'))
    await screen.findByRole('alert')

    // Back to how it was. The first save may have been stored, so it must go again.
    failing = false
    await fill(user, box(), '')
    await user.click(button('Save'))

    await waitFor(() => expect(notice()).toHaveTextContent('Saved 猫.'))
    const card = { cardId: 'c1', front: '猫', back: 'cat' }
    expect(inputs(sent)).toEqual([
      { ...card, [changed]: text },
      { ...card, [changed]: '' },
    ])
  })

  // covers: spec 0014 AC-10. A refusal stores nothing, so there is nothing to undo.
  it('leaves out a sentence that you changed back after the API refused it', async () => {
    let refusing = true
    const { sent } = deckApi([sleepy], () => (refusing ? apiError('BAD_USER_INPUT', 'too long') : undefined))
    const { user } = await openDeck()
    await user.click(button('Edit 猫 (cat)'))
    await fill(user, editSentence(), '長い。')
    await user.click(button('Save'))
    await screen.findByRole('alert')

    refusing = false
    await fill(user, editSentence(), SLEEPS)
    await user.click(button('Save'))

    await waitFor(() => expect(notice()).toHaveTextContent('Saved 猫.'))
    expect(inputs(sent)[1]).toEqual({ cardId: 'c1', front: '猫', back: 'cat' })
  })

  // covers: spec 0014 AC-3, AC-10. The refusal says nothing about the save before it,
  // which may have been stored with only its reply lost.
  it('still sends a sentence that you changed back when an earlier reply was lost', async () => {
    let reply: () => Reply | undefined = () => {
      throw new Error('offline')
    }
    const { sent } = deckApi([sleepy], () => reply())
    const { user } = await openDeck()
    await user.click(button('Edit 猫 (cat)'))
    const save = async (sentence: string) => {
      await fill(user, editSentence(), sentence)
      await user.click(button('Save'))
    }

    await save('猫がいる。')
    await screen.findByRole('alert')
    reply = () => apiError('BAD_USER_INPUT', 'too long')
    await save('長い。')
    expect(await screen.findByText('too long')).toBeInTheDocument()
    reply = () => undefined
    await save(SLEEPS)

    await waitFor(() => expect(notice()).toHaveTextContent('Saved 猫.'))
    expect(inputs(sent).map((input) => input.sentence)).toEqual(['猫がいる。', '長い。', SLEEPS])
  })

  // covers: spec 0014 AC-5
  it('stays open with your text when the API refuses the sentence', async () => {
    const server = deckApi([sleepy], () => apiError('BAD_USER_INPUT', 'card sentence cannot exceed 1000 characters'))
    const { user } = await openDeck()
    await user.click(button('Edit 猫 (cat)'))
    await fill(user, editSentence(), '長い。')
    await user.click(button('Save'))

    expect(await screen.findByRole('alert')).toHaveTextContent('card sentence cannot exceed 1000 characters')
    expect(editSentence()).toHaveValue('長い。')
    expect(server.cards).toEqual([sleepy])
  })
})

// covers: spec 0014 AC-7, AC-8
describe('everywhere else on the page', () => {
  it('the list and the delete dialog do not show a sentence', async () => {
    deckApi([sleepy])
    const { user } = await openDeck()
    expect(fronts()).toEqual(['猫'])
    expect(document.body.innerHTML).not.toContain(SLEEPS)

    await user.click(button('Delete 猫 (cat)'))

    expect(dialog().getByText('猫')).toBeInTheDocument()
    expect(document.body.innerHTML).not.toContain(SLEEPS)
  })

  it('the search does not find a text that is only in a sentence', async () => {
    deckApi([sleepy, dog])
    const { user } = await openDeck()

    await user.type(searchField(), '寝ている')
    await waitFor(() => expect(fronts()).toEqual([]))

    await fill(user, searchField(), '猫')
    await waitFor(() => expect(fronts()).toEqual(['猫']))
  })
})
