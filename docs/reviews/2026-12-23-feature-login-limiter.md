# Review, `feature/login-limiter`, 2026-12-23

**Reviewed by**: `claude-sonnet-5-6` (author on Claude Opus)
**Scope**: 76 files, branch vs `main` (merge base `98429d7`), including uncommitted work. Slice 1 is the committed AWS deploy. Slice 2 is the uncommitted login limiter. Skills, lock files and certificates were left out.
**Verdict**: Approve with nits

## Summary
Slice 1 prepares the API for Lambda and adds the Terraform. Slice 2 limits failed logins by username and by IP address. I found no blocker and no major bug. The limiter counts before it checks, holds under parallel guesses on a real database, and treats unknown usernames like real ones. The open points are about one request carrying hundreds of logins, a few edges of the deploy setup, and places where the spec says a little more than the code does.

## Minor
### 🟡 One request can carry about 500 logins, `apps/api/internal/platform/server/router.go:105` (slice 2)
**Problem**: `login { token }` costs 2 against the limit of 1000, so about 500 aliased logins fit in one request. The password check stays limited, but every alias still touches the database. When the username is blocked and the address is not, one alias makes about 7 round trips (count, clean up, count, then a transaction that gives the attempt back). These attempts never count against the address, so the sender can repeat this forever.
**Why it matters**: An anonymous caller can turn one request into thousands of queries on a `db.t4g.micro`. Only the shared API Gateway throttle holds it back. While registration is open, `register` can be aliased the same way, and each copy hashes a password.
**Confirmed**: by reading the complexity setup and the login steps. `TestRouter_AliasedLoginsAreCountedSeparately` shows aliases run. I did not send 500 of them.
**Suggested fix**: Give `login` and `register` a high fixed cost, as `studyStats` has, so only one or two fit in a request. The web app sends one. Add a case to `router_hardening_test.go`.

### 🟡 A null character in `register` is still an internal error, `apps/api/internal/user/infrastructure/persistence/postgres/repository.go:32` (slice 2)
**Problem**: The new null check covers `GetByUsername` only. `register` with the username `"a\u0000b"` passes validation, Postgres rejects the insert, and `Create` returns the raw error.
**Why it matters**: While registration is open, anyone can make `ERROR` log lines on demand. Once the alarms of slice 4 exist, that means emails on demand. `create_user` has the same gap.
**Confirmed**: by reading. Not run.
**Suggested fix**: Refuse the null character in the username rules, so the client gets `BAD_USER_INPUT`.

### 🟡 The image cleanup rule can delete an image you still need, `infrastructure/bootstrap/main.tf:68` (slice 1)
**Problem**: Only the last 10 images are kept, whether or not a Lambda version uses them. Failed or repeated deploys push new images while `live` stays on an old one. `rollback_to_version` can also point to a version whose image is gone.
**Why it matters**: Lambda can need the image again after a function has been idle for a long time. AC-8 promises you can go back to a chosen version, and neither the spec nor the README says that this only reaches back a few releases.
**Confirmed**: the rule, by reading. That an old version then fails to start is a suspicion from how Lambda reloads images. I did not test it.
**Suggested fix**: Keep more images (storage is cheap), and write the limit of rollback into the spec and the README.

### 🟡 No documented way to put slice 2 live, `infrastructure/README.md:8` (slice 1 and 2)
**Problem**: The deploy workflow is slice 3. The README covers only the first setup, and `terraform apply` ignores image changes. Yet `verify.md:30` says "once it is deployed (migrate first, then the API)" without saying how.
**Why it matters**: Following the README again changes nothing on the running functions, so the limiter looks deployed and is not. You would have to work out the commands for push, migrate, update, publish and move the alias.
**Suggested fix**: Either say in `verify.md` that these checks wait for slice 3, or add the short manual steps. Keep the order: migrate before the API.

### 🟡 Nothing in CI builds the images or checks the Terraform, `.github/workflows/api.yml:62` (slice 1)
**Problem**: No workflow runs `docker buildx build`, `terraform fmt -check` or `terraform validate`.
**Why it matters**: A broken Dockerfile or Terraform file shows up only during a manual deploy. The working directory bug fixed in `0913113` was found that way. The spec's slice 3 only runs the API and web checks before it builds.
**Suggested fix**: Add a small job that builds both targets and runs the two Terraform checks on pull requests.

### 🟡 Not every production log line is JSON, `apps/api/internal/platform/app/app.go:33` (slice 1)
**Problem**: The JSON logger is not set as the default, and the HTTP server has no `ErrorLog`. Lines from `net/http` (for example a panic in middleware, outside gqlgen) and `log.Printf` in `cmd/server/main.go:16` come out as plain text with no level.
**Why it matters**: AC-10 says production logs are JSON, and the planned alarm matches the level `ERROR`. Those lines would not match it.
**Suggested fix**: Set the logger as the `slog` default and give `http.Server` an `ErrorLog` that writes at error level.

## Nits
- ⚪ `docs/specs/_root/0001-deploy-to-aws/index.md:98` and `apps/api/internal/platform/dbadmin/dbadmin.go:28` (slice 1), the pattern allows any customer's RDS host in `us-east-1`, so "the owner password never goes anywhere else" is too strong. What really stops it is that the functions can only reach your database. Say that.
- ⚪ `apps/api/internal/platform/dbadmin/dbadmin.go:174` (slice 1), if `ALTER ROLE ... PASSWORD` fails, Postgres writes the statement, password included, to its own log.
- ⚪ `apps/api/.dockerignore:3` (slice 1), `.env*` matches only the top folder. Use `**/.env*` so a nested file never enters the build.
- ⚪ `infrastructure/production/web.tf:107` (slice 1), add `form-action 'self'` to the Content Security Policy, because `default-src` does not cover form posts.
- ⚪ `apps/web/src/api/graphql.ts:19` (slice 2), real users now see this text in production, and "Is the API running?" is a message for a developer.
- ⚪ `docs/specs/_root/0001-deploy-to-aws/verify.md:30` (slice 2), the 21 login check assumes a clean window. Say to wait 15 minutes after the earlier login checks, which count against the same address.

## Strengths
- The count is one upsert, so parallel guesses cannot all pass. A test sends 50 at once to real Postgres and checks exactly how many reach the password check.
- The limiter fails closed, and each way it can fail has a test.
- The visitor address is trusted only after a constant time secret check, IPv6 is grouped by /64, and IPv4 written as IPv6 is normalised.
- `tora_app` cannot change tables, and a test proves it with SQLSTATE 42501, on top of testing a broken migration and its repair.
- The web client now tells a gateway reply apart from an API error without losing the API's own message.

## Test coverage
Coverage is good: domain, service, real database (counting, giving back, cleanup, parallel use), router, origin middleware, settings, logger, migration tool and web client. Not covered: the cost of many logins in one request, a null character in `register`, the `createUser` wiring in `cmd/migrate`, and anything about the images or Terraform (see above).

Ran and passed: `go build`, `go vet`, `gofmt -l .` (no output), `go mod tidy -diff` (no output), `sqlc diff` (no output), Go tests for `internal/user`, `internal/platform`, `internal/interfaces` and `cmd` with `-p 1` on the test database, Vitest (84 tests), ESLint, `tsc -b`, `terraform fmt -check` and `terraform validate` for both folders.

Not run: `golangci-lint` (the local binary is v1 and the config needs v2), `govulncheck`, `-race`, the end to end test, the deck, card and review database packages, an image build, `terraform plan`, and anything against AWS.
