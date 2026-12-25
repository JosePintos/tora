# Tora web

The browser client for Tora: sign in, the Today page, decks, cards and the study screen. It is built with React 19, TypeScript and Vite, and talks only to the GraphQL API at `/query`. Its visual style is called Paper, in light and dark. So far only the Today, study and sign in pages use it fully.

## Getting started

You need Node 24, pnpm and the API running on port 8080 (see the [API README](../api/README.md)). From the repo root:

```bash
pnpm install
pnpm dev:web
```

Open the address Vite prints, usually <http://localhost:5173>. The dev server forwards `/query` to `http://localhost:8080`. Set `TORA_API_URL` to use an API somewhere else.

## Commands

Run these from `apps/web`:

| Command | What it does |
|---|---|
| `pnpm dev` | Starts the dev server |
| `pnpm test` | Runs the tests once |
| `pnpm e2e` | Runs the browser test: builds the app, then studies two cards in a real browser with the real API |
| `pnpm lint` | Runs ESLint |
| `pnpm codegen` | Generates the API types again. Run it after changing the schema or a query, and commit the result |
| `pnpm build` | Checks the types, then builds into `dist/` |
| `pnpm preview` | Serves the built files locally, and forwards `/query` like the dev server |

The browser test needs Go, the test database, and Playwright's browser, which you install once. From the repo root:

```bash
docker compose up -d postgres-test
pnpm --filter web exec playwright install --only-shell chromium
pnpm --filter web e2e
```

It uses its own database, `tora_browser`, and serves the app with the security headers and address rules in `infrastructure/production/web.tf`. After a failure, `test-results/` has a recording that you can open with `pnpm exec playwright show-trace <file>`.

## Where things are

| Path | Contents |
|---|---|
| `src/routes.tsx` | The address of each page, and what they all share |
| `src/layout/` | The header, with its number of ready cards, and the frame of each page |
| `src/api/` | The GraphQL request function, the session, the shared cache and the generated types |
| `src/screens/` | One component per page. `today.ts` and `studySession.ts` hold the rules of the Today and study pages |
| `src/components/` | Buttons, links that look like buttons, and the text of a card |
| `src/test/` | Test setup and the fake API |
| `e2e/` | The browser test and the server it uses in place of CloudFront |

Conventions, testing advice and gotchas are in [AGENTS.md](AGENTS.md). In production, the web app and `/query` must share one address. The [infrastructure guide](../../infrastructure/README.md) covers that setup.
