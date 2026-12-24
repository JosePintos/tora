# Review, feat/web-pages-and-data-layer, 2026-12-24

**Reviewed by**: Claude Sonnet 5.6 (author on Claude Opus)
**Scope**: 53 files, branch vs main (all uncommitted)
**Verdict**: Approve with nits

## Summary

The change gives every screen an address, moves all loading to one TanStack Query cache per session, generates the API types, and adds a CloudFront function for page addresses. The quality is high and I found no bug that loses data, leaks data between users or repeats a save. What is left is one small history bug and a few test gaps.

Checks I ran: Vitest (112 tests pass), `tsc -b` and ESLint (no errors). I generated the types into a scratch folder and they match the committed ones. I did not run the Go tests (the Go toolchain is unavailable), Terraform, or anything against AWS or a real browser.

## Minor

### 🟡 The Tora link adds a history entry that makes Back do nothing, `apps/web/src/layout/Header.tsx:28`
**Problem**: On `/decks`, clicking "Tora" pushes `/`, and the redirect replaces it with `/decks`. The history now holds `/decks` twice.
**Why it matters**: The first press of Back appears to do nothing. AC-1 says `/` leads to `/decks` without adding a step. I confirmed this with a throwaway test: Study, Decks, Tora, then Back still shows `/decks`.
**Suggested fix**: Make the link replace the entry when you are already on `/decks`. Add a test for it.

### 🟡 No test for a failed refresh of the cards, `apps/web/src/screens/DeckScreen.tsx:68`
**Problem**: Nothing tests that the cards stay on screen with "Couldn't refresh the cards" and a "Try again" button. The deck list has this test, the deck page does not.
**Why it matters**: It is error handling required by AC-10, and a later change could remove the cards on error without any test failing.
**Suggested fix**: Load the cards, fail the next request, then check the rows, the message and the recovery.

### 🟡 No test for Cancel on a card that was dropped, without saving first, `apps/web/src/screens/DeckScreen.tsx:247`
**Problem**: The AC-12 tests press Save first, which sets `gone`. The `!listed` half of `gone || !listed` never runs on its own.
**Why it matters**: This is the "closing an edit form whose card is gone" rule in the spec's cache table. It works when I read it, but it is not protected.
**Suggested fix**: Add a case that drops the card, presses Cancel at once, and checks the row, the focus and the refreshes.

### 🟡 The CloudFront function has no automated test, `infrastructure/production/web.tf:106`
**Problem**: The path rule is branching code that runs on every request to the default behaviour. The deploy check only covers `/decks` and `/`.
**Why it matters**: A later edit could break deck links or serve HTML for a missing asset, and nothing would fail before users see it. Today's code is right: I ran it with Node on 11 paths.
**Suggested fix**: A small test that extracts the function and checks `/decks/abc.`, `/assets/a.js`, `/favicon.svg` and `/study`.

## Nits

- ⚪ `infrastructure/production/web.tf:115`, a path under `/assets/` with no dot (such as `/assets/x`) gets the app's HTML, although AC-2 says a missing asset never does. No built file is named like that, so either exclude `/assets/` or leave it.
- ⚪ `apps/web/src/screens/DeckScreen.tsx:36`, going back to an unknown deck shows "Deck" and "Loading cards…" again before "Page not found", because a new fetch of a query with no data drops its error (read in the library source, not run).
- ⚪ `apps/web/src/screens/DeckScreen.tsx:124`, stored positions are only updated when the card list changes. With two dropped cards in edit, closing the first moves the second down one row (from reading, not run).
- ⚪ `apps/web/src/screens/DecksScreen.tsx:25` and `DeckScreen.tsx:93`, when "Try again" works, the focused button is removed and focus falls to the page. The counts bar already handles this.

## Strengths

- Expiry is decided in one place by comparing the token the request carried with the current one. It covers wrong passwords, late replies and other tabs, and each case has a test.
- One cache per session, keyed by token, keeps users apart without clearing anything.
- The cache rules live in the mutation options, so they run even if the screen is gone. `refresh` cancels before it invalidates, and there is a test for that race. I checked that a cancel does not undo a `setQueryData` write made during a fetch (query-core 5.108.9).
- Tests use the real `graphql()` over a fake `fetch`, and check focus, titles and request counts.

## Test coverage

Sessions, routing, focus, titles, counts, the study queue, offline saves and kept edits after Save are well covered. Gaps: a failed refresh of the cards, Cancel without Save on a dropped card, the CloudFront function, and the deck list's version of the "change during a first load" race (only the counts version is tested). The review guide would allow rating the untested branches as Major. I rated them Minor because I found them correct by reading or running them, and the scope still has an open `Test it` step. AC-2 on the live site and AC-4 at 375px can only be checked by hand (`verify.md`).
