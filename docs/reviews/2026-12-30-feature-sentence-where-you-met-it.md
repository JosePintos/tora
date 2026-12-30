# Review, feature/sentence-where-you-met-it, 2026-12-30

**Reviewed by**: Claude Sonnet 5.6 (author on Claude Opus 5.6)
**Scope**: 58 files (52 tracked, 6 untracked), branch vs main (merge base e28b6d1, all uncommitted)
**Verdict**: Approve with nits

## Summary
The change adds an optional sentence to a word's card, from a new column through the domain, API and card form to the Study answer, and raises the query cost limit and four fixed prices with it. It follows spec 0014 closely and keeps the layering, ownership checks and lost update protection that the reading already had. I found no blockers or majors. There is one small tracking gap and a few optional points.

## Minor
### 🟡 The null character bug in front and back is not listed in known gaps, `apps/api/internal/card/domain/card.go:131`
**Problem**: `cleanSides` does not refuse a null character, so `createCard` or `updateCard` with `\u0000` in `front` or `back` passes the domain and Postgres refuses it. The client gets `INTERNAL_SERVER_ERROR` instead of `BAD_USER_INPUT`. This bug is older than this change, and the sentence handles the case correctly. It is written down only under "Follow-up" in spec 0014, and `docs/known-gaps.md` mentions the null character only for `register`.
**Why it matters**: `AGENTS.md` puts acknowledged problems in `docs/known-gaps.md`. A note inside a finished spec is easy to lose, and each such request also logs an internal error that can set off your alarm.
**Suggested fix**: Add one entry to `docs/known-gaps.md`, or fix it in a separate change with a test. It could be a good small exercise for you.

## Nits
- ⚪ `apps/web/src/screens/NewCardForm.tsx:96`, a sentence of only spaces gets a different `requestId` from an empty one, although the API treats both as none. After a lost reply this could make a second card. The reading already behaves this way, so this is very unlikely to matter.
- ⚪ `apps/api/internal/card/application/services/card_service.go:84`, and the `updateCard` description in `card.graphqls`, have one line much longer than the lines around it.
- ⚪ `apps/api/internal/card/domain/card.go:29`, `MaxCardSideLength` now also limits the reading and the sentence, so a name such as `MaxCardTextLength` would say more.

## Strengths
- `COALESCE` with `sqlc.narg` keeps an unsent sentence inside the database, and the integration test loads a card, saves newer text and then saves the old copy, in both directions.
- `ports.Keep` replaces what would have been two `bool` arguments in a row, which are easy to swap.
- `useOptionalText` tracks unsure saves for each box, and the tests cover the hard sequence of a lost reply followed by a refusal.
- The new cost tests use plain numbers, so a later change to a price or the limit cannot move the expectation along with it.
- The ownership check runs before the kanji card rule, and a test shows that another user's kanji card still answers `NOT_FOUND`.
- The migration has a default, so the API version before it keeps working during a deploy.

## Test coverage
The domain rules, the service, the GraphQL layer, the cost limit and the web behaviour are covered, including refusals and the things that must not happen. Unit tests for the card packages and the server pass, and all 799 web tests pass. I read the repository and end to end tests but did not run them, because they need Postgres and change the test database. I also did not run the Playwright test, so the checks ticked in `verify.md` are not confirmed by this review. `golangci-lint` did not run, because the installed version is v1.64.8 and the config needs v2.

Generated code was checked only for consistency with its sources, by reading the diffs. I did not run codegen. I did not read `rationale.md`.
