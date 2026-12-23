# Review, `feature/study-stats`, 2026-12-23

**Reviewed by**: `claude-sonnet-5-6` (author on Claude Opus)
**Scope**: 29 files, uncommitted
**Verdict**: Approve with nits

## Summary
The change adds the `studyStats` query and shows the counts in the web header. I found the counts correct: they use the same rules as `dueCards`, `newCards` and the daily limit, they come from one statement, and they are scoped to the signed in user. I found no bug that gives wrong numbers right after a load and no leak between users. The two open points are about cost per request and about the reload button.

## Minor
### 🟡 One request can run 500 count queries, `apps/api/internal/platform/server/router.go:74`
**Problem**: `studyStats { dueNow }` costs 2 against the limit of 1000, so 500 aliases pass. I checked this in a throwaway copy of the API: all 500 aliases returned data. Each alias runs its own count over all of the caller's cards, schedules and reviews of today, and root fields can run at the same time.
**Why it matters**: Any registered user can send one small request that keeps the database connection pool busy and slows everyone else. The comment at `router.go:31` says the limit is there to stop this kind of alias trick. `dueCards(first: 1)` can be repeated in a similar way, but `studyStats` reads all rows on every run.
**Suggested fix**: Give `studyStats` a higher fixed cost in `newGraphQLServer`, high enough that only a few copies fit in one request. The web header sends one. Add a case to `router_hardening_test.go`.

### 🟡 Reloading the counts gives no feedback and drops focus, `apps/web/src/StudyStatsBar.tsx:56`
**Problem**: Pressing "Reload counts" keeps the old error on screen while the request runs. If it fails again with the same message, nothing changes at all. If it works, the button is removed and focus falls to the page body.
**Why it matters**: The user cannot tell if the button did anything. A screen reader user hears nothing on a second failure, and a keyboard user loses their place. The rest of the app takes care to keep focus. The keyboard test stops before checking where focus ends up.
**Suggested fix**: Show a loading state while a manual retry runs, as the other screens do. After it works, move focus to the list of counts.

## Nits
- ⚪ `apps/web/src/App.tsx:24`, counts refresh only on actions and screen changes. A page left open can show `Due now: 0` after a card rated Again is due, or yesterday's numbers after 00:00 UTC.
- ⚪ `apps/web/src/screens/DeckScreen.tsx:206`, when saving finds that the card was deleted, the header keeps the old counts until Cancel or a screen change.
- ⚪ `apps/api/internal/interfaces/graphql/schema/review.graphqls:104`, deleting a card removes its reviews, so "reviewed today" can go down. Say so here or in the ADR.
- ⚪ `apps/api/internal/review/infrastructure/persistence/postgres/stats_test.go:16`, `.claude/rules/testing.md` says integration tests live in `repository_test.go`. A separate file is reasonable, so move the tests or loosen the rule.

## Strengths
- One SQL statement gives all the counts from one snapshot, and the service reads the clock once.
- The integration test compares every count with the queue's own queries, so the repeated SQL conditions cannot drift unnoticed. It covers midnight, a card due exactly now, the daily limit, deletes and another user's data.
- The daily limit rule stays in the domain (`NewLeftToday`), and the resolver is thin and checks sign in.
- The header ignores late replies, keeps old numbers while new ones load, and hides them if the refresh fails.

## Test coverage
Coverage is good for domain, mapper, service, router, repository and web. The router mock computes the counts itself, so it only proves the wiring. The SQL is proven by the integration tests. Not covered: the cost of repeated `studyStats`, and focus after a reload of the counts.

Ran and passed: `go build`, `go vet`, `go mod tidy -diff`, the Go unit tests, the four repository integration packages with `-p 1` on the test database, `golangci-lint` v2.15.0 (0 issues), Vitest (71 tests), ESLint and `tsc -b`. `sqlc generate` and `gqlgen generate` in a scratch copy showed no drift. `gofmt -l internal` printed nothing.

Not run: `-race`, `govulncheck`, the web build, and the app in a browser.
