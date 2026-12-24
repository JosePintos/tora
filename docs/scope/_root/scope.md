# Scope: Tora MVP

A Japanese learning app built on spaced repetition. One learner adds cards, studies them on a schedule, and sees how much is left today. This scope covers the whole repo, because most slices touch both `apps/api` and `apps/web`.

**Build approach:** Tracer Bullet (one working thread through every layer first, then thicken it one slice at a time).
**Workflow:** Beta (after `/develop`, run `/check verify`, then `/test`). This is the project default level of rigor. `/architect` is the recommended first stop for a feature with a real decision, but you can skip it when you already know the build. Any feature can carry its own tag (e.g. `· GA`) to do more or less.

_These are recommendations to keep your build orderly, not requirements. Skip anything that does not fit: if you already know how to build a feature, use `/develop` and skip `/architect`. You decide when a feature is `done`._

## At a glance

Features 0 to 7 match slices S0 to S7 of the MVP roadmap.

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
| 7 | Deploy to AWS | Slice 7 | in-progress |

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

### 7. Deploy to AWS · in-progress · GA
Put the app online for you alone, as cheaply and simply as is sensible, using Docker, Terraform and AWS. Already decided: the API on Lambda, Postgres on RDS and the web app behind one CloudFront address, for about $14 a month, with public registration closed. This is the first time Tora faces the internet, so it gets the highest level of rigor.
**Done when:** the hosting choice and its monthly cost are recorded; you can complete the full loop over HTTPS from another device, with the web app and `/query` on one origin; the infrastructure can be created again from code; migrations run as a deploy step; secrets stay out of the repo and the image; login attempts are limited; production logs are structured and you know where to see errors. spec [0001](../../specs/_root/0001-deploy-to-aws/index.md) · code in `infrastructure/`, `.github/workflows/deploy.yml`, `.github/scripts/`, `apps/api/Dockerfile`, `apps/api/cmd/migrate/`, `apps/api/internal/platform/dbadmin/`, `apps/api/internal/interfaces/graphql/origin/`, `apps/api/internal/user/domain/login_limit.go`
- [x] Design it (spec): `/architect deploy to AWS`
- [x] Build it: `/develop deploy to AWS`
  - [x] One request through the whole path, from Terraform to a live page (AC-2, AC-3, AC-7, AC-9, AC-11, AC-13)
  - [x] Login attempts limited by username and IP address (AC-4, AC-5, AC-6)
  - [x] Ship and undo with a button, then your account and the full loop from another device (AC-1, AC-7, AC-8, AC-9)
  - [x] Alerts, a tried restore, and the setup guide (AC-10, AC-11, AC-12)
- [x] Verify it: `/check verify deploy to AWS`
- [ ] Test it: `/test deploy to AWS`
- [x] Review it (fresh model): `/check review deploy to AWS`
- [ ] Document it: `/document deploy to AWS`

## Deferred
Out of scope for the current build pass, kept so the plan stays honest.
- **Account deletion**: let a user remove their account and data. Fine to skip while only you use the app, but build it before you invite anyone · needs a decision
- **Rename and delete a deck**: deleting decks reopens a race that `docs/adrs/context-integration.md` accepts only while decks cannot be deleted · needs a decision
- **Study one deck at a time**: filter the study queue by deck
- **Personal study settings**: your own daily limit and time zone · needs a decision
- **Streaks and history**: progress beyond today · needs a decision
- **Undo the last answer**: take back a wrong rating · needs a decision
- **Import cards from CSV**: add many cards at once · needs a decision
- **Richer card types**: vocabulary fields, or studying a card in both directions · needs a decision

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
