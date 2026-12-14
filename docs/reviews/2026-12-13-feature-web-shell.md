# Review, feature/web-shell, 2026-12-13

**Reviewed by**: Sonnet 5.5 (author on a different model)
**Scope**: 163 files (about 100 outside vendored tooling), branch vs main (merge base eac9353)
**Verdict**: Approve with nits

## Summary
The branch adds the review bounded context (FSRS scheduling, append only review log, optimistic locking), cursor paginated `dueCards` and `newCards`, a card access port, a system clock, server hardening, and a bare React client for auth, decks and cards. The layering follows the project rules: the review domain imports nothing from other contexts, the card context is reached only through `cardaccess`, errors have kinds, and every resolver checks the authenticated user. I found no blockers or majors. The points below are small robustness and scaling issues. `go build`, `go vet` and the unit tests (everything except the postgres packages) pass. I did not run the integration tests because no database was started.

## Minor
### 🟡 Raising the complexity limit to 1000 weakens protection for unpaginated fields, `apps/api/internal/platform/server/router.go:30`
**Problem**: The limit went from 200 to 1000 so one full page of 50 due cards fits. But `decks { cards { front back } }` still costs 5, so one request under the 1 MiB cap can now carry about 200 aliases of it instead of about 40. Each alias runs a full deck query.
**Why it matters**: This makes the known gap "No pagination" worse, and it is the amplification case the comment itself names.
**Suggested fix**: Keep the limit tied to a real page cost (about 700) rather than a round number, or price `decks` and `Deck.cards` with a fixed estimate until they are paginated. Mention it in the known gap entry.

### 🟡 A clock difference between instances turns a retryable case into an internal error, `apps/api/internal/review/domain/review.go:55`
**Problem**: `NewReview` rejects `now` earlier than `before.LastReview` with `ErrInconsistentReview`, which has no kind, so clients see `INTERNAL_SERVER_ERROR`. With two API instances whose clocks differ by a few ms, answering a card right after another instance saved it can trigger this.
**Why it matters**: A normal rapid answer looks like a server fault, and an error is logged. Single instance deployments are unaffected.
**Suggested fix**: Decide the intended behavior: either treat tiny backwards skew as "now = last review", or classify it as a retryable kind. Keep the hard error for large jumps.

### 🟡 Register succeeds but the automatic login fails, leaving the user stuck, `apps/web/src/screens/AuthScreen.tsx:39`
**Problem**: Register and login are two calls in one try block. If login fails (network drop), the form stays in register mode, and pressing submit again returns `CONFLICT` for the username that was just created.
**Why it matters**: The user sees a confusing "already exists" error for their own new account.
**Suggested fix**: After a successful register, switch the mode to login (keep the credentials) before attempting the login, so a retry goes to the right call.

### 🟡 Deck list downloads every card id only to show a count, `apps/web/src/screens/DecksScreen.tsx:266`
**Problem**: The `decks` query asks for `cards { id }` just for `cards.length`. With no pagination this grows with the user's total cards.
**Why it matters**: Slower page loads as data grows, and it leans on the known "No pagination" gap.
**Suggested fix**: When pagination or a `cardCount` field is added to the API, use it here. Until then it is acceptable for an MVP.

## Nits
- ⚪ `apps/api/internal/interfaces/graphql/mapper/review.go:44`, `due` is formatted with `time.RFC3339` (whole seconds), so a client can see a due time up to one second earlier than the stored one; cursors keep full precision, so paging is not affected.
- ⚪ `apps/api/internal/interfaces/graphql/mapper/cursor.go:35`, a hand made cursor with an extreme year is accepted by the decoder; I did not verify how Postgres or pgx react to it. A range check would make it a clean `BAD_USER_INPUT`.
- ⚪ `apps/api/internal/review/application/services/review_service.go:57`, for a first review the stored `Before.Due` is `now`, not the card's creation time, so the log loses "how long the card had been waiting". Only matters if you later replay history for statistics.
- ⚪ `apps/web/vite.config.ts:11`, the proxy target `http://localhost:8080` is hard coded and there is no production API URL setting yet; fine now, needed before deploying.
- ⚪ `apps/web/src/screens/AuthScreen.tsx:88`, the hint says "At least 8 characters" but not the 72 byte maximum, and the input has no `minLength`; the server still enforces both.
- ⚪ `apps/web` has no test runner; given the end to end browser check, this is a minor point only.

## Strengths
- Optimistic locking is done properly: first review uses `INSERT ... ON CONFLICT DO NOTHING`, later ones a compare and set on `last_review`, both in one transaction with the log insert, and the clock truncates to microseconds so the comparison survives the database round trip.
- Clean context boundaries: `cardaccess` is a real anti corruption layer, ownership failures return the same `NOT_FOUND` as missing cards, and `GetOwnedMany` fails the whole batch so other users' cards cannot leak through the DataLoader.
- Keyset pagination matches its index, fetches one extra row instead of counting, and the page size is validated in the service; complexity is priced by page size with a test.
- The web client keeps user input in GraphQL variables, handles expired sessions, network failures and stale responses (`cancelled` flag), and documents the localStorage token trade off.

## Test coverage
Configured for Go. Domain rules (each inconsistent review case), the FSRS adapter, cursor encode/decode, the mapper, the loader, the card access port, service flows, router level tests (errors, paging, new cards, complexity) and repository tests (concurrent first review, stale schedule conflict, atomicity, per user isolation) are all present. I ran the unit tests only; the repository integration tests need `postgres-test` and were not run. Gaps: no test for the backwards clock case through the service, and no web tests (minor).
