# Scope: Tora MVP

A Japanese learning app built on spaced repetition. One learner adds cards, studies them on a schedule, and sees how much is left today. This scope covers the whole repo, because most slices touch both `apps/api` and `apps/web`.

**Build approach:** Tracer Bullet (one working thread through every layer first, then thicken it one slice at a time).
**Workflow:** Beta (after `/develop`, run `/check verify`, then `/test`). This is the project default level of rigor. `/architect` is the recommended first stop for a feature with a real decision, but you can skip it when you already know the build. Any feature can carry its own tag (e.g. `· GA`) to do more or less.

_These are recommendations to keep your build orderly, not requirements. Skip anything that does not fit: if you already know how to build a feature, use `/develop` and skip `/architect`. You decide when a feature is `done`._

## At a glance

Features 0 to 7 match slices S0 to S7 of the MVP roadmap. Features 8 to 16 are the milestone after it: a web client as capable as the API and comfortable to use every day, on a phone or with only a keyboard. Features 17 to 23 are the milestone after that: one word, properly understood.

| # | Feature | Phase | Status |
|---|---------|-------|--------|
| A | Accounts and login API | Before the slices | existing |
| B | Decks and cards API | Before the slices | existing |
| C | Review scheduling API | Before the slices | existing |
| 0 | API hardening | Slice 0 | existing |
| 1 | Web shell | Slice 1 | existing |
| 2 | Study screen | Slice 2 | existing |
| 3 | Daily new card limit | Slice 3 | done |
| 4 | Edit and delete a card | Slice 4 | done |
| 5 | Study stats | Slice 5 | done |
| 6 | Full loop test | Slice 6 | done |
| 7 | Deploy to AWS | Slice 7 | done |
| 8 | Pages with links | Web slice 1 | done |
| 9 | Shared data layer | Web slice 1 | done |
| 10 | Study session | Web slice 2 | done |
| 11 | Browser test of the study loop | Web slice 2 | done |
| 12 | Today page | Web slice 3 | done |
| 13 | Sign in polish | Web slice 3 | done |
| 14 | Card management | Web slice 4 | done |
| 15 | Rename a deck | Web slice 4 | done |
| 16 | Reading on cards | Web slice 4 | done |
| 17 | Look up and save a word | Word slice 1 | done |
| 18 | Dictionary updates | Word slice 1 | done |
| 19 | Kanji before words | Word slice 2 | done |
| 20 | Write your stories | Word slice 3 | done |
| 21 | Stories while you study | Word slice 3 | done |
| 22 | Words that share a kanji | Word slice 4 | done |
| 23 | The sentence where you met it | Word slice 4 | done |

## Already built

### A. Accounts and login API · existing
Register and log in with a username and password. code in `apps/api/internal/user/`

### B. Decks and cards API · existing
Create and list decks and cards, each visible only to its owner. code in `apps/api/internal/deck/`, `apps/api/internal/card/`

### C. Review scheduling API · existing
FSRS scheduling, the review log, and paged lists of due and new cards. code in `apps/api/internal/review/`

### 0. API hardening · existing
A working health check, length limits on passwords and cards, server timeouts, and a cap on request size. code in `apps/api/internal/platform/server/`

### 1. Web shell · existing
Sign in, decks, and cards in the browser, unstyled on purpose. code in `apps/web/src/`

### 2. Study screen · existing
Show the front, reveal the back, rate your recall, move on. Due cards come before new ones. code in `apps/web/src/screens/StudyScreen.tsx`

## Slice 3: A daily pace

### 3. Daily new card limit · done
Cap how many new cards you start each day, so adding a big deck does not bury you in reviews a week later. Already decided: a fixed limit of 20 per user on the server, a day is a UTC calendar day read from the `Clock` port, and the count comes from the review log (first reviews made today) with no counter table. The limit is soft: `answerCard` never enforces it, so answering a card that `newCards` did not offer can go over.
**Done when:** with 3 first reviews today, paging through `newCards` returns at most 17 cards and then reports no next page; the allowance resets on the next UTC day; due reviews are unaffected; the study screen no longer says there are no new cards when you have only reached the limit; the decision is recorded in `docs/adrs/review-scheduling.md`, and the UTC day and the soft limit in `docs/known-gaps.md`. code in `apps/api/internal/review/`, `apps/web/src/screens/StudyScreen.tsx`
- [x] Build it: `/develop daily new card limit`

## Slice 4: Fix your cards

### 4. Edit and delete a card · done
Fix a typo or drop a bad card, which real use needs from day one. Already decided: editing keeps the card's schedule, and deleting is permanent and also removes its schedule and review history. One effect to know about: deleting a card you first studied today gives that new card slot back, because the count in feature 3 comes from the same history.
**Done when:** you can edit and delete your own cards from the deck screen; edits follow the same rules as creating a card; someone else's card, a missing card, and a second delete all return `NOT_FOUND`; answering a card that was deleted in another tab reloads the study queue instead of leaving you stuck on it; a delete that lands while an answer is being saved returns a clear error code, not `INTERNAL_SERVER_ERROR`; the cards half of the update and delete entry is gone from `docs/known-gaps.md`. code in `apps/api/internal/card/`, `apps/api/internal/review/infrastructure/persistence/postgres/`, `apps/web/src/screens/DeckScreen.tsx`, `apps/web/src/screens/StudyScreen.tsx`
- [x] Build it: `/develop edit and delete a card`

## Slice 5: See what is left

### 5. Study stats · done
Answer "how much is left today?" at a glance. Already decided: one `studyStats` query with today's counts only, no streaks and no history. Builds on feature 3, whose rule sets the number of new cards left.
**Done when:** a signed in user sees due now, new left today, reviewed today, and cards by state in the web header; the numbers match the study queue, and new left today never exceeds the new cards you really have; cards never studied count as `NEW`; the counts update after you study; the query requires sign in. code in `apps/api/internal/review/`, `apps/web/src/StudyStatsBar.tsx`
- [x] Build it: `/develop study stats`

## Slice 6: Prove the loop

### 6. Full loop test · done
One automated Go test that proves the MVP works as a whole, over real HTTP and a real Postgres. Builds on features 3 and 5.
**Done when:** the test registers, logs in, creates a deck and a card, finds it in `newCards`, answers it, sees it in `dueCards` once it is due, and reads matching `studyStats`; a second user cannot reach the first user's data; it runs in the CI step that has the database, which used to pick up only packages under `persistence/postgres`. code in `apps/api/test/e2e/`, `.github/workflows/api.yml`
- [x] Build it: `/develop full loop test`

## Slice 7: Study from anywhere

### 7. Deploy to AWS · done · GA
Put the app online for you alone, as cheaply and simply as is sensible, using Docker, Terraform and AWS. Already decided: the API on Lambda, Postgres on RDS and the web app behind one CloudFront address, for about $14 a month, with public registration closed. This is the first time Tora faces the internet, so it gets the highest level of rigor.
**Done when:** the hosting choice and its monthly cost are recorded; you can complete the full loop over HTTPS from another device, with the web app and `/query` on one origin; the infrastructure can be created again from code; migrations run as a deploy step; secrets stay out of the repo and the image; login attempts are limited; production logs are structured and you know where to see errors. spec [0001](../../specs/_root/0001-deploy-to-aws/index.md) · code in `infrastructure/`, `.github/workflows/deploy.yml`, `.github/scripts/`, `apps/api/Dockerfile`, `apps/api/cmd/migrate/`, `apps/api/internal/platform/dbadmin/`, `apps/api/internal/interfaces/graphql/origin/`, `apps/api/internal/user/domain/login_limit.go`
- [x] Design it (spec): `/architect deploy to AWS`
- [x] Build it: `/develop deploy to AWS`
  - [x] One request through the whole path, from Terraform to a live page (AC-2, AC-3, AC-7, AC-9, AC-11, AC-13)
  - [x] Login attempts limited by username and IP address (AC-4, AC-5, AC-6)
  - [x] Ship and undo with a button, then your account and the full loop from another device (AC-1, AC-7, AC-8, AC-9)
  - [x] Alerts, a tried restore, and the setup guide (AC-10, AC-11, AC-12)
- [x] Verify it: `/check verify deploy to AWS`
- [x] Test it: `/test deploy to AWS`
- [x] Review it (fresh model): `/check review deploy to AWS`
- [x] Document it: `/document deploy to AWS`

## Web slice 1: Links that work

### 8. Pages with links · done
Give every screen its own address, inside one page layout with navigation, so reload, the back button and bookmarks work. Shares one spec with feature 9. Already decided: styles use CSS Modules with design tokens (shared CSS variables), and this feature adds only the few tokens the layout needs. In production, CloudFront must serve `index.html` for page addresses without custom error pages, which would hide `/query` errors.
**Done when:** reloading a deck's address keeps you on that deck, also in production; an unknown deck or address shows a "not found" page; the back button moves between screens; after an expired session you sign in and return to the page you were on; each page has its own title and one `h1`, and changing page moves focus to it. spec [0002](../../specs/_root/0002-web-pages-and-data-layer/index.md) · code in `apps/web/src/routes.tsx`, `apps/web/src/layout/`, `apps/web/src/screens/`, `apps/web/src/api/session.ts`, `infrastructure/production/web.tf`, `.github/scripts/check-site.sh`
- [x] Design it (spec): `/architect pages with links and shared data layer`
- [x] Build it: `/develop pages with links` (features 8 and 9 are built together, in the order of the spec's build plan)
  - [x] The deck list at its address, with the shared layout and sign in (AC-1, AC-3, AC-4, AC-5, AC-6, AC-11)
  - [x] Page addresses served by CloudFront and tested by the deploy check (AC-2)
  - [x] The deck and study pages at their addresses (AC-1, AC-3, AC-6)
  - [x] Released, and checked on the live site (AC-2)
- [x] Verify it: `/check verify pages with links`
- [x] Test it: `/test pages with links`

### 9. Shared data layer · done
Replace the fetching code each screen repeats with one shared cache, and generate the API types from the schema so they cannot drift. Shares one spec with feature 8. Already decided: TanStack Query on top of the existing `graphql()` function; `answerCard` is never retried by itself, because a repeat can record a second review; the study queue is not served from cache.
**Done when:** every screen and the study counts load through the shared layer; a screen you return to shows its data at once, then updates; counts update after an answer or a card change; signing out clears all cached data; CI fails when the schema changes and the web types were not generated again. spec [0002](../../specs/_root/0002-web-pages-and-data-layer/index.md) · code in `apps/web/src/api/`, `apps/web/codegen.ts`, `.github/workflows/web.yml`
- [x] Design it (spec): `/architect pages with links and shared data layer`
- [x] Build it: `/develop shared data layer`
  - [x] Generated types with their CI check, and the deck list through the cache (AC-7, AC-9, AC-10, AC-11, AC-13)
  - [x] The deck page's cards, with open edits kept (AC-7, AC-8, AC-10, AC-12)
  - [x] The counts and the study queue (AC-7, AC-8, AC-9, AC-10)
  - [x] The old fetching code and the hand written types removed (AC-7, AC-13)
- [x] Verify it: `/check verify shared data layer`
- [x] Test it: `/test shared data layer`

## Web slice 2: A session worth repeating

### 10. Study session · done
Make the screen you use every day fast and pleasant, and build the first shared components for it. The look and feel is still open, so start from two or three mockups of this screen. Needs no API change, because `answerCard` already returns when the card is due. Undo and interval previews on the rating buttons stay out.
**Done when:** you can finish a session with only the keyboard (Space to reveal, 1 to 4 to rate), or with one thumb on a 375px wide screen; you see your progress and a summary at the end; the end screen never says you are done when a card from this session comes back soon, and says when it does; line breaks in a card show as you typed them, here and in the card list; text and controls meet WCAG 2.2 AA. spec [0003](../../specs/_root/0003-study-session/index.md) · code in `apps/web/src/screens/Study*.tsx`, `apps/web/src/screens/studySession.ts`, `apps/web/src/components/`, `apps/web/src/styles/`
- [x] Design it (spec): `/architect study session`
- [x] Build it: `/develop study session`
  - [x] An honest session: progress, summary, returning cards and Finish (AC-5 to AC-11, AC-14, AC-15)
  - [x] Keys and safe presses (AC-1, AC-2, AC-4, AC-11)
  - [x] The Paper style: colours, card text, buttons and font (AC-1, AC-3, AC-12, AC-13, AC-14)
  - [x] Checked in a real browser, with production's security headers (AC-3, AC-13, AC-14)
- [x] Verify it: `/check verify study session`
- [x] Test it: `/test study session`

### 11. Browser test of the study loop · done
One automated test that drives a real browser against the real API and Postgres. Today the web tests fake the network, and the full loop test in feature 6 never opens the web app. Builds on feature 10.
**Done when:** the test signs in, studies a card with the keyboard and reaches the summary; it includes an automated accessibility check; the built app is served with the same security headers as production, so a blocked style or image fails the test; it runs in CI. spec [0004](../../specs/_root/0004-browser-test/index.md) · code in `apps/web/e2e/`, `apps/api/cmd/browserdb/`, `.github/workflows/browser.yml`
- [x] Design it (spec): `/architect browser test of the study loop`
- [x] Build it: `/develop browser test of the study loop`
  - [x] One thread through the built app, production's rules, the real API and a fresh database (AC-1 to AC-5, AC-9)
  - [x] The checks: browser problems, the font and accessibility (AC-6, AC-7, AC-8)
  - [x] In CI and before each deploy (AC-10)
  - [x] Broken on purpose, to prove that it fails when it should (AC-1, AC-3 to AC-9)
- [x] Verify it: `/check verify browser test of the study loop`
- [x] Test it: `/test browser test of the study loop`

## Web slice 3: Today

### 12. Today page · done
A home page that answers "what should I do now?". Uses the existing `studyStats` and `decks` queries. Streaks, charts and history stay out.
**Done when:** due now, new left today and reviewed today are easy to read, with one main action to study; having no decks, no cards, nothing due, or cards waiting each shows one clear next step; the full counts leave the header; the counts update when you come back to the tab. spec [0005](../../specs/_root/0005-today-page/index.md) · code in `apps/web/src/screens/Today*.tsx`, `apps/web/src/screens/today.ts`, `apps/web/src/layout/ReadyCount.tsx`, `apps/api/internal/review/domain/study_stats.go`
- [x] Design it (spec): `/architect today page`
- [x] Build it: `/develop today page`
  - [x] One thread from the database to the page, for when cards are ready (AC-1, AC-2, AC-10, AC-14)
  - [x] Every other state, with exact times and failures (AC-3 to AC-9)
  - [x] The header's ready number and the changed links (AC-11, AC-12, AC-13)
  - [x] The browser test, and a check on a phone width (AC-13, AC-15)
- [x] Verify it: `/check verify today page`
- [x] Test it: `/test today page`

### 13. Sign in polish · done
Bring the sign in and sign up screen to the new style, and make its messages useful to someone who did not build Tora.
**Done when:** signing up while registration is closed clearly says so and leads back to sign in; wrong password, too many attempts, expired session and unreachable server each have a clear message, with none that asks whether the API is running; the screen works on a 375px wide phone and with a password manager. code in `apps/web/src/screens/AuthScreen*`
- [x] Build it: `/develop sign in polish`
- [x] Verify it: `/check verify sign in polish`
- [x] Test it: `/test sign in polish`

## Web slice 4: Manage a real collection

### 14. Card management · done
Make adding 30 words quick and finding one card easy. Search runs in the browser, because the API already returns every card of a deck. Import, bulk edit, tags and pagination stay out.
**Done when:** you can add several cards in a row without the mouse, and focus returns to the front field after each one; you can search a deck's cards, and the search survives a reload; the card list and its forms work on a 375px wide phone; deleting asks in an accessible dialog that says the review history goes too; adding, editing and deleting each confirm success; a deck with 1,000 cards stays usable. spec [0006](../../specs/_root/0006-card-management/index.md) · code in `apps/web/src/screens/`, `apps/api/internal/card/`
- [x] Design it (spec): `/architect card management`
- [x] Build it: `/develop card management`
  - [x] Add a card with the keyboard, safe to repeat, from the form to the database (AC-1 to AC-6, AC-17)
  - [x] Find a card, also by romaji, in a deck of 1,000 (AC-7 to AC-12)
  - [x] Delete through the dialog (AC-14 to AC-17)
  - [x] The Paper style on both deck pages, proven in the browser test and on a phone (AC-2, AC-13, AC-14, AC-17, AC-18, AC-19)
- [x] Verify it: `/check verify card management`
- [x] Test it: `/test card management`

### 15. Rename a deck · done
Fix a typo in a deck name, which is permanent today. This is the only API change in the milestone: a `renameDeck` mutation that uses the existing `Deck.Rename` rules. Deleting a deck stays deferred.
**Done when:** you can rename your own deck from its page, and the new name shows everywhere; the name follows the same rules as creating a deck; someone else's deck and a missing deck both return `NOT_FOUND`; the entry in `docs/known-gaps.md` is narrowed to deleting. code in `apps/api/internal/deck/`, `apps/web/src/screens/RenameDeck.tsx`
- [x] Build it: `/develop rename a deck`
- [x] Verify it: `/check verify rename a deck`
- [x] Test it: `/test rename a deck`

### 16. Reading on cards · done
Give a card an optional reading in kana, so a search for "neko" finds a card that only says `猫`. Builds on the search in feature 14. Study shows the reading with the answer, and old cards stay as they are. from spec 0006
**Done when:** you can add, change and remove a card's reading; searching in kana or romaji finds a kanji card by its reading; cards without a reading work as before. spec [0007](../../specs/_root/0007-reading-on-cards/index.md) code in `apps/api/internal/card/`, `apps/web/src/screens/CardForm.tsx`, `apps/web/src/screens/cardSearch.ts`
- [x] Design it (spec): `/architect reading on cards`
- [x] Build it: `/develop reading on cards`
  - [x] Add a card with a reading and find it by its sound, from the form to the database (AC-1, AC-2, AC-4 to AC-7, AC-11, AC-12)
  - [x] Change and remove a reading, without ever losing one by accident (AC-3, AC-10)
  - [x] Show it in the list, the delete dialog and Study, proven in the browser test and on a phone (AC-8, AC-9, AC-13, AC-14)
- [x] Verify it: `/check verify reading on cards`
- [x] Test it: `/test reading on cards`

## Milestone: One word, properly understood

Features 17 to 23 turn Tora from a general flashcard app into one made for Japanese. Already decided for all of them: `docs/domain.md` describes the concepts and the learning path; the review context, its schedules and its history stay as they are; cards without a dictionary link keep working as today. The milestone worked if you add your next 50 words in Tora and not in Anki.

## Word slice 1: From a word to a card

### 17. Look up and save a word · done
Type a word you met, pick the right entry and meaning, and save it as a card without typing the rest. This is the first thread through every layer, with a new read only `dictionary` context. Already decided: the data comes from JMdict and lives in its own tables in your Postgres. KANJIDIC2, without the SKIP codes, which have their own licence terms, loads with feature 19, the first one that shows it.
**Done when:** you can find a word by kanji, kana or romaji; you choose the entry and the meaning, and can edit the text before you save; a word that is not in the dictionary can still be added by hand; every screen that shows dictionary data credits EDRDG; the size of the data and the speed of a search are measured on the production database. spec [0008](../../specs/_root/0008-look-up-and-save-word/index.md) · code in `apps/api/internal/dictionary/`, `apps/web/src/screens/WordSearch.tsx`
- [x] Design it (spec): `/architect look up and save a word`
- [x] Build it: `/develop look up and save a word`
  - [x] Find a word and save it as a card, from the dictionary file to the form (AC-1 to AC-4, AC-7 to AC-9, AC-11, AC-13, AC-15, AC-16, AC-18, AC-19)
  - [x] Choose the writing and meanings, undo, see words you already have, and add many in a row (AC-5, AC-6, AC-8 to AC-14)
  - [x] Make a load safe, the data read only and credited, and prove it in the browser test (AC-16 to AC-19, AC-21, AC-22)
  - [x] Load the full dictionary in production, and measure it (AC-16, AC-17, AC-19, AC-20)
- [x] Verify it: `/check verify look up and save a word`
- [x] Test it: `/test look up and save a word`

### 18. Dictionary updates · done
Keep the dictionary current. The EDRDG licence asks for a regular update, at least once a month for a web dictionary, so this ships together with feature 17 in production.
**Done when:** a new version of the data can be loaded at least once a month with a repeatable step; a failed update leaves the old data working; your cards keep their text, and a card whose entry was merged or removed still works. spec [0009](../../specs/_root/0009-dictionary-updates/index.md) · code in `apps/api/cmd/download/`, `apps/api/cmd/migrate/`, `apps/api/internal/dictionary/` and `infrastructure/production/dictionary_update.tf`
- [x] Design it (spec): `/architect dictionary updates`
- [x] Build it: `/develop dictionary updates`
  - [x] Download and load one file through the workflow, started by hand (AC-1, AC-2, AC-5, AC-6, AC-11, AC-13)
  - [x] Skip an unchanged file, try again after a failure, and count the cards whose entry is gone (AC-3 to AC-5, AC-7, AC-8)
  - [x] Run it every week, check the age every day, and email you when either stops working (AC-1, AC-2, AC-9 to AC-13)
- [x] Verify it: `/check verify dictionary updates` (open in `verify.md`: how long the age alarm takes when the daily check stops, and the bill after a month. The plan before the release was not checked, and no longer can be)
- [x] Test it: `/test dictionary updates`

## Word slice 2: The learning path

### 19. Kanji before words · done
Learn the parts, then the word. Saving a word offers cards for its kanji, placed just before it. Already decided: one card for each kanji, no locked words, and you can skip a kanji you know. Tora also suggests which reading each kanji has in the word, and you can correct it. The source for those suggestions is open, and so is how changed sounds are matched, such as `かみ` in `手紙` (`てがみ`). One effect to know about: a word with two new kanji uses 3 of your 20 new cards for the day. Builds on feature 17.
**Done when:** saving `世間` adds `世`, `間` and `世間`, and Study offers them in that order; saving `世界` later does not add `世` again; a skipped kanji counts as known and is not offered again; a kanji card asks for its meaning and for the reading in the word that brought it in. spec [0010](../../specs/_root/0010-kanji-before-words/index.md). code in `apps/api/internal/dictionary/`, `apps/api/internal/card/`, `apps/web/src/screens/`
- [x] Design it (spec): `/architect kanji before words`
- [x] Build it: `/develop kanji before words`
  - [x] Load the kanji data, split readings, and measure how good the splits are (AC-4, AC-17, AC-18)
  - [x] Save 世間 with its kanji and study them in order, from the form to the database (AC-1, AC-8 to AC-12, AC-16, AC-19, AC-20)
  - [x] Add the choices and the odd cases (AC-2 to AC-10, AC-12 to AC-15)
  - [x] Prove it in the browser test, add the kanji to the weekly update, release and measure (AC-18 to AC-21)
- [x] Verify it: `/check verify kanji before words`
- [x] Test it: `/test kanji before words`

## Word slice 3: Your stories

### 20. Write your stories · done
Write mnemonics where they belong: the meaning of a kanji, one reading of a kanji, or a whole word. Builds on feature 19.
**Done when:** `間` can hold different stories for `けん`, `かん` and `あいだ`, and each word uses the right one; `食べる` uses the story for `食` as `た`; `今日` works with only a story for the word; every story is optional, and only you can see yours. spec [0011](../../specs/_root/0011-write-your-stories/index.md) · code in `apps/api/internal/story/`, `apps/web/src/screens/StoriesScreen.tsx`
- [x] Design it (spec): `/architect write your stories`
- [x] Build it: `/develop write your stories`
  - [x] Write a story for a word, from its page to the database (AC-6, AC-7, AC-10 to AC-13, AC-15 to AC-17)
  - [x] Write stories for its kanji, each under the right reading (AC-1 to AC-5, AC-8 to AC-10, AC-16 to AC-18)
  - [x] Ask before leaving, link from the message after adding a card, and prove it in the browser test (AC-1, AC-2, AC-6, AC-9, AC-14, AC-19)
- [x] Verify it: `/check verify write your stories`
- [x] Test it: `/test write your stories`

### 21. Stories while you study · done
Show the right story at the right moment, so a kanji you know does not get in the way. Already decided: a kanji counts as learned when its schedule is in the `Review` state. Builds on feature 20.
**Done when:** no story ever shows before the answer; a word shows its own story first; the stories of a kanji show until you have learned it, then hide behind one tap or key press, and show again if you forget it; a word without a story looks tidy. spec [0012](../../specs/_root/0012-stories-while-you-study/index.md) · code in `apps/api/internal/story/`, `apps/web/src/screens/StudyStories.tsx`
- [x] Design it (spec): `/architect stories while you study`
- [x] Build it: `/develop stories while you study`
  - [x] Show the stories of a card under its answer (AC-1 to AC-5, AC-12, AC-14 to AC-16)
  - [x] Hide the stories of learned kanji behind one button (AC-6 to AC-9, AC-15)
  - [x] Add the key, steady rating buttons and the error line, and prove it in the browser test (AC-1, AC-6, AC-8 to AC-13, AC-16, AC-17)
- [x] Verify it: `/check verify stories while you study` (open in `verify.md`: what a screen reader says when an answer shows)
- [x] Test it: `/test stories while you study`

## Word slice 4: Connections

### 22. Words that share a kanji · done
Open a kanji and see its meanings, its readings, your stories, and which of your own words use it. Builds on feature 20.
**Done when:** `間` lists your words `世間` and `時間` with the reading it has in each; the list holds only your own words. spec [0013](../../specs/_root/0013-words-that-share-a-kanji/index.md) · code in `apps/api/internal/story/`, `apps/web/src/screens/KanjiScreen.tsx`, `apps/web/src/screens/KanjiListScreen.tsx`
- [x] Design it (spec): `/architect words that share a kanji`
- [x] Build it: `/develop words that share a kanji`
  - [x] Show your words with a kanji, grouped by reading, from the database to its page (AC-1 to AC-6, AC-9, AC-10, AC-14, AC-15, AC-17, AC-18)
  - [x] Add your stories, your progress and the odd cases (AC-5, AC-7 to AC-10, AC-14, AC-16, AC-19)
  - [x] List all your kanji, link it in the header, and prove it in the browser test (AC-1, AC-3, AC-7, AC-11 to AC-16, AC-18 to AC-20)
- [x] Verify it: `/check verify words that share a kanji`
- [x] Test it: `/test words that share a kanji`

### 23. The sentence where you met it · done
Keep the context: an optional sentence on a word's card. Builds on feature 17.
**Done when:** you can add, change and remove a sentence; Study shows it only with the answer; cards without one work as before. spec [0014](../../specs/_root/0014-sentence-where-you-met-it/index.md) · code in `apps/api/internal/card/`, `apps/web/src/screens/CardForm.tsx`, `apps/web/src/screens/StudyCard.tsx`
- [x] Design it (spec): `/architect the sentence where you met it`
- [x] Build it: `/develop the sentence where you met it`
  - [x] Add a sentence with a new card and see it in Study, from the form to the database (AC-1, AC-2, AC-4 to AC-6, AC-9, AC-11 to AC-15)
  - [x] Change and remove it, without losing a newer one (AC-1, AC-3, AC-5, AC-6, AC-10, AC-11, AC-13)
  - [x] Prove that nothing else shows it, and study one in the browser test (AC-2, AC-7, AC-8, AC-15)
- [x] Verify it: `/check verify the sentence where you met it`
- [x] Test it: `/test the sentence where you met it`

## Deferred
Out of scope for the current build pass, kept so the plan stays honest.
- **Account deletion**: let a user remove their account and data. Fine to skip while only you use the app, but build it before you invite anyone · needs a decision
- **Delete a deck**: it reopens a race that `docs/adrs/context-integration.md` accepts only while decks cannot be deleted · needs a decision
- **Browser test on a phone and in WebKit**: a 375px wide run, and the browser engine closest to Safari on iPhone. Wait until feature 11 is stable · from spec 0004
- **Automatic updates for the web packages**: Dependabot covers Go, Actions, Docker and Terraform, but not npm · from spec 0004
- **Study one deck at a time**: filter the study queue by deck
- **Personal study settings**: your own daily limit and time zone · needs a decision
- **Streaks and history**: progress beyond today · needs a decision
- **Undo the last answer**: take back a wrong rating · needs a decision
- **Import cards from CSV**: add many cards at once · needs a decision
- **Study a word in both directions**: also recall the word from its meaning, as a second card · needs a decision
- **Pitch accent**: show it on a word. Check first where the Kanjium data comes from · needs a decision
- **Audio**: hear a word. The hard part is a source with clear rights and correct pitch · needs a decision
- **Import from Anki**: bring your deck with its progress. It needs pagination and a place for media first · needs a decision
- **Weak kanji and readings**: find what you forget, from the review history. Wait until enough linked cards have reviews · needs a decision
- **Locked learning path**: hold a word back until you have learned its kanji · needs a decision
- **Look up words inside a text**: paste a text and tap a word to save it · needs a decision
- **Find a word by its changed form**: search `食べました` and get `食べる`. Only if you often search for words as you met them · needs a decision · from spec 0008
- **Grammar**: patterns with reliable explanations and exercises · needs a decision
- **Dependabot for npm packages**: weekly update pull requests for the web client, which gains its first libraries beyond React · from spec 0002
- **Exact return time after a reload**: a new API field, such as the next due time in `studyStats` · from spec 0003
- **Make an answer safe to repeat**: a lost reply to `answerCard` can record a second review, so the web client never repeats it. Use the request ID idea from card management · needs a decision · from spec 0006
- **Filter for cards without a reading**: list them, so you can fill in old cards. Only if editing them one by one gets tedious · from spec 0007
- **Split a word yourself**: type the reading of each kanji when Tora can't split the word. Only if it happens often with words you meet · from spec 0010
- **Public demo**: let visitors try Tora while registration is closed · needs a decision

## Legend

**The decision box.** A feature that needs a decision carries one box whose label ends with `(spec)`. Skills find it by that suffix. Every other box is a build or check step, and `/architect` never ticks one of those.

**Feature lifecycle**: the scope updates as a feature moves. Each row is what it shows and who sets it:

| State | Set by | The feature shows |
|---|---|---|
| `planned` · needs a decision | `/scope` | one box: `Design it (spec): /architect <feature>` |
| `planned` | `/scope` | one box: `Build it: /develop <feature>` |
| `in-progress` (designed) | `/architect` when it writes the spec | `Design it` ticked, spec linked, `Build it` with 2 to 5 milestones, then the closing boxes for its tier (`Verify it` from Alpha, `Test it` from Beta, `Review it` and `Document it` at GA) |
| `in-progress` (building) | `/develop` | milestones tick one by one, code pointer filled |
| `in-progress` (verified) | `/check verify` | `Build it` and `Verify it` ticked |
| `done` | you, when you decide it is; `/sync` reconciles | boxes you ran ticked, skipped ones marked skipped |

- **Next step** = the first unticked box.
- **needs a decision** = run `/architect` first; otherwise go straight to `/develop`. The tag drops once the spec exists.
- **Atomic build tasks live in the spec's `## Build plan`, not here.** The scope carries only the milestones.
- **Status** goes `planned` → `in-progress` → `done`, plus `existing` (built before this workflow) and `dropped` (removed from scope, kept for history).
- **Workflow tier tag** beside a heading (e.g. `· GA`) sets that feature's rigor above or below the default. **Prototype** = nothing after `/develop`; **Alpha** = `/check verify`; **Beta** = `/check verify` then `/test`; **GA** = adds a fresh model `/check review`, then `/document`.
- **Pointer line** (`spec <n> · code in <path>`): `/architect` adds the spec, `/develop` adds the code path.
