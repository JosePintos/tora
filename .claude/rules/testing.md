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
- Start each test with `test/database.New(t)`: it loads `.env.test`, applies the migrations and truncates `users ... CASCADE` on cleanup. Shared fixtures are in `test/fixtures`.
- The helper finds `.env.test` and `migrations/` through relative paths that assume the test package is exactly five directories below `apps/api`. Don't add integration tests at another depth without adapting the helper.
- Packages share one database, so run them with `-p 1` (CI does).
