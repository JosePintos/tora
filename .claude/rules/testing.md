---
paths:
  - "apps/api/**/*_test.go"
  - "apps/api/test/**"
---

# Testing conventions

## Unit tests

- Domain, service, resolver and middleware tests never use a real database.
- Mocks are hand-written in the test file that uses them, with optional function fields named `XxxFn` (for example `CreateFn`). Some older tests use `XxxFunc`; use `Fn` in new code. No mocking library.
- Control time with a fixed `Clock`, never with sleeps or `time.Now()`.
- Assert errors with `errors.Is`, never by comparing messages.
- Assert what must *not* happen too (no save after a rejected input, no read before an access check).

## Repository integration tests

- They live in `<context>/infrastructure/persistence/postgres/repository_test.go` and need `postgres-test` (port 5433) running.
- Start each test with `test/database.New(t)`: it loads `.env.test`, applies the migrations and truncates `users` (with `CASCADE`) and `login_attempts` on cleanup. Shared fixtures are in `test/fixtures`.
- Packages share one database, so run them with `-p 1` (CI does).
- `internal/platform/dbadmin` tests create a database of their own next to `tora_test`, because they break migrations on purpose and start from an empty schema.
- CI chooses the packages that need Postgres by path (`DB_PACKAGES` in `.github/workflows/api.yml`). Add any new location there, and to the unit test command in `AGENTS.md` and `apps/api/README.md`.

## End to end test

- `test/e2e` drives the production wiring over real HTTP with a real Postgres. Only the clock is replaced, so the test can move to when a card is due. The login limit uses the same clock.
- Keep it to the main path and the ownership checks. Rules and edge cases belong in the faster tests above.
- When you add an operation that takes a deck or card ID, add it to `assertHidden`.

## Browser test

- The test that opens the web app in a real browser is in `apps/web/e2e`, with its conventions in `apps/web/AGENTS.md`. It runs the real API, so a change here can break it.
- `cmd/browserdb` gives it a database of its own, `tora_browser`, next to `tora_test`, with no users and only the sample dictionary. It doesn't use `dbadmin.Migrate`, which creates the user `tora_app` for the whole server and would make the `dbadmin` tests fail.
