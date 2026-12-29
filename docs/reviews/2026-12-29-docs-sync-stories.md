# Review, docs/sync-stories, 2026-12-29

**Reviewed by**: Claude Sonnet (author on Claude Opus)
**Scope**: 64 files, uncommitted (48 modified, 16 untracked)
**Verdict**: Approve with nits

## Summary
The change shows your stories under each answer in Study, and hides the stories of learned kanji behind one button and the key S. It follows spec 0012 closely. The layers are clean, ownership and user IDs are handled correctly, and the tests are strong. I found no blockers or majors. There is one browser support issue and a few small things.

## Minor
### 🟡 `AbortSignal.any` is missing in some browsers that the build targets, `apps/web/src/api/stories.ts:87`
**Problem**: `useStudyStories` calls `AbortSignal.any`. It exists from Safari 17.4, Chrome 116 and Firefox 124. `vite.config.ts` sets no build target, so Vite keeps its default, which includes older versions (Safari 16.4, Chrome 111). Vite does not add missing browser functions. Nothing else in the web app uses this function. I did not run it in an old browser.
**Why it matters**: On an older iPhone the call would throw before any request is sent. Every card would show "Couldn't load your stories.", and **Try again** could never work. Studying itself would keep working.
**Suggested fix**: Join the two signals by hand with an `AbortController`, in one small helper. Or decide which browsers Tora supports and write it down. The spec names `AbortSignal.any`, so update that line too if you change it.

## Nits
- ⚪ `apps/web/src/screens/StudyCard.module.css:81`, the comment says the padding is "at least as high as the scroll padding", but it is `3rem` against `9rem`. It means that the padding plus the bar of ratings reaches `9rem`. Say that.
- ⚪ `apps/web/src/screens/StudyCard.module.css:83`, by my arithmetic the margin on a touch phone is about 2px, because the key hints are hidden and the bar is shorter. The browser test uses only the `Desktop Chrome` profile, so it never checks that layout. A taller line or a smaller bar could let the buttons move (AC-12).
- ⚪ `apps/web/src/layout/Page.module.css:20`, `.compact` also covers the loading, empty and summary views of Study. They now push the footer below the window too, with no bar to keep in place. Cards without stories also get more bottom padding, which shows only on long cards.
- ⚪ `docs/scope/_root/scope.md:277`, `/check verify` is ticked, but the screen reader step in `docs/specs/_root/0012-stories-while-you-study/verify.md` is still open. Do that check or say that it is pending (AC-17).

## Strengths
- The learned rule is a small pure function in the `story` domain. Each context is reached through its own port, and `saveKanjiStory` does not pay for the two new reads.
- `ListStates` filters by `user_id` and the IDs come from the user's own `learner_kanji` rows. The Postgres test includes another learner's schedule for the same card.
- The web code handles the hard cases: the query key includes the round, the error line does not use `isError`, focus is kept when **Try again** goes away, and the same failure is announced again.
- The tests check behavior, not only happy paths: held key and modifiers, a late reply for the previous card, a request that hangs, and a deleted card.

## Test coverage
Coverage is good. The domain rule, both adapters, the two new service methods, the story service (including failures and the cases that must not read anything), the Postgres queries, the API over HTTP and the screen all have tests. I saw no important branch without one. Two small gaps: the touch phone layout (see the nit above), and the manual screen reader check.

Commands I ran:
- `go build ./...` and `go vet ./...` in `apps/api`: passed.
- Unit tests, `go test $(go list ./... | grep -vE 'persistence/postgres|platform/dbadmin|test/e2e')`: passed (exit 0, no failures; some results may come from the Go cache).
- `gofmt -l internal test cmd`: no files listed.
- `pnpm --filter web test`: 32 files and 722 tests passed.
- `pnpm lint:web`: passed.
- `pnpm --filter web exec tsc -b --noEmit`: no errors.

Not run: the Postgres integration tests, the Go tests in `test/e2e`, the Playwright tests, `golangci-lint` and `govulncheck`. I compared the generated files with their sources by reading them, and did not run the generators.
