# 0006. Add, find and fix cards quickly

**Date**: 2026-12-26
**Status**: Accepted

## Summary

The deck page gets a form at the top, a search under it, and a list with the newest card first. You add cards in a row with Ctrl+Enter, and find one by typing kana, romaji (Japanese in Latin letters, such as "neko"), kanji or its meaning. The list shows 50 cards at a time, so a deck with 1,000 cards stays quick. The API gains one optional value on `createCard`, so sending the same card twice after a lost connection never creates two.

This spec covers scope feature 14. It changes these earlier rules:

| Earlier rule | What changes |
|---|---|
| Scope, slice 4: renaming a deck is the only API change in the milestone | `createCard` also changes, with one new column (AC-6) |
| Scope, feature 4: deleting asks with the browser's own question | A dialog on the page asks (AC-14, AC-15) |
| After a delete, focus goes to the page title | Focus goes to the next card (AC-16) |
| The deck page lists the oldest card first, with the form at the end | Newest first, with the form at the top (AC-1) |
| [Spec 0004](../0004-browser-test/index.md): what the browser test covers | It also adds, finds and deletes a card on a phone width (AC-19) |

## Requirements

**User stories**:
- As the learner, I want to add 30 words without touching the mouse, so that I spend my time on the words.
- As the learner, I want to find a card without thinking about how I typed it, so that I can fix it at once.
- As the learner, I want to know that a change worked, so that I don't check or repeat it.

**Acceptance criteria**:

Page and adding
- **AC-1**: The deck page shows, in this order: the new card form, the search, the number of cards, and the cards with the newest first. A deck without cards shows no search, and says that it has no cards yet.
- **AC-2**: Ctrl+Enter or Cmd+Enter in either field sends the form. Enter alone adds a new line. The keys do nothing extra while they are held down, or while a Japanese keyboard is still composing text.
- **AC-3**: While a card is being added, its fields can't be changed and a second press sends nothing. After it is added, both fields are empty and focus is in Front, unless you moved focus out of the form.
- **AC-4**: You can add several cards in a row with only the keyboard.
- **AC-5**: If adding fails, your text stays and the reason shows next to the form. If no reply came within 30 seconds, or the connection failed, the message also says that adding the same card again won't create a second one.
- **AC-6**: Sending the same new card again after a lost reply leaves one card in the deck, also when both requests arrive at the same time. If you change the text first, it counts as a new card.

Search
- **AC-7**: Search ignores the difference between hiragana and katakana, full and half width, upper and lower case, and letters with and without accents. `が` and `か` stay different. Romaji finds kana: "neko" finds `ねこ` and `ネコ`. A word that is also English finds both, so "take" finds "take" and `たけ`.
- **AC-8**: A card matches when every word you typed is somewhere on its front or its back, in any order. Search covers all cards of the deck, not only those shown.
- **AC-9**: The page says how many cards match, and a screen reader hears it once you stop typing. With no match, it says so. While there is a search, **Clear search** removes it and puts focus in the search field.
- **AC-10**: The search is in the address as `?q=`. It survives a reload, returning with the Back button, and signing in again. The last 300 ms of typing may be missing. Typing never adds a step to the Back button, and never moves the scroll position or focus.
- **AC-11**: If a card you add or save doesn't match the search, the search stays, the card isn't shown, and the success message says why. The same goes for a saved card that is below the cards shown. A card whose edit form is open stays on the page, whatever you search for.

Long decks
- **AC-12**: The page shows at most 50 matching cards, plus any with an open form, and a button that shows up to 50 more. That button moves focus into the first card it added. A new search starts at 50 again.
- **AC-13**: With 1,000 cards, the page responds within 200 ms to each key in the form and the search, on a computer slowed down 4 times.

Deleting and messages
- **AC-14**: Delete opens a dialog that shows the card, and says that its review history goes too and that this can't be undone. It opens with focus on Cancel. Focus never reaches the page behind it, Escape closes it, and closing it returns focus to the Delete button.
- **AC-15**: While the card is being deleted, the dialog can't be closed and a second press sends nothing. If it fails, or no reply comes within 30 seconds, the dialog stays open and shows the reason.
- **AC-16**: After a delete, focus goes to the Delete button of the next card shown, else the previous one, else the page title.
- **AC-17**: Adding, saving and deleting each show a success message that names the card. It stays visible while you scroll, a screen reader reads it, and it stays until your next action. It never disappears by itself.

Style
- **AC-18**: The deck page and the Decks page use the Paper style. Both work on a 375px wide screen without sideways scrolling, with controls at least 44px high and text fields at 16px or more, and meet WCAG 2.2 AA in light and dark.
- **AC-19**: The browser test adds two cards with the keyboard, finds one by typing romaji, reloads, and deletes it through the dialog, at 375px wide. It checks accessibility on the page, during a search and with the dialog open.

**Out of scope**: import, bulk edit, tags, other sort orders, pages from the API, highlighting the matching text, finding a kanji by its reading ("neko" for a card that only says `猫`), which needs a reading on each card and is its own feature, search across decks, warnings about a front you already have, undoing a delete, and keeping unsent text after a reload. The Decks page changes only in style.

## Decision

**Chosen option**: Option 1: rebuild the deck page in the web client, searching and limiting the list in the browser, with one optional request ID on `createCard`.

**Implementation skills**: `react-router-data-mode` (`remix-run/agent-skills`, `.claude/skills/react-router-data-mode/`), only for the value in the address. `playwright-best-practices` (`currents-dev/playwright-best-practices-skill`, `.claude/skills/playwright-best-practices/`), only for the browser test. The conventions in `apps/web/AGENTS.md` override parts of both.

## Rationale

Reasoning and options: see [rationale.md](rationale.md).

## Feature design

### Files

| File | Change |
|---|---|
| `apps/api/migrations/000009_add_request_id_to_cards.{up,down}.sql` | New: the column and its unique index |
| `apps/api/sql/queries/cards.sql` | `CreateCard` returns the existing card on a repeat |
| `apps/api/internal/card/application/` | `CreateCardCommand.RequestID`, and `CardRepository.Create` returns the stored card |
| `apps/api/internal/interfaces/graphql/schema/card.graphqls` and its resolver | `requestId` on `CreateCardInput` |
| `apps/web/src/screens/DeckScreen.tsx` | Keeps the page, the load errors and the success message. The rest moves out |
| `apps/web/src/screens/CardForm.tsx`, `CardList.tsx`, `CardRow.tsx`, `DeleteCardDialog.tsx` | The parts, each with the styles it needs in a CSS Module |
| `apps/web/src/screens/cardSearch.ts` | New: pure functions for matching |
| `apps/web/package.json` | New dependency: `wanakana` 5.3.1 (MIT, no dependencies of its own) |
| `apps/web/src/screens/useSearchText.ts` | New: the search text and its copy in the address |
| `apps/web/src/components/Field.module.css` | New: labels, inputs, text areas and the error line, moved from `AuthScreen.module.css`. Used by sign in, the deck page and the Decks page |
| `apps/web/src/components/Button.tsx` | An optional visible text for `keyHint`, because "Control+Enter" is the name for assistive tools, not for people |
| `apps/web/src/api/cards.ts` | `useCreateCard` sends `requestId`. Adding, saving and deleting give up after 30 seconds |
| `apps/web/src/screens/DecksScreen.tsx` | Paper controls. Keep the words, which the browser test reads |
| `apps/web/src/test/setup.ts` | A small stand in for `showModal` and `close`, which jsdom 31 doesn't have |

### Data model sketch

One new column. Nothing else changes, and a deck still has many cards.

| `cards` column | Type | Rules |
|---|---|---|
| `id` | `UUID` | Primary key |
| `deck_id` | `UUID` | Required, foreign key to `decks` |
| `front`, `back` | `TEXT` | Required |
| `created_at` | `TIMESTAMPTZ` | Required |
| `request_id` | `UUID` | **New**, optional. The ID the client sent with the request that created the card |

- Add a unique index on `(deck_id, request_id)`. Postgres never treats two empty values as equal, so cards without a request ID don't clash.
- The ID is unique inside a deck, not across the table. A client can then never learn that another user's ID exists.
- The value goes away with its card, so nothing needs cleaning up.
- `request_id` is not part of `domain.Card`. It describes the request, not the card.

### API surface

| Operation | Key inputs | Key outputs | Auth | Key errors |
|---|---|---|---|---|
| `createCard` | `deckId`, `front`, `back`, and new: `requestId: ID`, optional | The card, as today | bearer, and you must own the deck | `UNAUTHENTICATED`, `NOT_FOUND` (deck), `BAD_USER_INPUT` (text, or an ID that isn't a UUID) |
| `cards`, `updateCard`, `deleteCard` | Unchanged | Unchanged | Unchanged | Unchanged |

- A repeat returns the card that the first request created, **as it is now**, and ignores the text it carries. Say this in the schema's description.
- Without `requestId`, every call creates a card, as today. Tabs with the older web app keep working.
- Text rules and ownership are checked on every call, before the repeat is looked up.
- If the first card was deleted in the meantime, the repeat creates it again.

**One statement, not a check and then an insert.** Two requests at the same moment would both find nothing and both insert. Use:

```sql
INSERT INTO cards (id, deck_id, front, back, created_at, request_id)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (deck_id, request_id) DO UPDATE SET request_id = EXCLUDED.request_id
RETURNING *;
```

The update changes nothing. It is there because `DO NOTHING` returns no row. The second request waits for the first, then gets its card.

`CardRepository.Create` takes the optional ID and returns the stored card. The service must return **that** card, not the one it built, or a repeat would answer with an ID that doesn't exist.

### Adding a card

- One form component serves New card and Edit card, as today. Both get the keys.
- Handle the keys on the text areas. Act on `Enter` with Ctrl or Cmd and without Alt. Call `preventDefault()`, then stop if the key is repeating, or if the keyboard is composing (`isComposing`, or `keyCode` 229, which Safari sends). Otherwise call the form's `requestSubmit()`, so the browser's own check for empty fields still runs.
- Show the hint "Ctrl+Enter" on the button, or "⌘ Enter" on Apple devices. Both keys work everywhere.
- While saving, use `readOnly` on the fields and `aria-disabled` on the buttons, never `disabled`, which can lose focus. Ignore presses in code.
- After success, clear the fields and focus Front, if `focusIsFree(form)`.
- **The request ID**: the form remembers the text and the ID of **every** failed attempt, not only the last. If the text to send is exactly the same as one of them, send its ID. Otherwise make a new one with `newId()`, which also works without HTTPS. After success, forget only the attempt that worked. They live in memory, and go when you leave the page.
- On `NETWORK_ERROR`, show the usual message and add: "If this card was already saved, pressing Add card again now won't make a second one."
- **Give up after 30 seconds**: pass `AbortSignal.timeout(30_000)` to `graphql()` for adding, saving and deleting. It already reports an aborted request as `NETWORK_ERROR`. On a weak phone connection a request can hang for minutes, and would keep the form or the dialog locked. A second delete is safe, because `NOT_FOUND` counts as success.
- The app never sends a card again by itself. Only your press does.

### Search

`cardSearch.ts` turns text into a search key, in this order:

1. `normalize('NFKC')`, which joins full and half width forms (`ﾈｺ` becomes `ネコ`, `ＣＡＴ` becomes `CAT`)
2. `toLowerCase()`
3. `normalize('NFD')`, remove only `U+0300` to `U+036F`, then `normalize('NFC')`. This removes accents. The marks that turn `か` into `が` are outside that range, so they stay
4. Move katakana `U+30A1` to `U+30F6`, `U+30FD` and `U+30FE` down by `0x60`, which gives hiragana

**Romaji**, only for the words you typed, never for the cards:
- After the steps above, take each word made only of `a` to `z`, `'` and `-`, with at least one letter, and turn it into hiragana with `toHiragana` from `wanakana`.
- Use the result only if no Latin letter is left in it. "neko" gives `ねこ`. "cat" can't be converted completely, so it stays only English.
- A word matches a side that contains it as typed **or** as kana. With several words, each one may match either way.
- Halfway through a word, such as "nek", nothing may match for a moment. Don't guess the missing letter: "dog" would then find every card with `ど`.
- Type long vowels as on a Japanese keyboard: "toukyou" for `とうきょう`, and "ko-hi-" for `コーヒー`. "tokyo" finds neither.
- Let the matching function take a list of texts for each card, today front and back. A reading can then join later without a change to the rules.

**For both**:
- Use the same four steps for the cards and for what you typed. Split what you typed on spaces, after step 1, which also turns the wide Japanese space into a normal one.
- Compute the keys of a deck once for each new list of cards (`useMemo`).
- The long vowel mark stays as it is: `こーひー` finds `コーヒー`, and `こうひい` doesn't.
- Filter on every change, also while a Japanese keyboard is composing. Android keyboards compose plain words too, so waiting would leave search dead there.

**When there is a search**: when at least one word is left after splitting. The "12 of 1,000" count, **Clear search** and `?q=` all follow this, so spaces alone do nothing. The limit goes back to 50 only when the list of words changes.

**The address** (`useSearchText`):
- The field has its own state, and reads `?q=` once, when the page opens.
- Write it 300 ms after the last change and when the field loses focus, with `replace: true` and `preventScrollReset: true`. Without the second, `ScrollRestoration` jumps to the top. Safari also refuses too many address changes in a short time, which the wait avoids.
- Without a search, remove `q`. When the deck has no rows left, clear the field too, or a hidden search would filter your next card. Cancel a waiting write when the page goes away, or it would land on the next page's address.
- Limit the field, and what is read from the address, to 200 characters. A Japanese character takes 9 in an address, and CloudFront refuses very long ones.

### The list

Work in this order, on the whole deck:

1. Reverse the API's list, so the newest is first. Memoize it, because `openEdits` compares lists by identity
2. Add the open edits that the API no longer returns (`withOpenEdits`, unchanged)
3. Keep the rows that match the search **or have an open form**
4. Keep the first 50 **matching** rows, or as many as you asked for, **and every row with an open form**. An open row that doesn't match is extra, and never uses one of the 50 places

- The count is "1,000 cards" or "12 of 1,000 cards". Rows kept only by an open form don't count as matches. Format numbers in the device's language.
- When more match than are shown, say "Showing 50 of 120" and show **Show 50 more**, or the smaller number that is left.
- "Showing" and the number on the button count only matching rows. The limit isn't in the address.
- **Show more** moves focus to the Edit button of the first new row, or to Front if that row's form is open.
- `CardList` stays on the page also when the deck is empty, and so does its dialog. Hide only the search and its counts, and only when there are no rows at all. A card deleted elsewhere whose form is open is still a row.
- Use a list (`<ul role="list">`, because Safari drops the role of an unstyled list), not a table. Front and back sit side by side, and one above the other on a narrow screen, with the buttons below.

### Delete dialog

- Use the browser's `<dialog>` with `showModal()`. It keeps focus inside, makes the page behind it inert and handles Escape.
- Render one dialog in `CardList`, not one in each row, so it survives a refresh that removes the row. It keeps its own copy of the card.
- Title "Delete this card?", both sides of the card (each cut after 3 lines by CSS), "This also deletes its review history and can't be undone.", then **Cancel** and **Delete**. Cancel comes first in the page, so the browser focuses it. Name the dialog with the title and describe it with the warning.
- Close with `close()` before removing the element, or the browser doesn't return focus. If the button is gone, focus the page title.
- While deleting, set `closedby="none"` and also prevent the `cancel` event, for browsers without `closedby`.
- Ignore a repeating Enter (`preventDefault()`), or holding the key opens and closes the dialog again and again.
- `NOT_FOUND` still counts as success: the card is gone, which is what you asked for.
- Work out which card gets focus next **before** deleting, among the shown rows without an open form.

### Messages and focus

- One message line, on the page from the start, after the link to all decks. Screen readers don't get this line but a visually hidden `role="status"` copy, filled 500 ms later. Edge doesn't report a change made while the dialog closes, and Narrator skipped one that came with a move of focus. The visible line has `position: sticky` at the top, and the page's background when it has text. Keep its line height free when it is empty, so a short message doesn't move the page.
- Add `scroll-padding-top` while it has text, so a focused element is never under it. Don't make it sticky in a window lower than `30rem`, as in `StudyCard.module.css`.
- The texts are "Added 猫.", "Saved 猫." and "Deleted 猫.", with the front cut to 30 characters and marked `lang="ja"`. For AC-11, add "It isn't shown, because it doesn't match your search.", or for a saved card past the limit, "It is further down the list." Decide this when the reply arrives, with the search as it is then, not as it was when you pressed.
- Clear it when you send another change, open an edit form or the dialog, or change the search. Typing in a form doesn't clear it. Clearing first also makes a screen reader read the same words twice when you add the same card twice.
- Errors stay next to what failed, with `role="alert"`.
- A second, visually hidden `role="status"` reads the number of matches, 700 ms after the last change to the search. Empty it on each change, or the same number twice in a row isn't read. Only a change of the search fills it: not the first load, and not adding, saving or deleting.
- After Save or Cancel, focus returns to Edit. If closing the form made the row leave, because of the search or the limit, use the Edit button of the next row, else the previous, else the page title. `CardList` must do this, because the row's own code is gone by then. Never move focus if you are already elsewhere.

### The page

- **Design source**: the existing Paper style (`tokens.css`, Today, Study and sign in). There is no design file.
- **Main action**: only **Add card** is `primary` on the page. In the dialog, **Delete** is.
- **Components**: `Page`, `Button` and `CardText` exist. The form, the list, the row and the dialog belong to this page. Only the field styles are shared.
- **Headings**: `h1` with the deck's name, `h2` "New card", `h2` "Cards", and `h3` "Edit card". No images or icons.
- **Search field**: `type="search"`, labelled "Search cards", with `lang="ja"` so kanji use Japanese shapes. Turn off spelling, automatic capitals and suggestions.

```text
Kana
← All decks
[ Added 猫.                          ]  sticks to the top

New card
Front  [                             ]
Back   [                             ]
( Add card  Ctrl+Enter )

Cards
Search cards [                       ]
12 of 1,000 cards        (Clear search)

猫              cat
(Edit) (Delete)
--------------------------------------
Showing 50 of 120
( Show 50 more )
```

### State of the page

| State | What shows |
|---|---|
| Loading | "Loading cards…", as today |
| Failed, nothing cached | The reason and **Try again**. No form |
| Failed, cards cached | The same above the cards, which stay |
| Unknown deck | "Page not found", as today |
| No cards | The form, and "This deck has no cards yet." |
| Cards | The form, the search and the list |
| No match | The form, the search, "No cards match your search." and any open edit form |

### Value sourcing

| Action | Value produced or displayed | Source |
|---|---|---|
| Add a card | `requestId` | `newId()`, or the ID of a failed attempt with the same text |
| `createCard` | The returned card | The row from `RETURNING`: the new one, or the one with that `request_id` |
| `createCard` | Who owns the deck | The user ID from the token, through `DeckAccess` |
| List | Order, newest first | The API's order (`created_at`, then `id`), reversed |
| List | Total | The length of the API's list |
| List | Matches | `cardSearch.ts`, on `front` and `back` |
| Search | The kana of a romaji word | `toHiragana` from `wanakana` |
| List | How many to show | Page state: starts at 50, grows by 50 |
| Search | The text | The field. At the start, `?q=` |
| Messages | The card's front | Added and saved: the card in the API's reply. Deleted: the dialog's copy |
| Messages | Whether the card is hidden | The card in the reply, checked against the search and the limit when the reply arrives |
| Add, save, delete | When to give up | 30 seconds, a constant in `api/cards.ts` |
| Form | "Ctrl+Enter" or "⌘ Enter" | The device's platform, from `navigator` |
| Dialog | Both sides of the card | A copy taken when the dialog opens |
| Page | The deck's name | The `decks` list, as today |

### Key invariants

- One request ID creates at most one card in a deck. The database enforces it.
- Text in an open form is never lost to a search, a limit or a refresh.
- Search and the count always cover the whole deck, never only the rows shown.
- No delete is sent without a press on Delete inside the dialog.
- Every change ends in a success message or a visible error.

### Security model

- Nothing changes in who can do what. `createCard` still checks that you own the deck, before the repeat is looked up.
- `requestId` comes from the client, so never use it to find a card outside the deck that was just checked.
- Card text and the search are always shown as text, never as HTML.
- The search is in the address, so it is in the browser's history, and reaches CloudFront on a reload. CloudFront keeps no access logs today. No regulated data is involved.

### Release

One deploy, in the order `deploy.yml` already has: the migration, the API, then the web app. The column is optional, so the previous API version works with it. Going back to an older API by hand while this web app is live breaks **adding cards**, because that API doesn't know `requestId`. Undo the web app too.

### Critical test scenarios

API:
- The same `requestId` twice in one deck: one row, and both replies have the same card ID, verifies **AC-6**
- Two at the same time, against a real Postgres: one row, verifies **AC-6**
- The same `requestId` in two decks, and two cards without one: separate cards, verifies **AC-6**
- A repeat after the card was edited returns the edited text, and after it was deleted creates it again, verifies **AC-6**
- A `requestId` that isn't a UUID is `BAD_USER_INPUT`. Another user's deck is `NOT_FOUND`, also with an ID that was used there, verifies **AC-6**

Web, without a page:
- `ネコ`, `ねこ` and `ﾈｺ` find each other. So do `ﾊﾞﾅﾅ` and `ばなな`, `ＣＡＴ` and `cat`, `cancion` and `canción`. `か` doesn't find `が`, verifies **AC-7**
- "neko", "NEKO" and "ｎｅｋｏ" find `ねこ` and `ネコ`. So do "kyou" and `きょう`, "gakkou" and `がっこう`, "hon" and `ほん`, "ko-hi-" and `コーヒー`, verifies **AC-7**
- "take" finds both "take" and `たけ`. "cat" and "dog" find no kana. "neko cat" finds `ねこ` with "cat" on the back, verifies **AC-7**, **AC-8**
- "neko" doesn't find a card with only `猫` and "cat", and does once its back is "ねこ, cat", verifies **AC-7**
- Two words on different sides, in both orders, split by a wide space. One word that is missing, verifies **AC-8**

Web, on the page:
- Ctrl+Enter and Cmd+Enter send. Enter, a repeating key and a composing key don't, verifies **AC-2**
- Two quick presses send one request, and the fields can't change meanwhile, verifies **AC-3**
- Add two cards with the keyboard: focus is in Front after each. With focus moved to the search meanwhile, it stays there, verifies **AC-3**, **AC-4**
- The network fails, then the same text sends the same ID. Changed text sends a new one, and going back to the first text sends the first ID, verifies **AC-5**, **AC-6**
- No reply for 30 seconds: the form and the dialog unlock and show the reason, verifies **AC-5**, **AC-15**
- Save or Cancel makes a row leave, because of the search and because of the limit: focus goes to the next Edit button, verifies **AC-11**, **AC-12**
- Change the search while a card is being saved: the message fits the new search, verifies **AC-11**
- Delete the last card during a search, then add one: it shows, and the address has no `q`, verifies **AC-1**, **AC-10**
- Only spaces in the search: the normal count, no Clear search, no `q`, verifies **AC-9**, **AC-10**
- An open form that doesn't match, with 120 matches: 50 matches show besides it, verifies **AC-12**
- Open `/decks/1?q=ねこ`: the field and the list follow it. Type, wait, and the address changes without a new history entry, verifies **AC-10**
- Type, then leave at once: the next page's address has no `q`, verifies **AC-10**
- The session expires during a search, and signing in again shows the same search, verifies **AC-10**
- Add and save cards that don't match: they aren't shown, the message says why, and focus follows the rules, verifies **AC-11**
- Type in an edit form, search for something else, then show more: the text is still there, verifies **AC-11**, **AC-12**
- 1,000 cards: 50 rows, then 100 with focus on the 51st card's Edit button. A search finds the oldest card, and a new search shows 50 again, verifies **AC-8**, **AC-12**
- The dialog opens on Cancel, and Cancel sends nothing. Two quick presses on Delete send one request, verifies **AC-14**, **AC-15**
- Delete fails: the dialog stays with the reason, and Delete works on the second try, verifies **AC-15**
- Delete the first, the last and the only card, and one next to an open form: focus goes where AC-16 says, verifies **AC-16**
- Each message appears, stays, and clears on the next action. Adding the same card twice is announced twice, verifies **AC-17**
- The existing tests about refreshes, open edits and unknown decks still pass, verifies **AC-1**, **AC-11**

Browser test, because jsdom can't check them: focus never reaches the page behind the dialog, Escape closes it, the layout at 375px, and accessibility, verifies **AC-14**, **AC-18**, **AC-19**.

## Build plan

The order follows Tracer Bullet: one safe add through every layer first, then finding, then deleting, then the rest of the style.

**Slice 1: add a card, from the keyboard to the database**
1. [x] Add migration `000009` and change `CreateCard`, then run `sqlc generate`. Return the stored card from the repository and the service, with the integration tests, satisfies **AC-6**
2. [x] Add `requestId` to the schema and the resolver, run `go tool gqlgen generate` and `pnpm codegen`, with the resolver tests, satisfies **AC-6**
3. [x] Split `DeckScreen.tsx` into its parts without changing what it does. The existing tests must pass unchanged, satisfies **AC-1**
4. [x] Put the form at the top and the newest card first. Add the keys, the locked fields, focus, the request ID, the 30 second limit and the message for a lost reply, satisfies **AC-1** to **AC-6**
5. [x] Add the success line, used by adding and saving, satisfies **AC-17**

**Slice 2: find a card in a long deck**

6. [x] Add `wanakana`, and write `cardSearch.ts` with its tests, satisfies **AC-7**, **AC-8**
7. [x] Add the search field, the counts and `useSearchText`, satisfies **AC-8**, **AC-9**, **AC-10**
8. [x] Limit the rows, keep open forms, and add Show more and the rules for hidden cards, satisfies **AC-11**, **AC-12**

**Slice 3: delete with a dialog**

9. [x] Add the stand in to `test/setup.ts`, then `DeleteCardDialog` with its focus rules and message, satisfies **AC-14** to **AC-17**

**Slice 4: Paper, and proof in a browser**

10. [x] Move the field styles to `Field.module.css`, and style the deck page and the Decks page, satisfies **AC-18**
11. [x] Extend the browser test, satisfies **AC-14**, **AC-18**, **AC-19**
12. [x] Follow `verify.md`: 1,000 cards on a slowed down computer, a real phone, a Japanese keyboard and a screen reader, satisfies **AC-2**, **AC-13**, **AC-17**, **AC-18**

## Consequences

**Positive**:
- A lost reply can no longer leave you with the same card twice.
- Search needs no request, so it is instant and works on a slow connection.
- Deleting shows its errors in a place you can't miss.

**Negative / tradeoffs**:
- "neko" doesn't find a card that only says `猫`. Until cards have a reading, write it on one side, for example "ねこ, cat".
- One new library, last released in 2023. Kana rules don't change, so the risk is small. Check how much it adds to the build.
- Short English words can show extra cards: "to" also finds every card with `と`.
- The feature is no longer web only. It adds a migration, and three sets of generated files change.
- The whole deck still loads each time you add a card. With 1,000 short cards that is roughly 100 KB. It is the known gap "No pagination".
- The browser's own Ctrl+F finds only the rows shown.
- Ctrl+Enter must be learned, which the hint on the button helps with.
- You wait for the server after each card.
- If you change the text after a lost reply, both versions can end up in the deck.
- A list loses the column headings that a table had. The names on the buttons still say which side is which.

**Neutral**:
- The list order on the page is now the opposite of the study order.
- Cards created before this change have no request ID, and need none.

## Follow-up

- [ ] A reading on each card, so "neko" finds `猫`. It is scope feature 16, because it needs a column, API fields, a third box in the form, and a decision about old cards
- [ ] Make `answerCard` safe to repeat with the same idea. It is in the scope's Deferred list. Today a lost reply there can record a second review, so the web client never repeats it
- [ ] After the build, `/sync` updates `apps/web/AGENTS.md`: the new files, that every page uses Paper controls, Ctrl+Enter, and the line "Declined: Agent Skills and MCP servers for `wanakana`"
- [ ] When a deck grows far beyond 1,000 cards, search must move to the API together with pagination, with the same matching rules
