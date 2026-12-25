# Review, feature/today-page, 2026-12-25

**Reviewed by**: Claude Sonnet (author on Claude Opus, as reported by the owner)
**Scope**: 50 files, feature/today-page vs main (all uncommitted, merge base 1dfbdf3): 39 tracked, 9 new code files, and the spec's `index.md` and `verify.md`
**Verdict**: Approve with nits

## Summary
The change adds a Today page at `/`, two new values in `studyStats` (time to the next card and time to the daily reset), and replaces the header counts with one ready number. The work is careful and matches the spec, the layering rules and the security rules. I found no blockers and no majors. There are three minor points about stale text for some users and one missing test path.

## Minor

### An old error shows again when you open Today, `apps/web/src/screens/TodayScreen.tsx:28`
**Problem**: The cache keeps the error of a failed refresh together with the old counts. The header then hides its number without saying why. If you now open Today, the first render already sees `status === 'error'` and copies that error into `failure`. The page shows the alert and Try again while a new request is already on its way. If that request works, the alert goes away on its own. I found this by reading the code. I did not reproduce it.
**Why it matters**: On a brief network fault, you open Today and see (and hear, as an alert) a failure that may be minutes old. AC-10 says the page loads fresh counts when you open it. The spec rule that keeps an error during a refresh was written for a page that stays open.
**Suggested fix**: Decide what a newly opened page should show. One option is to treat an error older than this visit as loading until the new reply arrives, as `StudyScreen` does with `errorUpdatedAt >= roundStartedAt`. Add a test that fails a refresh on `/decks` and then opens Today.

### The hidden announcement can keep an old number, `apps/web/src/screens/TodayScreen.tsx:146`
**Problem**: `announcement` changes only when `kind` changes. Cards become ready and the region gets "1 card is ready.". A later reload on return to the tab gives 5. The visible message says 5, and the hidden status still says 1.
**Why it matters**: A screen reader user who reads through the page finds two sentences that disagree.
**Suggested fix**: Clear the announcement when the message changes while the state stays Ready, or keep it in step with the message. Cover it with a test that goes from waiting to 1 ready card and then to 5.

### Try again after a later failure has no test, `apps/web/src/screens/TodayScreen.test.tsx:266`
**Problem**: Both Try again tests (lines 266 and 280) start from a failed first load. The test for a later failure (line 254) never presses the button. No test has a background refresh succeed while focus is on Try again, which the spec lists under Focus and announcements.
**Why it matters**: The query behaves differently here. With cached counts, a new request keeps `status` as error and keeps the error. Without them, it goes back to pending. AC-9 says "first or later". From reading the code it works, but nothing would catch a break.
**Suggested fix**: Add one test: load counts, fail a refresh, press Try again twice, check one request, then succeed and check focus on the message. Add one where the tab return succeeds while Try again has focus.

## Nits
- `apps/web/src/screens/TodayScreen.tsx:142`, `kind` is typed as `string`. `TodayView['kind'] | 'failed'` would let the compiler catch a typo in `'ready'` or `'loading'`.
- `apps/web/src/screens/StudyScreen.tsx:50` and `:121`, the rule "ready is due plus new" is still written by hand here, while `readyCards` now exists. The header also imports it from `screens/today`, so `api/study.ts` may be a better home.
- `apps/web/src/screens/today.ts:10`, the new `Counts` type has the same name as a different `Counts` in `studySession.ts:73`.
- `apps/web/src/screens/TodayScreen.test.tsx:155`, the wrong device clock test cannot fail. The whole app and the test share the shifted clock, and the reply holds no server date.
- `apps/web/AGENTS.md:16` and `:54`, these lines still say the header shows study counts and that only Study uses the Paper controls. The spec leaves this to `/sync`, so run it before the merge.

## Strengths
- The API sends lengths of time rounded up, not dates. A wrong device clock does not matter and the page never asks too early.
- The cap for a card planned up to 100 years ahead is handled in the mapper and tested, so one far card cannot fail the whole query.
- The rules live in pure functions with `now` as a parameter, with good boundary tests (exactly one hour, days of 23 and 25 hours, midnight).
- One `ButtonLink` stays in place when Waiting turns into Ready, so focus survives. A test checks that it is the same element.
- The timer is capped at one minute, which also avoids the `setTimeout` limit of about 24 days.
- Deploy order is safe: `deploy.yml` switches the API before it uploads the web app.

## Test coverage
Good. The domain methods, the end of the day, the service, the mapper, the SQL query, the full API loop, every row of the state table, the timer, the failures and the header are covered. The gaps are the two Try again paths above.

What I ran:
- `go build ./...` and `go vet ./...`: pass.
- Go unit tests (without `persistence/postgres`, `platform/dbadmin`, `test/e2e`): pass, results from cache.
- `gofmt -l internal test`: no files listed.
- `sqlc diff` (v1.31.1): no difference.
- `go tool gqlgen generate` on a copy of `apps/api` outside the repo, then a diff of `internal`: no difference.
- `graphql-codegen --check`: pass.
- `tsc -b`: pass.
- `eslint .`: pass.
- `vitest run`: 17 files, 337 tests, all pass.

What I did not run:
- The Postgres integration tests and `test/e2e`, because they change the test database and this review was limited to read only checks.
- The Playwright browser test, and any manual check in a browser (375px, zoom, dark mode, screen reader).
- `golangci-lint`: the local install is v1.64.8 and cannot read the v2 config (CI uses v2.15.0).
- `govulncheck`.
