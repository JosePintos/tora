# Review, feature/card-management, 2026-12-26

**Reviewed by**: Claude Sonnet (author on Claude Opus, as you reported)
**Scope**: 64 files, uncommitted (compared with HEAD, b72214b)
**Verdict**: Changes requested

## Summary
You rebuilt the deck page (form, search, list of 50, delete dialog, messages) and made `createCard` safe to repeat with a request ID. The quality is high, and I found no correctness or security bug that I could confirm. The one major finding is about test coverage on the Decks page, rated by the review rubric; the code there looks right.

I traced the request ID path on purpose: the ID is unique per deck, ownership is checked before the insert, and the insert is one statement. One user cannot reach or detect another user's card through it. Migration 000009 adds a nullable column, and the old API still works with it.

## Major
### 🟠 The new double submit guard on the New deck form has no test, `apps/web/src/screens/DecksScreen.tsx:56`
**Problem**: You replaced `disabled={submitting}` with `if (submitting) return`, `aria-disabled` and `readOnly`. No test presses Create deck twice while the request is pending. The old assertion at `DecksScreen.test.tsx:65` (`toBeEnabled()`) can no longer fail, because the button is never disabled now.
**Why it matters**: The guard is now the only thing that stops two decks from one double click or a repeated Enter. If someone removes it, every test still passes. The code is correct today.
**Suggested fix**: Hold the `createDeck` reply with `deferred`, submit twice, and expect one mutation, a read only Name field and `aria-disabled="true"`. Replace the `toBeEnabled()` check with one on `aria-disabled`.

## Minor
### 🟡 Clear search can leave `?q=` in the address (unconfirmed), `apps/web/src/screens/useSearchText.ts:26`
**Problem**: `write` compares the new value with `params` from the last render. Clicking **Clear search** first blurs the field, which runs `writeNow` and changes the address. If the click runs before React renders again (possibly on a quick tap), `clear()` still sees no `q`, decides nothing changed and returns.
**Why it matters**: The field would be empty while the address keeps the search, so a reload brings it back. It needs a first search that was not written yet (typed less than 300 ms earlier). I did not reproduce it; the existing Clear search test does not check the address.
**Suggested fix**: Add a test that types, clicks Clear search at once and expects an empty query. If it fails, keep the last written value in a ref, or drop the early return for `clear`.

### 🟡 Some actions keep the old success message, `apps/web/src/screens/CardList.tsx:202` and `:224`
**Problem**: `cancelEdit` and `showMore` do not call `onNotice(null)`.
**Why it matters**: AC-17 says the message stays until your next action. After "Saved X." you can press Cancel on another card or Show 50 more, and the message stays.
**Suggested fix**: Clear the notice in both, or write in the spec which actions count.

## Nits
- ⚪ `apps/web/src/screens/DeckScreen.tsx:130`, `crypto.randomUUID` exists only on HTTPS or localhost. If you open the dev server from a phone over plain HTTP, adding a card shows "Something went wrong." Production is not affected.
- ⚪ `apps/web/src/screens/CardForm.tsx:76`, if you hold Enter on **Add card**, or release Ctrl before Enter, the repeats add empty lines to the new, empty Front once focus lands there.
- ⚪ `apps/web/src/screens/cardSearch.ts:40`, typing only `-` also searches for `ー` (I checked `toHiragana('-')`), so it lists every card with a long vowel mark. This follows the spec rule as written.
- ⚪ `apps/web/src/api/cards.ts:64`, a repeat that returns an older card puts it at the end of the cached list, so it shows as newest until the refetch lands.
- ⚪ `apps/web/src/screens/DeckScreen.search.test.tsx`, "keeps the search when the session expires" has stray blank lines inside it.

## Strengths
- One `ON CONFLICT` statement instead of a check and then an insert, with tests for concurrent repeats, two decks, edit then repeat and delete then repeat. The service returns the stored card, and a unit test pins that.
- Uniqueness per deck rather than per table closes the information leak by design.
- The focus and timing work is careful: `useLatest` for judging by the current search, a keyed dialog against the late `close` event, and held Enter and IME handling.
- `cardSearch.ts` is small, pure and well tested, including the cases that must not match.

## Test coverage
Good for the request ID, search, adding, deleting, focus and messages. Gaps: the New deck guard (above) and the address after Clear search. `DeleteCardDialog` tests use a stand in for `showModal`, so focus trapping and Escape depend on the browser test.

Spec criteria: I found AC-1 to AC-16, AC-18 and AC-19 implemented in the code, with AC-17 subject to the minor finding above. AC-6 concurrency, AC-13 speed, AC-14 focus trapping and AC-18 layout rest on tests or manual checks that I did not run.

Known gap, not new: `cards` has no pagination (`docs/known-gaps.md`), so the 50 card limit only limits what is drawn.

## Commands
Run, all passed:
- `go build ./...` and `go vet ./...` in `apps/api`
- Unit tests in `apps/api` (the filtered `go test` command; results came from the Go test cache where shown)
- `gofmt -l internal` (no output)
- `pnpm --filter web test`: 23 files, 455 tests
- `pnpm lint:web`
- `npx --no-install tsc -b --noEmit` in `apps/web`
- A one line `node` script to see what `wanakana` returns for punctuation

Not run: integration tests (including the new repository tests), end to end and browser tests, migrations, `sqlc`, `gqlgen` and web codegen, `golangci-lint`, `govulncheck`, the race detector, `pnpm build`, and any manual or performance check. I compared the generated diffs with their sources by reading them.
