import { screen, waitFor } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { apiError, type Operation } from '../test/api'
import {
  button,
  cat,
  deckApi,
  dialog,
  dog,
  editBack,
  editFront,
  editReading,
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

const neko = { ...cat, reading: 'ねこ' }
const row = () => document.querySelector('[data-card]')!
const inputs = (sent: Operation[]) => mutations(sent).map((op) => op.variables.input as Record<string, string>)

// An empty text clears the box.
async function fill(user: User, box: HTMLElement, text: string) {
  await user.clear(box)
  if (text) await user.type(box, text)
}

async function add(user: User, front: string, reading: string, back: string) {
  await fill(user, newFront(), front)
  await fill(user, newReading(), reading)
  await fill(user, newBack(), back)
  await user.click(button('Add card'))
}

// covers: spec 0007 AC-1
describe('the Reading box', () => {
  it('is between Sentence and Back, optional, and says that it takes kana', async () => {
    deckApi([])
    const { user } = await openDeck()

    await user.click(newSentence())
    await user.tab()
    expect(newReading()).toHaveFocus()
    await user.tab()
    expect(newBack()).toHaveFocus()

    expect(newReading()).toHaveAccessibleName('Reading (optional)')
    expect(newReading()).toHaveAccessibleDescription('In kana, such as ねこ.')
    expect(newReading()).not.toBeRequired()
    expect(newReading()).toHaveAttribute('lang', 'ja')
  })

  it('sends with Ctrl+Enter, and Enter alone adds a line', async () => {
    const { sent } = deckApi([])
    const { user } = await openDeck()
    await user.type(newFront(), '日')
    await user.type(newBack(), 'day')

    await user.type(newReading(), 'にち{Enter}ひ')
    expect(newReading()).toHaveValue('にち\nひ')
    expect(mutations(sent)).toEqual([])
    await user.keyboard('{Control>}{Enter}{/Control}')

    await waitFor(() => expect(inputs(sent)).toMatchObject([{ front: '日', reading: 'にち\nひ', back: 'day' }]))
  })
})

describe('adding a card', () => {
  // covers: spec 0007 AC-2, AC-8
  it('stores the reading, shows it, and empties all three boxes', async () => {
    deckApi([])
    const { user } = await openDeck()

    await add(user, '猫', 'ねこ', 'cat')

    await waitFor(() => expect(newFront()).toHaveValue(''))
    expect(newReading()).toHaveValue('')
    expect(newBack()).toHaveValue('')
    expect([...row().querySelectorAll('span')].slice(0, 3).map((text) => text.textContent)).toEqual(['猫', 'ねこ', 'cat'])
  })

  it('leaves out an empty reading', async () => {
    const { sent } = deckApi([])
    const { user } = await openDeck()

    await add(user, '猫', '', 'cat')

    await waitFor(() => expect(inputs(sent)).toHaveLength(1))
    expect(inputs(sent)[0]).not.toHaveProperty('reading')
  })

  // covers: spec 0007 AC-4
  it('shows why the API refused a reading, and keeps the three texts', async () => {
    deckApi([], () => apiError('BAD_USER_INPUT', 'card reading must be in kana'))
    const { user } = await openDeck()

    await add(user, '猫', 'neko', 'cat')

    expect(await screen.findByRole('alert')).toHaveTextContent('card reading must be in kana')
    expect([newFront(), newReading(), newBack()].map((box) => (box as HTMLTextAreaElement).value)).toEqual([
      '猫',
      'neko',
      'cat',
    ])
  })

  // covers: spec 0007 AC-12
  it('repeats the ID after a lost reply only with the same three texts', async () => {
    const { sent } = deckApi([], () => {
      throw new Error('offline')
    })
    const { user } = await openDeck()

    // The first one never had a reading. The last two have an emptied box, and one
    // with only spaces (a normal one and a wide Japanese one).
    for (const [index, reading] of ['', 'ねこ', 'ねこ', 'ネコ', '', ' 　'].entries()) {
      await add(user, '猫', reading, 'cat')
      await waitFor(() => expect(inputs(sent)).toHaveLength(index + 1))
      await screen.findByRole('button', { name: 'Add card' })
    }

    const [none, first, same, other, emptied, spaces] = inputs(sent).map((input) => input.requestId)
    expect(same).toBe(first)
    expect(emptied).toBe(none)
    expect(spaces).toBe(none)
    expect(inputs(sent)[5]).not.toHaveProperty('reading')
    expect(new Set([none, first, other]).size).toBe(3)
  })
})

describe('editing a card', () => {
  // covers: spec 0007 AC-3, AC-8
  it('starts from the reading, and removes it when you empty the box', async () => {
    const { sent } = deckApi([neko])
    const { user } = await openDeck()
    expect(row()).toHaveTextContent('ねこ')

    await user.click(button('Edit 猫 (cat)'))
    expect(editReading()).toHaveValue('ねこ')
    await user.clear(editReading())
    await user.click(button('Save'))

    await waitFor(() => expect(notice()).toHaveTextContent('Saved 猫.'))
    expect(inputs(sent)).toEqual([{ cardId: 'c1', front: '猫', back: 'cat', reading: '' }])
    expect(row()).not.toHaveTextContent('ねこ')
  })

  // covers: spec 0007 AC-1, AC-3, AC-8
  it('adds a reading to a card without one, and then changes it', async () => {
    const { sent } = deckApi([cat])
    const { user } = await openDeck()

    for (const reading of ['ねこ', 'にゃんこ']) {
      await user.click(button('Edit 猫 (cat)'))
      expect(editReading()).toHaveAccessibleDescription('In kana, such as ねこ.')
      await fill(user, editReading(), reading)
      await user.click(button('Save'))
      await waitFor(() => expect(row()).toHaveTextContent(`猫${reading}cat`))
    }

    expect(inputs(sent).map((input) => input.reading)).toEqual(['ねこ', 'にゃんこ'])
  })

  // covers: spec 0007 AC-3
  it('forgets a reading you typed when you cancel', async () => {
    const { sent } = deckApi([neko])
    const { user } = await openDeck()
    await user.click(button('Edit 猫 (cat)'))
    await fill(user, editReading(), 'いぬ')
    await user.click(button('Cancel'))

    expect(row()).toHaveTextContent('猫ねこcat')
    await user.click(button('Edit 猫 (cat)'))
    expect(editReading()).toHaveValue('ねこ')
    expect(mutations(sent)).toEqual([])
  })

  // covers: spec 0007 AC-4
  it('keeps the form and your three texts when the API refuses the reading', async () => {
    deckApi([neko], () => apiError('BAD_USER_INPUT', 'card reading must be in kana'))
    const { user } = await openDeck()
    await user.click(button('Edit 猫 (cat)'))
    await fill(user, editFront(), '子猫')
    await fill(user, editReading(), 'koneko')
    await fill(user, editBack(), 'kitten')
    await user.click(button('Save'))

    expect(await screen.findByRole('alert')).toHaveTextContent('card reading must be in kana')
    expect(editFront()).toHaveValue('子猫')
    expect(editReading()).toHaveValue('koneko')
    expect(editBack()).toHaveValue('kitten')
  })

  // covers: spec 0007 AC-10
  it('leaves out a reading that you changed back before saving', async () => {
    const { sent } = deckApi([neko])
    const { user } = await openDeck()
    await user.click(button('Edit 猫 (cat)'))
    await fill(user, editReading(), 'いぬ')
    await fill(user, editReading(), 'ねこ')
    await user.click(button('Save'))

    await waitFor(() => expect(inputs(sent)).toEqual([{ cardId: 'c1', front: '猫', back: 'cat' }]))
  })

  // covers: spec 0007 AC-10. Only a failed save that sent a reading may have stored one.
  it('still leaves out an untouched reading after a failed save', async () => {
    let failing = true
    const { sent } = deckApi([neko], () => {
      if (failing) throw new Error('offline')
      return undefined
    })
    const { user } = await openDeck()
    await user.click(button('Edit 猫 (cat)'))
    await fill(user, editBack(), 'a cat')
    await user.click(button('Save'))
    await screen.findByRole('alert')

    failing = false
    await user.click(button('Save'))

    await waitFor(() => expect(notice()).toHaveTextContent('Saved 猫.'))
    const input = { cardId: 'c1', front: '猫', back: 'a cat' }
    expect(inputs(sent)).toEqual([input, input])
    expect(row()).toHaveTextContent('ねこ')
  })

  // covers: spec 0007 AC-10
  it('leaves out a reading you did not touch, also when a refresh brings one', async () => {
    const server = deckApi([cat])
    const { user } = await openDeck()
    await user.click(button('Edit 猫 (cat)'))

    // Added on another device. The second card shows that the refresh is in.
    server.cards = [neko, dog]
    window.dispatchEvent(new Event('visibilitychange'))
    await waitFor(() => expect(fronts()).toHaveLength(2))
    await fill(user, editBack(), 'a cat')
    await user.click(button('Save'))

    await waitFor(() => expect(notice()).toHaveTextContent('Saved 猫.'))
    expect(inputs(server.sent)).toEqual([{ cardId: 'c1', front: '猫', back: 'a cat' }])
    expect(server.cards[0].reading).toBe('ねこ')
  })

  // covers: spec 0007 AC-3. The first save can be stored with only its reply lost.
  it('sends the first reading when you change it back after a failed save', async () => {
    let failing = true
    const { sent } = deckApi([neko], () => {
      if (failing) throw new Error('offline')
      return undefined
    })
    const { user } = await openDeck()
    await user.click(button('Edit 猫 (cat)'))
    await fill(user, editReading(), 'にゃんこ')
    await user.click(button('Save'))
    await screen.findByRole('alert')

    failing = false
    await fill(user, editReading(), 'ねこ')
    await user.click(button('Save'))

    await waitFor(() => expect(notice()).toHaveTextContent('Saved 猫.'))
    expect(inputs(sent).map((input) => input.reading)).toEqual(['にゃんこ', 'ねこ'])
  })

  // covers: spec 0007 AC-10. A refusal stores nothing, so there is nothing to undo.
  it('leaves out a reading that you changed back after the API refused it', async () => {
    let refusing = true
    const server = deckApi([cat], () =>
      refusing ? apiError('BAD_USER_INPUT', 'card reading must be in kana') : undefined,
    )
    const { user } = await openDeck()
    await user.click(button('Edit 猫 (cat)'))
    await fill(user, editReading(), 'neko')
    await user.click(button('Save'))
    await screen.findByRole('alert')

    // Added on another device.
    server.cards = [neko]
    refusing = false
    await fill(user, editReading(), '')
    await user.click(button('Save'))

    await waitFor(() => expect(notice()).toHaveTextContent('Saved 猫.'))
    expect(inputs(server.sent)[1]).toEqual({ cardId: 'c1', front: '猫', back: 'cat' })
    expect(server.cards[0].reading).toBe('ねこ')
  })

  // covers: spec 0007 AC-3. The refusal says nothing about the save before it.
  it('still sends the first reading when a refusal follows a lost reply', async () => {
    const replies = [
      () => {
        throw new Error('offline')
      },
      () => apiError('BAD_USER_INPUT', 'card reading must be in kana'),
    ]
    const { sent } = deckApi([neko], () => replies.shift()?.())
    const { user } = await openDeck()
    await user.click(button('Edit 猫 (cat)'))

    for (const reading of ['にゃんこ', 'neko']) {
      await fill(user, editReading(), reading)
      await user.click(button('Save'))
      await screen.findByRole('alert')
    }
    await fill(user, editReading(), 'ねこ')
    await user.click(button('Save'))

    await waitFor(() => expect(notice()).toHaveTextContent('Saved 猫.'))
    expect(inputs(sent).map((input) => input.reading)).toEqual(['にゃんこ', 'neko', 'ねこ'])
  })
})

describe('searching', () => {
  // covers: spec 0007 AC-6
  it('finds a kanji card by its reading', async () => {
    deckApi([neko, dog])
    const { user } = await openDeck()

    await user.type(searchField(), 'neko cat')

    expect(fronts()).toEqual(['猫'])
  })

  // covers: spec 0007 AC-7
  it('shows a card that matches only by its reading after adding and saving it', async () => {
    deckApi([dog])
    const { user } = await openDeck('?q=neko')

    await add(user, '猫', 'ねこ', 'cat')
    await waitFor(() => expect(notice()).toHaveTextContent('Added 猫.'))
    expect(notice().textContent).toBe('Added 猫.')
    expect(fronts()).toEqual(['猫'])

    await user.click(button('Edit 猫 (cat)'))
    await user.type(editFront(), '!')
    await user.click(button('Save'))
    await waitFor(() => expect(notice()).toHaveTextContent('Saved 猫!.'))
    expect(notice().textContent).toBe('Saved 猫!.')
    expect(fronts()).toEqual(['猫!'])
  })
})

// covers: spec 0007 AC-8
describe('the delete dialog', () => {
  it.each([
    { name: 'with a reading', card: neko, texts: ['猫', 'ねこ', 'cat'] },
    { name: 'without one', card: cat, texts: ['猫', 'cat'] },
  ])('shows each text in an element of its own: $name', async ({ card, texts }) => {
    deckApi([card])
    const { user } = await openDeck()
    const blocks = (box: Element) => [...box.querySelectorAll('span')].map((text) => text.parentElement!)

    await user.click(button('Delete 猫 (cat)'))

    const inDialog = blocks(dialog().getByText('猫').parentElement!.parentElement!)
    const inList = blocks(row()).slice(0, texts.length)
    for (const shown of [inDialog, inList]) {
      expect(shown.map((block) => block.textContent)).toEqual(texts)
      expect(new Set(shown).size).toBe(texts.length)
    }
  })
})
