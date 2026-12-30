import { randomUUID } from 'node:crypto'
import { expect, test, type Locator, type Page } from '@playwright/test'
import { checkAccessibility } from './accessibility.ts'
import { collectProblems, type Problems } from './browserProblems.ts'
import { createLearner, type Learner } from './learner.ts'

const DECK = {
  name: 'Browser test',
  cards: [
    { front: '猫', reading: 'ねこ', back: 'cat', sentence: '猫が寝ている。' },
    { front: '水', back: 'water' },
  ],
}

// Missing when the browser itself fails to open.
let problems: Problems | undefined

test.beforeEach(({ page }) => {
  problems = collectProblems(page)
})

// Also after a failed step, because a problem here is often the reason.
test.afterEach(async () => {
  await problems?.settle()
  expect(problems?.found ?? [], 'problems in the browser').toEqual([])
})

// covers: spec 0004 AC-1 to AC-8, spec 0005 AC-13, AC-15, spec 0007 AC-9, AC-14, and spec 0014 AC-9
test('a learner signs in, studies two cards with the keyboard and sees the summary', async ({ page, request }) => {
  let learner: Learner

  await test.step('prepare a user with two cards', async () => {
    learner = await createLearner(request, DECK)
  })

  await test.step('sign in', async () => {
    // No file has this address: the page rule in web.tf must answer with the app.
    await page.goto('/study')
    await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
    await expect(page).toHaveURL('/study')
    await checkAccessibility(page, 'sign in')

    await page.goto('/decks')
    await page.getByLabel('Username').fill(learner.username)
    await page.getByLabel('Password').fill(learner.password)
    await page.getByLabel('Password').press('Enter')
  })

  await test.step('the decks, with the ready number in the header', async () => {
    await expect(page.getByRole('listitem').filter({ hasText: DECK.name })).toHaveText('Browser test (2 cards)')
    // The number loads apart from the decks.
    await expect(page.getByRole('banner').getByRole('link', { name: /^Study ?, 2 cards ready$/ })).toBeVisible()
    await checkAccessibility(page, 'decks')
  })

  await test.step('open Study from Today', async () => {
    await page.getByRole('link', { name: 'Today' }).click()
    await expect(page.getByRole('heading', { name: 'Today' })).toBeFocused()
    await expect(page.getByText('2 cards are ready.', { exact: true })).toBeVisible()
    await checkAccessibility(page, 'today')

    await page.getByRole('main').getByRole('link', { name: 'Study' }).click()
  })

  await test.step('first card: Good', async () => {
    await expect(page.getByText('0 answered, 2 left', { exact: true })).toBeVisible()
    await expectFront(page, '猫')
    await expectCardFont(page)
    await checkAccessibility(page, 'card front')

    await expect(page.getByText('ねこ')).toHaveCount(0)
    await expect(page.getByText('猫が寝ている。')).toHaveCount(0)
    // Three lines, which the browser joins with spaces here.
    await showAnswer(page, 'ねこ cat 猫が寝ている。')
    await expectSentenceFont(page, '猫が寝ている。')
    await checkAccessibility(page, 'answer shown')
    await rate(page, '3')
  })

  await test.step('second card: Easy', async () => {
    await expect(page.getByText('1 answered')).toBeVisible()
    await expectFront(page, '水')
    await showAnswer(page, 'water')
    await rate(page, '4')
  })

  await test.step('summary', async () => {
    await expect(page.getByRole('heading', { name: 'Session summary' })).toBeFocused()
    // Below the window only while a card shows.
    await expect(page.getByRole('contentinfo')).toBeInViewport({ ratio: 1 })
    await expect(page.getByText('2 answers', { exact: true })).toBeVisible()
    await expectTally(page, { Again: 0, Hard: 0, Good: 1, Easy: 1 })
    // When it comes back is up to the API, and time passes.
    await expect(page.getByText(/^Next card in about \d+ minutes\.$/)).toBeVisible()
    await checkAccessibility(page, 'summary')
  })
})

// covers: spec 0005 AC-15
test('Today fits a phone, even with a long deck name', async ({ page, request }) => {
  const name = 'W'.repeat(80)
  const learner = await createLearner(request, { name, cards: [] })
  await page.setViewportSize({ width: 375, height: 667 })

  await page.goto('/')
  await page.getByLabel('Username').fill(learner.username)
  await page.getByLabel('Password').fill(learner.password)
  await page.getByLabel('Password').press('Enter')

  const action = page.getByRole('main').getByRole('link', { name: `Add cards to ${name}` })
  await expect(action).toBeVisible()
  expect(await page.evaluate(() => document.documentElement.scrollWidth), 'no sideways scrolling').toBe(375)
  expect((await action.boundingBox())!.height, 'big enough for a thumb').toBeGreaterThanOrEqual(44)
  await checkAccessibility(page, 'today without cards, on a phone')
})

test('signing in and signing up work on a phone', async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 667 })

  // A wrong password is left to the unit tests: the API's refusal counts as a
  // problem in the browser, and this test allows none.
  await test.step('the sign in form fits', async () => {
    await page.goto('/')
    await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
    await expectFitsPhone(page)
    await checkAccessibility(page, 'sign in, on a phone')
  })

  await test.step('a new account goes straight to Today', async () => {
    await page.getByRole('button', { name: 'Create an account' }).click()
    await expect(page.getByRole('heading', { name: 'Create an account' })).toBeFocused()
    await expectFitsPhone(page)
    await checkAccessibility(page, 'sign up, on a phone')

    await page.getByLabel('Username').fill(`browser-${randomUUID()}`)
    await page.getByLabel('Password').fill(randomUUID())
    await page.getByLabel('Password').press('Enter')
    await expect(page.getByRole('heading', { name: 'Today' })).toBeVisible()
  })
})

// covers: spec 0006 AC-10, AC-14, AC-18, AC-19, spec 0007 AC-6, AC-8, AC-13, AC-14, and
// spec 0014 AC-1, AC-2, AC-7, AC-9, AC-15
test('a learner adds, finds, deletes and studies cards, and renames the deck, on a phone', async ({ page, request }) => {
  // No spaces, so a page that can't wrap it would scroll sideways.
  const long = { front: '長'.repeat(500), reading: 'な'.repeat(1000), back: 'W'.repeat(1000), sentence: '文'.repeat(1000) }
  const learner = await createLearner(request, { name: 'Animals', cards: [long] })
  await page.setViewportSize({ width: 375, height: 667 })

  await test.step('open the deck', async () => {
    await page.goto('/decks')
    await page.getByLabel('Username').fill(learner.username)
    await page.getByLabel('Password').fill(learner.password)
    await page.getByLabel('Password').press('Enter')
    await expect(page.getByRole('link', { name: 'Animals' })).toBeVisible()
    await expectFitsPhone(page)
    await checkAccessibility(page, 'decks, on a phone')

    await page.getByRole('link', { name: 'Animals' }).click()
    await expect(page.getByRole('heading', { name: 'Animals' })).toBeFocused()
  })

  const front = page.getByLabel('Front')
  await test.step('add two cards with the keyboard', async () => {
    await front.focus()
    for (const [word, sentence, reading, meaning] of [
      ['いぬ', 'いぬがいる。', '', 'dog'],
      ['猫', '', 'ねこ', 'cat'],
    ]) {
      await page.keyboard.insertText(word)
      await page.keyboard.press('Tab')
      if (sentence) await page.keyboard.insertText(sentence)
      await page.keyboard.press('Tab')
      if (reading) await page.keyboard.insertText(reading)
      await page.keyboard.press('Tab')
      await page.keyboard.type(meaning)
      await page.keyboard.press('Control+Enter')
      await expect(page.getByText(`Added ${word}.`).first()).toBeVisible()
      await expect(front).toHaveValue('')
      await expect(front).toBeFocused()
    }
    await expect(page.getByText('3 cards', { exact: true })).toBeVisible()
    await expect(page.getByText('いぬがいる。')).toHaveCount(0)
    await expectFitsPhone(page)
    await checkAccessibility(page, 'a deck, on a phone')
  })

  const cards = page.getByRole('list', { name: 'Cards' }).getByRole('listitem')
  await test.step('find one by typing romaji, also after a reload', async () => {
    const search = page.getByLabel('Search cards')
    await search.focus()
    await search.evaluate((field) => window.scrollTo(0, field.getBoundingClientRect().top + window.scrollY - 200))
    const scrolledTo = await page.evaluate(() => window.scrollY)
    // One letter at a time: "n" matches nothing, so the list disappears.
    for (const letter of 'neko') {
      await page.keyboard.type(letter)
      const position = await page.evaluate(
        // After a frame, so the browser has laid out the new list.
        () => new Promise((resolve) => requestAnimationFrame(() => resolve(window.scrollY))),
      )
      expect(position, `the page jumped after "${letter}"`).toBe(scrolledTo)
    }
    // The front is a kanji, so only the reading can match.
    await expect(cards).toHaveCount(1)
    await expect(cards.getByText('ねこ', { exact: true })).toBeVisible()
    await expect(page.getByText('1 of 3 cards').first()).toBeVisible()
    await checkAccessibility(page, 'a search, on a phone')
    await expect(page).toHaveURL(/\?q=neko$/)

    await page.reload()
    await expect(page.getByLabel('Search cards')).toHaveValue('neko')
    await expect(cards).toHaveCount(1)
  })

  const dialog = page.getByRole('dialog', { name: 'Delete this card?' })
  const remove = page.getByRole('button', { name: 'Delete 猫 (cat)' })
  await test.step('the dialog keeps focus, and Escape closes it', async () => {
    await remove.focus()
    await page.keyboard.press('Enter')
    await expect(dialog.getByRole('button', { name: 'Cancel' })).toBeFocused()
    await expectFitsPhone(page)
    await checkAccessibility(page, 'the delete dialog, on a phone')

    for (let presses = 0; presses < 5; presses++) {
      await page.keyboard.press('Tab')
      // Focus may leave for the browser's own toolbar, but not for the page.
      const behind = await page.evaluate(
        () => document.activeElement !== document.body && !document.activeElement?.closest('dialog'),
      )
      expect(behind, 'focus is on the page behind the dialog').toBe(false)
    }

    await page.keyboard.press('Escape')
    await expect(dialog).toBeHidden()
    await expect(remove).toBeFocused()
  })

  await test.step('delete it', async () => {
    await page.keyboard.press('Enter')
    await dialog.getByRole('button', { name: 'Delete' }).click()
    await expect(page.getByText('Deleted 猫.').first()).toBeVisible()
    // The copy for screen readers comes a moment later.
    await expect(page.getByRole('status').filter({ hasText: 'Deleted 猫.' })).toHaveCount(1)
    await expect(page.getByRole('heading', { name: 'Animals' })).toBeFocused()

    await page.getByRole('button', { name: 'Clear search' }).click()
    await expect(cards).toHaveCount(2)
  })

  await test.step('a very long card leaves the buttons of the dialog on the screen', async () => {
    await page.getByRole('button', { name: 'Delete 長' }).click()
    await expect(dialog.getByRole('button', { name: 'Delete' })).toBeInViewport({ ratio: 1 })
    await expect(dialog.getByRole('heading')).toBeInViewport({ ratio: 1 })
    await expectFitsPhone(page)
    await dialog.getByRole('button', { name: 'Cancel' }).click()
    await expect(dialog).toBeHidden()
  })

  await test.step('its edit form fits, with the long sentence', async () => {
    await page.getByRole('button', { name: 'Edit 長' }).click()
    await expect(page.getByLabel('Sentence (optional)').last()).toHaveValue(long.sentence)
    await expectFitsPhone(page)
    await checkAccessibility(page, 'editing a very long card, on a phone')
    await page.getByRole('button', { name: 'Cancel' }).click()
  })

  await test.step('rename the deck', async () => {
    // As long as a name can be, without spaces.
    const name = 'W'.repeat(100)
    await page.getByRole('button', { name: 'Rename deck' }).press('Enter')
    const field = page.getByLabel('Deck name')
    await expect(field).toBeFocused()
    await expect(field).toHaveValue('Animals')
    await expectFitsPhone(page)
    await checkAccessibility(page, 'renaming a deck, on a phone')
    await field.fill(name)
    await field.press('Enter')

    await expect(page.getByRole('heading', { name })).toBeVisible()
    await expect(page.getByRole('button', { name: 'Rename deck' })).toBeFocused()
    await expectFitsPhone(page)
    await page.reload()
    await expect(page.getByRole('heading', { name })).toBeVisible()
  })

  await test.step('study both, with the sentence only in the answer', async () => {
    await page.goto('/study')
    for (const card of [long, { front: 'いぬ', back: 'dog', sentence: 'いぬがいる。' }]) {
      await expectFront(page, card.front)
      await expect(page.getByText(card.sentence)).toHaveCount(0)
      await page.keyboard.press('Space')
      await expect(page.locator(':focus').getByText(card.sentence, { exact: true })).toBeVisible()
      await expectFitsPhone(page)
      await checkAccessibility(page, `the answer with the sentence of ${card.back.slice(0, 5)}, on a phone`)
      await rate(page, '4')
    }
    await expect(page.getByRole('heading', { name: 'Session summary' })).toBeFocused()
  })
})

// covers: spec 0008 AC-18, AC-21, AC-22, and spec 0010 AC-1, AC-8, AC-11, AC-12, AC-19, AC-21
test('a learner finds a word, saves it with its kanji and studies them, with the keyboard on a phone', async ({
  page,
  request,
}) => {
  const learner = await createLearner(request, { name: 'Reading list', cards: [] })
  await page.setViewportSize({ width: 375, height: 667 })

  await test.step('open the deck', async () => {
    await page.goto('/decks')
    await page.getByLabel('Username').fill(learner.username)
    await page.getByLabel('Password').fill(learner.password)
    await page.getByLabel('Password').press('Enter')
    await page.getByRole('link', { name: 'Reading list' }).click()
    await expect(page.getByRole('heading', { name: 'Reading list' })).toBeFocused()
  })

  const search = page.getByRole('textbox', { name: 'Find a word' })
  const words = page.getByRole('list', { name: 'Words found' }).getByRole('listitem')
  const word = words.filter({ has: page.getByRole('heading', { name: '世界 せかい', exact: true }) })
  await test.step('find a word by typing romaji', async () => {
    await search.focus()
    await page.keyboard.type('sekai')
    await page.keyboard.press('Enter')

    // Exact matches first: 世界的 also starts with it.
    await expect(words.first().getByRole('heading')).toHaveText('世界 せかい')
    await expect(page.getByText('2 words found.', { exact: true })).toBeVisible()
    await expect(page.getByText('You have this word')).toHaveCount(0)
    // The date of the sample.
    await expect(page.getByText('Data: JMdict by EDRDG, CC BY-SA 4.0, 2026-12-26.')).toBeVisible()
    await expectFitsPhone(page)
    await checkAccessibility(page, 'the words found, on a phone')
  })

  await test.step('use it, and add the card', async () => {
    await tabTo(page, word.getByRole('button', { name: 'Use this word' }))
    await page.keyboard.press('Enter')

    await expect(page.getByRole('button', { name: 'Add card' })).toBeFocused()
    await expect(page.getByLabel('Front')).toHaveValue('世界')
    await expect(page.getByLabel('Reading (optional)')).toHaveValue('せかい')
    await expect(page.getByLabel('Back')).toHaveValue(/^the world; /)
    await expect(page.getByText('From the dictionary: 世界')).toBeVisible()
    for (const [kanji, reading] of [
      ['世', 'せ'],
      ['界', 'かい'],
    ]) {
      const row = page.getByRole('group', { name: kanji, exact: true })
      await expect(row.getByLabel(`Reading of ${kanji}`)).toHaveValue(reading)
      await expect(row.getByLabel('Learn', { exact: true })).toBeChecked()
      await expect(row.getByLabel(`Meaning of ${kanji}`)).toHaveValue(/world/)
    }
    // The date of the sample.
    await expect(page.getByText(/^Kanji: KANJIDIC2 by EDRDG, CC BY-SA 4\.0, \d{4}-\d\d-\d\d\.$/)).toBeVisible()
    await expectFitsPhone(page)
    await checkAccessibility(page, 'a card filled from the dictionary, on a phone')

    await page.keyboard.press('Enter')
    await expect(page.getByText('Added 世界 with its kanji.').first()).toBeVisible()
    await expect(search).toBeFocused()
    await expect(search).toHaveValue('')
    await expect(words).toHaveCount(0)
  })

  await test.step('search again: you have it', async () => {
    await page.keyboard.type('sekai')
    await page.keyboard.press('Enter')
    await expect(word.getByText('You have this word, in Reading list.')).toBeVisible()
    await expect(page.getByText('You have this word')).toHaveCount(1)
    await checkAccessibility(page, 'a word you have, on a phone')
  })

  await test.step('the About page has the full credit', async () => {
    await page.getByRole('contentinfo').getByRole('link', { name: 'About' }).click()
    await expect(page.getByRole('heading', { name: 'About' })).toBeFocused()
    await expect(page.getByText('Tora uses the JMdict and KANJIDIC2 dictionary files.')).toBeVisible()
    await expectFitsPhone(page)
    await checkAccessibility(page, 'about, on a phone')
  })

  await test.step('the deck shows which word each kanji is from', async () => {
    await page.goto('/decks')
    await page.getByRole('link', { name: 'Reading list' }).click()
    const cards = page.getByRole('list', { name: 'Cards' }).getByRole('listitem')
    await expect(cards).toHaveCount(3)
    await expect(cards.getByText('in 世界', { exact: true })).toHaveCount(2)
    await expectFitsPhone(page)
    await checkAccessibility(page, 'kanji cards, on a phone')
  })

  await test.step('Study asks for the kanji before the word', async () => {
    await page.goto('/study')
    for (const front of ['世 in 世界', '界 in 世界', '世界']) {
      await expectFront(page, front)
      if (front === '世 in 世界') {
        await expectFitsPhone(page)
        await checkAccessibility(page, 'a kanji card, on a phone')
      }
      await page.keyboard.press('Space')
      await expect(page.locator(':focus')).toContainText('world')
      await rate(page, '4')
    }
    await expect(page.getByRole('heading', { name: 'Session summary' })).toBeFocused()
  })
})

// covers: spec 0011 AC-1, AC-2, AC-6, AC-9, AC-14, AC-19
test('a learner writes stories with the keyboard on a phone, and finds one again in another word', async ({
  page,
  request,
}) => {
  const learner = await createLearner(request, {
    name: 'Letters',
    cards: [
      { front: '世間', reading: 'せけん', back: 'society' },
      { front: '世界', reading: 'せかい', back: 'the world' },
    ],
  })
  await page.setViewportSize({ width: 375, height: 667 })
  const box = (name: string) => page.getByRole('textbox', { name: `Story for ${name}` })

  await test.step('open the stories of a card', async () => {
    await page.goto('/decks')
    await page.getByLabel('Username').fill(learner.username)
    await page.getByLabel('Password').fill(learner.password)
    await page.getByLabel('Password').press('Enter')
    await page.getByRole('link', { name: 'Letters' }).click()
    await expect(page.getByRole('heading', { name: 'Letters' })).toBeFocused()

    await tabTo(page, page.getByRole('link', { name: 'Stories for 世間 (society)' }))
    await page.keyboard.press('Enter')
    await expect(page.getByRole('heading', { name: 'Stories for 世間' })).toBeFocused()
    // The date of the sample.
    await expect(page.getByText(/^Kanji: KANJIDIC2 by EDRDG, CC BY-SA 4\.0, \d{4}-\d\d-\d\d\.$/)).toBeVisible()
    await expectFitsPhone(page)
    await checkAccessibility(page, 'stories, on a phone')
  })

  await test.step('write one for the word and one for a kanji', async () => {
    for (const [name, story] of [
      ['the word 世間', 'People between worlds.'],
      ['世 as せ', 'Say it to the world.'],
    ]) {
      await tabTo(page, page.getByRole('button', { name: `Write a story for ${name}` }))
      await page.keyboard.press('Enter')
      await expect(box(name)).toBeFocused()
      // The press that opened the box adds no line to it.
      await expect(box(name)).toHaveValue('')
      await page.keyboard.type(story)
      await expectFitsPhone(page)
      await checkAccessibility(page, `a story for ${name}, on a phone`)
      await page.keyboard.press('Control+Enter')
      await expect(page.getByRole('button', { name: `Edit the story for ${name}` })).toBeFocused()
      await expect(page.getByText(story)).toBeVisible()
    }
    await expect(page.getByRole('status')).toHaveText('Saved.')
  })

  await test.step('leaving with changed text asks, and Escape stays', async () => {
    await page.keyboard.press('Enter')
    await expect(box('世 as せ')).toBeFocused()
    await page.keyboard.press('End')
    await page.keyboard.type(' More.')

    await page.goBack()
    const dialog = page.getByRole('dialog', { name: 'Leave without saving?' })
    await expect(dialog.getByRole('button', { name: 'Stay' })).toBeFocused()
    await expectFitsPhone(page)
    await checkAccessibility(page, 'the leave dialog, on a phone')
    await page.keyboard.press('Escape')
    await expect(dialog).toBeHidden()
    await expect(box('世 as せ')).toBeFocused()
    await expect(box('世 as せ')).toHaveValue(/More\./)

    // The browser's own question. Dismissing it cancels the reload.
    const asked = page.waitForEvent('dialog')
    const reload = page.evaluate(() => window.location.reload())
    const question = await asked
    expect(question.type()).toBe('beforeunload')
    await question.dismiss()
    await reload
    await expect(box('世 as せ')).toHaveValue(/More\./)

    await tabTo(page, page.getByRole('button', { name: 'Cancel' }))
    await page.keyboard.press('Enter')
  })

  await test.step('both are there after a reload', async () => {
    await page.reload()
    await expect(page.getByText('People between worlds.')).toBeVisible()
    await expect(page.getByText('Say it to the world.')).toBeVisible()
  })

  await test.step('the kanji story is in another word too, and the word story is not', async () => {
    await tabTo(page, page.getByRole('link', { name: '← Back to the deck' }))
    await page.keyboard.press('Enter')
    await tabTo(page, page.getByRole('link', { name: 'Stories for 世界 (the world)' }))
    await page.keyboard.press('Enter')
    await expect(page.getByRole('heading', { name: 'Stories for 世界' })).toBeFocused()
    await expect(page.getByText('Say it to the world.')).toBeVisible()
    await expect(page.getByText('People between worlds.')).toBeHidden()
  })
})

// covers: spec 0012 AC-1, AC-7, AC-9 to AC-12, AC-17
test('stories help while a kanji is new and step aside once it is learned, with the keyboard on a phone', async ({
  page,
  request,
}) => {
  // As long as a story can be, and without spaces after the start.
  const story = 'Say it to the world. '.padEnd(1000, 'W')
  const learner = await createLearner(request, {
    name: 'Worlds',
    cards: [
      { front: '世間', reading: 'せけん', back: 'society', stories: [{ kanji: '世', reading: 'せ', story }] },
      {
        front: '世界',
        reading: 'せかい',
        back: 'the world',
        dictionaryEntryId: '1373860',
        kanji: [
          { kanji: '世', readings: ['せ'], choice: 'LEARN', meaning: 'generation; world' },
          { kanji: '界', readings: ['かい'], choice: 'LEARN', meaning: 'world' },
        ],
      },
    ],
  })
  await page.setViewportSize({ width: 375, height: 667 })
  const stories = page.getByRole('region', { name: 'Your stories' })
  const good = page.getByRole('button', { name: 'Good' })
  // Where it is in the window.
  const goodAt = async () => (await good.boundingBox())!.y
  const show = page.getByRole('button', { name: 'Show kanji stories' })
  const hide = page.getByRole('button', { name: 'Hide kanji stories' })

  await test.step('stories that arrive after the answer move nothing', async () => {
    let release = () => {}
    const released = new Promise<void>((resolve) => (release = resolve))
    await page.route('**/query', async (route) => {
      if (route.request().postData()?.includes('query StudyStories')) await released
      await route.continue()
    })

    await page.goto('/study')
    await page.getByLabel('Username').fill(learner.username)
    await page.getByLabel('Password').fill(learner.password)
    await page.getByLabel('Password').press('Enter')
    await expectFront(page, '世間')
    await showAnswer(page, 'せけん society')
    await expect(stories).toHaveCount(0)
    const before = await goodAt()
    await expect(good).toBeInViewport({ ratio: 1 })

    release()
    await expect(stories.getByText(story)).toBeVisible()
    expect(await goodAt(), 'the rating buttons moved').toBe(before)
    await page.unroute('**/query')
  })

  await test.step('世 is not learned, so its story shows', async () => {
    await expect(stories.getByText('世 せ', { exact: true })).toBeVisible()
    await expect(show).toHaveCount(0)
    await expect(page.getByRole('status').filter({ hasText: 'Stories below the answer.' })).toHaveCount(1)
    await expectFitsPhone(page)
    await checkAccessibility(page, 'an answer with a long story, on a phone')
    await rate(page, '3')
  })

  await test.step('learn 世, and go past 界', async () => {
    await expectFront(page, '世 in 世界')
    await expect(page.getByText(story)).toHaveCount(0)
    await page.keyboard.press('Space')
    await expect(stories.getByText(story)).toBeVisible()
    await rate(page, '4')

    await expectFront(page, '界 in 世界')
    await page.keyboard.press('Space')
    await expect(good).toBeVisible()
    await rate(page, '4')
  })

  await test.step('世界 hides the story of 世, and S shows and hides it', async () => {
    await expectFront(page, '世界')
    await page.keyboard.press('s')
    await showAnswer(page, 'せかい the world')
    await expect(show).toBeVisible()
    await expect(page.getByText(story)).toHaveCount(0)
    await expect(page.getByRole('status').filter({ hasText: 'Your kanji stories are hidden.' })).toHaveCount(1)
    await expectFitsPhone(page)
    await checkAccessibility(page, 'hidden kanji stories, on a phone')
    const before = await goodAt()

    await page.keyboard.press('s')
    await expect(hide).toBeVisible()
    await expect(stories.getByText('世 せ', { exact: true })).toBeInViewport({ ratio: 1 })
    expect(await goodAt(), 'the rating buttons moved on opening').toBe(before)
    await expectFitsPhone(page)
    await checkAccessibility(page, 'open kanji stories, on a phone')

    // Read to the end of the story, but not down to the footer. Hiding it then
    // makes the page shorter than where you are.
    await page.evaluate(() => {
      const footer = document.querySelector('footer')!.getBoundingClientRect()
      window.scrollBy(0, footer.top - window.innerHeight - 40)
    })
    expect(await page.evaluate(() => window.scrollY), 'the story is long enough to scroll').toBeGreaterThan(200)
    expect(await goodAt()).toBe(before)
    await page.keyboard.press('s')
    await expect(show).toBeVisible()
    expect(await goodAt(), 'the rating buttons moved on hiding').toBe(before)

    await rate(page, '4')
    await expect(page.getByRole('heading', { name: 'Session summary' })).toBeFocused()
  })
})

// covers: spec 0013 AC-1, AC-3, AC-7, AC-14, AC-20
test('a learner goes from a word to its kanji, to another word and to the list, with the keyboard on a phone', async ({
  page,
  request,
}) => {
  const learner = await createLearner(request, {
    name: 'Between',
    cards: [
      { front: '世間', reading: 'せけん', back: 'society', stories: [{ kanji: '間', reading: 'けん', story: 'The ken between two gates.' }] },
      { front: '時間', reading: 'じかん', back: 'time' },
      // As long as a back can be, and without spaces.
      { front: '人間', reading: 'にんげん', back: 'W'.repeat(1000) },
    ],
  })
  await page.setViewportSize({ width: 375, height: 667 })
  const title = (name: string) => page.getByRole('heading', { level: 1, name, exact: true })
  const follow = async (link: Locator) => {
    await tabTo(page, link)
    await page.keyboard.press('Enter')
  }

  await test.step('from the stories of 世間 to 間', async () => {
    await page.goto('/decks')
    await page.getByLabel('Username').fill(learner.username)
    await page.getByLabel('Password').fill(learner.password)
    await page.getByLabel('Password').press('Enter')
    await follow(page.getByRole('link', { name: 'Between' }))
    await expect(title('Between')).toBeFocused()
    await follow(page.getByRole('link', { name: 'Stories for 世間 (society)' }))
    await expect(title('Stories for 世間')).toBeFocused()
    const kanji = page.getByRole('main').getByRole('link', { name: '間', exact: true })
    expect((await kanji.boundingBox())!.height, 'big enough for a thumb').toBeGreaterThanOrEqual(44)
    await follow(kanji)
  })

  const words = (reading: string) => page.getByRole('region', { name: reading, exact: true }).getByRole('listitem')
  await test.step('its words are grouped by reading, also after a reload', async () => {
    await expect(title('間')).toBeFocused()
    await expect(page).toHaveURL(`/kanji/${encodeURIComponent('間')}`)
    for (const reload of [false, true]) {
      if (reload) await page.reload()
      await expect(page.getByRole('heading', { level: 2 })).toHaveText(['けん', 'かん'])
      await expect(words('けん')).toHaveText([/^人間 にんげん · here げん/, /^世間 せけんsociety/])
      await expect(words('かん')).toHaveText([/^時間 じかんtime/])
      await expect(page.getByText('The ken between two gates.')).toBeVisible()
    }
    await expect(page.getByText(/^On: .*カン.*Kun: .*あいだ/)).toBeVisible()
    await expect(page.getByText('You have no kanji card for it.')).toBeVisible()
    // The date of the sample.
    await expect(page.getByText(/^Kanji: KANJIDIC2 by EDRDG, CC BY-SA 4\.0, \d{4}-\d\d-\d\d\.$/)).toBeVisible()
    await expectFitsPhone(page)
    await expectTallLinks(page, 'main li a, main a[href="/kanji"]')
    await checkAccessibility(page, 'a kanji, on a phone')
  })

  await test.step('to the stories of another word', async () => {
    await follow(page.getByRole('link', { name: 'Stories for 時間 (time)' }))
    await expect(title('Stories for 時間')).toBeFocused()
  })

  await test.step('through the header to all your kanji', async () => {
    // Focus is past the header, so start again from the top, as a new page does.
    await page.reload()
    await expect(title('Stories for 時間')).toBeVisible()
    await follow(page.getByRole('banner').getByRole('link', { name: 'Kanji' }))
    await expect(title('Your kanji')).toBeFocused()
    const kanji = page.getByRole('region', { name: 'Without a card' }).getByRole('link')
    await expect(kanji).toHaveText([/^間 .+, 3 words$/, /^世 .+, 1 word$/, /^時 .+, 1 word$/, /^人 .+, 1 word$/])
    await expectFitsPhone(page)
    await expectTallLinks(page, 'main li a')
    await checkAccessibility(page, 'all your kanji, on a phone')
    await follow(kanji.first())
    await expect(title('間')).toBeFocused()
  })
})

// Opening scrolls to the story. One that just fits must not bring the footer into
// view, which would push the rating buttons up. A longer story doesn't show this.
// Also on a touch screen, where the buttons show no keys.
//
// covers: spec 0012 AC-12
for (const touch of [false, true]) {
  test.describe(touch ? 'on a touch screen' : 'with a mouse', () => {
    test.use({ hasTouch: touch, isMobile: touch })

    test('opening a story that just fits a phone keeps the rating buttons in place', async ({ page, request }) => {
      const learner = await createLearner(request, {
        name: 'Worlds',
        cards: [
          {
            front: '世界',
            reading: 'せかい',
            back: 'the world',
            dictionaryEntryId: '1373860',
            kanji: [
              { kanji: '世', readings: ['せ'], choice: 'KNOWN' },
              { kanji: '界', readings: ['かい'], choice: 'KNOWN' },
            ],
            stories: [{ kanji: '世', reading: 'せ', story: Array(12).fill('Say it to the world.').join('\n') }],
          },
        ],
      })
      await page.setViewportSize({ width: 375, height: 667 })
      await page.goto('/study')
      await page.getByLabel('Username').fill(learner.username)
      await page.getByLabel('Password').fill(learner.password)
      await page.getByLabel('Password').press('Enter')
      await expectFront(page, '世界')
      await showAnswer(page, 'せかい the world')

      const good = page.getByRole('button', { name: 'Good' })
      const goodAt = async () => (await good.boundingBox())!.y
      const show = page.getByRole('button', { name: 'Show kanji stories' })
      await expect(show).toBeVisible()
      await expect(show.getByText('S', { exact: true })).toBeVisible({ visible: !touch })
      const before = await goodAt()

      await page.keyboard.press('s')
      await expect(page.getByRole('button', { name: 'Hide kanji stories' })).toBeVisible()
      expect(await page.evaluate(() => window.scrollY), 'opening scrolled to the story').toBeGreaterThan(0)
      expect(await goodAt(), 'the rating buttons moved on opening').toBe(before)

      await page.keyboard.press('s')
      await expect(show).toBeVisible()
      expect(await goodAt(), 'the rating buttons moved on hiding').toBe(before)
    })
  })
}

// tabTo presses Tab until target has focus, as someone without a mouse does.
async function tabTo(page: Page, target: Locator) {
  for (let presses = 0; presses < 30; presses++) {
    await page.keyboard.press('Tab')
    if (await target.evaluate((element) => element === document.activeElement)) return
  }
  throw new Error('Tab never reached it')
}

async function expectFitsPhone(page: Page) {
  expect(await page.evaluate(() => document.documentElement.scrollWidth), 'no sideways scrolling').toBe(375)
  // A box or circle to tick is small, but its whole label takes the tap.
  const tick = ':is([type=checkbox], [type=radio])'
  const controls = `:is(header :is(a, button), footer a, main :is(input:not(${tick}), label:has(${tick}), textarea, button))`
  for (const control of await page.locator(controls).all()) {
    expect((await control.boundingBox())!.height, 'big enough for a thumb').toBeGreaterThanOrEqual(44)
  }
  for (const input of await page.locator(`main :is(input:not(${tick}), textarea)`).all()) {
    const size = await input.evaluate((element) => parseFloat(getComputedStyle(element).fontSize))
    expect(size, 'iPhones zoom in on smaller text').toBeGreaterThanOrEqual(16)
  }
}

// For links that stand on their own. One inside a sentence may be smaller.
async function expectTallLinks(page: Page, selector: string) {
  const links = await page.locator(selector).all()
  expect(links.length, 'the page has such links').toBeGreaterThan(0)
  for (const link of links) {
    expect((await link.boundingBox())!.height, 'big enough for a thumb').toBeGreaterThanOrEqual(44)
  }
}

async function expectFront(page: Page, front: string) {
  await expect(page.getByRole('heading', { name: front, exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Show answer' })).toBeFocused()
}

// Not `document.fonts.check()`: it's also true for a font the page doesn't have.
async function expectCardFont(page: Page) {
  const loaded = () =>
    page.evaluate(() =>
      [...document.fonts].some((font) => font.family.includes('Noto Serif JP') && font.status === 'loaded'),
    )
  await expect.poll(loaded, 'the Japanese font is loaded').toBe(true)
}

// A class that is missing from the CSS file would lose the Japanese font silently.
async function expectSentenceFont(page: Page, sentence: string) {
  const fontOf = (element: Locator) => element.evaluate((e) => getComputedStyle(e).fontFamily)
  const front = page.locator('#study-front [lang=ja]').first()
  expect(await fontOf(page.getByText(sentence, { exact: true }))).toBe(await fontOf(front))
}

async function showAnswer(page: Page, answer: string) {
  await page.keyboard.press('Space')
  // The answer has no role or label. It takes focus when it appears.
  // As drawn, so two texts on one line don't pass for two lines.
  await expect(page.locator(':focus')).toHaveText(answer, { useInnerText: true })
}

async function rate(page: Page, key: string) {
  // The app ignores ratings for 300 ms after the answer shows, and nothing on
  // the page tells when that ends. Don't press until it works instead: a second
  // press could rate the next card.
  await page.waitForTimeout(350)
  await page.keyboard.press(key)
}

async function expectTally(page: Page, tally: Record<string, number>) {
  for (const [label, count] of Object.entries(tally)) {
    const row = page.locator('dl > div').filter({ has: page.getByText(label, { exact: true }) })
    await expect(row.locator('dd'), label).toHaveText(String(count))
  }
}
