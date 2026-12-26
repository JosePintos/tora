import { randomUUID } from 'node:crypto'
import { expect, test, type Page } from '@playwright/test'
import { checkAccessibility } from './accessibility.ts'
import { collectProblems, type Problems } from './browserProblems.ts'
import { createLearner, type Learner } from './learner.ts'

const DECK = {
  name: 'Browser test',
  cards: [
    { front: '猫', reading: 'ねこ', back: 'cat' },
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

// covers: spec 0004 AC-1 to AC-8, spec 0005 AC-13, AC-15, and spec 0007 AC-9, AC-14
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
    // Two lines, which the browser joins with a space here.
    await showAnswer(page, 'ねこ cat')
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

// covers: spec 0006 AC-10, AC-14, AC-18, AC-19, and spec 0007 AC-6, AC-8, AC-13, AC-14
test('a learner adds, finds and deletes a card, and renames the deck, on a phone', async ({ page, request }) => {
  // No spaces, so a page that can't wrap it would scroll sideways.
  const long = { front: '長'.repeat(500), reading: 'な'.repeat(1000), back: 'W'.repeat(1000) }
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
    for (const [word, reading, meaning] of [
      ['いぬ', '', 'dog'],
      ['猫', 'ねこ', 'cat'],
    ]) {
      await page.keyboard.insertText(word)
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
})

async function expectFitsPhone(page: Page) {
  expect(await page.evaluate(() => document.documentElement.scrollWidth), 'no sideways scrolling').toBe(375)
  for (const control of await page.locator(':is(header :is(a, button), main :is(input, textarea, button))').all()) {
    expect((await control.boundingBox())!.height, 'big enough for a thumb').toBeGreaterThanOrEqual(44)
  }
  for (const input of await page.locator('main :is(input, textarea)').all()) {
    const size = await input.evaluate((element) => parseFloat(getComputedStyle(element).fontSize))
    expect(size, 'iPhones zoom in on smaller text').toBeGreaterThanOrEqual(16)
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
