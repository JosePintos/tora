# Rationale for 0006: card management

## Context

The deck page works, but it was built before anyone added many cards. The form is under the list, so in a long deck you scroll past everything to reach it. Adding takes the mouse, or several presses of Tab. There is no way to find a card except to look for it, and after a change nothing tells you that it worked.

Forces that shape the design:

- **Japanese text.** The same word can be typed in hiragana, katakana, or half width letters. A plain text comparison treats them as different. Japanese keyboards also use Enter to confirm a word, so Enter often doesn't mean "send".
- **Readings aren't stored.** Dictionaries such as Jisho find `猫` from "neko" because they hold a reading for each word. A Tora card holds only its front and back.
- **The whole deck is already in the browser.** The API returns every card, and pagination is out of scope.
- **Drawing is the slow part.** In a quick test in Node, building the search keys for 1,000 cards took about 2 ms, and one search under 1 ms. Each row on the page holds buttons, state and hooks, and costs far more.
- **A lost reply is ambiguous.** When the connection drops, the browser can't know if the card was saved. The app never repeats a save by itself, but you will.
- **Rules that already exist.** Text in an open form survives a refresh, focus never jumps while you type elsewhere, and live regions stay on the page.

## Options considered

### Option 1: Search and limit the list in the browser, with a request ID in the API

The page filters the list it already has and draws 50 rows at a time. `createCard` accepts an optional ID that makes a repeat safe.

**Pros**:
- Search is instant, and its rules are pure functions with fast tests.
- No library for the list, and ordinary page elements that keyboards and screen readers understand.
- A repeated add is safe in the only place that can guarantee it, the database.

**Cons**:
- A change in every layer of the API for what was planned as web work.
- The whole deck is loaded after each change.

### Option 2: The web client only

The same page. After a lost reply, a message says that the card may have been saved, and the list loads again.

**Pros**:
- No migration, no API change, and a smaller feature.

**Cons**:
- You have to check the list yourself, at the moment when the connection is bad and the list may not load.

### Option 3: Search and pages from the API

Postgres searches and returns one page at a time.

**Pros**:
- Works for any size of deck, and sends less data.

**Cons**:
- Each key waits for the network.
- The kana rules need a normalized column or a Postgres function, kept equal to the rules in the browser.
- The scope left pagination out, and 1,000 cards don't need it.

### Option 4: A virtual list

As option 1, but a library draws only the rows on the screen while you scroll through all of them.

**Pros**:
- You can scroll through the whole deck.

**Cons**:
- A new library, and rows of different heights must be measured.
- An open form or a focused button that scrolls away is removed from the page.
- Screen readers see only a part of the list.

## Rationale

Option 1 fits the size of the problem. The data is already in the browser and searching it takes no time, so option 3 would add network waits to solve a problem that doesn't exist yet. Option 4 gives smooth scrolling through 1,000 rows, but nobody finds a card that way once there is a search.

The recommendation for a lost reply was option 2's message. The engineer chose the fix in the API instead, and it is the better answer to the problem: it removes the duplicate instead of explaining it. The price is a migration and an API field. This pattern is called an **idempotency key** (a value that makes repeating a request safe).

**The smaller choices:**

| Choice | Why | Runner up |
|---|---|---|
| Built in Unicode functions for matching | Four short steps, no dependency | `Intl.Collator` with base sensitivity. It ignores the difference between `が` and `か`, and has no "contains" |
| Romaji becomes kana, only in the search | The same way Jisho reads "neko". An exact conversion of a whole word keeps English words such as "cat" out | Turning the kana on the cards into romaji. It would match halfway through a word, but has several spellings (`shi`, `si`) and finds more wrong cards |
| The WanaKana library | Small `っ`, `kya` and `n` are easy to get wrong | A table of about 100 entries, with no dependency |
| A romaji word finds kana and English | No card is ever missed | Quotes for English only, as on Jisho. It can be added later |
| A reading field later, as its own feature | It changes the card in every layer, and this feature is useful without it | A dictionary in the browser, which is a large download and guesses wrong when a word has several readings |
| Every word, on either side | Narrows as you type, and joins front and back | The exact phrase, which can't join them |
| The search in the address | Survives reload, Back and signing in again, with no cleanup | `sessionStorage`, which needs clearing on sign out |
| The hidden card is explained, not shown | The list always tells the truth about the search | Showing it until the search changes, which needs a second kind of row |
| Ctrl+Enter | Enter keeps its normal meaning, and confirming a Japanese word can't send a card. Anki uses it too | Enter to add, which is faster but risks half finished cards |
| Locked fields while saving | Nothing typed can be lost | Clearing at once, which needs somewhere to return a failed card |
| Giving up after 30 seconds | A hanging request would lock the form or the dialog, and a reload would lose the text and its ID | Waiting for the browser, which can take minutes |
| 50 rows | About five screens on a computer, and quick to draw | 100 |
| A list, not a table | Two columns and buttons don't fit 375px, and a table restyled as blocks can lose its meaning for screen readers | The table, with sideways scrolling |
| The browser's `<dialog>` | Focus, Escape and the inert page come built in | A dialog library |
| Focus on Cancel | Enter pressed too fast deletes nothing | Focus on Delete, which saves one press |
| A message that stays | Nobody reads against a timer, and there is always one place to look | A pop up that fades |
| `request_id` on `cards` | One statement, and nothing to clean up | A general table of handled requests. It would serve `answerCard` too, but needs an owner between contexts, a transaction and a cleanup |
| Unique inside a deck | Another user's ID can't clash or be discovered | The client choosing the card's own ID, where a clash reveals that a card exists |
| New text means a new ID | One ID stands for one exact request | Replacing the text, where creating could also change a card |
| The API ignores the text of a repeat | Comparing it would fail after a normal edit of the card | An error when the text differs |

## Evidence

Checked while designing, on 2026-12-26:

- The matching steps, run in Node: `ﾈｺ` gives `ねこ`, `ﾊﾞﾅﾅ` gives `ばなな`, `ＣＡＴ` gives `cat`, `Café` gives `cafe`, and `が` and `か` stay different.
- The installed jsdom (31.2.0) has `requestSubmit` and `crypto.randomUUID`, but not `showModal`. The unit tests need a stand in, and only the browser test can prove the dialog's focus and Escape.
- `deploy.yml` applies migrations, then switches the API, then uploads the web app.
- The rule for page addresses in `web.tf` looks only at the path, so `?q=` doesn't affect it.
- WanaKana 5.3.1 on the npm registry: MIT, no dependencies, last changed in November 2023. It isn't installed, so its conversions and its size in the build are unchecked. The unit tests cover the first.
- Not checked: speed with 1,000 rows in a browser, and how the sticky line behaves with a phone's keyboard open. Both are steps in `verify.md`.
