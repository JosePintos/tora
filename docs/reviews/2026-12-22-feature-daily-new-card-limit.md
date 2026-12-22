# Review, feature/daily-new-card-limit, 2026-12-22

**Reviewed by**: claude-sonnet-5-6 (author on Claude Opus)
**Scope**: 20 files, uncommitted (compared with main at 14ac7ea)
**Verdict**: Approve with nits

## Summary
The change limits `newCards` to what is left of 20 first reviews per UTC day, counted from the review log, with time from the `Clock`. It does what you asked: the cap is applied before the cursor, `hasNextPage` is false at the cap, and due reviews are not touched. I found no blockers and no majors. The one thing worth fixing is that your docs describe the wrong way to go over the soft limit.

## Minor
### The "two tabs" way past the limit does not happen, `docs/known-gaps.md:13`
**Problem**: The text says two tabs that loaded their queues earlier can go over the limit. With the current web client they cannot. `newCards` always returns the oldest unreviewed cards, cut at what is left. So every queue loaded earlier holds cards from the same oldest 20. Example: tab A and tab B both load cards 1 to 20. You answer all of them in A. B then answers card 1 again, but that review has `prev_state` other than `new`, so the count stays at 20. A tab loaded after 5 answers holds cards 6 to 20, still inside the same set. New cards get a later `created_at`, so they join at the end.
**Why it matters**: You would repeat this explanation in an interview, and it is wrong. The real ways over are a client that answers a card by ID (your text already says this) and the race in the first nit below. The same claim is in the comment at `apps/api/internal/platform/server/router_review_test.go:492` and in the "Already decided" line at `docs/scope/_root/scope.md:51`.
**Suggested fix**: Name only the real paths in `known-gaps.md` and the test comment. The same applies to the ADR reason at `docs/adrs/review-scheduling.md`, under the hard limit alternative: two answers for different cards reading 19 needs one of those cards to be outside what `newCards` offered.

## Nits
- `apps/api/internal/review/application/services/list_cards.go:51` and `:59`: the count and the list are two separate statements. If an answer from another request commits between them, the count is old but the answered card has already left the list, so card 21 of the day is offered. This is fine for a soft limit, but the comment at `:46` ("the end of the list doesn't move") is only true without that overlap. One SQL statement that counts and lists would close it.
- `docs/scope/_root/scope.md:22`: feature 3 is already marked `done`, while the workflow at the top of that file says to run `/check verify` and `/test` after `/develop`. Check that you agree before you commit.

## Strengths
- The cut happens in the subquery, before the cursor, so small pages cannot walk past the limit. `TestListNew_PagesStopAtMaxTotal` checks this against real Postgres, including an answer between two pages.
- The rule and the day boundary live in `review/domain`, the service only coordinates, and the midnight edges are tested at microsecond precision.
- Reading the log avoids a second counter that could drift, and migration 7 adds the index the new query needs.

## Test coverage
Good. The domain, the service (cap, over the cap, next day, error from the count, due list ignores the limit), both SQL queries and the GraphQL paging are covered. The router test uses an in memory copy of the SQL cut, so the real proof of that cut is the integration test. Nothing tests the overlap in the first nit.

Commands I ran:
- `go build ./...` and `go vet ./...`: pass.
- `go test -p 1 -count=1 ./internal/review/... ./internal/platform/server/...`: pass, integration tests included.
- `gofmt -l .`: no output.
- `sqlc diff` (v1.31.1): no drift. For `generated.go` I only read the diff, which matches the schema text; I did not run gqlgen.
- In `apps/web`: `vitest run` (29 tests pass), `eslint .` and `tsc -b --noEmit` printed no errors.
- `golangci-lint` did not run: the local install is v1 and the config needs v2.
