# Verify: Browser test of the study loop · spec 0004 · updated 2026-12-25

_Steps derived from spec 0004 acceptance criteria. `/check verify` runs these; `/test` locks the durable ones._

Undo each change to a file before the next step. Start Postgres first with `docker compose up -d postgres-test`.

## UI / manual

- [x] Open a pull request that touches `apps/web` → the "Study loop" job runs on Linux and passes → AC-9, AC-10
- [x] Make that job fail on a throwaway branch → it isn't tried again, and `browser-test-results` can be downloaded, with 7 days to live → AC-10
- [x] Start a deploy from `main` → the deploy job waits for "Browser" and doesn't start if it fails → AC-10 (the wait was seen in a real deploy; the stop was accepted from the `needs` rule, not seen with a failing browser test)

## Commands

- [x] `pnpm --filter web e2e` → 2 tests pass, and nothing listens on ports 4300 and 4301 afterwards → AC-1, AC-2, AC-5 to AC-9
- [x] `pnpm --filter web test` → the tests in `e2e/webTf.test.ts` and `src/pageAddress.test.ts` pass → AC-3, AC-4
- [x] Stop `postgres-test`, then run the browser test → the message names `docker compose up -d postgres-test` → AC-9 (checked with a closed port, not by stopping the container)

## Where each value comes from

- [x] Security headers: change `"DENY"` to `var.x` in `web.tf` → the run stops and names `frame_option` → AC-3
- [x] Security headers: add `font-src 'none'` to the policy in `web.tf` → the font never loads and the blocks are listed → AC-3, AC-6, AC-7
- [x] Page addresses: remove the rewrite from `page_address` in `web.tf` → `/study` answers 403 → AC-4
- [x] Visitor address: make `viewer_ip` in `web.tf` set `'not an address'` → `/query` answers 403 in the first step → AC-4, AC-5
- [x] Origin secret: give the site server another secret in `playwright.config.ts` → `/query` answers 403 in the first step → AC-5
- [x] Database address: compare `DATABASE_URL` in `playwright.config.ts` with `databaseURL` in `cmd/browserdb/main.go` → the same, and both end in `tora_browser` → AC-9
- [x] "2 left": add a third card in `study.e2e.ts` → the decks step fails on "2 cards" → AC-1
- [x] Ratings: make key 3 send Hard in `StudyCard.tsx` → the summary step fails on "Hard" → AC-1
- [x] Problem list: add a `console.error` to `StudyScreen.tsx` → every step passes and the test still fails → AC-6
- [x] Accessibility: make `--color-muted` too pale, only in dark mode → contrast violations in dark mode only → AC-8

## Acceptance criteria coverage

- AC-1: the full run, the third card, key 3
- AC-2: the full run
- AC-3: the unit tests, `var.x`, `font-src 'none'`
- AC-4: the unit tests, the removed rewrite, the visitor address
- AC-5: the full run, the visitor address, the other secret
- AC-6: `font-src 'none'`, the `console.error`
- AC-7: `font-src 'none'`
- AC-8: the full run, the pale colour
- AC-9: the full run, Postgres stopped, the database address, the job on Linux
- AC-10: the pull request, the failed job, the deploy
