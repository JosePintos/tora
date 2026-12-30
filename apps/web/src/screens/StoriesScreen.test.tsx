import { act, createEvent, fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import type { CardStories, KanjiStories } from '../api/stories'
import { apiError, count, deferred, mockApi, studyStats, type Operation, type Reply } from '../test/api'
import { renderApp } from '../test/app'
import { deckApi, newBack, newFront, notice, openDeck } from '../test/deck'

const reading = (reading: string, sounds = [reading], story: string | null = null) => ({ reading, sounds, story })
const kanji = (kanji: string, meanings: string[], ...readings: KanjiStories['readings']): KanjiStories => ({
  kanji,
  meanings,
  meaningStory: null,
  readings,
})

function page(id: string, front: string, back: string, kanji: KanjiStories[], more: Partial<CardStories['card']> = {}) {
  const card = { id, deckId: 'd1', front, back, reading: null, inWord: null, ...more }
  return { card, wordStory: null, kanji, kanjiSourceDate: '2026-12-28' } as CardStories
}
const letter = () =>
  page(
    'letter',
    '手紙',
    'letter',
    [kanji('手', ['hand'], reading('て')), kanji('紙', ['paper'], reading('かみ', ['がみ']))],
    { reading: 'てがみ' },
  )
const society = () => page('society', '世間', 'society', [kanji('間', ['interval'], reading('けん'))])
const human = () => page('human', '人間', 'human', [kanji('間', ['interval'], reading('けん', ['げん']))])

type Input = { cardId: string; kanji?: string; reading?: string | null; story: string }

// A small server. Like the API, it shares the kanji stories between the pages.
// With `reply`, a test answers a request itself.
function storiesApi(pages: CardStories[], reply: (op: Operation) => Reply | Promise<Reply> | undefined = () => undefined) {
  const server = { pages, sent: [] as Operation[] }
  server.sent = mockApi((op) => {
    if (op.name === 'StudyStats') return studyStats()
    if (op.name === 'Decks') return { data: { decks: [{ id: 'd1', name: 'Animals', cardCount: 1 }] } }
    if (op.name === 'Cards') return { data: { cards: server.pages.map(({ card }) => card) } }
    return reply(op) ?? answer(op)
  })

  function answer({ name, variables }: Operation): Reply {
    if (name === 'CardStories') {
      const found = server.pages.find(({ card }) => card.id === variables.cardId)
      return found ? { data: { cardStories: found } } : apiError('NOT_FOUND')
    }
    const input = variables.input as Input
    const story = input.story.trim() || null
    if (name === 'SaveWordStory') {
      server.pages = server.pages.map((p) => (p.card.id === input.cardId ? { ...p, wordStory: story } : p))
      return { data: { saveWordStory: story } }
    }
    server.pages = server.pages.map((p) => ({
      ...p,
      kanji: p.kanji.map((row) => {
        if (row.kanji !== input.kanji) return row
        if (input.reading === null) return { ...row, meaningStory: story }
        const readings = row.readings.map((r) => (r.reading === input.reading ? { ...r, story } : r))
        return { ...row, readings: readings.filter((r) => r.sounds.length > 0 || r.story) }
      }),
    }))
    return { data: { saveKanjiStory: story } }
  }
  return server
}

async function openStories(id: string, title: string) {
  const user = userEvent.setup()
  const app = renderApp(`/cards/${id}/stories`)
  await screen.findByRole('heading', { level: 1, name: `Stories for ${title}` })
  const go = (to: string | number) => act(() => app.router.navigate(to as string))
  return { user, go, ...app }
}

const button = (name: string) => screen.getByRole('button', { name })
const box = (name: string) => screen.getByRole('textbox', { name: `Story for ${name}` })
const form = (name: string) => within(screen.getByRole('form', { name: `Story for ${name}` }))
const saves = (sent: Operation[]) => sent.filter(({ name }) => name.startsWith('Save')).map((op) => op.variables.input)
const leaveDialog = () => screen.queryByRole('dialog', { name: 'Leave without saving?' })
const refetch = () => act(() => void document.dispatchEvent(new Event('visibilitychange', { bubbles: true })))

// covers: spec 0011 AC-2, AC-5, AC-6, AC-7, AC-8, AC-9, AC-10, AC-18
describe('the Stories page', () => {
  it('has the word, and each kanji with its meaning and reading', async () => {
    storiesApi([letter()])
    await openStories('letter', '手紙')

    expect(document.title).toBe('Stories for 手紙 · Tora')
    expect(screen.getByText('手紙')).toHaveAttribute('lang', 'ja')
    expect(screen.getByText('letter')).toBeVisible()
    expect(screen.getByRole('link', { name: '← Back to the deck' })).toHaveAttribute('href', '/decks/d1')
    expect(screen.getAllByRole('heading', { level: 2 }).map((h) => h.textContent)).toEqual(['The word', 'Its kanji'])
    expect(screen.getAllByRole('heading', { level: 3 }).map((h) => h.textContent)).toEqual(['手', '紙'])
    expect(screen.getByText('かみ').parentElement).toHaveTextContent(/^かみ, here がみ$/)
    // The same sound needs no note.
    expect(screen.getByText('て').parentElement).toHaveTextContent(/^て$/)
    expect(screen.getByText(/shared by all your words with the same kanji and reading/)).toBeVisible()
    expect(screen.getByText(/^Kanji:/)).toHaveTextContent('Kanji: KANJIDIC2 by EDRDG, CC BY-SA 4.0, 2026-12-28.')
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
    for (const name of ['the word 手紙', 'the meaning of 紙', '紙 as かみ']) button(`Write a story for ${name}`)
  })

  // covers: spec 0014 AC-7
  it('does not show the sentence of a card', async () => {
    const stories = letter()
    const card = { ...stories.card, sentence: '手紙を書く。' }
    storiesApi([{ ...stories, card }])
    await openStories('letter', '手紙')

    expect(document.body.innerHTML).not.toContain('手紙を書く。')
  })

  it('has no word story for a kanji card, and says which word it is from', async () => {
    const rows = [kanji('間', ['interval'], reading('けん'), reading('あいだ', [], 'Between two friends.'))]
    storiesApi([page('k', '間', 'interval', rows, { inWord: '世間', reading: 'けん' })])
    await openStories('k', '間')

    expect(screen.queryByRole('heading', { name: 'The word' })).not.toBeInTheDocument()
    expect(screen.getByText('世間').parentElement).toHaveTextContent('in 世間')
    expect(screen.getByText('Between two friends.')).toBeVisible()
    expect(screen.getByText('あいだ').parentElement).toHaveTextContent(/^あいだ$/)
  })

  it('has only the word when the front has no kanji', async () => {
    storiesApi([page('cat', 'ねこ', 'cat', [])])
    await openStories('cat', 'ねこ')

    button('Write a story for the word ねこ')
    expect(screen.queryByRole('heading', { name: 'Its kanji' })).not.toBeInTheDocument()
    expect(screen.queryByText(/^Kanji:/)).not.toBeInTheDocument()
  })

  it('has only meanings for a word that has no reading for each kanji', async () => {
    storiesApi([page('today', '今日', 'today', [kanji('今', ['now']), kanji('日', ['day'])])])
    await openStories('today', '今日')

    expect(screen.getAllByRole('button', { name: /^Write a story for/ }).map((b) => b.ariaLabel)).toEqual([
      'Write a story for the word 今日',
      'Write a story for the meaning of 今',
      'Write a story for the meaning of 日',
    ])
  })

  it('works without kanji data, and then credits nobody', async () => {
    storiesApi([{ ...page('today', '今日', 'today', [kanji('今', []), kanji('日', [])]), kanjiSourceDate: null }])
    await openStories('today', '今日')

    button('Write a story for the meaning of 今')
    expect(screen.queryByText(/^Kanji:/)).not.toBeInTheDocument()
  })

  it('shows a story as the text you wrote, never as HTML', async () => {
    const text = '<img src="x" alt="oops"> & <b>bold</b>'
    storiesApi([{ ...letter(), wordStory: text }])
    await openStories('letter', '手紙')

    expect(screen.getByText(text)).toBeVisible()
    expect(screen.queryByRole('img')).not.toBeInTheDocument()
  })

  it.each(['NOT_FOUND', 'BAD_USER_INPUT'])('is "Page not found" after %s', async (code) => {
    storiesApi([], () => apiError(code))
    renderApp('/cards/nope/stories')

    await screen.findByRole('heading', { level: 1, name: 'Page not found' })
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('says why it could not load, and tries again', async () => {
    let broken = true
    storiesApi([letter()], () => (broken ? apiError('INTERNAL_SERVER_ERROR', 'Oh no') : undefined))
    renderApp('/cards/letter/stories')

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load the stories: Oh no")
    broken = false
    await userEvent.click(button('Try again'))
    await screen.findByRole('heading', { level: 1, name: 'Stories for 手紙' })
  })

  it('keeps the stories when a refresh fails, and recovers with Try again', async () => {
    let broken = false
    storiesApi([{ ...letter(), wordStory: 'My story.' }], (op) =>
      broken && op.name === 'CardStories' ? apiError('INTERNAL_SERVER_ERROR', 'Oh no') : undefined,
    )
    await openStories('letter', '手紙')
    broken = true
    refetch()

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't refresh the stories: Oh no")
    expect(screen.getByText('My story.')).toBeVisible()
    broken = false
    await userEvent.click(button('Try again'))
    await waitFor(() => expect(screen.queryByRole('alert')).not.toBeInTheDocument())
  })

  it('is linked from each card in the list', async () => {
    deckApi([{ id: 'c9', front: '手紙', back: 'letter', reading: null, sentence: null, inWord: null }])
    await openDeck()

    expect(screen.getByRole('link', { name: 'Stories for 手紙 (letter)' })).toHaveAttribute('href', '/cards/c9/stories')
  })

  it('is linked from the message after you add a card, until your next action', async () => {
    deckApi([])
    const { user } = await openDeck()
    await user.type(newFront(), '手紙')
    await user.type(newBack(), 'letter')
    await user.click(button('Add card'))

    await waitFor(() => expect(notice()).toHaveTextContent('Added 手紙.'))
    const link = screen.getByRole('link', { name: 'Write its stories for 手紙' })
    // The ID that createCard returned.
    expect(link).toHaveAttribute('href', '/cards/new-1/stories')
    expect(link.closest('[aria-hidden]')).toBeNull()
    expect(newFront()).toHaveFocus()

    await user.click(button('Edit 手紙 (letter)'))
    expect(screen.queryByRole('link', { name: /^Write its stories/ })).not.toBeInTheDocument()
  })
})

// covers: spec 0011 AC-1, AC-11, AC-12, AC-13
describe('writing a story', () => {
  it('saves it, shows what is stored, returns focus and says so', async () => {
    const { sent } = storiesApi([letter()])
    const { user } = await openStories('letter', '手紙')

    await user.click(button('Write a story for 紙 as かみ'))
    expect(box('紙 as かみ')).toHaveFocus()
    expect(box('紙 as かみ')).toHaveAccessibleDescription(
      'At most 1,000 characters. Empty it to remove the story.',
    )
    await user.type(box('紙 as かみ'), ' A god{Enter}of paper ')
    await user.click(form('紙 as かみ').getByRole('button', { name: 'Save' }))

    await waitFor(() => expect(button('Edit the story for 紙 as かみ')).toHaveFocus())
    expect(screen.getByText(/A god/).textContent).toBe('A god\nof paper')
    expect(saves(sent)).toEqual([{ cardId: 'letter', kanji: '紙', reading: 'かみ', story: ' A god\nof paper ' }])
    await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent('Saved.'))
  })

  it('sends a word story and a meaning story as what they are', async () => {
    const { sent } = storiesApi([letter()])
    const { user } = await openStories('letter', '手紙')

    for (const name of ['the word 手紙', 'the meaning of 手']) {
      await user.click(button(`Write a story for ${name}`))
      await user.type(box(name), 'x{Control>}{Enter}{/Control}')
      await waitFor(() => expect(button(`Edit the story for ${name}`)).toHaveFocus())
    }
    expect(saves(sent)).toEqual([
      { cardId: 'letter', story: 'x' },
      { cardId: 'letter', kanji: '手', reading: null, story: 'x' },
    ])
  })

  it('removes an emptied one', async () => {
    storiesApi([{ ...letter(), wordStory: 'Old text.' }])
    const { user } = await openStories('letter', '手紙')

    await user.click(button('Edit the story for the word 手紙'))
    await user.clear(box('the word 手紙'))
    await user.click(button('Save'))

    await waitFor(() => expect(button('Write a story for the word 手紙')).toHaveFocus())
    expect(screen.queryByText('Old text.')).not.toBeInTheDocument()
    await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent('Removed.'))
  })

  it('moves focus to the kanji when its reading goes away with the story', async () => {
    const rows = [kanji('間', [], reading('けん'), reading('あいだ', [], 'Old text.'))]
    storiesApi([page('k', '間', 'interval', rows, { inWord: '世間' })])
    const { user } = await openStories('k', '間')

    await user.click(button('Edit the story for 間 as あいだ'))
    await user.clear(box('間 as あいだ'))
    await user.click(button('Save'))

    await waitFor(() => expect(screen.getByRole('heading', { level: 3, name: '間' })).toHaveFocus())
    expect(screen.queryByText('あいだ')).not.toBeInTheDocument()
  })

  it('does not send while a Japanese keyboard composes, and is locked while it saves', async () => {
    const reply = deferred<Reply>()
    const { sent } = storiesApi([letter()], (op) => (op.name === 'SaveWordStory' ? reply.promise : undefined))
    const { user } = await openStories('letter', '手紙')
    await user.click(button('Write a story for the word 手紙'))
    const field = box('the word 手紙')
    await user.type(field, 'x')

    const composing = createEvent.keyDown(field, { key: 'Enter', ctrlKey: true, isComposing: true })
    fireEvent(field, composing)
    // It would be locked at once, and the request goes out a moment later.
    expect(field).not.toHaveAttribute('readonly')
    expect(saves(sent)).toHaveLength(0)

    await user.keyboard('{Control>}{Enter}{/Control}')
    expect(field).toHaveAttribute('readonly')
    await user.keyboard('{Control>}{Enter}{/Control}')
    await user.click(button('Cancel'))
    expect(field).toBeInTheDocument()
    expect(saves(sent)).toHaveLength(1)
    // Still not saved, so leaving asks.
    await user.click(screen.getByRole('link', { name: 'Decks' }))
    expect(leaveDialog()).toBeInTheDocument()

    await act(async () => reply.resolve({ data: { saveWordStory: 'x' } }))
    expect(leaveDialog()).toHaveTextContent('Your changes are saved now.')
  })

  it('keeps the text and the error of one that fails, and leaves the other alone', async () => {
    storiesApi([letter()], (op) => (op.name === 'SaveWordStory' ? apiError('BAD_USER_INPUT', 'Too long') : undefined))
    const { user } = await openStories('letter', '手紙')
    await user.click(button('Write a story for the word 手紙'))
    await user.type(box('the word 手紙'), 'first')
    await user.click(button('Write a story for 手 as て'))
    await user.type(box('手 as て'), 'second')

    await user.click(form('the word 手紙').getByRole('button', { name: 'Save' }))

    expect(await form('the word 手紙').findByRole('alert')).toHaveTextContent('Too long')
    expect(box('the word 手紙')).toHaveValue('first')
    expect(box('手 as て')).toHaveValue('second')
    expect(form('手 as て').queryByRole('alert')).not.toBeInTheDocument()

    await user.click(form('手 as て').getByRole('button', { name: 'Save' }))
    await waitFor(() => expect(button('Edit the story for 手 as て')).toBeVisible())
    expect(box('the word 手紙')).toHaveValue('first')
  })

  it('leaves focus where you moved it while it saved', async () => {
    const reply = deferred<Reply>()
    const server = storiesApi([letter()], (op) => (op.name === 'SaveWordStory' ? reply.promise : undefined))
    const { user } = await openStories('letter', '手紙')
    await user.click(button('Write a story for the word 手紙'))
    await user.type(box('the word 手紙'), 'first')
    await user.click(button('Save'))
    await user.click(button('Write a story for 手 as て'))
    await user.type(box('手 as て'), 'sec')

    server.pages = [{ ...letter(), wordStory: 'first' }]
    await act(async () => reply.resolve({ data: { saveWordStory: 'first' } }))
    expect(await screen.findByRole('button', { name: 'Edit the story for the word 手紙' })).toBeVisible()
    expect(box('手 as て')).toHaveFocus()
    await user.keyboard('ond')
    expect(box('手 as て')).toHaveValue('second')
  })

  // Nobody knows whether a save was stored when its reply gets lost. Here it was.
  it('looks again, here and on other pages, after a save whose reply got lost', async () => {
    const [first, other] = [society(), human()]
    for (const { kanji } of [first, other]) kanji[0].readings[0].story = 'old'
    const server = storiesApi([first, other], (op) => {
      if (op.name !== 'SaveKanjiStory') return undefined
      server.pages = server.pages.map((p) => ({ ...p, kanji: [kanji('間', [], reading('けん', ['けん'], 'new'))] }))
      throw new TypeError('Failed to fetch')
    })
    const { user, go } = await openStories('human', '人間')
    await go('/cards/society/stories')
    await user.click(await screen.findByRole('button', { name: 'Edit the story for 間 as けん' }))
    await user.clear(box('間 as けん'))
    await user.type(box('間 as けん'), 'mine')
    await user.click(button('Save'))
    expect(await form('間 as けん').findByRole('alert')).toBeVisible()
    expect(box('間 as けん')).toHaveValue('mine')

    await user.click(button('Cancel'))
    expect(await screen.findByText('new')).toBeVisible()

    await go('/cards/human/stories')
    expect(screen.queryByText('old')).not.toBeInTheDocument()
    expect(await screen.findByText('new')).toBeVisible()
  })

  it('does not show the old text after you leave a save whose reply got lost', async () => {
    const back = deferred<Reply>()
    let returned = false
    const server = storiesApi([{ ...letter(), wordStory: 'old' }], (op) => {
      if (op.name === 'CardStories' && returned) return back.promise
      if (op.name !== 'SaveWordStory') return undefined
      server.pages = [{ ...letter(), wordStory: 'mine' }]
      throw new TypeError('Failed to fetch')
    })
    const { user, go } = await openStories('letter', '手紙')
    await user.click(button('Edit the story for the word 手紙'))
    await user.clear(box('the word 手紙'))
    await user.type(box('the word 手紙'), 'mine')
    const before = count(server.sent, 'CardStories')
    await user.click(button('Save'))
    expect(await form('the word 手紙').findByRole('alert')).toBeVisible()
    await waitFor(() => expect(count(server.sent, 'CardStories')).toBe(before + 1))

    await user.click(screen.getByRole('link', { name: 'Decks' }))
    await user.click(within(leaveDialog()!).getByRole('button', { name: /^Leave/ }))
    await screen.findByRole('heading', { level: 1, name: /decks/i })
    // The page's own request is still on its way, so this is the cached text.
    returned = true
    await go('/cards/letter/stories')
    expect(await screen.findByText('mine')).toBeVisible()
    expect(screen.queryByText('old')).not.toBeInTheDocument()
  })

  it('does not show the old page of a card that you deleted', async () => {
    const server = storiesApi([{ ...letter(), wordStory: 'Old text.' }], (op) => {
      if (op.name !== 'DeleteCard') return undefined
      server.pages = []
      return { data: { deleteCard: op.variables.cardId } }
    })
    const { user, go } = await openStories('letter', '手紙')
    await go('/decks/d1')
    await user.click(await screen.findByRole('button', { name: 'Delete 手紙 (letter)' }))
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: /^Delete/ }))
    await waitFor(() => expect(screen.queryByRole('button', { name: 'Delete 手紙 (letter)' })).not.toBeInTheDocument())

    await go('/cards/letter/stories')
    expect(screen.queryByText('Old text.')).not.toBeInTheDocument()
    expect(await screen.findByRole('heading', { level: 1, name: 'Page not found' })).toBeVisible()
  })

  it('never shows the old text of a shared story on a page that you opened before', async () => {
    const old = human()
    old.kanji[0].readings[0].story = 'old'
    const first = society()
    first.kanji[0].readings[0].story = 'old'
    storiesApi([first, old])
    const { user, go } = await openStories('human', '人間')
    expect(screen.getByText('old')).toBeVisible()

    await go('/cards/society/stories')
    await user.click(await screen.findByRole('button', { name: 'Edit the story for 間 as けん' }))
    await user.clear(box('間 as けん'))
    await user.type(box('間 as けん'), 'new')
    await user.click(button('Save'))
    await screen.findByText('new')

    await go('/cards/human/stories')
    expect(screen.queryByText('old')).not.toBeInTheDocument()
    expect(await screen.findByText('new')).toBeVisible()
  })

  it('does not show the old page of a card that you changed', async () => {
    const reply = deferred<Reply>()
    const hand = page('letter', '手', 'letter', [])
    const server = storiesApi([letter()], (op) => {
      if (op.name === 'UpdateCard') {
        server.pages = [hand]
        return { data: { updateCard: hand.card } }
      }
      return server.pages[0] === hand && op.name === 'CardStories' ? reply.promise : undefined
    })
    const { user, go } = await openStories('letter', '手紙')
    await go('/decks/d1')
    await user.click(await screen.findByRole('button', { name: 'Edit 手紙 (letter)' }))
    await user.click(button('Save'))
    await screen.findByRole('button', { name: 'Edit 手 (letter)' })

    await go('/cards/letter/stories')
    expect(screen.getByText('Loading stories…')).toBeVisible()
    await act(async () => reply.resolve({ data: { cardStories: hand } }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Stories for 手' })).toBeVisible()
  })
})

// covers: spec 0011 AC-11, AC-14
describe('an open box', () => {
  it('stays, in its place, when the page no longer has its kanji', async () => {
    const server = storiesApi([letter()])
    const { user } = await openStories('letter', '手紙')
    await user.click(button('Write a story for 手 as て'))
    await user.type(box('手 as て'), 'my text')

    server.pages = [{ ...letter(), kanji: [letter().kanji[1]] }]
    const before = count(server.sent, 'CardStories')
    refetch()
    await waitFor(() => expect(count(server.sent, 'CardStories')).toBe(before + 1))

    await waitFor(() => expect(screen.getAllByRole('heading', { level: 3 }).map((h) => h.textContent)).toEqual(['手', '紙']))
    expect(box('手 as て')).toHaveValue('my text')
    expect(box('手 as て')).toHaveFocus()
    // The API would refuse any other story for it.
    expect(screen.queryByRole('button', { name: 'Write a story for the meaning of 手' })).not.toBeInTheDocument()
    expect(button('Write a story for the meaning of 紙')).toBeVisible()

    await user.click(button('Cancel'))
    expect(screen.queryByRole('heading', { level: 3, name: '手' })).not.toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1 })).toHaveFocus()
  })

  it('stays when the card turns out to be deleted, until you close it', async () => {
    const server = storiesApi([letter()])
    const { user } = await openStories('letter', '手紙')
    await user.click(button('Write a story for the word 手紙'))
    await user.type(box('the word 手紙'), 'my text')

    server.pages = []
    refetch()
    expect(await screen.findByRole('alert')).toHaveTextContent('This card was deleted.')
    expect(box('the word 手紙')).toHaveValue('my text')

    await user.click(button('Cancel'))
    expect(screen.getByRole('heading', { level: 1, name: 'Page not found' })).toHaveFocus()
  })

  it('stays when saving finds out that the card was deleted', async () => {
    const server = storiesApi([letter()], (op) => (op.name === 'SaveWordStory' ? apiError('NOT_FOUND') : undefined))
    const { user } = await openStories('letter', '手紙')
    await user.click(button('Write a story for the word 手紙'))
    await user.type(box('the word 手紙'), 'my text')
    server.pages = []
    await user.click(button('Save'))

    expect(await form('the word 手紙').findByRole('alert')).toHaveTextContent('This card was deleted')
    expect(box('the word 手紙')).toHaveValue('my text')
  })
})

// covers: spec 0011 AC-14
describe('leaving', () => {
  const unload = () => {
    const event = new Event('beforeunload', { cancelable: true })
    window.dispatchEvent(event)
    return event.defaultPrevented
  }

  async function withText(text: string) {
    const server = storiesApi([{ ...letter(), wordStory: 'stored' }])
    const app = await openStories('letter', '手紙')
    await app.user.click(button('Edit the story for the word 手紙'))
    if (text) await app.user.type(box('the word 手紙'), text)
    return { ...server, ...app }
  }

  it('asks when you changed a text, and stays or leaves as you choose', async () => {
    const { user, address } = await withText(' more')
    expect(unload()).toBe(true)

    const link = screen.getByRole('link', { name: '← Back to the deck' })
    await user.click(link)
    expect(within(leaveDialog()!).getByRole('button', { name: 'Stay' })).toHaveFocus()
    await user.keyboard('{Enter}')
    await waitFor(() => expect(leaveDialog()).not.toBeInTheDocument())
    expect(address()).toBe('/cards/letter/stories')
    expect(box('the word 手紙')).toHaveValue('stored more')

    await user.click(link)
    await user.click(button('Leave'))
    await waitFor(() => expect(address()).toBe('/decks/d1'))
    expect(await screen.findByRole('heading', { level: 1, name: 'Animals' })).toHaveFocus()
    expect(unload()).toBe(false)
  })

  it('asks on Back too', async () => {
    storiesApi([letter()])
    const user = userEvent.setup()
    const { router, address } = renderApp('/decks/d1')
    await user.click(await screen.findByRole('link', { name: 'Stories for 手紙 (letter)' }))
    await user.click(await screen.findByRole('button', { name: 'Write a story for the word 手紙' }))
    await user.type(box('the word 手紙'), 'x')

    await act(() => router.navigate(-1))
    expect(leaveDialog()).toBeInTheDocument()
    expect(address()).toBe('/cards/letter/stories')
    await user.click(button('Leave'))
    await waitFor(() => expect(address()).toBe('/decks/d1'))
  })

  // The browser reports that a dialog closed a little later. That must not answer
  // the next question.
  it('asks again when you go Back right after Stay', async () => {
    storiesApi([letter()])
    const user = userEvent.setup()
    const { router, address } = renderApp('/decks/d1')
    await user.click(await screen.findByRole('link', { name: 'Stories for 手紙 (letter)' }))
    await user.click(await screen.findByRole('button', { name: 'Write a story for the word 手紙' }))
    await user.type(box('the word 手紙'), 'x')
    await act(() => router.navigate(-1))

    const closed = new Promise((resolve) => leaveDialog()!.addEventListener('close', resolve))
    fireEvent.click(button('Stay'))
    await act(() => router.navigate(-1))
    await act(() => closed)

    expect(leaveDialog()).toHaveAttribute('open')
    expect(button('Stay')).toHaveFocus()
    await user.click(button('Leave'))
    await waitFor(() => expect(address()).toBe('/decks/d1'))
  })

  it.each([
    ['a text that you did not change', ''],
    ['only spaces more', '  '],
  ])('does not ask for %s', async (_name, text) => {
    const { user, address } = await withText(text)
    expect(unload()).toBe(false)
    await user.click(screen.getByRole('link', { name: 'Decks' }))
    expect(address()).toBe('/decks')
  })

  it.each(['Save', 'Cancel'])('does not ask after %s', async (name) => {
    const { user, address } = await withText(' more')
    await user.click(button(name))
    await waitFor(() => expect(screen.queryByRole('textbox')).not.toBeInTheDocument())
    expect(unload()).toBe(false)
    await user.click(screen.getByRole('link', { name: 'Decks' }))
    expect(address()).toBe('/decks')
  })

  it('starts without the open box on the page of another card', async () => {
    storiesApi([letter(), society()])
    const { user, go, address } = await openStories('letter', '手紙')
    await user.click(button('Write a story for the word 手紙'))
    await user.type(box('the word 手紙'), 'x')

    await go('/cards/society/stories')
    await user.click(button('Leave'))
    await screen.findByRole('heading', { level: 1, name: 'Stories for 世間' })
    expect(address()).toBe('/cards/society/stories')
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
  })

  // The one exception to AC-11: the text is lost, and nothing asks.
  it('does not ask when a save finds out that your session has expired', async () => {
    storiesApi([letter()], (op) => (op.name === 'SaveWordStory' ? apiError('UNAUTHENTICATED') : undefined))
    const { user } = await openStories('letter', '手紙')
    await user.click(button('Write a story for the word 手紙'))
    await user.type(box('the word 手紙'), 'x')
    await user.click(button('Save'))

    expect(await screen.findByRole('heading', { level: 1, name: 'Sign in' })).toBeVisible()
    expect(leaveDialog()).not.toBeInTheDocument()
    expect(unload()).toBe(false)
  })

  it('does not ask when you sign out', async () => {
    const { user, address } = await withText(' more')
    await user.click(button('Sign out'))
    expect(await screen.findByRole('heading', { level: 1, name: 'Sign in' })).toBeVisible()
    // Whoever signs in next starts from Today.
    expect(address()).toBe('/')
    expect(leaveDialog()).not.toBeInTheDocument()
    expect(unload()).toBe(false)
  })
})
