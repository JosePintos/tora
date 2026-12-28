# Review, feature/kanji-before-words, 2026-12-28

**Reviewed by**: Claude Sonnet 5.6 (author on Claude Opus 5.6)
**Scope**: 126 files, feature/kanji-before-words vs main (merge base c7ee785)
**Verdict**: Approve with nits

## Summary

The change loads KANJIDIC2, suggests how each kanji sounds in a word, and saves the kanji cards with the word in one transaction. The quality is high. I traced concurrent saves, request ID retries, lock order, ownership, the rollback of a failed load and compatibility with the previous API, and found no blocker or major problem. What is left are three small robustness gaps and a few nits.

## Minor

### 🟡 The first download step sends no input to a function that now reads one, `apps/api/cmd/download/main.go:39`
**Problem**: The handler now takes an `event`, so the Lambda library decodes the payload as JSON (`aws-lambda-go` `handler.go`, `decoder.Decode`). An empty payload would fail with `EOF`. The `Download` state (`infrastructure/production/dictionary_update.asl.json:7`) has no `Payload`.
**Why it matters**: If Lambda passed an empty body, the weekly word download would fail every time. I believe Lambda receives `{}` in this case, but I could not confirm it from the AWS documentation, and `TestHandle` never sends an empty payload.
**Suggested fix**: Give the `Download` state `"Payload": {"dictionary": "words"}`, so it matches `DownloadKanji` and depends on no default. Otherwise run `test-state` on it before the release and add that step to `verify.md`.

### 🟡 `createCard` got much heavier and still has no price, `apps/api/internal/platform/server/router.go:111`
**Problem**: One `createCard` can now claim 20 kanji, store up to 1,000 readings and add 20 cards, but it costs the same as before. A request can alias about 500 mutations under the limit of 1,050. With 20 kanji in each, that is over 10,000 statements in one request when every kanji already has a card, and about 30,000 when they are all new (three for each kanji). I traced this in the code and did not load test it.
**Why it matters**: The complexity limit exists to stop this kind of amplification. It needs a signed in user, and registration limits who that can be, but a request like this would hit the 20 second timeout and hold a small database busy. Because each alias is its own transaction, part of it would be saved.
**Suggested fix**: Price `Mutation.CreateCard` from its input, for example a base cost plus one for each kanji, and add a cost test. The web client sends one card per request, so it stays far under the limit.

### 🟡 A kanji file with the right count and no content replaces good data, `apps/api/internal/dictionary/infrastructure/persistence/postgres/kanji.go:108`
**Problem**: The only quality check is the number of kanji. The reader keeps a kanji that has no reading and no meaning (`infrastructure/kanjidic/reader.go:175`). If EDRDG renamed `rmgroup`, `r_type` or the value `ja_on`, the load would succeed with 13,000 empty rows.
**Why it matters**: Every word with two or more kanji would show "can't be split", no kanji would have a meaning, the workflow would report success and no email would go out. The next good file fixes it.
**Suggested fix**: Refuse a file in which too few kanji have any reading (a new error in `refusals`), so the old data stays.

## Nits

- ⚪ `apps/web/src/screens/NewCardForm.tsx:14`, the promise that adding again "won't make a second one" does not hold if you search again after a lost reply and use the word again: its kanji now say "You have it", so it gets a new request ID and a second word card. Spec 0010 accepts this.
- ⚪ `apps/web/src/screens/NewCardForm.tsx:118`, "and its new kanji" also shows when the API skipped every `LEARN` because each kanji already had a card. It follows AC-11 as written.
- ⚪ `apps/api/internal/dictionary/application/services/split_check_service.go:68`, with words loaded but no kanji, the check says "no dictionary is loaded", which points at the wrong file.
- ⚪ `apps/api/internal/interfaces/graphql/mapper/card.go:45`, the default branch maps any other value to `KanjiChoiceKnown`. A new enum value would silently mean "I know it"; map `KNOWN` explicitly.
- ⚪ `apps/web/src/edrdg.ts:3`, the spec says to check the KANJIDIC project link before publishing. I did not check it, and `verify.md` has no step for it.

## Strengths

- The save is safe under concurrency: the word goes in first so a repeat stops early, `ON CONFLICT DO UPDATE` locks each kanji row, and the claims always run in one order. The integration test saves words with shared kanji in opposite order at the same moment.
- Search reads words and kanji in one repeatable read, read only transaction, so a load can't mix two versions.
- The kanji load deletes and inserts in one transaction, so a cut off, old or small file leaves the old kanji working, and the words are never touched.
- The kanji statuses come only from the user in the token, and a test with two users proves it. A failed status query is an error and never makes every kanji look new.
- `SplitReading` is pure, remembers results by position, and returns nothing on a tie instead of guessing.
- The migrations only add, and the old API keeps working because sqlc lists its columns.

## Test coverage

Strong. Domain table tests cover the splitting and the kanji rules, integration tests cover ordering, repeats, concurrency and rollback against Postgres, router tests cover prices and isolation between users, and web tests cover the form states. Gaps tied to the findings: no test sends an empty payload to `download`, none bounds the cost of many `createCard` aliases, and none loads a file whose kanji have no readings. The `LoadKanji` output has not been run with `test-state` (already listed in `verify.md`).

Commands run: `go build`, `go vet`, `gofmt -l`, the unit tests, the Postgres, `dbadmin`, API end to end and `cmd` tests, the web tests (637 passed), the web lint and the web typecheck all passed. `golangci-lint` did not run, because only version 1 is installed here. The Playwright browser test, `govulncheck` and the full dictionary split check (AC-17) were not run. I did not judge the quality of the splits on the full dictionary.
