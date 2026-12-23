# Verify: Deploy to AWS · spec 0001 · updated 2026-12-23

_Steps derived from spec 0001 acceptance criteria. `/check verify` runs these; `/test` locks the durable ones._

This covers **slice 1** (one request through the whole path) and **slice 2** (protect login, at the end of each list). Slices 3 and 4 add their own steps when they are built. The AWS steps need the first setup in [infrastructure/README.md](../../../../infrastructure/README.md), whose step 7 defines `$SITE`, `$DIRECT` and `$LOGIN`.

## UI / manual

- [x] Open the site address on another device → the sign in page loads over HTTPS, with no Content Security Policy errors in the browser console → AC-1
- [x] Try to sign up on the site → "registration is closed", and `verify` still counts 0 users → AC-3
- [x] In the RDS console, open `tora-production` → "Publicly accessible" is No, and backups are kept 7 days → AC-2, AC-12
- [x] In CloudWatch, open `/aws/lambda/tora-production-api` → the server's lines are JSON, and the group keeps 30 days → AC-10
- [ ] On the site, enter a wrong password 11 times for one username → the first 10 say "invalid username or password", the 11th says "too many sign in attempts, try again in a few minutes" → AC-4

## Commands

### On AWS

- [x] `curl -s "$SITE/query" -H 'Content-Type: application/json' -d "$LOGIN"` → `UNAUTHENTICATED`, which proves the path to the database, `tora_app`'s password and the verified certificate → AC-1
- [x] The same request to `"$DIRECT/query"` → HTTP 403 → AC-2
- [x] The same request to `"$DIRECT/query"` with a made up `X-Viewer-IP` and `X-Origin-Secret` → HTTP 403 → AC-2, AC-6
- [x] The same request to `"$SITE/query"` with `-H 'X-Viewer-IP: not-an-ip'` → still `UNAUTHENTICATED`, not 403, because CloudFront overwrites the header → AC-6
- [x] `curl -s -o /dev/null -w '%{http_code}' "$DIRECT/health"` → 404 → AC-2
- [x] Invoke `tora-production-migrate` with `{}` twice → `{"version":7}` both times → AC-7
- [x] Invoke `tora-production-migrate` with `{"action":"status"}` → an error saying it only applies migrations → AC-9
- [x] Invoke `tora-production-operator` with `{"action":"status"}` → `{"version":7,"dirty":false}` → AC-7
- [x] `terraform -chdir=infrastructure/production plan` right after an apply → "No changes" → AC-11
- [x] `git status --short --ignored infrastructure` → `backend.hcl`, `terraform.tfvars` and the state files are listed as ignored (`!!`) → AC-9

Slice 2, once it is deployed (migrate first, then the API). Each block lasts 15 minutes:

- [ ] Invoke `tora-production-migrate` with `{}` → `{"version":8}` → AC-7
- [ ] Send `$LOGIN` to `"$SITE/query"` 11 times → 10 times `UNAUTHENTICATED`, then `RATE_LIMITED`, for a username that doesn't exist → AC-4, AC-5
- [ ] Right after that, send 21 logins with a different username each and a different made up `X-Viewer-IP` each → the first 20 get `UNAUTHENTICATED` and the 21st `RATE_LIMITED`, because all 31 count under your real address → AC-6
- [ ] Wait 15 minutes and send `$LOGIN` again → `UNAUTHENTICATED` → AC-4

### Local (from `apps/api`)

- [x] `go test ./internal/platform/config ./internal/platform/logger` → pass: strict production settings, registration open only for exactly `true`, JSON logs → AC-3, AC-10, AC-13
- [x] `go test ./internal/interfaces/graphql/origin ./internal/platform/server` → pass: 403 without the secret or a valid address, IPv6 cut to /64, `/health` exempt → AC-2, AC-6
- [x] `go test ./internal/user/application/services ./cmd/migrate` → pass: closed registration touches nothing, and migrate refuses every operator action → AC-3, AC-9
- [x] `go test ./internal/platform/dbadmin` (needs `postgres-test`) → pass: a broken migration reports an error, and `tora_app` gets 42501 on table changes and `schema_migrations` → AC-7, AC-9
- [ ] `go test ./internal/user/domain ./internal/user/application/services` → pass: the 11th and 31st are refused without a password check, the same for unknown usernames, a success keeps earlier failures of the address, moving the clock 15 minutes unblocks, and a database failure refuses the login → AC-4, AC-5
- [ ] `go test ./internal/user/infrastructure/persistence/postgres` (needs `postgres-test`) → pass: of 50 parallel guesses, exactly 10 for one username and 30 from one address reach the password check → AC-6
- [ ] `go test -run TestRouter_LoginRateLimited ./internal/platform/server` → pass: `RATE_LIMITED`, counted under CloudFront's address and not `X-Forwarded-For` → AC-4, AC-6
- [ ] From `apps/web`, `corepack pnpm test` → pass: API Gateway's 429 and 5xx replies get a readable message → AC-1, AC-4

## Acceptance criteria coverage

| Criterion | Covered here | Still to come |
|---|---|---|
| AC-1 | The site and one request through the whole path | The full study loop from another device (slice 3) |
| AC-2 | Yes | |
| AC-3 | Closed registration | `create_user` on AWS (slice 3, after the login limit) |
| AC-4, AC-5 | Yes | |
| AC-6 | Yes | |
| AC-7 | Migrations run apart from the API and report failures | Stopping a deploy (slice 3) |
| AC-8 | No | Slice 3 |
| AC-9 | Ignored files, `tora_app`'s rights, migrate's limits | The deploy role and workflow logs (slice 3) |
| AC-10 | JSON logs kept 30 days | Emails (slice 4) |
| AC-11 | No changes on a second plan | The complete README (slice 4) |
| AC-12 | Backups are on | A tried restore (slice 4) |
| AC-13 | Yes | |
