# 0003. A study session with keys, progress and an honest ending

**Date**: 2026-12-24
**Status**: In Progress

## Summary

The study page becomes a session you can finish with only the keyboard or with one thumb. It shows your progress and ends with a summary. When cards you just answered come back in a few minutes, it says so instead of telling you that you are done. Tora also gets its first visual style, called Paper: warm colours, one red accent and a serif Japanese font. Only the web client changes. The API already returns everything this needs.

This spec covers scope feature 10. On `/study` only, it replaces two rules of [spec 0002](../0002-web-pages-and-data-layer/index.md): AC-4, where every page's header shows the study counts, and AC-10, where a failed refresh replaces the counts with an error. Here the header hides them, and the progress line shows only your answers. Both rules still hold on every other page.

## Requirements

**User stories**:
- As the learner, I want to study with only the keyboard, or with one thumb, so that a daily session is quick.
- As the learner, I want to see my progress and a summary so that I know how the session went.
- As the learner, I want to know when cards come back so that I don't stop too early.
- As the learner, I want cards to look the way I typed them so that readings and examples are easy to read.

**Acceptance criteria**:
- **AC-1**: You can finish a session with only the keyboard. Space shows the answer, 1 to 4 rate Again, Hard, Good and Easy once the answer shows, and focus is already in the right place on each new card. Once the answer shows, Space has no special meaning.
- **AC-2**: The keys work only while focus is inside the card area. Clicking anywhere in that area turns them on again. Elsewhere on the page they do nothing. They ignore a key held down, and any press with Ctrl, Alt or Meta.
- **AC-3**: On a 375px wide screen, Show answer and the four ratings stay at the bottom of the screen, also when a long card scrolls. Each is at least 44px tall, and nothing scrolls sideways.
- **AC-4**: One action never saves two things, and you can't rate a card before its answer shows. Ratings ignore every press for 300 ms after the answer appears, and while an answer is saving.
- **AC-5**: While you study, you see how many answers this session has saved and how many cards are ready now, for example "12 answered, 8 left". If the counts can't be loaded, you see only the answers.
- **AC-6**: Finish appears after the first saved answer. The summary says how many cards are still ready, and offers Keep studying, which continues the same session, and a link to your decks.
- **AC-7**: The summary shows the number of answers and how many were Again, Hard, Good and Easy.
- **AC-8**: The page never says you are done while a card is ready or due back within minutes. If this visit knows when, it says "Next card in about 8 minutes" and keeps that number current. This stays right when the device clock is wrong.
- **AC-9**: When that time comes, a Continue button appears and a screen reader announces it. Nothing else moves. Continue loads the ready cards and keeps the session's numbers. If the card is gone by then, the page doesn't offer it again.
- **AC-10**: After you leave or reload the page, the session's numbers start at zero. If nothing is ready but you have cards in learning, the page says that cards come back in a few minutes.
- **AC-11**: Only answers the server confirmed are counted. A failed save keeps the card, shows the error, and the keys still work. A card that changed or was deleted reloads the queue with a notice, as today, and isn't counted.
- **AC-12**: Line breaks in a card show as you typed them, on the study page and in a deck's card list. A long word wraps instead of widening the page.
- **AC-13**: Every page uses the Paper colours, in light or dark mode as the device asks. The front of a card uses the serif Japanese font in both places, also in production, where the security policy allows only the site's own files. If the font fails to load, the text still shows.
- **AC-14**: Text and controls meet WCAG 2.2 AA in both modes. This includes contrast, visible focus that the pinned buttons don't cover, 200% zoom, and a screen reader hearing each new state.
- **AC-15**: The header's study counts are hidden on the study page and shown on every other page.

**Out of scope**: undo, next review times on the rating buttons, streaks, time spent, accuracy, and restyling the forms and lists of other pages.

## Decision

**Chosen option**: Option 1: improve the study screen in place, with the session kept in the page's memory.

Keep the round based queue of spec 0002. Add a small set of pure functions that track the session, split the screen into three components, and put the Paper style in the shared tokens.

**Implementation skills**: `react-router-data-mode` (`remix-run/agent-skills`, `.claude/skills/react-router-data-mode/`), only for links and `useMatch`. Spec 0002 overrides its advice on loaders and actions.

## Rationale

Reasoning and options: see [rationale.md](rationale.md).

## Feature design

### Files

| File in `apps/web/src` | Owns |
|---|---|
| `screens/StudyScreen.tsx` | The queue, the session, and which view shows |
| `screens/StudyCard.tsx` | One card: reveal, rate, keys and focus |
| `screens/StudySummary.tsx` | The view when you finish or nothing is ready |
| `screens/studySession.ts` | Pure functions for the session. They take `now` as a parameter |
| `api/study.ts` | As today. `answerCard` asks for more fields, and the queue's result becomes `{ cards, sentAt }` |
| `focusIsFree.ts` | The focus check that `DeckScreen` has today, now shared |
| `components/Button.tsx` | The first shared button: `primary` or `plain`, with an optional key hint |
| `components/CardText.tsx` | One side of a card: line breaks, wrapping, and for the front `lang="ja"` and the serif font |
| `styles/tokens.css` | The Paper colours and the font names |

Styles use CSS Modules, one beside each component. The deck list uses `CardText`. Only the study page uses `Button` for now.

### Data model sketch

No database change and no saved data. The session lives in `StudyScreen`'s state and ends when you leave the page:

| Field | Type | Meaning |
|---|---|---|
| `round`, `position` | number | As today: which loaded queue, and which card in it |
| `tally` | a count for each rating | Confirmed answers. The total is their sum |
| `waiting` | map of card ID to `readyAt` | Cards from this visit that come back within minutes. `readyAt` is a time on the device's clock |
| `finished` | boolean | You pressed Finish |
| `roundStartedAt` | time | When this round began, on the device's clock. It tells whether the counts are up to date |
| `hasShown` | boolean | A card or a summary has already shown on this visit. Only the focus rule uses it |

**After a confirmed answer:**
- Add one to the rating in `tally`.
- If the returned `state` is `LEARNING` or `RELEARNING`, set `waiting[cardId]` to the time the reply arrived plus (`due` minus `lastReview`). Both times come from the server, so a wrong device clock doesn't matter. The reply arrives slightly after the server's time, so a card is never offered too early.
- `lastReview` can be null in the schema, though never after an answer. If it is null, use `due` as it is.
- For any other state, remove the card from `waiting`. Those cards come back in a day or more.
- Update with functions of the previous state, because a reply can arrive after other changes.

**On `NOT_FOUND`**, remove the card from `waiting`.

**When a loaded queue is empty**, ignore every waiting card whose `readyAt` is at or before the queue's `sentAt`. It was deleted, or answered in another tab. Without this rule, Continue would appear again at once, forever. The queue's `queryFn` takes `sentAt` from the device's clock just before it sends the request. Work this out while rendering, not in an effect, so Continue never flashes.

### Views

Check these from top to bottom. The first match wins:

| When | View |
|---|---|
| The queue failed to load | The error and "Try again", as today. The session is kept |
| `finished` | Summary, with Keep studying |
| The queue is loading | "Loading cards…" |
| The queue has a card at `position` | The card, with progress and Finish |
| The queue is empty | Summary, by the next table |

What the summary says when the queue is empty. The first match wins:

| When | Message | Action |
|---|---|---|
| A waiting card's `readyAt` has passed | "A card is ready." | **Continue** |
| Up to date counts show ready cards (`dueNow + newLeftToday` above zero) | "Cards are ready." For one, "A card is ready." | **Continue** |
| Cards are waiting | "Next card in about N minutes." With more than one waiting, add "N cards come back soon." | None until then |
| The counts are not up to date yet, or failed to load | "Nothing is ready right now." | Check again |
| The counts show cards in `learning` or `relearning` | "Cards you are learning come back in a few minutes." | Check again |
| None of these | Today's text: "You're done for now. Nothing is due and there are no new cards left for today." | Check again |

- Every summary has a "Your decks" link. The answers and ratings show only when the session has at least one answer.
- **Up to date** means that the counts arrived after this round began (`dataUpdatedAt` is at or after `roundStartedAt`) and didn't fail. Counts from before your last answer could wrongly say that you are done. Don't use `isFetching`: the counts also refresh when you return to the tab, and the text would flicker. Don't compare with the time the queue arrived either: the two requests run together, and if the counts arrive first the page would wait forever.
- **Failed** means `isError`, even when older counts are still in the cache. This holds for the progress line, the Finish text and this table.
- **The heading** (`h2`) is "Session summary" when the session has answers, and "Nothing to study right now" when it has none. With no answers but ready cards, it is "Cards to study", so it doesn't contradict the message.
- After Finish, the summary says "N cards are still ready", or "1 card is still ready". If the counts failed, it says "Cards are still ready". A waiting card whose time has passed counts only as ready. The waiting message covers only cards with a `readyAt` still to come, and leaves out the card you were on. Nothing is announced there when a time passes. Its only button is Keep studying, which returns to the same card with its answer hidden.
- Continue, Check again and "Try again" start a new round and refresh the counts, as today.
- 60 seconds or less reads "Next card in less than a minute." Anything longer is rounded up to whole minutes, so it is always 2 or more. "N cards come back soon" counts every waiting card, including the next one.
- Use the singular for one: "1 answer", not "1 answers".
- Use one timer, set for the next change of text. Work the time out again from the clock when it fires and when the tab becomes visible, because browsers slow timers down in hidden tabs.

### The study page

- **Design source:** direction A, Paper, chosen from three mockups. There is no design file. The tokens and rules here are the source.
- **Order on the page:** the `h1` "Study" (small), a line with the progress and Finish, any notice, the card's state ("New card", "Review"), the front as an `h2`, the answer, then the buttons.
- The "← All decks" link goes away, because the header's Decks link does the same job and the page needs the space.
- **Left** is `dueNow + newLeftToday` from `studyStats`, and never less than the cards still in the loaded queue. It includes the card on screen. It goes up when a card comes back. After an answer, the last number stays until the new one arrives.
- **Counts:** `StudyScreen` calls `useStudyStats` itself, because the header no longer loads the counts on this page.
- **All four ratings look the same.** The red accent is only for Show answer, Continue and Keep studying.
- **Pinned buttons:** a bar with `position: sticky; bottom: 0` and the page colour behind it. Make the card area fill the height that is left with `100dvh` (the visible height on phones), so the bar sits at the bottom for short cards too. Pin it only when the window is at least 30rem high, so it never covers the card at high zoom. Set `scroll-padding-bottom` so that focus is never hidden behind it.
- The answer is in the normal sans serif font, because it often mixes Japanese and English.
- No images and no animation.

### Keys and focus

- Put one `onKeyDown` on the card's `<section>`, with `tabIndex={-1}`, so a click on it takes focus. Don't listen on `document`. This is how WCAG 2.1.4 (shortcuts made of one character) is met without a setting.
- Compare `event.key`, not `event.code`, so other keyboard layouts and the number pad work. Ignore `event.repeat`, Ctrl, Alt and Meta.
- For Space, do nothing when the target is a button: the browser already presses it, and handling both would act twice. Anywhere else in the card, show the answer and stop the page from scrolling. Once the answer shows, leave Space alone. It scrolls, as usual, or presses a button that has focus.
- As today, a new card puts focus on Show answer, and showing the answer puts focus on the answer.
- **The guard:** store when the answer appeared, and have the one function that rates ignore calls before the answer shows and for 300 ms after. Clicks and keys both go through it. Don't disable the buttons for it.
- **While saving:** use `aria-disabled` and ignore presses, for the ratings and for Finish. A button with `disabled` can lose focus or swallow keys, so the keys would stop working after a failed save. The saving state must live in `StudyScreen`, because Finish needs it.
- When the summary replaces a card or a button you pressed, move focus to its `h2`. "Loading cards…" often shows in between, so don't look at the previous view: use `hasShown`. Move focus only if it is true and focus is free, which `focusIsFree` checks. So nothing moves if the summary is the first thing the page shows, or if you have moved focus elsewhere.
- **Announcements:** `StudyScreen` keeps one visually hidden `role="status"` element on the page from the start, outside the part that switches views. When the queue is empty, put the summary's message there once it is settled: the counts are up to date or failed, or a waiting card already decides the message. For waiting cards, say "The next card comes back soon." with no minutes, so it doesn't speak again each minute. When the time comes it changes to "A card is ready." Leave it empty in every other view. The visible minutes and progress are not live regions.
- Buttons carry `aria-keyshortcuts`. The visible hint is `aria-hidden`, so the button's name stays "Good". Show hints only under `@media (hover: hover) and (pointer: fine)`.

### Tokens

Light values go in `:root`, and dark ones in `@media (prefers-color-scheme: dark)`. Contrast is measured against the page colour:

| Token | Light | Dark | Contrast, light and dark |
|---|---|---|---|
| `--color-page` | `#faf6ee` | `#1d1916` | |
| `--color-text` | `#2b2622` | `#f1eadf` | 13.9, 14.6 |
| `--color-muted` | `#6b6055` | `#b8ab9a` | 5.7, 7.8 |
| `--color-border` (decoration only) | `#d9cfbd` | `#453d35` | Not needed |
| `--color-control` (button borders) | `#857866` | `#8f8273` | 4.0, 4.7. At least 3 is needed |
| `--color-accent` (links and main buttons) | `#a0351a` | `#f08a68` | 6.4, 7.1 |
| `--color-on-accent` (text on the accent) | `#ffffff` | `#1d1916` | 7.0, 7.1 against the accent |
| `--color-focus` | same as text | same as text | |

- `--font-japanese`: `'Noto Serif JP', 'Hiragino Mincho ProN', 'Yu Mincho', serif`.
- Apply the page, text and link colours in `index.css`, so every page changes. Keep `color-scheme: light dark`, so native inputs and buttons follow.
- An error is never shown by colour alone, because the accent is already red. Keep the words and `role="alert"`.

### Font

- Add `@fontsource/noto-serif-jp` (5.3.2 when checked on 2026-12-24, OFL 1.1 licence). Use weight 400 only, also in the `h2`. The browser downloads only the pieces your characters need, about 17 KB each.
- Load `@fontsource/noto-serif-jp/400.css` with a dynamic `import()` after the signed in part first shows. Its list of pieces is 110 KB before compression, so it must not hold up the first page. Ignore a failed import, because the fallback fonts cover it.
- In `vite.config.ts`, set `build.assetsInlineLimit` so that `.woff` and `.woff2` files are never embedded in the CSS. Vite embeds small files as `data:` addresses, which `default-src 'self'` blocks. No WOFF2 piece is that small today, but an update could change that.
- Don't change the Content Security Policy.

### API surface

No GraphQL change. One query in the client asks for more fields, so run `pnpm codegen`:

| Operation | Key inputs | Key outputs | Auth | Codes the page acts on |
|---|---|---|---|---|
| `answerCard` | `cardId`, `rating` | `cardId`, and now `state`, `due`, `lastReview` | bearer | `CONFLICT`, `NOT_FOUND`: reload the queue |
| `dueCards`, `newCards` | `first` | Unchanged | bearer | none |
| `studyStats` | none | Unchanged | bearer | none |

### Value sourcing

| Action | Value produced or displayed | Source |
|---|---|---|
| Study | Number answered, and by rating | `tally`, from confirmed replies |
| Study | Number left | `studyStats`: `dueNow + newLeftToday`, at least the cards left in the queue. Not shown if `isError` |
| Finish | Cards still ready | The same number |
| Answer | Whether the card returns within minutes | `state` in the reply |
| Answer | When it returns | Reply time on the device, plus `due` minus `lastReview` |
| Summary | "About N minutes" | The earliest `readyAt` still to come, minus the device's time now |
| Summary | Whether the counts are up to date | `dataUpdatedAt` from TanStack Query, against `roundStartedAt` |
| Summary, empty queue | Whether a waiting card is gone | Its `readyAt`, against the queue's `sentAt` |
| Summary | Whether cards became ready since the queue loaded | Up to date `studyStats`: `dueNow + newLeftToday` |
| Summary, after a reload | Whether cards return soon | `studyStats.cardsByState`: `learning + relearning` |
| Continue | The cards to show | A new round of the queue. Never cards kept from before |
| Rate | Whether 300 ms have passed | When the answer appeared, kept in `StudyCard` |
| Header | Whether to show the counts | The path, with `useMatch('/study')` |

### Key invariants

- The page says "done" only when the queue is empty, no card is waiting, and up to date counts show nothing ready and nothing in learning.
- One press saves at most one answer. The app never repeats a save by itself.
- The session never offers a card by itself. Cards always come from the API's queue, so FSRS sees real gaps.
- Session data stays in memory. Nothing is written to browser storage.

### Security model

- Nothing changes on the server. Ownership checks and sign in stay as they are.
- Card text is shown as text, never as HTML. Line breaks come from CSS (`white-space: pre-wrap`). Add `overflow-wrap: anywhere`, not `break-word`, because only `anywhere` lets a table column shrink below its longest word.
- The font comes from the site itself, so no other company sees your visits.
- No new personal data and no compliance scope.

### Critical test scenarios

- Study two cards with only Space and number keys, and reach the summary, verifies **AC-1**, **AC-7**
- Press 3 with focus on a header link: nothing is sent. Click the card and press 3: one answer is sent, verifies **AC-2**
- Hold 3 down, or press Ctrl and 3: nothing is sent, verifies **AC-2**
- Press Space on Show answer: the answer shows, and nothing is rated, verifies **AC-1**, **AC-4**
- Press 3 before the answer shows: nothing is sent, verifies **AC-4**
- Rate within 300 ms of the answer appearing, by click and by key: nothing is sent. After that, one answer is sent, verifies **AC-4**
- In a real browser at 375 by 667, with a card longer than the screen, verifies **AC-3**, **AC-14**
- Counts fail to load: only the number answered shows, verifies **AC-5**
- Finish isn't there before the first saved answer, verifies **AC-6**
- Finish while one card waits and another's time has passed: only the first gives minutes, verifies **AC-6**, **AC-8**
- Finish, then Keep studying: same card, answer hidden, numbers kept. Finish does nothing while an answer saves, verifies **AC-6**
- Rate the only card Again, with the device clock an hour wrong: "in less than a minute", then Continue. Rate a new card Good: "in about 10 minutes", verifies **AC-8**, **AC-9**
- Rate a review card Good, with nothing else left: the page says you are done, verifies **AC-8**
- Continue finds an empty queue: the page doesn't offer Continue again, verifies **AC-9**
- Open the page with nothing ready and two cards in learning, verifies **AC-10**
- Old counts say zero in learning while new ones load: the page doesn't say you are done, verifies **AC-8**, **AC-10**
- The queue is empty but the counts show a ready card: Continue shows, and the page doesn't say you are done, verifies **AC-8**
- The counts arrive before the empty queue: the message still settles, verifies **AC-8**
- A refresh of the counts fails with older counts in the cache: the page uses neither the old number nor "done", verifies **AC-5**, **AC-8**
- Answer the last card: focus moves to the summary's heading after the loading step. Move focus to a header link first, and it stays there, verifies **AC-14**
- The settled message is announced once, and passing minutes announce nothing, verifies **AC-9**, **AC-14**
- A save fails, then pressing 3 works. The answer counts once, verifies **AC-11**
- A front and back with line breaks, on both pages, and a very long word at 375px in the deck list, verifies **AC-12**
- Build the app and find no `data:font` in it. Open it with production's security headers and see the serif font, verifies **AC-13**
- The font import fails: the card still shows, verifies **AC-13**
- The counts are missing from the header on `/study` and present on `/decks`, verifies **AC-15**

Existing tests rate a card right after showing its answer, so they will meet the 300 ms guard. Let the test's time pass. Don't add a switch that turns the guard off.

## Build plan

The order follows Tracer Bullet: one honest session first, through every part, then the comfort and the style.

**Slice 1: an honest session**
1. [x] Ask for `state`, `due` and `lastReview` in `answerCard`, run `pnpm codegen`, and return `sentAt` with the queue, satisfies **AC-8**
2. [x] Write `studySession.ts` with its unit tests: tally, waiting cards, dropping stale ones, and minutes, satisfies **AC-7**, **AC-8**, **AC-9**, **AC-11**
3. [x] Split the screen, add the summary and its messages, Continue, and its focus and announcement, satisfies **AC-7**, **AC-8**, **AC-9**, **AC-10**, **AC-14**
4. [x] Add the progress line, Finish and Keep studying. Hide the header counts on `/study`, satisfies **AC-5**, **AC-6**, **AC-15**

**Slice 2: keys and safe presses**

5. [x] Add the keys, the 300 ms guard and `aria-disabled` while saving, satisfies **AC-1**, **AC-2**, **AC-4**, **AC-11**

**Slice 3: the Paper style**

6. [x] Add the tokens and apply them on every page, satisfies **AC-13**, **AC-14**
7. [x] Add `CardText`, and use it on the study page and in the deck list, satisfies **AC-12**
8. [x] Add `Button` with key hints, and the pinned layout, satisfies **AC-1**, **AC-3**, **AC-14**
9. [x] Add the font, its delayed loading and the Vite setting, satisfies **AC-13**
10. [x] Check it in a real browser: 375px wide, both modes, 200% zoom, only the keyboard, and the built app with production's headers, satisfies **AC-3**, **AC-13**, **AC-14**

## Consequences

**Positive**:
- The end of a session tells the truth, which is the point of learning steps that last minutes.
- Features 12 to 14 get tokens, a button and a card text component to build on.
- No API, database or infrastructure change.

**Negative / tradeoffs**:
- Leaving the page loses the session's numbers.
- After a reload, the page can't give an exact time, because no query returns it.
- A card that comes back during a round waits until the loaded cards are finished, up to 20 cards, as today.
- The build gains about 250 font files, which each deploy uploads. The first visit downloads several pieces, and the text can change shape when they arrive.
- Until features 13 and 14, other pages have the new colours but plain controls.
- The waiting messages assume that learning steps last minutes. If the API's steps grow to hours, the texts must change.
- Most study tests need changes.

**Neutral**:
- If a save's reply is lost and you rate again, the server can hold two reviews while the session counts one. That is today's behaviour.
- The style changes on every page, so expect small visual changes outside Study.

## Follow-up

- [ ] After the build, `apps/web/AGENTS.md` needs updates: the plain look is no longer "on purpose", and it should name the tokens, the shared components, the key rules and the 300 ms guard. The root `AGENTS.md` also calls the web client "unstyled on purpose". `/sync` owns this
- [ ] Record Agent Skills and MCP servers for the font package as declined, so they aren't offered again. `/sync` owns this
- [ ] Feature 11 can check AC-13 and AC-14 automatically, because it uses a real browser and production's headers
- [ ] An exact return time after a reload needs a new API field, such as the next due time in `studyStats`. Feature 12 could use it too
