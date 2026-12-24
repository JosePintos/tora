# Tora web

The browser client for Tora: sign in, decks, cards, the study screen and today's stats. It is built with React 19, TypeScript and Vite, and talks only to the GraphQL API at `/query`. Its visual style is called Paper, in light and dark. So far only the study page uses it fully.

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
| `pnpm lint` | Runs ESLint |
| `pnpm codegen` | Generates the API types again. Run it after changing the schema or a query, and commit the result |
| `pnpm build` | Checks the types, then builds into `dist/` |
| `pnpm preview` | Serves the built files locally, and forwards `/query` like the dev server |

## Where things are

| Path | Contents |
|---|---|
| `src/routes.tsx` | The address of each page, and what they all share |
| `src/layout/` | The header and the frame of each page |
| `src/StudyStatsBar.tsx` | Today's study counts, in the header |
| `src/api/` | The GraphQL request function, the session, the shared cache and the generated types |
| `src/screens/` | One component per page |
| `src/test/` | Test setup and the fake API |

Conventions, testing advice and gotchas are in [AGENTS.md](AGENTS.md). In production, the web app and `/query` must share one address. The [infrastructure guide](../../infrastructure/README.md) covers that setup.
