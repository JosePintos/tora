# Review, feature/reading-on-cards, 2026-12-26

**Reviewed by**: Claude Sonnet (author on Claude Opus)
**Scope**: 56 files, feature/reading-on-cards vs main (merge base 8e93660, with uncommitted and untracked files)
**Verdict**: Approve with nits

## Summary
This change adds an optional kana reading to a card, from the Go domain and Postgres through GraphQL to the form, list, search, delete dialog and Study. It is careful work. The risky part, keeping a stored reading when a client does not send one, is solved in the SQL statement and tested against that exact race. I found no blockers or majors. There is one narrow case in the edit form where a reading added elsewhere can still be erased, and it follows the spec as written.

I checked AC-1 to AC-14 against the code and found each one implemented. Your uncommitted edits to spec 0007 only change the status to Accepted and tick the build tasks. No criterion moved.

## Minor
### 🟡 A refused save still makes the form send the reading later, `apps/web/src/screens/CardForm.tsx:72`
**Problem**: `mayBeStored` becomes true after any failed save that sent a reading. That includes `BAD_USER_INPUT`, where the API has said that nothing was stored.

**Why it matters**: Here is the path. You open the edit form on a card with no reading. You type `neko` and the API refuses it. You empty the box, change the back and press Save. The form now sends `reading: ""`. If you added a reading on your phone while this form was open, it is erased. You did touch the box, so AC-10 is not broken, and the spec asks for "every later try". But the reason for that rule (the reply may be lost) does not apply to a refusal.

**Suggested fix**: Set the flag only when the outcome is unknown, such as a network or internal error, and not for a definite refusal. Update the sentence in spec 0007 to match, and add a test next to "sends the first reading when you change it back after a failed save". This is a good small exercise if you want it. The idea to study is an unknown outcome versus a known failure, which comes up in interviews about retries and idempotency.

## Nits
- ⚪ `apps/web/src/screens/DeckScreen.tsx:141`, a box with only spaces gets a different `requestId` from an empty box, although the API treats both as no reading. After a lost reply this could make two cards. It is very unlikely, and front and back behave the same way with spaces.
- ⚪ `apps/web/e2e/study.e2e.ts:141`, the 1,000 character reading is checked at 375px in the list and dialog only. The browser test studies a short reading, so a long one in Study relies on your manual check and on the shared wrapping rule in `CardText`.

## Strengths
- `COALESCE(sqlc.narg('reading')::text, reading)` in `apps/api/sql/queries/cards.sql:16` avoids a lost update in one statement, and the service returns the stored row and not the one it built.
- The migration (`TEXT NOT NULL DEFAULT ''`) works with the previous API version, and a test inserts a row without the column to prove it.
- One `cardKeys` function replaces two copies of the searched texts, so the list and the "Added" message cannot drift apart.
- The kana rule uses its own Unicode tables with the reason written down, and the table test covers the awkward cases (long vowel mark alone, hidden characters, broken UTF 8, the rune limit).
- The Study test checks that the reading is not anywhere in the HTML before the answer, which also covers screen readers.

## Test coverage
Good. Domain rules, service ordering (nothing loaded or saved for bad input), GraphQL left out, null, empty and kana, repository keep and remove, repeat create, ownership, search, form payloads, list, dialog and Study all have tests with real assertions. The one gap is the path in the Minor finding: no test covers a refused reading followed by putting the box back.

## Checks
Ran by this review:
- `go build ./...` in `apps/api`: passed
- `go vet ./...` in `apps/api`: passed
- `go test $(go list ./... | grep -vE 'persistence/postgres|platform/dbadmin|test/e2e')`: passed (exit 0, some results cached)
- `gofmt -l internal test cmd`: no files listed
- `pnpm --filter web test`: 25 files and 516 tests passed
- `pnpm lint:web`: passed
- `npx tsc -b --noEmit` in `apps/web`: no errors

Not run: the Postgres integration tests, `dbadmin` tests, the Go end to end test, the browser test, `golangci-lint`, `govulncheck`, code generation drift checks and the manual checks in `verify.md`. The ticks in `verify.md` are the author's record and I did not confirm them.
