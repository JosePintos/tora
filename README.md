# Tora

[![API](https://github.com/JosePintos/tora/actions/workflows/api.yml/badge.svg?branch=main)](https://github.com/JosePintos/tora/actions/workflows/api.yml)
[![Web](https://github.com/JosePintos/tora/actions/workflows/web.yml/badge.svg?branch=main)](https://github.com/JosePintos/tora/actions/workflows/web.yml)

Tora is a Japanese learning app built on spaced repetition: you make flashcards, and it brings each one back shortly before you would forget it.

It has a Go and GraphQL API, a React web client and a PostgreSQL database. It runs on AWS for about $14 a month. I built it to study Japanese, and to practise designing, shipping and operating a small production system.

<!-- Add a screenshot or a short GIF of the study screen here. -->

## What it does

- **Decks and cards:** create decks, and add, edit and delete cards.
- **Study:** see the front, reveal the back, and rate your recall as Again, Hard, Good or Easy. Due cards come before new ones.
- **Scheduling:** [FSRS](https://github.com/open-spaced-repetition/go-fsrs) picks each card's next review, aiming for 90% recall.
- **A daily pace:** up to 20 new cards a day, so a big deck doesn't bury you in reviews a week later.
- **Stats:** what is due now, how many new cards are left today, and what you have reviewed.

The MVP is complete and deployed. Public registration is closed, so to try Tora, [run it locally](#run-it-locally). The web client has its first visual style, in light and dark. So far only the Today, study and sign in pages use it fully.

## Architecture

The backend is one deployable modular monolith, split into six bounded contexts: `user`, `deck`, `card`, `dictionary`, `review` and `story`. Each one uses hexagonal architecture, so its business rules know nothing about GraphQL or PostgreSQL.

```mermaid
flowchart LR
    client[GraphQL resolvers] --> services
    subgraph context[One bounded context]
        services[Application services] --> domain[Domain]
        services --> ports[Ports]
        adapters[Adapters] -. implement .-> ports
    end
    adapters --> db[(PostgreSQL)]
    adapters --> fsrs[FSRS library]
    adapters --> other[Another context's service]
```

In production, the web app and the API share one HTTPS address:

```mermaid
flowchart LR
    browser[Browser] -->|HTTPS| cf[CloudFront]
    cf -->|"web files"| s3[Private S3 bucket]
    cf -->|"/query"| gw[API Gateway]
    gw --> api[API on Lambda]
    api --> rds[(RDS PostgreSQL, private network)]
    gh[GitHub Actions] -->|migrations| migrate[Migrate Lambda]
    migrate --> rds
```

| Part | Tools |
|---|---|
| API | Go, gqlgen, pgx, sqlc, golang-migrate, go-fsrs |
| Web | React 19, TypeScript, Vite, Vitest |
| Database | PostgreSQL 17 |
| Infrastructure | AWS (CloudFront, S3, API Gateway, Lambda, RDS), Terraform, Docker |
| CI/CD | GitHub Actions, signing in to AWS with OIDC instead of stored keys |

## Decisions worth reading

- **[A modular monolith](docs/adrs/monolith.md).** One service is simpler to run. [Contexts talk only through ports](docs/adrs/context-integration.md), so one could still be extracted later.
- **[FSRS instead of SM-2](docs/adrs/review-scheduling.md).** It models how memory fades. The library sits behind a port, so it can be replaced without touching the domain.
- **[Errors have kinds](docs/adrs/error-kinds.md).** Clients get stable codes. An error nobody classified is logged and hidden, so forgetting one never leaks details.
- **Other people's data looks missing.** Asking for someone else's card returns the same `NOT_FOUND` as a card that doesn't exist, so IDs can't be probed.
- **Two answers at once can't overwrite each other.** Saving an answer uses an optimistic check, and the one that loses gets `CONFLICT`.
- **[Lambda and RDS, designed around cost](docs/specs/_root/0001-deploy-to-aws/index.md).** The spec covers the design, and [its rationale](docs/specs/_root/0001-deploy-to-aws/rationale.md) the options I compared.
- **Deploys undo themselves.** If the site check fails, users go back to the previous API version. Migrations are never undone, so each one must also work with the version before it.

[Known gaps](docs/known-gaps.md) lists the limits I know about and have accepted for now.

## Run it locally

You need Docker, Go (the version in [`go.mod`](apps/api/go.mod)), Node 24, pnpm and the [`migrate`](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate) CLI.

1. From the repo root, start the database:

   ```bash
   docker compose up -d postgres
   ```

2. Create `apps/api/.env`:

   ```dotenv
   APP_ENV=development
   PORT=8080
   DATABASE_URL=postgres://postgres:postgres@localhost:5432/tora?sslmode=disable
   JWT_SECRET=<any long random string>
   REGISTRATION_ENABLED=true
   ```

3. Apply the migrations and start the API:

   ```bash
   cd apps/api
   migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/tora?sslmode=disable" up
   go run ./cmd/server
   ```

4. In another terminal, from the repo root, start the web client:

   ```bash
   pnpm install
   pnpm dev:web
   ```

Open the address Vite prints, usually <http://localhost:5173>, and create an account.

The [API README](apps/api/README.md) covers settings, code generation and linting. The [infrastructure guide](infrastructure/README.md) goes from an empty AWS account to a running site.

## Tests

```bash
# Web, from the repo root
pnpm --filter web test

# API, from apps/api (needs: docker compose up -d postgres-test)
go test -p 1 ./...
```

The API has unit tests, integration tests against a real PostgreSQL, and an end-to-end test of the full study loop over HTTP. CI also runs the Go race detector, linters, a vulnerability scan, and a check that generated code is up to date.

## Repository layout

| Path | Contents |
|---|---|
| [`apps/api`](apps/api) | Go API |
| [`apps/web`](apps/web) | React web client |
| [`infrastructure`](infrastructure) | Terraform and the AWS guide |
| [`docs`](docs) | Vision, domain, decisions, specs and reviews |
| [`.github/workflows`](.github/workflows) | CI and the Deploy button |

I build Tora with AI coding tools. Their project instructions are in [`AGENTS.md`](AGENTS.md).

## License

[MIT](LICENSE)
