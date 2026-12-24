# Verify: Web pages with links and a shared data layer · spec 0002 · updated 2026-12-24

_Steps derived from spec 0002 acceptance criteria and its Value sourcing table. `/check verify` runs these; `/test` locks the durable ones._

Run the API and `pnpm dev:web`, and sign in with a user who has a deck with two cards. The **Production** steps need task 13 of the build plan.

## UI / manual

- [ ] Open `/`, `/decks`, a deck's address and `/study`, and reload each → the same page comes back, and `/` becomes `/decks` with no extra step when you press back → AC-1
- [ ] Open `/nowhere`, `/decks/not-an-id`, `/decks/` with a random UUID, and a deck of another user → the same "Page not found" page each time, with the header and a link to your decks → AC-3
- [ ] Follow Decks, a deck and Study, then press back and forward → the pages follow, the current link is marked, and no link is marked on a deck's page → AC-4
- [ ] Set the browser to 375px wide → the header wraps and nothing scrolls sideways → AC-4
- [ ] On a deck's page, replace `tora.token` in local storage with `x`, reload → the sign in form says the session expired and the address stays. Sign in → that deck → AC-5
- [ ] Sign out on a deck's page, then sign in → the deck list, with no "expired" notice. Try a wrong password too → its own message, no notice → AC-5
- [ ] Use only the keyboard: the first Tab shows "Skip to content", and each page you open puts focus on its `h1`. On Study, focus goes to "Show answer" → AC-6
- [ ] Check the tab title and count the `h1` on every page, signed out included → the titles in the spec's Pages table, one `h1` each → AC-6
- [ ] Slow the network in the developer tools, leave the deck list and return → the old list shows at once, then updates → AC-7
- [ ] Add a deck in a second tab, then come back to the first → it appears without a reload → AC-7
- [ ] Add a card, delete a card, answer a card, change page → the header counts update each time, and the deck list shows the right card count → AC-8
- [ ] While studying, switch tabs and return → the card doesn't change and no `StudyQueue` request is sent. Leave Study and return → one is sent → AC-9
- [ ] Go offline in the developer tools, press a rating → one `AnswerCard` request and an error. Go online and wait → nothing more is sent → AC-9
- [ ] Stop the API with the deck list open, then return to the tab → two `Decks` requests, the list stays with "Couldn't refresh your decks", and the counts are replaced by an error. Start it, then press "Try again" and "Reload counts" → both recover, and "Reload counts" keeps focus while it loads → AC-10
- [ ] Sign out in one tab → the other shows sign in, with no notice. Sign in there as another user → nothing of the first user appears in either tab → AC-11
- [ ] Start editing a card, delete it in a second tab, return → the row, form and text stay, also for the deck's only card. Save → "This card was deleted". Cancel → the row goes → AC-12

Production, after `terraform apply` and a deploy:

- [ ] Reload `/decks`, a deck's address, `/study` and `/nowhere` on the live site → the right page each time, with no Content Security Policy errors in the console → AC-2
- [ ] Open `/decks/abc.` → "Page not found", inside the app → AC-2
- [ ] Sign in and study a card → `/query` works as before → AC-2

## Commands

- [ ] `pnpm lint`, `pnpm test` and `pnpm build` in `apps/web` → all pass → AC-1, AC-3 to AC-12
- [ ] `go test -count=1 ./test/deploy` in `apps/api` → passes, with the cases where `/decks` doesn't return the app → AC-2
- [ ] In `apps/web`, after the work is committed: `pnpm codegen`, then `git status --porcelain` → prints nothing → AC-13
- [ ] Change `cardCount: Int!` to `Int` in `deck.graphqls`, run `pnpm codegen` and `git status --porcelain` → it lists `src/api/generated/graphql.ts`. Undo both → AC-13
- [ ] Open a pull request that changes only a `.graphqls` file → the Web workflow runs and fails at "Generated types are up to date" → AC-13
- [ ] `curl -sI "$SITE/assets/missing.js" | head -1` → an error status, not 200 → AC-2
- [ ] `curl -s "$SITE/query" -H 'Content-Type: application/json' -d "$LOGIN"` (from `infrastructure/README.md`) → `UNAUTHENTICATED` as JSON, not HTML → AC-2
- [ ] The Deploy workflow → "Check the site" passes, so `/decks` returned the app → AC-2
