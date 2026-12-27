---
paths:
  - "apps/api/migrations/**"
  - "apps/api/sql/**"
  - "apps/api/sqlc.yaml"
  - "apps/api/internal/**/infrastructure/persistence/**"
---

# Database, migrations and repositories

## Migrations (`apps/api/migrations/`)

- Name files `00000N_name.up.sql` and `00000N_name.down.sql`; every migration has both. Down migrations use `DROP TABLE IF EXISTS` where appropriate.
- Never modify a migration that has been applied to a shared or persistent database; add a new one.
- Every migration must also work with the previous API version. A deploy migrates before it switches users, and undoing a deploy never undoes the database. Remove or rename a column in a later release than the code that stops using it (expand and contract).
- Add foreign keys, constraints and indexes, including between tables of different bounded contexts. One exception: `cards.dictionary_entry_id` has no foreign key on purpose, because a load replaces every dictionary entry and a card must outlive its entry. Code that reads it treats a missing entry as normal.
- Store enums as `TEXT` with a `CHECK` constraint and map them explicitly in `mapper.go`, never as the Go constant's number.
- Migrations are sqlc's schema source; queries live in `sql/queries/`. Run `sqlc generate` after changing either.
- The server never applies migrations. Apply them with `migrate -path migrations -database "$DATABASE_URL" up` (it doesn't read `.env`) or the `migrate` compose service under the `tools` profile.

## Repositories (`<context>/infrastructure/persistence/postgres/`)

- Use the generated sqlc queries; map rows to domain objects in `mapper.go`. `pgtype` and other Postgres types never leave the package.
- When a requested row doesn't exist, return `(nil, nil)`, not `pgx.ErrNoRows`. The service turns that into its not-found error. Don't confuse a missing row with a database failure.
- Translate driver errors that have a business meaning into domain errors, for example a unique violation on `users_username_key` into `domain.ErrUsernameTaken`. Services never see Postgres error codes.
- When one operation writes several tables, run it in one repository method with `pgx.BeginFunc` and `queries.WithTx(tx)`; the constructor takes the `*pgxpool.Pool` (see `review/infrastructure/persistence/postgres`). Introduce a unit of work only when a transaction must span repositories.
- Guard read-modify-write updates with an optimistic compare-and-set (`UPDATE ... WHERE <column> = <value read>`) and report 0 rows as a `Conflict` domain error. READ COMMITTED alone doesn't prevent lost updates.
- Truncate timestamps to microseconds (Postgres precision) before comparing or round-tripping them.
