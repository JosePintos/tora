# Verify: Today page · spec 0005 · updated 2026-12-25
_Steps derived from spec 0005 acceptance criteria. `/check verify` runs these; `/test` locks the durable ones._

Use the built app, the real API and a test account. To reach a state quickly, change the `StudyStats` reply in the browser's tools.

## UI / manual

- [x] Sign in at `/` → Today opens with focus on its heading. Sign out from a deck and sign in again → Today opens → AC-1
- [x] With 12 due and 8 new cards → "20 cards are ready.", and Study opens `/study`. The numbers are 12, 8 and today's answers → AC-2
- [x] With a new account → "Create your first deck". With one empty deck → "Add cards to" and its name, which opens that deck. With two → "Choose a deck" → AC-3, AC-4
- [x] Rate the only card Again and go back to Today → "Next card in less than a minute.", and Study appears by itself within about a minute → AC-5, AC-6
- [x] Repeat with focus on Add cards and a screen reader on → focus stays on the link, the ready message is read once, and the minutes are never read → AC-6
- [x] With the next card in 61 minutes, then the next day, then in 3 days → a clock time (or "tomorrow" near midnight), "Next card tomorrow." and "Next card in 3 days." → AC-7
- [x] Set the device's time zone to one where midnight UTC falls tomorrow, then today, with more new cards than the daily limit → "resets tomorrow at" and "resets at", both in local time → AC-7, AC-8
- [x] Change the browser's language → clock times follow its format → AC-7, AC-8
- [x] Set the device's clock one hour ahead, then one hour behind → the same minutes as with the right clock → AC-14
- [x] Block `StudyStats`, load Today, then allow it and come back to the tab → the reason with Try again and Study, no numbers, then the counts → AC-9, AC-10
- [x] While it fails, press Try again twice quickly with the keyboard → one request, and focus lands on the message once it works → AC-9
- [x] Block only `Decks` with cards ready → nothing on Today changes → AC-2
- [x] Answer a card three times today → Answers today goes up by three → AC-2
- [x] Open `/decks`, a deck and an unknown address with 12 cards ready → "Study (12)" in the header. On `/` and `/study` → plain "Study" → AC-11
- [x] Block `StudyStats` on `/decks` → plain "Study" and no error → AC-12
- [x] Look at `/decks` and at the end of a session → no "Study now", and "Back to Today" → AC-13
- [x] Give another account a card due sooner → your next card time doesn't change → AC-14
- [x] At 375px, at 200% zoom, in light and in dark, with a very long deck name → no sideways scrolling, and actions at least 44px high → AC-15

## Commands

- [x] From `apps/api`, with postgres-test running: `go test -p 1 ./...` → all pass → AC-14
- [x] From `apps/api`: `sqlc generate` and `go tool gqlgen generate` → no new changes → AC-14
- [x] From `apps/web`: `pnpm lint && pnpm test && pnpm build` → all pass → all
- [x] From `apps/web`: `pnpm codegen` → no new change in `src/api/generated/` → AC-14
- [x] From `apps/web`: `pnpm e2e` → all pass → AC-13, AC-15

## Acceptance criteria coverage

Every criterion from AC-1 to AC-15 has at least one step above. Each step names the ones it covers.
