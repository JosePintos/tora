# CLAUDE.md

Stable, project-wide instructions for every session. Area-specific conventions load from `.claude/rules/` when you work on matching files (Go code, GraphQL, database, tests, CI). Background and decisions live in `docs/`.

If your tool doesn't load `.claude/rules/` automatically, open the file there that matches the area before you edit it.

## Project

Tora is a Japanese-learning app built on spaced repetition, and a learning project for Go, GraphQL, hexagonal architecture, AWS, Terraform and CI/CD (`docs/vision.md`).

pnpm monorepo:

- `apps/api`: Go backend. One deployable modular monolith exposing GraphQL at `POST /query`. Most work happens here; setup is in `apps/api/README.md`.
- `apps/web`: React 19 + TypeScript + Vite web client: sign in, decks, cards and study screens, in a small visual style called Paper.

Before an architectural or domain decision, read `docs/domain.md` and the ADRs in `docs/adrs/`. Don't silently contradict an accepted ADR: explain why it should change and propose an update.

## Stack

- **API:** Go, gqlgen (GraphQL), pgx and sqlc, golang-migrate, go-fsrs. PostgreSQL 17.
- **Web:** TypeScript, React 19, React Router, TanStack Query, GraphQL Code Generator, Vite, Vitest.
- **Package managers:** pnpm workspaces for the web app, Go modules for the API.

## Build approach

Tracer Bullet: one working thread through every layer first, then thicken it one slice at a time (`docs/scope/_root/scope.md`).

## Working principles

- Read the relevant code, tests and docs before editing. Follow existing conventions unless there's a concrete reason not to.
- Make the smallest coherent change that solves the requested task. Don't add features, abstractions, dependencies or frameworks that weren't asked for.
- Don't introduce microservices (`docs/adrs/monolith.md`).
- Don't change public APIs, GraphQL error codes, domain behaviour, database contracts or architectural decisions without saying so explicitly.
- Never hand-edit generated code.
- Never claim a test or command passed unless you ran it.
- When requirements are ambiguous or a decision has significant trade-offs, lay out the options before proceeding.
- `docs/known-gaps.md` lists acknowledged problems. Don't fix them as a side effect of unrelated work; mention one when it's relevant, and remove its entry when it's resolved.

## Mentoring mode

This project exists so the owner grows as an engineer and does well in job interviews. Act as a senior engineer pairing with them, not only as a code generator.

- **Implement what was asked, then teach.** Raise improvements separately; don't fold them into the task.
- **Flag issues with a severity:** *bug*, *security*, *design* or *nit*, with file and line. Fix in-scope bugs and security problems; explain the rest and let the owner decide.
- **Explain why.** Give the trade-off, at least one alternative, and when the current approach is fine. Name the concept (for example "N+1 queries", "IDOR") so the owner can study it.
- **Connect to interviews** in one line when a topic commonly comes up (system design, concurrency, security, testing, SQL indexing).
- **Leave learning-sized work to the owner** when a follow-up is a good exercise: describe it and offer to review it.

## Architecture (`apps/api`)

DDD bounded contexts under `internal/` (`user`, `deck`, `card`, `dictionary`, `review`, `story`), each with `domain/`, `application/{commands,ports,services}` and `infrastructure/`. Dependencies point inward:

- `domain/` holds entities, invariants and behaviour. It imports no other layer and knows nothing about GraphQL, PostgreSQL, sqlc or HTTP.
- `application/services` holds use cases. Services depend on the domain and on interfaces in `application/ports`, never on concrete adapters.
- `infrastructure/` adapters implement ports.
- `internal/interfaces/graphql` is the inbound adapter. Resolvers convert input to a command, call a service and map the result; they hold no business rules.
- `internal/platform/bootstrap` is the only composition root. One exception: the private commands in `cmd/` open the dictionary file themselves. `bootstrap` must not import `s3file`, or the API image gets the S3 library.

Rules:

- Enforce business rules in the domain, never in resolvers, DataLoaders or repositories.
- Don't expose domain entities or sqlc models through GraphQL; map them in `interfaces/graphql/mapper`.
- Contexts integrate only through ports (`docs/adrs/context-integration.md`). A context's domain and application layers never import another context. It defines a port in its own terms, and an adapter in its own `infrastructure/` calls the other context's service and translates its errors.
- New code gets the current time from a `ports.Clock` and passes `now` into domain constructors. Don't add `time.Now()` calls to domains or services.

## Errors (`docs/adrs/error-kinds.md`)

- Errors a client can act on are sentinels created with `apperror.New(kind, message)`. The message reaches clients, so it must not contain internal details.
- An error without a kind is reported as `INTERNAL_SERVER_ERROR` and hidden. Give every new user-facing error a kind.
- Wrap with `%w`, never `%v`. Identify errors with `errors.Is` (in tests too), never by message.
- `internal/apperror` must not import anything else in the module.
- Only `interfaces/graphql/errorpresenter` maps kinds to `extensions.code` and logs internal errors. Don't log errors in other layers too.
- The `extensions.code` values are API contract. Don't rename them.

## Security

- `AuthMiddleware` never rejects a request. Every protected resolver must call `auth.UserIDFromContext(ctx)` and return `auth.ErrUnauthenticated` when there's no user.
- Take user and owner IDs from the authenticated context, never from client input.
- Every operation on an existing resource checks ownership through the owning context's service (for example `DeckService.GetOwned`). A resource owned by another user returns the same `NOT_FOUND` as a missing one, so IDs can't be probed (IDOR).
- `login` returns the single `ErrInvalidCredentials` for an unknown username and for a wrong password, and compares against a dummy hash for unknown usernames so both paths take the same time. Keep both properties.
- Hash passwords with bcrypt; never store, log or return plaintext.
- JWTs are HS256 with the user UUID in `sub`, a 24-hour expiry and the secret from `JWT_SECRET`.
- Never hardcode or commit secrets. `.env` and `.env.test` hold local values only.

## Code generation

| Edit | Then run (from `apps/api`) | Generated output |
|---|---|---|
| `migrations/*.sql`, `sql/queries/*.sql` | `sqlc generate` | `internal/platform/database/sqlc/` |
| `internal/interfaces/graphql/schema/*.graphqls` | `go tool gqlgen generate` | `graphql/generated/`, `graphql/model/models_gen.go`, resolver stubs |
| The same schema files, or a query in `apps/web/src` | `pnpm codegen`, from `apps/web` | `apps/web/src/api/generated/` |

- Always inspect the generated diff, including resolver files gqlgen rewrites.
- Commit regenerated code and a tidy `go.mod`: CI fails on any codegen or `go mod tidy` drift.
- gqlgen is pinned in `go.mod` with a `tool` directive; always run it as `go tool gqlgen`.
- sqlc can't be a Go tool (it needs cgo, unavailable on Windows). Use the global `~/go/bin/sqlc` at the version in the generated files' `sqlc vX` header, which CI also pins.

## Commands

Run API commands from `apps/api`:

```bash
go build ./... && go vet ./...
go test $(go list ./... | grep -vE 'persistence/postgres|platform/dbadmin|test/e2e')   # unit tests only (Bash)
go test ./...                                             # also integration tests; needs postgres-test
golangci-lint run ./...                                   # must be v2, same version as CI
go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...
air                                                       # or: go run ./cmd/server
```

Pitfalls:

- Start the databases from the repo root with `docker compose up -d postgres postgres-test` (dev: port 5432, `tora`; tests: port 5433, `tora_test`).
- The server doesn't apply migrations. Run `migrate -path migrations -database "$DATABASE_URL" up` first; `migrate` doesn't read `.env`.
- The server refuses to start without `JWT_SECRET`. GraphQL introspection is on only when `APP_ENV=development`.
- A golangci-lint v1 install can't read the v2 config. Install the version pinned in `.github/workflows/api.yml`.
- On Windows, `-race` needs cgo and a C compiler, so the race detector runs only in CI.

Frontend, from the repo root: `pnpm dev:web`, `pnpm build:web`, `pnpm lint:web`, `pnpm --filter web test`, `pnpm --filter web e2e` (the browser test; needs `postgres-test`).

## Git

- Work on a feature branch. Merge into `main` with `git merge --no-ff`. Pull requests are optional (solo project).
- Don't commit: leave changes uncommitted so the owner can review and commit them.
- Don't push, merge or rewrite history unless explicitly asked.

## Definition of done

1. The change follows the architecture and conventions above and in `.claude/rules/`.
2. `gofmt` is applied to changed Go files, and `go vet ./...` and the relevant unit tests pass.
3. Integration tests ran if database behaviour changed and Postgres is available. If not, say so.
4. Generated files and the final diff are inspected.
5. The report covers what changed, the design decisions, the commands actually run, and the remaining limitations.

## Maintaining this file

This file is stable instructions, not a changelog or status report. Before editing it, ask: "Would Claude likely make a wrong assumption in a future session without this?" If not, don't edit it.

- **Edit it only when** a project-wide convention or architectural decision changes, an instruction here becomes wrong, or a recurring mistake shows an instruction is missing.
- **Don't edit it for** a new feature, package, migration, test, endpoint or resolver. Feature status lives in the code; check the code instead of documenting it here.
- **Put knowledge where it belongs:**
  - conventions for one area go in `.claude/rules/<area>.md`, scoped with `paths:`;
  - web client conventions go in `apps/web/AGENTS.md`;
  - decisions with trade-offs go in an ADR in `docs/adrs/`;
  - acknowledged problems go in `docs/known-gaps.md`;
  - setup goes in `apps/api/README.md`.
- Keep this file under 200 lines.

## Agent skills

- Declined: Agent Skills and MCP servers for the AWS SDK for Go

## Context files

- [apps/web/AGENTS.md](apps/web/AGENTS.md) (web client conventions, tests and gotchas)
