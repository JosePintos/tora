# Review, `feature/edit-delete-card`, 2026-12-23

**Reviewed by**: `claude-sonnet-5-6` (author model not given)
**Scope**: 28 files, uncommitted
**Verdict**: Approve with nits

## Summary
The change adds `updateCard` and `deleteCard`, buttons on the deck screen, and a reload on the study screen when a card is gone. It also writes the review log before the schedule, so an answer and a delete take locks in the same order. The backend is solid: I found no bug and no leak between users. The open points are small ones in the web screens and in one known gap entry.

## Minor
### 🟡 A finished delete steals focus, `apps/web/src/screens/DeckScreen.tsx:81`
**Problem**: `removeCard` always moves focus to the deck heading. It runs when the server answers, not when the user clicks.
**Why it matters**: On a slow network, the user clicks Delete and then starts typing in the New card form, or edits another row. The response arrives, focus jumps to the heading, and the next keystrokes are lost.
**Suggested fix**: Move focus only if focus was still in the deleted row or had fallen to the page body. Add a test with a held reply.

### 🟡 Saving a deleted card leaves a ghost row, `apps/web/src/screens/DeckScreen.tsx:166`
**Problem**: `save` does not handle `NOT_FOUND`. The form shows "card not found" and stays open. After Cancel, the old row is still in the table. Delete and the study screen both treat this code as "the card is gone", but edit does not.
**Why it matters**: The user deletes a card in one tab and edits it in another. Every Save fails, and the message does not say that the card was deleted or what to do.
**Suggested fix**: Keeping the typed text is a fair choice, and a test expects it. Say in your own words that the card was deleted, and remove the row when the user cancels.

### 🟡 A delete can now fail a whole study queue load, `docs/known-gaps.md:10`
**Problem**: The entry says a failing card batch cannot happen today. A delete now makes a related case reachable. `dueCards` or `newCards` lists a card, another tab deletes it, and then the card loader runs. The loader fails only that key (`loaders.go:85`), but `ScheduledCard.card` is non null, so GraphQL drops the whole response.
**Why it matters**: The study screen shows "Couldn't load your cards: card not found". Try again works. The window is very small and the code is correct otherwise.
**Suggested fix**: Do not change code now. Update the entry to describe this race, so the gap list stays true.

## Nits
- ⚪ `apps/web/src/screens/StudyScreen.tsx:114`, this comment line is much longer than its neighbours. Wrap it again.
- ⚪ `apps/web/src/screens/DeckScreen.tsx:215`, two cards with the same front get the same button names, and a long front makes a very long name and confirm message.
- ⚪ `docs/adrs/review-scheduling.md:17`, the text still calls the review log append only. Deleting a card now removes rows through the cascade. Line 17 could say "append only while the card exists".

## Strengths
- The lock order fix in `SaveReview` is correct. The answer locks the card before the schedule, like the delete does. The foreign key error is matched by code and constraint name, and becomes `NOT_FOUND`.
- The two race tests force both orders with real locks, and do not rely on timed sleeps to order the work.
- Missing cards and cards of other users give the same `NOT_FOUND`, and tests check that nothing is written.
- `cleanSides` keeps one set of rules for create and edit, and a failed edit leaves the card unchanged.

## Test coverage
Coverage is good. It includes domain rules, service errors, router error codes, repository cascades, both delete races, the daily limit after a delete, and the deck screen flows. All Go unit tests passed. The card and review repository integration tests passed with `-p 1`. All 44 web tests passed. `go build`, `go vet` and `go mod tidy -diff` ran with no output. `golangci-lint` was not run, because the local install is v1 and the config needs v2. I did not run codegen drift checks, web lint, the web build, or the app in a browser. Not covered by tests: focus after a delete that finishes late.
