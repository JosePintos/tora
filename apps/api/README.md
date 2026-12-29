# Tora API

Go backend for Tora: a modular monolith that exposes a single GraphQL endpoint. It is organised as DDD bounded contexts (`internal/user`, `internal/deck`, `internal/card`, `internal/dictionary`, `internal/review`, `internal/story`) using hexagonal architecture. Background and decisions live in [`docs/`](../../docs), and contributor and agent conventions in [`CLAUDE.md`](../../CLAUDE.md).

## Stack

| Concern | Tool |
|---|---|
| HTTP + GraphQL | `net/http`, [gqlgen](https://gqlgen.com) (schema-first) |
| Database | PostgreSQL 17, [pgx v5](https://github.com/jackc/pgx) |
| Queries | [sqlc](https://sqlc.dev) (SQL in, typed Go out) |
| Migrations | [golang-migrate](https://github.com/golang-migrate/migrate) |
| Auth | bcrypt password hashing, HS256 JWT |
| Hot reload | [air](https://github.com/air-verse/air) |

## Getting started

Prerequisites: Go (see `go.mod`), Docker, and the CLIs `sqlc`, `migrate` and `air` installed with `go install`. gqlgen needs no install: it is pinned in `go.mod` and runs with `go tool gqlgen`.

1. Start the databases (from the repo root):

   ```bash
   docker compose up -d postgres postgres-test
   ```

2. Create `apps/api/.env`:

   ```dotenv
   APP_ENV=development
   PORT=8080
   DATABASE_URL=postgres://postgres:postgres@localhost:5432/tora?sslmode=disable
   JWT_SECRET=<any long random string>
   REGISTRATION_ENABLED=true
   ```

   Without `REGISTRATION_ENABLED=true`, `register` answers `FORBIDDEN`. See [Settings](#settings) for the rest.

3. Apply the migrations:

   ```bash
   migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/tora?sslmode=disable" up
   ```

4. Run the server with hot reload (or `go run ./cmd/server`):

   ```bash
   air
   ```

5. Optional: add a test user with cards ready to study. Its login is at the top of `cmd/seed/main.go`. Run it again for another deck.

   ```bash
   go run ./cmd/seed
   ```

   It refuses to run unless `APP_ENV=development` and the database is on this machine.

6. Optional: load the dictionary, so "Find a word" has words to find. Download `JMdict_e.gz` (about 11 MB) from the [JMdict project](https://www.edrdg.org/wiki/JMdict-EDICT_Dictionary_Project.html), and keep it outside the repo.

   ```bash
   go run ./cmd/dictionary <path to JMdict_e.gz>
   ```

   It takes about half a minute and 200 MB of disk. Run it again to replace the dictionary with a newer file; your cards don't change. It has the same two limits as the seed.

   It also refuses a file that is older than the data you have, or that holds fewer than 90% of its words. To load one anyway, put `-allow-older` or `-allow-smaller` before the path.

   For the kanji of each word, also load `kanjidic2.xml.gz` (about 1.5 MB) from the [KANJIDIC project](https://www.edrdg.org/wiki/KANJIDIC_Project.html). It takes a second, and has the same limits and flags. The last command loads nothing: it measures how many words Tora can split by their kanji, and shows 100 examples.

   ```bash
   go run ./cmd/dictionary -kanji <path to kanjidic2.xml.gz>
   go run ./cmd/dictionary -check-splits
   ```

GraphQL is served at `POST http://localhost:8080/query`. To call authenticated operations, send `Authorization: Bearer <token>` with the token returned by the `login` mutation.

## Settings

| Name | Needed | Purpose |
|---|---|---|
| `APP_ENV` | no | `development` allows GraphQL introspection. `production` turns on JSON logs and strict setting checks |
| `PORT` | no | Port to listen on, 8080 by default |
| `DATABASE_URL` | yes | Connection string |
| `JWT_SECRET` | yes | Signs tokens. At least 32 characters in production |
| `REGISTRATION_ENABLED` | no | Opens `register` only when it is exactly `true` |
| `ORIGIN_SECRET` | in production | Proves a request came through CloudFront, at least 32 characters. Leave it unset locally: once set, `/query` refuses requests without it |

In production the server refuses to start when a needed setting is missing or a secret is too short.

## Container images

The `Dockerfile` builds two images for AWS Lambda: `api` (the server) and `migrate` (`cmd/migrate`, with the SQL files embedded, and `cmd/download`, which fetches the dictionary files). The infrastructure is in [`infrastructure/`](../../infrastructure).

```bash
docker buildx build --platform linux/arm64 --provenance=false --target api -t tora-api .
docker buildx build --platform linux/arm64 --provenance=false --target migrate -t tora-migrate .
```

`cmd/migrate` and `cmd/download` run only on Lambda. Locally, keep using the `migrate` CLI and `cmd/dictionary`.

## Tests

```bash
go test ./...                                                # unit + integration (needs postgres-test)
go test $(go list ./... | grep -vE 'persistence/postgres|platform/dbadmin|test/e2e')  # unit only
```

Integration tests read `.env.test` and apply the migrations to `tora_test` themselves. Run them one package at a time (`-p 1`), because the packages share and truncate the same database.

## Lint and security checks

```bash
golangci-lint run ./...                                      # golangci-lint v2, config in .golangci.yml
go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...       # known vulnerabilities in reachable code
```

CI (`.github/workflows/api.yml`) runs lint, unit and integration tests, and `govulncheck` on every push to `main` and on pull requests.

## Code generation

```bash
sqlc generate     # after changing migrations/ or sql/queries/
go tool gqlgen generate   # after changing internal/interfaces/graphql/schema/ (version pinned in go.mod)
```
