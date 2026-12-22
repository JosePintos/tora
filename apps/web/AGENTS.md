# Web client

## Overview

The browser client for Tora: sign in, decks, cards and the study screen. It talks only to the GraphQL API at `/query`. The rules in the root `AGENTS.md` apply here too.

## Stack

React 19, TypeScript, Vite, Vitest with Testing Library and jsdom. There is no router, state library, GraphQL client library or component library.

## Key files

| File | Owns |
|---|---|
| `src/App.tsx` | Session state, sign out, and which screen is showing |
| `src/api/graphql.ts` | The only place that calls `fetch`; error codes and messages |
| `src/api/token.ts` | Reading and storing the session token |
| `src/api/types.ts` | API types, written by hand to match the `.graphqls` schema |
| `src/screens/` | One component per screen, with its queries and mutations in the same file |
| `src/test/api.ts` | The fake API for tests (`mockApi`, `apiError`, `deferred`) |

## Commands

Run from `apps/web`:

```bash
pnpm dev      # forwards /query to http://localhost:8080; set TORA_API_URL to change it
pnpm lint
pnpm test     # Vitest, one run
pnpm build    # typechecks the app and its tests, then bundles
```

## Conventions

- Send every request through `graphql()`. Pass user input in `variables`, never inside the query text.
- Branch on `GraphQLError.code`, never on the message. Show errors with `errorMessage(err)`.
- After sign in, every request handles `UNAUTHENTICATED` by calling the `onUnauthenticated` prop. `App` then clears the token and shows a notice.
- Model loading as one `Load` union with a `status` field, not several booleans.
- Effects that fetch set a `cancelled` flag in their cleanup, so a late response is ignored.
- Keep callbacks that screens list as effect dependencies stable with `useCallback`. A new identity on each render would fetch again.
- When the schema changes, update `src/api/types.ts` by hand. Add only the fields the screens use.
- The UI is unstyled on purpose until a design direction is chosen. Use plain semantic HTML.
- Mark Japanese text and inputs with `lang="ja"`. Use `role="alert"` for errors, `role="status"` for notices, and a real `<label>` for each input.

## Testing

- Tests sit beside the source as `*.test.tsx`. Import `describe`, `it`, `expect` and `vi` from `vitest`; globals are off.
- Fake the network with `mockApi`, which replaces `fetch`. Don't mock `graphql()`, so request building and error mapping run too.
- Name every GraphQL operation, because `mockApi` routes replies by that name.
- Find elements by role or visible text, and use `userEvent` for interaction.

## Gotchas

- The study queue always fetches the first page and never sends a cursor. Answered cards leave the lists, and a card rated "Again" soon becomes due again.
- While more due cards wait beyond the page, the study screen holds back new cards so due cards stay first.
- `CONFLICT` on an answer reloads the queue. It does not detect a stale screen, because `answerCard` sends no version.
- The password limit counts bytes on the server. Don't add `minLength` or `maxLength`, which count characters.
- The dev proxy exists only in `vite dev`. A deployment must serve the web app and `/query` from the same origin.
- `erasableSyntaxOnly` is on, so TypeScript enums and constructor parameter properties don't compile. Use string unions.

_Drafted by /audit from the repo, worth a quick human pass. Edit freely: once a line stops matching this draft, later runs treat it as curated and will flag rather than overwrite it._
