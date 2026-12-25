# 0005. A Today page that says what to do now

**Date**: 2026-12-25
**Status**: In Progress

## Summary

Tora opens on a new page called Today. It says in one sentence where you stand, offers one next step, and shows three numbers: due now, new left today and answers today. When nothing is ready, it says when the next card comes back. The API gains two values for this. The header drops its study counts and shows only how many cards are ready, next to Study, on the pages about decks.

This spec covers scope feature 12. It replaces these earlier rules:

| Earlier rule | What changes |
|---|---|
| [Spec 0002](../0002-web-pages-and-data-layer/index.md), AC-4: the header shows the study counts, and `/` leads to the decks | `/` is Today, and the header shows one number (AC-1, AC-11, AC-12) |
| Spec 0002, AC-10: the header replaces failed counts with an error | Today does this. The header shows no error (AC-9, AC-12) |
| [Spec 0003](../0003-study-session/index.md), AC-6: the study summary links to your decks | It links to Today (AC-13) |
| Spec 0003, AC-15: every page but Study shows the counts in the header | The header number is hidden on Study and on Today (AC-11) |
| [Spec 0004](../0004-browser-test/index.md): the browser test opens Study from the decks, and checks accessibility in five states | It opens Study from Today, and checks Today as a sixth state (AC-15) |

## Requirements

**User stories**:
- As the learner, I want to open Tora and know at once what to do, so that I start studying without thinking.
- As the learner, I want to know when the next card comes back, so that I know whether to wait or to stop.
- As a new user, I want to be led to my first deck and card, so that an empty app isn't a dead end.

**Acceptance criteria**:
- **AC-1**: `/` shows a page titled "Today", with a message, then the action and the three numbers that its state has (see the state table). Signing in at `/` and signing out both lead there. Changing to this page moves focus to its `h1`.
- **AC-2**: When cards are ready, the message is "20 cards are ready." or "1 card is ready.", and the main action is **Study**, which opens `/study`. Ready means `dueNow + newLeftToday`.
- **AC-3**: With no decks, the main action is **Create your first deck**, which opens the Decks page.
- **AC-4**: With decks but no cards, the main action leads to adding one. With one deck it opens that deck. With several it opens the Decks page.
- **AC-5**: Waiting means that nothing is ready and the next card is due within one hour. The message is "Next card in about 8 minutes." and stays current while the page is open. The action is a plain **Add cards** link.
- **AC-6**: When the next card's time comes, the open page loads the counts again by itself. The Study action appears, a screen reader hears it, and focus doesn't move. If that load fails, AC-9 applies.
- **AC-7**: Done means that nothing is ready and nothing is due within one hour. The message says "You're done for now." and when the next card comes: "Next card at 18:40.", "Next card tomorrow." or "Next card in 3 days." The action is a plain **Add cards** link.
- **AC-8**: If you are done but the daily limit holds back new cards, the page also says how many wait and when the limit resets, in your local time.
- **AC-9**: If the counts fail to load, first or later, Today shows the reason, **Try again** and a plain **Study** link. It shows no old numbers. Try again works with only the keyboard, and sends one request for two quick presses.
- **AC-10**: The counts update when you open the page and when you come back to the tab.
- **AC-11**: The header links to Today, Decks and Study, and marks the current one. It shows the ready number as "Study (12)", except on Today and Study. The full counts are gone from it.
- **AC-12**: The header shows plain "Study" when the number is zero, still loading or failed to load. It never shows an error.
- **AC-13**: The Decks page no longer has "Study now". The study summary links "Back to Today" instead of "Your decks".
- **AC-14**: `studyStats` returns the seconds until the next card is due and until the daily limit resets, both from the server's clock. A wrong device clock doesn't change the minutes shown. Only the signed in user's cards count.
- **AC-15**: Today works on a 375px wide screen without sideways scrolling, and meets WCAG 2.2 AA in light and dark. The browser test studies from Today and checks its accessibility.

**Out of scope**: streaks, charts, history, cards by state, studying one deck, the exact time on the Study page, and restyling other pages.

## Decision

**Chosen option**: Option 1: a page at `/` that works out its state from the two queries that exist, with two new values in `studyStats`.

The API says what is true and how long until it changes. One set of pure functions in the web client turns that into a state, a message and an action.

**Implementation skills**: `react-router-data-mode` (`remix-run/agent-skills`, `.claude/skills/react-router-data-mode/`), only for links, `useMatch` and the index route. `playwright-best-practices` (`currents-dev/playwright-best-practices-skill`, `.claude/skills/playwright-best-practices/`), only for the browser test. Specs 0002 and 0004 override parts of both.

## Rationale

Reasoning and options: see [rationale.md](rationale.md).

## Feature design

### Files

| File | Change |
|---|---|
| `apps/api/sql/queries/reviews.sql` | `GetStudyStats` also returns `next_due` |
| `apps/api/internal/review/domain/` | The two new values, and when a study day ends |
| `apps/api/internal/review/application/services/study_stats.go` | Records the moment of the counts |
| `apps/api/internal/interfaces/graphql/schema/`, `mapper/` | The two new fields |
| `apps/web/src/screens/TodayScreen.tsx`, `TodayScreen.module.css` | New: the page |
| `apps/web/src/screens/today.ts` | New: pure functions for the state, the messages and the next change. `now` is a parameter |
| `apps/web/src/components/ButtonLink.tsx` | New: a `Link` that looks like `Button`, `primary` or `plain`, using the styles in `Button.module.css` |
| `apps/web/src/layout/ReadyCount.tsx` | New: the header number |
| `apps/web/src/layout/Header.tsx`, `routes.tsx` | The new links, the page at `/`, and when counts refresh |
| `apps/web/src/screens/DecksScreen.tsx`, `StudySummary.tsx` | The links in AC-13 |
| `apps/web/src/StudyStatsBar.tsx` and its test | Removed. Move its failure rules and their tests to Today |

### Data model sketch

No table, column, index or migration changes. The new value reads `card_schedules.due`, and `idx_card_schedules_user_id_due` already exists.

`domain.StudyStats` gains two fields:

| Field | Type | Meaning |
|---|---|---|
| `At` | `time.Time` | The moment the counts describe. The service sets it from the same clock reading it passes to the repository |
| `NextDue` | `time.Time` | The earliest `due` after `At` among the user's studied cards, in any state. The zero time means none |

- Two methods return whole seconds, rounded **up**, so the page never asks too early. One is for the next card, and also says when there is none. The other is for the reset, which is the start of the next UTC day.
- Put the end of the study day next to `StartOfDay`, so the day rule stays in one file.
- In SQL: `(min(own.due) FILTER (WHERE own.due > @now))::timestamptz AS next_due`, in the subquery that counts `due_now`. The two conditions are opposites, so each card is either due or a candidate for next. Without the cast, sqlc can't tell the type.

### API surface

No new operation. The change only adds fields, so older web versions keep working.

| Operation | Key inputs | Key outputs | Auth | Key errors |
|---|---|---|---|---|
| `studyStats` | none | As today, plus `nextDueInSeconds: Int` and `newCardsResetInSeconds: Int!` | bearer | `UNAUTHENTICATED` |
| `decks` | none | Unchanged: `id`, `name`, `cardCount` | bearer | `UNAUTHENTICATED` |

- `nextDueInSeconds` is null when no studied card is due later. A card due now counts in `dueNow`, never here, so the value is at least 1.
- `newCardsResetInSeconds` is from 1 to 86,400.
- Cap `nextDueInSeconds` at the largest 32 bit number in the mapper. FSRS can plan a card up to 100 years ahead, which is over that limit, and `ToGraphQLCount` would then fail the whole query.
- Describe both fields in the schema, including what null means.

### State transitions

Today picks its state from top to bottom. The first match wins. *Total* is the sum of `cardsByState`.

| # | State | When | Message | Action |
|---|---|---|---|---|
| 1 | Failed | The counts failed, even if older ones are cached | "Couldn't load your counts: " and the reason | **Try again**, and a plain **Study** link |
| 2 | Loading | No counts yet | "Loading your counts…" | None |
| 3 | Ready | `dueNow + newLeftToday` is above zero | "20 cards are ready." | **Study**, primary, to `/study` |
| 4 | Loading | Total is zero, and the decks are still loading | "Loading your counts…" | None |
| 5 | No decks | Total is zero, and the deck list is empty | "You have no decks yet." | **Create your first deck**, primary, to `/decks` |
| 6 | No cards | Total is zero, with one deck | "Kana has no cards yet." | **Add cards to Kana**, primary, to that deck |
| 7 | No cards | Total is zero, with several decks | "Your decks have no cards yet." | **Choose a deck**, primary, to `/decks` |
| 8 | No cards | Total is zero, and the decks failed with none cached | "You have no cards yet." | **Go to your decks**, primary, to `/decks` |
| 9 | Waiting | The next card is due within one hour, one hour included | "Next card in about 8 minutes." | **Add cards**, plain, to `/decks` |
| 10 | Done | None of these | "You're done for now." and the sentences below | **Add cards**, plain, to `/decks` |

- The decks matter only when the total is zero. In every other state, ignore whether they loaded. Load both queries at the same time.
- Show the three numbers in Ready, Waiting and Done. Everywhere else they would be zeros or unknown.
- If a refresh of the decks failed but older decks are cached, use those.

**What Done adds**, in this order, each only when it applies:
1. The next card, if there is one. Compare local calendar dates: on the same day "Next card at 18:40.", on the next day "Next card tomorrow.", later "Next card in 3 days."
2. New cards held back, if `cardsByState.new` is above zero: "30 more new cards wait. The daily limit resets at 21:00." For one: "1 more new card waits." If the reset falls on the next local day, say "resets tomorrow at 09:00".

### Time on the page

- Each time is `dataUpdatedAt` (when the reply arrived, on the device's clock) plus the seconds from the server. Work with that difference, never with a date from the server. This is why a wrong device clock doesn't matter for the minutes.
- `now` is the later of the page's clock and `dataUpdatedAt`, as on the Study page.
- For Waiting, use `waitingText` and `nextTextChange` from `studySession.ts`. "Next card in less than a minute." also stays while the page loads the new counts.
- Use **one timer**, only in Waiting and Done. Set it for the earliest of these still to come: the next change of the minutes (in Waiting), the next card, and the reset (in Done).
- **Never set the timer for more than one minute.** When it fires, read the clock and set it again. This only renders the text again, and sends nothing. So "tomorrow" after midnight, and the change from Done to Waiting, are at most a minute late. It also avoids a trap: `setTimeout` fires at once for a wait over about 24 days, and a card can be months away.
- When the timer fires and the next card's time or the reset has passed since the counts arrived, refresh the counts, once.
- Don't add a listener for coming back to the tab. TanStack Query already loads the counts again then, and a new reply sets a new timer.
- Format times with `Intl.DateTimeFormat`, using the device's language and time zone.

### The page

- **Design source:** the existing Paper style, with the "action first" layout chosen from three sketches. There is no design file.
- **Order:** the `h1` "Today", the message (larger than body text), the action, a line, then the numbers.

```text
Today

20 cards are ready.

+--------------------------+
|          Study           |
+--------------------------+

----------------------------
Due now   New left   Answers
          today      today
12        8          31
```

- The numbers are a `<dl>` in a row of three equal columns, like the tally in `StudySummary`. The labels are "Due now", "New left today" and "Answers today". The last one isn't "Reviewed today", because a card answered three times counts three times.
- The action is at least `--target-size` high, and as wide as the page on a narrow screen. A long deck name wraps.
- Use only the tokens in `tokens.css`. No images, no icons and no new font.

### Focus and announcements

- Render the action in states 3 to 10 as **one `ButtonLink` in the same place, without a `key`**. React then keeps the same element when Waiting becomes Ready, so focus on it isn't lost.
- Keep one visually hidden `role="status"` on the page from the start. When any other state becomes Ready after the page appeared, set it to the Ready message. This includes a page that opened on cached counts, and one that failed in between. The first load isn't such a change. Leave it empty otherwise, also when the number changes while the page stays Ready. The minutes are never announced.
- Keep these rules from `StudyStatsBar`: the error uses `role="alert"`, and stays during a refresh you didn't ask for. An error from before you opened the page doesn't show: the page is Loading until the new reply. While Try again loads, the button stays in place with `aria-disabled`, and "Loading your counts…" shows as a status. A second failure is announced again. When the counts arrive and focus is free, focus moves to the message.
- **Try again** is a plain `Button`. The Study link beside it stays while it loads.
- When a change of state removes the element that has focus, move focus to the message. For example, the timer's refresh fails while you are on **Add cards**, or a later refresh works while you are on **Try again**. If focus was anywhere else, don't move it.

### Header and routes

- The links are Tora, Today, Decks and Study, then Sign out. Tora and Today both go to `/`. Only Today is marked as current. Its `NavLink` needs `end`, or it would be marked on every page.
- `ReadyCount` sits inside the Study link and calls `useStudyStats` itself, so the header loads nothing where the number is hidden. It shows on every page except `/` and `/study`, including "Page not found".
- Hide the number when there are no counts yet, when it is zero, or when `isError` is true, even if older counts are cached. Keep it while a refresh runs in the background, or it would blink on each page change.
- A screen reader hears "Study, 12 cards ready", or "Study, 1 card ready". Hide "(12)" from it, and add the words in visually hidden text. It isn't a live region.
- The index route renders `TodayScreen` instead of redirecting. `useOnPageChange` skips `/` today because it only redirected. **Remove that exception**, or focus never moves to Today's `h1`.
- Render `RefreshCountsOnPageChange` only where the header shows the number. On `/` and `/study` the page itself mounts the query, which already loads fresh counts, and doing both would ask twice.
- `signOut` keeps going to `/`. The link on "Page not found" still goes to the decks.

### Value sourcing

| Action | Value produced or displayed | Source |
|---|---|---|
| Today, header | Cards ready | `studyStats.dueNow + newLeftToday` |
| Today | Due now, new left today, answers today | `dueNow`, `newLeftToday`, `reviewedToday` |
| Today | Whether you own any card | The sum of `studyStats.cardsByState` |
| Today | Whether you own a deck, and the only deck's name and ID | `decks` |
| Today | When the next card is due | `dataUpdatedAt` plus `nextDueInSeconds` |
| Today | Waiting or Done | The next card's time minus `now`, against one hour, a constant in `today.ts` |
| Today | "Tomorrow", "in 3 days" and clock times | That time, in the device's time zone and language |
| Today | New cards held back | `cardsByState.new`, because `newLeftToday` is zero in Done |
| Today | When the daily limit resets | `dataUpdatedAt` plus `newCardsResetInSeconds` |
| `studyStats` | `nextDueInSeconds` | The earliest `card_schedules.due` after now, minus now, both on the API's `Clock` |
| `studyStats` | `newCardsResetInSeconds` | The start of the next UTC day, from `review/domain`, minus the same now |

### Key invariants

- Every state except Loading offers a next step, and only one action is ever `primary`.
- Today never says you are done while its counts show a ready card or one due within the hour.
- A card is in `dueNow` or can be the next card, never both.
- The rule for what a day is exists only in the review domain.
- All of `studyStats` describes one moment: one clock reading and one SQL statement.

### Security model

- `studyStats` keeps its sign in check, and filters by the user ID from the token. `next_due` comes from a subquery that already filters by it.
- Deck names are shown as text, never as HTML.
- No new personal data and no compliance scope.

### Critical test scenarios

API:
- The next card is the earliest one due later, in any state. One due exactly now isn't it, and another user's earlier card is ignored, verifies **AC-14**
- No studied cards, and only due cards: `nextDueInSeconds` is null, verifies **AC-14**
- Half a second before the due time gives 1, and 100 years gives the cap, not an error, verifies **AC-14**
- The reset at midnight UTC is 86,400, and one second before it is 1, verifies **AC-14**
- In the full loop test, the value is 1 just before the card is due and null once it is, verifies **AC-14**

Web:
- Each row of the state table, with its message, link and numbers, verifies **AC-2** to **AC-5**, **AC-7**, **AC-9**
- Due in exactly one hour is Waiting. One second more is Done, verifies **AC-5**, **AC-7**
- The device clock is one hour wrong: the minutes are still right, verifies **AC-14**. Check this by hand (`verify.md`): in a unit test the page and the test share one clock, so it can't fail
- Time passes to the next card: one request is sent, Study appears, the status speaks once, and focus stays on the action, verifies **AC-6**
- The next card is 60 days away: no request is sent by itself in the first hour, verifies **AC-7**
- The timer's refresh fails with focus on Add cards: focus goes to the message. The next refresh works: Ready is announced, verifies **AC-6**, **AC-9**
- In Done, local midnight passes: within a minute "tomorrow" becomes a time, and no request is sent, verifies **AC-7**
- Same day, next day and three days, across a local midnight and a clock change, verifies **AC-7**
- Held back cards, with the reset today and tomorrow in local time, verifies **AC-8**
- The first load fails, and a later refresh fails: no old number shows. Try again by keyboard, twice quickly, sends one request, and focus moves to the message, verifies **AC-9**
- The decks fail while cards are ready: nothing on the page changes, verifies **AC-2**
- Return to the tab: the counts load again, verifies **AC-10**
- Go from Decks to Today, to Study and back: each step asks for the counts once, and focus lands on the `h1`, verifies **AC-1**, **AC-10**
- The header on each page, with the number at 12, at 1, at zero, loading, refreshing, and failed with older counts cached, verifies **AC-11**, **AC-12**
- Signed out at `/`: only the sign in form shows, and nothing is requested, verifies **AC-1**
- The browser test signs in, checks Decks, opens Today, checks its accessibility in both modes, and studies from there, verifies **AC-13**, **AC-15**

## Build plan

The order follows Tracer Bullet: one ready state from the database to the page first, then the other states, then the header.

**Slice 1: one thread, from the database to the page**
1. [x] Add `next_due` to `GetStudyStats`, run `sqlc generate`, and add the domain fields and methods with their tests, satisfies **AC-14**
2. [x] Add the two schema fields and the mapping with its cap, run `go tool gqlgen generate`, and extend the integration and full loop tests, satisfies **AC-14**
3. [x] Ask for the new fields in `StudyStats`, run `pnpm codegen`, and add `ButtonLink` and `TodayScreen` at `/` with Loading, Ready and the numbers. Add the Today link, and fix the focus exception, satisfies **AC-1**, **AC-2**, **AC-10**

**Slice 2: every state**

4. [x] Write `today.ts` with its tests, then add No decks, No cards, Waiting and Done, satisfies **AC-3**, **AC-4**, **AC-5**, **AC-7**, **AC-8**
5. [x] Add the timer, the refresh when a time passes, and the announcement, satisfies **AC-5**, **AC-6**
6. [x] Move the failure rules and their tests from `StudyStatsBar` to Today, satisfies **AC-9**

**Slice 3: the rest of the app**

7. [x] Replace the header counts with `ReadyCount`, limit `RefreshCountsOnPageChange`, and delete `StudyStatsBar`, satisfies **AC-11**, **AC-12**
8. [x] Change the links on the Decks page and the study summary, satisfies **AC-13**
9. [x] Update the browser test, then check the page at 375px, at 200% zoom and with only the keyboard, satisfies **AC-13**, **AC-15**
10. [x] Add the two values to the `studyStats` rules in `docs/adrs/review-scheduling.md`, and update the file table in `apps/web/README.md`, satisfies **AC-14**

## Consequences

**Positive**:
- Tora opens on an answer, not on a list.
- The header can no longer fail, and it loads nothing on Today and Study.
- The API can now tell any client when to come back, also after a reload.

**Negative / tradeoffs**:
- The feature is no longer web only, as the scope planned. It changes SQL, the domain, the schema and three sets of generated files.
- Many web tests name "Study now", "Your decks" or the counts in the header, and must change.
- Going back to an earlier API version while the new web app is live breaks every page that asks for `studyStats`: Today shows its error, and Study and the header lose their numbers. Studying still works. Undo the web app too.
- On Decks pages, you can't tell "nothing ready" from "failed to load".
- After a reload, Today gives an exact time and Study doesn't.
- In Ready, the numbers can grow old on a page left open and visible. They update when you return or change page.

**Neutral**:
- Today and Tora lead to the same place.
- `/` stops redirecting. Old bookmarks to `/decks` still work.
- Today sends the `decks` query on each visit, though it needs it only for new users. The Decks page then opens at once.

## Follow-up

- [ ] Use `nextDueInSeconds` on the Study page after a reload. It is already in the scope's Deferred list as "Exact return time after a reload", and needs only web work now
- [ ] After the build, `apps/web/AGENTS.md` needs updates: the header's role, the new files, and that Today also uses the Paper controls. `/sync` owns this
- [ ] A time zone per user would make the reset match your own midnight. It stays in `docs/known-gaps.md`, and Today needs no change when it comes
