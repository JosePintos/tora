# Web client

## Overview

The browser client for Tora: sign in, the Today page, decks, cards, stories, your kanji and the study screen. It talks only to the GraphQL API at `/query`. The rules in the root `AGENTS.md` apply here too.

## Stack

React 19, TypeScript, Vite, React Router (data mode), TanStack Query, Vitest with Testing Library and jsdom, Playwright with axe for the browser test. GraphQL Code Generator writes the API types. There is no GraphQL client library or component library. The design is in [spec 0002](../../docs/specs/_root/0002-web-pages-and-data-layer/index.md).

## Key files

| File | Owns |
|---|---|
| `src/routes.tsx` | The route table, the signed in and signed out views, and focus when the page changes |
| `src/layout/` | `Header` (navigation, sign out, and the number of ready cards from `ReadyCount`, except on Today and Study), `Footer` (the About link) and `Page` (`<main>`, the `h1` and the browser title) |
| `src/api/graphql.ts` | The only place that calls `fetch`; error codes and messages |
| `src/api/session.ts` | The current token and why the last session ended. The only module that reads or writes the stored token |
| `src/api/queryClient.ts` | Cache defaults, and the `refresh` helper |
| `src/api/decks.ts`, `cards.ts`, `study.ts`, `dictionary.ts`, `stories.ts`, `kanji.ts` | Queries, mutations, and what each change refreshes |
| `src/api/generated/` | Generated types. Never edit them by hand |
| `src/screens/` | One component per page. `StudyScreen` also has `StudyCard`, `StudySummary` and the pure session logic in `studySession.ts`. `TodayScreen` has its pure rules in `today.ts`. `cardSearch.ts` has the pure rules of the card search, and its `cardKeys` is the only place that lists the texts a search covers. `wordChoice.ts` has the pure rules of the dictionary search: what to send, and what goes on the card. `kanjiChoice.ts` has the ones for the kanji of a word, and `openStories.ts` the ones for the open text boxes of the Stories page. `KanjiScreen` is the page of one kanji, and `KanjiListScreen` lists them all. Link to a kanji with `kanjiAddress` |
| `src/components/` | Shared pieces: `Button`, `ButtonLink` (a link that looks like a button), and `CardText` for the front, reading, back or sentence of a card |
| `src/styles/tokens.css` | The Paper style's CSS variables, for light and dark |
| `src/styles/cardFont.ts` | Loads the Japanese serif font after the first page |
| `src/test/api.ts` | The fake API for tests (`mockApi`, `apiError`, `deferred`) |
| `src/test/app.tsx` | `renderApp(address)`, which opens the whole app at an address |
| `e2e/` | The browser test, and `site.ts`, the local server that stands in for CloudFront. `webTf.ts` reads the headers and address rules from `web.tf` |

## Commands

Run from `apps/web`:

```bash
pnpm dev      # forwards /query to http://localhost:8080; set TORA_API_URL to change it
pnpm lint
pnpm test     # Vitest, one run
pnpm e2e      # the browser test: builds, then runs on the real API; needs Go, postgres-test and Playwright's Chromium (see README.md)
pnpm codegen  # generates the API types again, from the schema and the queries
pnpm build    # typechecks the app and its tests, then bundles
```

## Conventions

- Send every request through `graphql()`. Pass user input in `variables`, never inside the query text.
- Branch on `GraphQLError.code`, never on the message. Show errors with `errorMessage(err)`.
- `graphql()` ends the session on `UNAUTHENTICATED`, but only if the request carried the current token. Screens don't handle it.
- Load data with the hooks in `src/api/`, not in effects. Don't use route loaders, actions, `Form` or `useFetcher`: TanStack Query owns the data.
- Each session gets its own `QueryClient` (`key={token}` in `routes.tsx`). Never share one between sessions, or save the cache to storage.
- A new mutation states what it refreshes, in its `useMutation` options in `src/api/`. Callbacks passed to `mutate()` don't run once the screen is gone. Use `refresh`, which cancels running requests first, and don't return its promise from `onSuccess`, or the form stays busy.
- A change to a card also refreshes the dictionary searches, because they say which decks have the word. Use `refreshWordSearch` in `cards.ts` for that: `refresh` matches only a whole key.
- A change to a card or a story can show on any kanji page and in the list of kanji. Call `forgetKanjiPages` from `src/api/kanji.ts` after it, also when it failed, unless the API answered `BAD_USER_INPUT`: the change may have been saved with only its reply lost.
- Never let the app repeat a save or send it later: keep `networkMode: 'always'` and mutation `retry: false`.
- Write queries with `gql(...)`. After changing one, or the schema, run `pnpm codegen` and commit the result. CI fails if they differ.
- Wrap each page in `Page`, also while it loads, so it has one `h1` and a title. Change page with `Link`, not a button.
- The visual style is Paper, from [spec 0003](../../docs/specs/_root/0003-study-session/index.md). Use semantic HTML, CSS Modules and the variables in `tokens.css`, never a fixed colour. Text and controls must meet WCAG 2.2 AA in light and dark.
- Show card text with `CardText`, which keeps line breaks and sets the font and language. It is inline, so give each text a block element of its own.
- Shortcuts of a single key work only while focus is in their own area, never on the whole document. They ignore held keys, and any press with Ctrl, Alt or Meta.
- A form with text areas gets its keys from `useSendKeys`: Ctrl+Enter or ⌘ Enter sends it, and Enter adds a line.
- Ratings can't be undone. Send every one through `rate()` in `StudyCard`, which ignores presses for 300 ms after the answer shows and while an answer saves.
- Keep a live region on the page from the start, and change only its text. One that arrives with its text is often not read. When focus moves at the same moment, delay the text with `useAnnounced`.
- Where a screen shows data from JMdict or KANJIDIC2, name its source with `Credit`. The licence requires it. Saved cards need none.
- Mark Japanese text and inputs with `lang="ja"`. Use `role="alert"` for errors, `role="status"` for notices, and a real `<label>` for each input.

## Testing

- Tests sit beside the source as `*.test.tsx`. Import `describe`, `it`, `expect` and `vi` from `vitest`; globals are off.
- Fake the network with `mockApi`, which replaces `fetch`. Don't mock `graphql()`, so request building and error mapping run too.
- Open a page with `renderApp('/decks')`. It signs you in unless you pass `token: null`.
- Name every GraphQL operation, because `mockApi` routes replies by that name.
- Find elements by role or visible text, and use `userEvent` for interaction.
- The browser test in `e2e/` studies two cards in Chromium, finds a word in the sample dictionary, saves it with its kanji and studies them, writes stories, and checks Today, the deck page, About, sign in and sign up on a phone width, with nothing faked. Its design is in [spec 0004](../../docs/specs/_root/0004-browser-test/index.md). Playwright runs `*.e2e.ts`, and Vitest runs the `*.test.ts` files there.
- The browser test allows no exceptions: no retries, no ignored console errors, no excluded accessibility rules. Fix the cause instead.
- It finds elements by their labels and text, so update it when you change the words on the sign in, Today, decks or study pages.
- It reads the security headers and address rules from `infrastructure/production/web.tf`. Never copy them into the test. A form that `e2e/webTf.ts` doesn't know stops the run, so teach it the new form.

## Gotchas

- An address must not start with `/query`, which goes to the API, or have a dot in its last part, which CloudFront reads as a file. Only `/decks/...` may have the dot, so no built file may live there.
- The CloudFront rule for page addresses is in `infrastructure/production/web.tf`, and `src/pageAddress.test.ts` tests it.
- In development, `StrictMode` runs effects twice, so opening Study sends `StudyQueue` twice. The production build sends one.
- The study queue always fetches the first page and never sends a cursor. Answered cards leave the lists, and a card rated "Again" soon becomes due again.
- While more due cards wait beyond the page, the study screen holds back new cards so due cards stay first.
- `CONFLICT` on an answer reloads the queue. It does not detect a stale screen, because `answerCard` sends no version.
- Fonts must stay separate files: the Content Security Policy blocks `data:` addresses. `assetsInlineLimit` in `vite.config.ts` does this.
- The browser clicks a focused button on each repeat of a held Enter. A key handler must call `preventDefault()` to stop it; returning early is not enough.
- The password limit counts bytes on the server. Don't add `minLength` or `maxLength`, which count characters.
- The dev proxy exists only in `vite dev`. A deployment must serve the web app and `/query` from the same origin.
- `erasableSyntaxOnly` is on, so TypeScript enums and constructor parameter properties don't compile. Use string unions.

## Agent skills

- [react-router-data-mode](../../.claude/skills/react-router-data-mode/): `remix-run/agent-skills`, React Router's data mode. The conventions above override its advice on loaders, actions, `Form` and `useFetcher`.
- [playwright-best-practices](../../.claude/skills/playwright-best-practices/): `currents-dev/playwright-best-practices-skill`, writing and debugging Playwright tests. Spec 0004 overrides its advice on retries, page objects and allowed console errors.
- Declined: MCP servers for Playwright and axe
- Declined: Agent Skills and MCP servers for `@fontsource/noto-serif-jp`

_Drafted by /audit from the repo, worth a quick human pass. Edit freely: once a line stops matching this draft, later runs treat it as curated and will flag rather than overwrite it._
