# Review, feature/write-your-stories, 2026-12-29

**Reviewed by**: Claude Sonnet (author on Claude Opus 5.6)
**Scope**: 83 files, feature/write-your-stories vs origin/main (merge base aa18ed6), including untracked files
**Verdict**: Changes requested

## Summary

The change adds the Stories page: a new `story` context, the dictionary reading behind each sound, three GraphQL operations and the web page with its editors and leave dialog. Quality is high, and I found no problem with ownership, concurrent saves, error kinds, context boundaries or the migration. One path in the web page crashes and loses every unsaved story, and it should be fixed before merge.

## Major

### 🟠 Opening a box on a kanji that the page no longer has crashes and loses all drafts, `apps/web/src/screens/openStories.ts:25`
**Problem**: While a box is open, `withOpenStories` keeps a kanji that the new data dropped, and that row still renders "Meaning" with a "Write a story" button (`StoriesScreen.tsx`, the `Kanji` component). The button calls `edit`, which passes the server data, not the rows on screen, to `openStory` (`StoriesScreen.tsx:55`). There `page.kanji.findIndex` returns `-1`, `kanji` is `undefined`, and `kanji.readings` throws a `TypeError`. It throws inside the `setOpen` updater, so it happens during render.
**Why it matters**: To reproduce: open a box for 紙 as かみ and type, change the front of that card in another tab so it has no 紙, come back (the page refetches on focus), then press "Write a story for the meaning of 紙". The page breaks and every open draft is gone. This is the loss that AC-11 and AC-14 and the "an open box stays" rule exist to prevent. I ran `openStory` with that data in Node and got `TypeError: Cannot read properties of undefined (reading 'readings')`. I did not run it in a browser.
**Suggested fix**: Don't offer to open a new box on a row that the page no longer has (the API would refuse the save anyway), and make `openStory` safe when the kanji is missing. Extend the test "stays, in its place, when the page no longer has its kanji" to check that no such button exists or that pressing it keeps the draft.

## Nits

- ⚪ `apps/api/internal/story/domain/story.go:25`, "load the page again" asks for a reload, which drops the text in the box. Say to copy the text first, or to press Cancel (which already fetches the page again).
- ⚪ `apps/web/src/api/stories.ts:75`, after a lost reply the other pages are forgotten, but the current one is not refreshed. If you then choose Leave instead of Cancel, coming back shows the old text until the fetch ends, and a box opened in that moment starts from it.
- ⚪ `apps/web/src/screens/StoryEditor.tsx`, nothing shows the limit of 1,000 characters until a save is refused. A counter or a hint would help. The spec does not ask for one.
- ⚪ `AGENTS.md`, the list of bounded contexts does not have `story` yet. The spec leaves this to `/sync`, and `apps/web/AGENTS.md` (`useSendKeys`, `useAnnounced`, the new screens) should go with it.

## Strengths

- Ownership is checked before any story is read or written, the user ID comes only from the token, another user's card looks like a missing one, and a test proves that no repository call happens before the check. All three operations are in `assertHidden`.
- Saves are single upserts and deletes, so a repeat is safe and no lost update or request ID question arises. A card deleted between check and insert becomes "card not found".
- The server stores a kanji story only for a subject that the page shows, so the stored readings stay the ones the dictionary chose, while removal stays repeatable.
- The bound on candidate length in `SplitReading` keeps the worst case small: 1,000 repeated kanji with 1,000 kana took about 4.5 ms and 3.4 MB in a benchmark I ran on a copy of the module.
- The web side handles the hard cache cases: other pages are forgotten after a save, open boxes survive a refresh or a deleted card, and the leave question covers links, Back and reload but not an expired session.

## Test coverage

Strong. Domain table tests cover the base readings and story rules, service tests use fakes and assert what must not be written, integration tests cover saves at the same moment and card deletion, router tests cover prices and malformed IDs, and many web tests cover saving, caching, open boxes and leaving, with a keyboard browser test on a phone width. The gap tied to the finding: no test presses a button on a kanji row that the page has lost.

Commands run: `go build`, `go vet`, `gofmt -l` (clean), the API unit tests (all passed), `tsc --noEmit` for the app, node and e2e configs, `pnpm lint` and `pnpm test` (699 passed). A Node script confirmed the crash, and a Go benchmark measured `SplitReading`; both ran in the scratchpad. `golangci-lint` did not run, because only version 1 is installed here. Not run: the Postgres integration tests (including the new repository tests and the API end to end test), the Playwright browser test, `govulncheck`, and the code generators, so I did not check for codegen drift.
