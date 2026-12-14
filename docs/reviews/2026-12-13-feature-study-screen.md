# Review, feature/study-screen, 2026-12-13

**Reviewed by**: Sonnet 5.5 (author on a different model)
**Scope**: 4 files, uncommitted changes on top of merge base 802c653 (`App.tsx`, `api/types.ts`, `DecksScreen.tsx`, new `StudyScreen.tsx`)
**Verdict**: Approve with nits

## Summary
You added a Study screen that loads `dueCards` then `newCards` in one request, shows the front, reveals the back, sends `answerCard` and moves to the next card. It refetches on `CONFLICT`, returns to sign in on `UNAUTHENTICATED`, and shows a "done" state when the queue is empty. The code is small, follows the sibling screens, and handles the async edges well (cancelled effect, disabled buttons, keyed card component). I found no blockers or majors. The points below are about queue order past one page, one dead end on a deleted card, and a comment that promises more than the server delivers. I did not run anything; the gate you described (tsc, build, eslint, manual verify) is your signal here.

## Minor
### 🟡 With more than 20 due cards, new cards jump ahead of the rest of the due ones, `apps/web/src/screens/StudyScreen.tsx:67`
**Problem**: The queue is built as the first 20 due cards followed by the first 20 new cards. If you have 35 due cards, you study 20 due, then 20 new, and only after that does the refetch bring the other 15 due cards.
**Why it matters**: The slice says "dueCards first, then newCards". With a real backlog (the normal state for a spaced repetition app after a few days away) overdue reviews wait behind new material, and overdue reviews are the ones whose recall is fading. This is the cursor pagination concept: a page is a window, not the whole list, so a queue built from two windows is only ordered inside each window.
**Suggested fix**: Pick one. Either build the queue from the due page only while `dueCards.pageInfo.hasNextPage` is true (and add new cards only when the due list is fully consumed), or request the maximum page of 50 and accept the same limit later. The first option keeps your "always refetch the first page" idea and needs `pageInfo { hasNextPage }` in the query.

### 🟡 A card deleted elsewhere traps you on an error you cannot clear, `apps/web/src/screens/StudyScreen.tsx:179`
**Problem**: Any error other than `UNAUTHENTICATED` and `CONFLICT` shows "Couldn't save your answer" and keeps the same card for a retry. If the card was deleted in another tab, the answer returns `NOT_FOUND` every time.
**Why it matters**: Retrying can never work, and the queue never advances. The only way out is the Back button, and coming back loads the same stale view only if you reopen it, so the user sees a confusing loop first.
**Suggested fix**: Treat `NOT_FOUND` like `CONFLICT`: the card you hold no longer matches the server, so refetch the queue (with a short notice). Keep the retry path for network and server errors only.

### 🟡 The conflict comment promises more than the server checks, `apps/web/src/screens/StudyScreen.tsx:94`
**Problem**: The comment says the server rejects an answer "because the card was answered somewhere else since we loaded it". I traced the server and that is only partly true. `answerCard` carries no version, and `ReviewService.Answer` reads the stored schedule at request time. For a card that already has a schedule, a stale tab simply gets the newer schedule as its starting point, so the second answer succeeds. The compare and set in `repository.go` only protects two requests that overlap on the server. The one stale case that does conflict is a brand new card (the insert finds the row already there). This confirms your point (b).
**Why it matters**: In practice the `CONFLICT` branch fires for new cards answered twice or for requests that truly race, not for "I studied on my phone and my laptop tab is old". A future reader will believe the stale tab case is protected and will not look for the gap. This is optimistic concurrency seen from the client: the check only works if the client sends the version it saw.
**Suggested fix**: Reword the comment to say what is guaranteed today. Record the gap in `docs/known-gaps.md` (the owner can decide if it belongs there). The real fix is a contract change, for example an optional `lastReview` or version in `AnswerCardInput` that the service compares before scheduling. That changes the public API, so it is a decision for you and an ADR update, not part of this slice.

### 🟡 A lost response turns your own save into a "conflict" notice, `apps/web/src/screens/StudyScreen.tsx:177`
**Problem**: If the answer is saved but the response never arrives (network drop), you see "Couldn't save your answer" and the card stays. When you press the rating again, the server reads the fresh schedule. For a new card this returns `CONFLICT`, and the notice shows the server's message, which tells you to reload the card even though the client just did. This extends your point (a).
**Why it matters**: The first answer was recorded, so the screen is lying about the result and the second message blames something that did not happen. It is the idempotency problem: a retry after an unknown outcome cannot tell "not saved" from "saved".
**Suggested fix**: For the notice, write your own client text on `CONFLICT` (for example "This card changed since you loaded it. Your queue was refreshed.") instead of echoing `err.message`. Do not change the server message; the `extensions.code` values are contract, and the message text is a separate matter you can discuss later.

## Nits
- ⚪ `apps/web/src/screens/StudyScreen.tsx:111`, a `role="status"` region that appears together with its text is often not announced by screen readers. Render the empty `<p role="status">` always and fill it, if you care about this.
- ⚪ `apps/web/src/screens/StudyScreen.tsx:210`, the button you click is disabled while saving, so focus drops to the page. After an error the buttons come back but focus does not. Moving focus back to the group or the error text would match what you did for reveal.
- ⚪ `apps/web/src/screens/StudyScreen.tsx:24`, `PAGE_SIZE = 20` mirrors the server default and the server allows up to 50. A short comment saying why 20 would help the next reader.
- ⚪ `apps/web/src/screens/StudyScreen.tsx:26`, the `Page` type lives in the screen while `ScheduledCard` lives in `api/types.ts`. Moving it next to its sibling keeps types in one place.

## Strengths
- The effect has a `cancelled` flag, a stable `onUnauthenticated` dependency and the same Load state union as the sibling screens, so a late response cannot overwrite a newer one and the pattern is familiar.
- Always refetching the first page instead of holding an `endCursor` is the right call for a queue whose members leave the list as you answer, and the comment explains the Again case clearly.
- `key={card.id}` resets reveal and error state for each card without extra code, the answer buttons are disabled while saving, and non conflict errors keep the card so a retry is possible.
- `UNAUTHENTICATED` returns to sign in from both the load and the answer path, as the project requires.

## Test coverage
None by design for `apps/web`; the gate is `tsc -b`, `vite build`, `eslint .` and the manual run, plus `/check verify` against the real stack (including a real CONFLICT). The runtime shapes that types cannot prove are the two lists in one response and the error codes; verify showed both. Two paths the manual loop probably did not hit, worth one manual try: more than 20 due cards (queue order), and answering a card deleted in another tab.
