# Review, `feature/words-that-share-a-kanji`, 2026-12-30

**Reviewed by**: claude-sonnet-5-6 (author on Claude Opus 5.6)
**Scope**: 68 files, `git diff 7896431 HEAD` (the 7 commits of the feature, generated code not read line by line)
**Verdict**: Approve with nits

## Summary
This change adds a page for each kanji and a list of all your kanji, through two queries that only read. The quality is high: user filtering, the context boundaries, the shared reading logic and the cache handling all held up when I checked them. I found no blockers or majors. There is one small interface problem, where a hint asks you to do something that is sometimes impossible, and two nits.

## Minor
### 🟡 The hint about the first story shows when you can't follow it, `apps/web/src/screens/KanjiScreen.tsx:82`
**Problem**: The hint "To write the first story for a reading, use the Stories link of a word with that reading." depends only on `hasWords(page)`, so it also counts `otherWords`. Two cases make it wrong. First, without kanji data every word is under "Your words", and no word has a reading. Second, with kanji data, all your words with the kanji may be in "Other words" (for example your only word with 今 is 今日).
**Why it matters**: There is no word "with that reading" to pick. If you follow a Stories link anyway, `readingsIn` finds no reading for that word, so its Stories page offers no new reading story for this kanji. You end up looking for a box that isn't there.
**Suggested fix**: Show the hint only when at least one group in `readings` has words, and add a test for a page with only `otherWords`. AC-8 of spec 0013 says "With words", so you may want to adjust that sentence in the spec too.

## Nits
- ⚪ `apps/api/internal/card/domain/kanji.go:269`, every rune in the Han script counts as a kanji, so the common placeholder 〇 (U+3007, as in 〇〇さん) gets its own tile in your list and its own page. CJK compatibility ideographs and Kangxi radicals pasted from a PDF also become separate tiles without a meaning. This rule existed before the feature, but the list now makes it visible. If you change it, change `apps/api/internal/story/domain/page.go:40` in the same way, or a tile could link to "Page not found".
- ⚪ `apps/api/internal/platform/server/router.go:82`, the comment says "four fit in one request, or one with every field". That is true for `kanjiPage`, but a `myKanji` with every field costs 251, so four of those fit too (1,004 of 1,050). You could make the comment name the page.

## Strengths
- `readingsIn` is now the single place that decides the reading of a kanji in a word, and `TestExplainKanji_AgreesWithExplainWord` compares both paths, including rendaku, the repeat mark, irregular readings and stored sounds. This is a solid way to keep AC-17 true.
- The number of queries stays fixed: decks, cards and stored readings are read in batches, and the dictionary is read once. Deck IDs come only from the authenticated user, so there is no ID to probe (IDOR).
- `strpos` with a bound parameter, after a check for exactly one Han rune, avoids both injection and `LIKE` wildcard surprises.
- The AC-19 web tests cover slow replies, lost replies, refused changes and pages that are already open, which is where cache bugs usually hide.

## Test coverage
Coverage is good across domain, services, adapters, the GraphQL price limits, the HTTP flow and both screens. The untested case I found is the hint on a page whose words are all in `otherWords`. I saw no test that ties the counting rule of the card context to the accepting rule of the story context, which matters only if one of them changes.

Checks I ran:
- `go build ./... && go vet ./...` in `apps/api`: passed.
- `go test $(go list ./... | grep -vE 'persistence/postgres|platform/dbadmin|test/e2e')` in `apps/api`: passed.
- `pnpm test` in `apps/web`: 34 files, 773 tests passed.
- `pnpm lint` in `apps/web`: no errors reported.
- A temporary timing test for `SplitReading`, added with `go test -overlay` from a scratch folder, on long fronts and readings: the slowest case took about 4 ms for one word, so I did not report the splitting cost.

I did not run the Postgres integration tests, `test/e2e`, the Playwright test, `golangci-lint` or the code generators.
