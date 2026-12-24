# 0002. Web pages with links and a shared data layer

**Date**: 2026-12-24
**Status**: In Progress

## Summary

Every screen in the web client gets its own address, so reload, the back button and bookmarks work. All screens load their data through one shared cache (a copy kept in the browser's memory), so a page you return to shows its data at once and then updates. TypeScript types are generated from the GraphQL schema, and CI fails when they are out of date. The API and the database don't change, but CloudFront needs one small function, which you apply before the first deploy.

This spec covers scope features 8 and 9.

## Requirements

**User stories**:
- As the learner, I want each page to have an address so that reload, bookmarks and the back button work.
- As the learner, I want pages I return to to appear at once so that moving around feels quick.
- As the learner, I want to come back to the same page after signing in again so that an expired session costs me little.
- As the owner, I want types generated from the schema so that the web client can't drift from the API.

**Acceptance criteria**:
- **AC-1**: The deck list is at `/decks`, a deck at `/decks/:deckId`, and studying at `/study`. `/` leads to `/decks` without adding a step to the browser history. Opening or reloading any of them shows that page.
- **AC-2**: The same holds in production, for AC-3's cases too, except an unknown address outside `/decks/` with a dot in its last part. `/query` replies and errors are unchanged, and a missing file under `/assets/` is never answered with the app's HTML. The deploy check opens `/decks` and fails if the app doesn't come back.
- **AC-3**: An unknown address, a deck that doesn't exist, a deck you don't own, and a malformed deck ID all show the same "Page not found" page, inside the normal layout, with a link to your decks.
- **AC-4**: Every page shares one header with Tora (home), Decks, Study, Sign out and the study counts. Pages are reached through real links, the link to the current page is marked (Decks only on `/decks` itself, Tora never), and back and forward move between pages. At 375px wide the header wraps and causes no sideways scrolling.
- **AC-5**: When the session expires, the sign in form replaces the page and the address stays. Signing in shows that page again. After you press Sign out, signing in leads to `/decks`.
- **AC-6**: Each page has its own browser title and exactly one `h1`. Changing page moves focus to the `h1`. The first page load doesn't move it. On the study page, focus then moves to "Show answer" when a card arrives, as today.
- **AC-7**: Every screen and the study counts load through the shared layer. A page you return to during a session shows its last data at once, then updates. Data on screen also updates when you come back to the browser tab.
- **AC-8**: The counts in the header update after an answer, after adding or deleting a card, and when you change page. A deck's card count is right when you return to the deck list.
- **AC-9**: The study queue is never shown from cache and never changes under you during a session. No save, `answerCard` included, is ever sent twice or sent later by the app itself, even if you were offline.
- **AC-10**: A failed load retries once by itself, and only for `NETWORK_ERROR`. When a refresh fails, lists stay on screen with a message and a "Try again" button, and the counts are replaced by the error.
- **AC-11**: Signing out, expiring, or changing account, in this tab or another, leaves no data from the previous session on screen or in memory. A late reply from an old session can't end or change the new one.
- **AC-12**: If a refresh finds that a card you are editing was deleted, the row, the form and your text stay until you close the form.
- **AC-13**: CI fails when the schema or a query changes and the web types were not generated again. This also runs when only the API's schema files changed.

## Decision

**Chosen option**: Option 1: React Router with TanStack Query and generated types.

Use React Router in data mode for pages, TanStack Query on top of the existing `graphql()` function for data, and GraphQL Code Generator for types. A CloudFront Function serves `index.html` for page addresses.

**Implementation skills**: `react-router-data-mode` (`remix-run/agent-skills`, `.claude/skills/react-router-data-mode/`; this spec overrides its advice on loaders, actions, `Form` and `useFetcher`, because TanStack Query owns data) · `terraform-style-guide` (`hashicorp/agent-skills`, `.claude/skills/terraform-style-guide/`) · `github-actions-hardening` (`github/awesome-copilot`, `.claude/skills/github-actions-hardening/`)

## Rationale

Reasoning and options: see [rationale.md](rationale.md).

## Feature design

### Packages

| Package | Kind | Version checked on 2026-12-24 |
|---|---|---|
| `react-router` | runtime | 8.5.5 |
| `@tanstack/react-query` | runtime | 5.108.9 |
| `@graphql-codegen/cli` | development | 8.0.0 |
| `@graphql-codegen/client-preset` | development | 7.0.1 |
| `graphql` | development | 17.1.0 |
| `@graphql-typed-document-node/core` | development | 3.3.0. The generated files import its types, and pnpm doesn't expose packages you didn't list |

### Files

| File in `apps/web/src` | Owns |
|---|---|
| `routes.tsx` | The route table and the root component |
| `layout/Header.tsx` | Navigation, sign out, and `StudyStatsBar` |
| `layout/Page.tsx` | `<main>`, the page's `h1` and its browser title |
| `screens/` | One component per page, as today, plus `NotFoundScreen` |
| `api/graphql.ts` | Still the only place that calls `fetch` |
| `api/session.ts` | The current token and why the last session ended. Replaces `api/token.ts` |
| `api/queryClient.ts` | Cache defaults |
| `api/decks.ts`, `api/cards.ts`, `api/study.ts` | Queries, mutations and the rules that update the cache |
| `api/generated/` | Generated, committed, never edited by hand. Replaces `api/types.ts` |
| `styles/tokens.css` | Shared CSS variables |

### Data model sketch

No database change. This is what the cache holds, one cache per session:

| Key | Holds | Kept for |
|---|---|---|
| `['decks']` | Deck list: `id`, `name`, `cardCount` | The session |
| `['cards', deckId]` | One deck's cards: `id`, `front`, `back` | The session |
| `['studyStats']` | Today's counts | The session |
| `['studyQueue', round]` | One loaded queue | Not kept: `gcTime: 0`. `round` goes up by one each time the queue is fetched again |

### Pages

| Address | `h1` | Browser title |
|---|---|---|
| `/decks` | Your decks | Your decks · Tora |
| `/decks/:deckId` | The deck's name, "Deck" until it is known | The same, then · Tora |
| `/study` | Study | Study · Tora |
| Anything else, or a deck you can't open | Page not found | Page not found · Tora |
| Signed out, at any address | Sign in, or Create an account | The same, then · Tora |

- Use `createBrowserRouter` with one root route and these pages as children. `/` renders `<Navigate to="/decks" replace />`. Export the route table separately, so tests can use `createMemoryRouter`.
- Don't use route loaders or actions. Two fetching systems would mean two sets of rules.
- The root component reads the session. Without a token it renders `AuthScreen`. With one it renders the header and the page.
- The root route has an error page: "Something went wrong" with a button that reloads. It catches rendering bugs that would otherwise leave a blank screen.
- **Titles:** set `document.title` in an effect in `Page`. Don't use React's `<title>` element: `index.html` already has one, and browsers read the first.
- **Focus:** the root moves focus to the `h1` when the page key changes, with `preventScroll`. The page key is the path, or `sign-in` when signed out. Ignore `/`, which only redirects. Store the previous page key and move focus only when the new one differs, so the first page never takes focus. A "first render" flag fails, because React's `StrictMode` runs effects twice in development. React Router's `ScrollRestoration` handles scrolling.
- `Page` always renders its `h1`, loading included. The deck page keeps the same `h1` element when it turns into "Page not found", so focus isn't lost.
- Other headings move up one level: forms and the card front become `h2`.
- Links replace the buttons that change page: deck names, "Study now" and "All decks".

### Session

- `session.ts` holds the token in memory, starting from `localStorage` under the same key, `tora.token`. React reads it with `useSyncExternalStore`. It offers `startSession(token)` and `endSession(reason)`, where the reason is `signed-out` or `expired`.
- **Expiry is detected inside `graphql()`.** When a reply is `UNAUTHENTICATED`, end the session only if that request carried a token and it is still the current one. This one rule covers two traps: `login` returns the same code for a wrong password but sends no token, and a late reply from an old session carries an old token. The `onUnauthenticated` props go away.
- The root renders the signed in part with `key={token}` and creates a new `QueryClient` inside it. A new session therefore starts with an empty cache, and a late save from the old session can only write to the old, unreachable one. Don't share one client and clear it.
- **Other tabs:** listen to the browser's `storage` event. If the stored token differs from the one in memory, adopt it, or show sign in if it is gone. Show no notice, because the reason isn't known.
- Sign out ends the session, then goes to `/`. The "session has expired" notice shows only for `expired`.

### Cache rules

Defaults in `queryClient.ts`:

| Setting | Value | Why |
|---|---|---|
| `networkMode` | `always`, for queries **and** mutations | The default pauses a save made offline and sends it later by itself. That breaks AC-9 |
| Query `retry` | Once, only for `NETWORK_ERROR` | AC-10 |
| Mutation `retry` | `false` | A repeated `answerCard` can record a second review |
| `staleTime` | `0` | Always refresh behind the cached data |
| `gcTime` | `Infinity` | Data lasts until the session ends. It is small |
| `refetchOnWindowFocus` | `true` | AC-7 |

What each change does. "Refresh" means a shared helper that awaits `cancelQueries` and then calls `invalidateQueries` for each key. Cancelling first matters: during a first load, `invalidateQueries` alone keeps waiting for the old request, whose reply would hide the change (tested):

| Change | Write now | Then refresh |
|---|---|---|
| `createDeck` | Add to `['decks']` | `['decks']` |
| `createCard` | Add to `['cards', deckId]` | that list, `['decks']`, `['studyStats']` |
| `updateCard` | Replace in `['cards', deckId]` | that list |
| `deleteCard`, or its `NOT_FOUND` | Remove from `['cards', deckId]` | that list, `['decks']`, `['studyStats']` |
| Closing an edit form whose card is gone | Remove from `['cards', deckId]` | that list, `['decks']`, `['studyStats']` |
| `answerCard`, any outcome | Nothing | `['studyStats']` |
| A new `round` of the study queue, "Check again" and "Try again" included | Nothing | `['studyStats']` |
| Page change | Nothing | `['studyStats']` |

- Put these rules in the `useMutation` options in `src/api/`. Callbacks passed to `mutate()` don't run if the component is gone. Forms await `mutateAsync` for their own state.
- Don't return the refresh promise from `onSuccess`, or the form stays busy until the refresh ends.
- Write only into lists that are already cached.

**Study queue:** `gcTime: 0`, `staleTime: Infinity`, `refetchOnWindowFocus: false`. The position in the queue is component state. Reaching the end, `CONFLICT`, `NOT_FOUND`, "Check again" and "Try again" raise `round`, which loads a fresh first page. Keep today's rules: never send a cursor, and hold back new cards while more due cards wait.

**Deck page:** `cards(deckId)` decides whether the deck exists. `NOT_FOUND` and `BAD_USER_INPUT` both mean "Page not found", even over cached data. The name comes from `['decks']`. If only the deck list fails, show "Deck" as the heading, a "Couldn't load the deck's name" message with "Try again", and the cards.

**Open edits:** each row tells the deck page when its edit form opens and closes. For each open form the page keeps the card and its position. The typed text stays in the form. Build one row list from the API's cards plus any kept card the API no longer returned, at its old position, with the card ID as the key. The table and the "no cards yet" message both follow this list, so editing the only card is safe. Saving then gives today's "This card was deleted" message. The card count above the table counts only cards the API returned.

**Failed refresh:** a list with data keeps it and adds an alert, "Couldn't refresh your decks" or "Couldn't refresh the cards", with the error and "Try again".

**Counts bar:** on error it shows the error and "Reload counts", even over older counts. It keeps its own "you asked to retry" flag and the last error message, set when you press the button and cleared when counts arrive. While the flag is set, the button stays in place and keeps focus, and the error gives way to "Loading your counts…" until the reply. Don't read this from the query's status: after a failed first load, fetching again sets it back to `pending` and drops the error (tested). A refresh you didn't ask for changes nothing until its reply arrives: the error and button stay.

### API surface

No GraphQL change. The web client keeps using these on `POST /query`:

| Operation | Key inputs | Key outputs | Auth | Codes the page acts on |
|---|---|---|---|---|
| `register` | `username`, `password` | `id` | public | shown in the form |
| `login` | `username`, `password` | `token` | public | `UNAUTHENTICATED` means a wrong password here |
| `decks` | none | `id`, `name`, `cardCount` | bearer | none |
| `createDeck` | `name` | the deck | bearer | shown in the form |
| `cards` | `deckId` | `id`, `front`, `back` | bearer | `NOT_FOUND`, `BAD_USER_INPUT`: not found page |
| `createCard`, `updateCard` | `deckId` or `cardId`, `front`, `back` | the card | bearer | `NOT_FOUND` on update: card deleted |
| `deleteCard` | `cardId` | the ID | bearer | `NOT_FOUND`: already deleted, treat as done |
| `dueCards`, `newCards` | `first` | cards with their state, `hasNextPage` | bearer | none |
| `answerCard` | `cardId`, `rating` | `cardId` | bearer | `CONFLICT`, `NOT_FOUND`: reload the queue |
| `studyStats` | none | the counts | bearer | none |

### Value sourcing

| Action | Value produced or displayed | Source |
|---|---|---|
| Open a deck | Which deck | `:deckId` in the address |
| Open a deck | Its name | `['decks']`, matched by ID. No query returns one deck |
| Open a deck | Whether it exists for you | The error code of `cards(deckId)` |
| Return after expiry | The page to show | The address, which never changed |
| Any request | The bearer token | `session.ts`, read once when the request is sent |
| `UNAUTHENTICATED` reply | Whether to end the session | The token that request carried, compared with the current one |
| Sign in form | The notice | The reason passed to `endSession` |
| Header | The current page | The path, through `NavLink`, which sets `aria-current="page"`. Decks uses `end`, because `NavLink` also matches longer paths. Tora is a plain `Link` |
| Header | The counts | `studyStats` |
| Add or delete a card | The new `cardCount` | `decks`, fetched again. Not computed in the browser |
| Deploy check | The site address | `SITE_URL`, already set |

### Generated types

- `codegen.ts` in `apps/web` reads `../api/internal/interfaces/graphql/schema/*.graphqls` and the queries in `src/`, leaving out tests and `src/api/generated/`.
- Use the `client` preset with `documentMode: 'string'`, `useTypeImports: true`, `scalars: { ID: 'string' }`, `fragmentMasking: false` and `gqlTagName: 'gql'`. These settings were tried on the real schema and compile with this project's TypeScript 6 options, `erasableSyntaxOnly` included.
- Queries are written with `gql(...)`. `graphql()` takes the resulting document and infers its variables and result, so callers stop naming result types.
- `pnpm codegen` generates the files. ESLint ignores them.
- In `web.yml`, run `pnpm codegen` after the install, then fail if `git status --porcelain` prints anything, as `api.yml` does. Add `apps/api/internal/interfaces/graphql/schema/**` to both path filters.

### Production

- Add a CloudFront Function on `viewer-request` of the **default** behaviour. If the path starts with `/decks/`, or its last part has no dot, change it to `/index.html`. The first rule covers a deck link copied with a full stop. No built file may live under `/decks/`. Everything else passes through, so a missing asset still fails. `/query` has its own behaviour and never reaches this function.
- Don't add custom error pages. They would hide `/query` errors.
- Addresses must not start with `/query`, which the Vite dev server forwards to the API, and must not have a dot in their last part.
- `check-site.sh` also requests `$SITE_URL/decks` and expects the page. Update its test in `apps/api/test/deploy/scripts_test.go`.

### Layout

- The design source is today's plain look. No design file exists yet. Feature 10 or a later Figma file can change the token values.
- Styles use CSS Modules. The only tokens are `--space-s` (0.5rem), `--space-m` (1rem), `--page-width` (48rem, as today), `--color-border` and `--color-focus`. Build the two colours from the system colours `CanvasText` and `Canvas`, so light and dark both work.
- Component inventory: `Header` and `Page`, both new. No images.
- The first item is a "Skip to content" link that appears on focus.

### Key invariants

- `graphql()` is the only caller of `fetch`, and the session module is the only reader of the stored token.
- One session, one cache.
- No save is repeated or delayed by the app. Only a person sends it again.
- The not found page never says whether a deck belongs to someone else.
- Generated files match the schema on every commit that CI accepts.

### Security model

- Ownership stays on the server. The router hides nothing by itself: an address is not permission.
- Sign in has no return address parameter, so there is no open redirect (a link that sends you to another site after sign in).
- The cache lives in memory only. Never save it to `localStorage`.
- The production Content Security Policy stays as it is. Don't add inline styles or scripts in HTML.
- No new personal data and no compliance scope.

### Critical test scenarios

- Happy path: open `/decks`, follow a deck link, reload, go back, verifies **AC-1**, **AC-4**
- Production: reload a deck address on the live site. `/decks/abc.` shows the not found page. Request `/assets/missing.js` and get an error, not HTML, verifies **AC-2**
- An unknown address, `NOT_FOUND` and `BAD_USER_INPUT` give the same page, verifies **AC-3**
- The session expires on `/decks/d1`, then sign in shows that deck. Sign out there, then sign in shows the deck list, verifies **AC-5**
- A wrong password shows its own message and no "expired" notice, verifies **AC-5**
- Title, one `h1` and focus on each page. Nothing takes focus on the first load, tested inside `StrictMode`, verifies **AC-6**
- Return to the deck list with the reply held back: the old list shows at once, verifies **AC-7**
- Counts refresh after an answer, a new card, a delete, "Check again" and a page change, verifies **AC-8**
- Add a card while the counts or the deck list are still loading for the first time: the late reply doesn't win, verifies **AC-8**
- With `fetch` failing and the browser offline, one press on a rating sends one request and shows an error. Going online sends nothing, verifies **AC-9**
- Leave `/study` and return: the queue is fetched again and no old card appears, verifies **AC-9**
- A list with data whose refresh fails keeps its rows. `RATE_LIMITED` isn't retried, `NETWORK_ERROR` is retried once, verifies **AC-10**
- The first counts load fails, then "Reload counts" keeps its focus until the counts arrive, verifies **AC-10**
- User A signs out and B signs in: none of A's decks appear, even when A's reply arrives late, verifies **AC-11**
- A `storage` event that removes or changes the token, verifies **AC-11**
- Type in an edit form, then refresh without that card: the text stays, also when it was the deck's only card, verifies **AC-12**
- Change a schema field without generating: the CI step fails, verifies **AC-13**

## Build plan

The order follows Tracer Bullet: the deck list goes through every layer first, production included, then the other pages follow.

**Slice 1: the deck list through every layer**
1. [x] Add the packages, `codegen.ts`, the `pnpm codegen` script and the ESLint ignore. Make `graphql()` accept generated documents, and still accept plain strings until task 11, satisfies **AC-13**
2. [x] Add the CI drift step and the schema path to `web.yml`, satisfies **AC-13**
3. [x] Add `session.ts` with expiry inside `graphql()` and the `storage` listener, and remove `token.ts`, satisfies **AC-5**, **AC-11**
4. [x] Add `queryClient.ts`, and `api/decks.ts` with its cache rules, satisfies **AC-7**, **AC-9**, **AC-10**
5. [x] Add the route table, root, `Header`, `Page`, tokens and `NotFoundScreen`, then move the deck list and sign in to them. Add test helpers that render the app at an address and set the session, and stub `window.scrollTo`, which jsdom lacks, satisfies **AC-1**, **AC-3**, **AC-4**, **AC-5**, **AC-6**
6. [x] Add the CloudFront Function, the `/decks` request in `check-site.sh`, its test, and the order of work in `infrastructure/README.md`, satisfies **AC-2**

**Slice 2: the deck page**

7. [x] Move the deck page to its address, with `api/cards.ts`, its cache rules and the not found cases, satisfies **AC-1**, **AC-3**, **AC-7**, **AC-8**, **AC-10**
8. [x] Keep open edits when a refresh drops their card, satisfies **AC-12**

**Slice 3: study and counts**

9. [x] Move the counts to `api/study.ts`, refreshed by the table above, satisfies **AC-7**, **AC-8**, **AC-10**
10. [x] Move the study page to its address, with the queue rules, satisfies **AC-1**, **AC-6**, **AC-9**

**Slice 4: finish**

11. [x] Remove `types.ts`, plain string queries, the `View` state and the `onUnauthenticated` and `onCountsChanged` props, satisfies **AC-7**, **AC-13**
12. [x] Update the "no router, so it needs no fallback page" line in spec 0001, satisfies **AC-2**
13. [ ] Apply the infrastructure, deploy, and check the live site, satisfies **AC-2**

You run task 13, because it changes AWS. Work isn't released until all four slices are merged, so users never see half of the pages moved.

## Migration plan

**Strategy**: replace directly. The web client is small and has tests for each screen.

**Phases**:
1. Run `terraform apply` in `infrastructure/production`. The current web app keeps working: a page address simply starts to return the app.
2. Run the deploy workflow.

**Rollback**: revert the merge and deploy again. The workflow's "go back" button moves only the API, not the web files. The CloudFront Function can stay, because it does no harm to the old app.

**Risks**: if you deploy before phase 1, the new check fails, the API returns to its previous version, and the web files are not uploaded. Nothing breaks for users. Apply, then deploy again. The same check runs when you use the "go back" button.

## Consequences

**Positive**:
- Reload, bookmarks and back work, and features 10 to 15 have pages to build on.
- Fetching, retry and expiry rules live in one place instead of every screen.
- A schema change that breaks the web client fails CI.

**Negative / tradeoffs**:
- Two runtime libraries to keep updated and a larger download, where there were none.
- More requests: each page open, tab return and card change fetches again. API Gateway allows 10 a second for everyone.
- Caches bring a new kind of bug: data that is out of date. A new mutation must state what it refreshes.
- Most screen tests need changes, because navigation uses links and an address.
- An API change to the schema now also needs `pnpm codegen` in `apps/web`.
- Unsaved text in a form is lost when you leave the page or the session changes, as today.

**Neutral**:
- An unknown address returns HTTP 200 with the not found page, because the server can't tell. This is fine for an app behind sign in.
- An address outside `/decks/` with a dot in its last part, such as `/a.b`, shows CloudFront's error in production instead of the app's page.

## Follow-up

- [ ] After the build, record in `apps/web/AGENTS.md` the router, cache, session and generated type conventions, and the `react-router-data-mode` skill. Several current lines there become wrong. `/sync` owns this
- [ ] After the build, add the web types to the code generation table in the root `AGENTS.md`
- [ ] Dependabot doesn't cover npm packages. Consider adding them, now that the web client gains runtime libraries
- [ ] Feature 12 takes over `/` and moves the counts out of the header
- [ ] Skills found but not chosen, so don't offer them again: `tanstack-query-best-practices` (`deckardger/tanstack-agent-skills`) and `cloudfront` (`aws/agent-toolkit-for-aws`)
