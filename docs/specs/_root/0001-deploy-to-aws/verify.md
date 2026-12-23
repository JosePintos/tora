# Verify: Deploy to AWS · spec 0001 · updated 2026-12-23

_Steps derived from spec 0001 acceptance criteria. `/check verify` runs these; `/test` locks the durable ones._

This covers **slice 1** (one request through the whole path). Slices 2 to 4 add their own steps when they are built. The AWS steps need the first setup in [infrastructure/README.md](../../../../infrastructure/README.md), whose step 7 defines `$SITE`, `$DIRECT` and `$LOGIN`.

## UI / manual

- [ ] Open the site address on another device → the sign in page loads over HTTPS, with no Content Security Policy errors in the browser console → AC-1
- [ ] Try to sign up on the site → "registration is closed", and `verify` still counts 0 users → AC-3
- [ ] In the RDS console, open `tora-production` → "Publicly accessible" is No, and backups are kept 7 days → AC-2, AC-12
- [ ] In CloudWatch, open `/aws/lambda/tora-production-api` → the server's lines are JSON, and the group keeps 30 days → AC-10

## Commands

### On AWS

- [ ] `curl -s "$SITE/query" -H 'Content-Type: application/json' -d "$LOGIN"` → `UNAUTHENTICATED`, which proves the path to the database, `tora_app`'s password and the verified certificate → AC-1
- [ ] The same request to `"$DIRECT/query"` → HTTP 403 → AC-2
- [ ] The same request to `"$DIRECT/query"` with a made up `X-Viewer-IP` and `X-Origin-Secret` → HTTP 403 → AC-2, AC-6
- [ ] The same request to `"$SITE/query"` with `-H 'X-Viewer-IP: not-an-ip'` → still `UNAUTHENTICATED`, not 403, because CloudFront overwrites the header → AC-6
- [ ] `curl -s -o /dev/null -w '%{http_code}' "$DIRECT/health"` → 404 → AC-2
- [ ] Invoke `tora-production-migrate` with `{}` twice → `{"version":7}` both times → AC-7
- [ ] Invoke `tora-production-migrate` with `{"action":"status"}` → an error saying it only applies migrations → AC-9
- [ ] Invoke `tora-production-operator` with `{"action":"status"}` → `{"version":7,"dirty":false}` → AC-7
- [ ] `terraform -chdir=infrastructure/production plan` right after an apply → "No changes" → AC-11
- [ ] `git status --short --ignored infrastructure` → `backend.hcl`, `terraform.tfvars` and the state files are listed as ignored (`!!`) → AC-9

### Local (from `apps/api`)

- [ ] `go test ./internal/platform/config ./internal/platform/logger` → pass: strict production settings, registration open only for exactly `true`, JSON logs → AC-3, AC-10, AC-13
- [ ] `go test ./internal/interfaces/graphql/origin ./internal/platform/server` → pass: 403 without the secret or a valid address, IPv6 cut to /64, `/health` exempt → AC-2, AC-6
- [ ] `go test ./internal/user/application/services ./cmd/migrate` → pass: closed registration touches nothing, and migrate refuses every operator action → AC-3, AC-9
- [ ] `go test ./internal/platform/dbadmin` (needs `postgres-test`) → pass: a broken migration reports an error, and `tora_app` gets 42501 on table changes and `schema_migrations` → AC-7, AC-9

## Acceptance criteria coverage

| Criterion | Covered here | Still to come |
|---|---|---|
| AC-1 | The site and one request through the whole path | The full study loop from another device (slice 3) |
| AC-2 | Yes | |
| AC-3 | Closed registration | `create_user` on AWS (slice 3, after the login limit) |
| AC-4, AC-5 | No | Slice 2 |
| AC-6 | The visitor's address can't be faked | Parallel guesses (slice 2) |
| AC-7 | Migrations run apart from the API and report failures | Stopping a deploy (slice 3) |
| AC-8 | No | Slice 3 |
| AC-9 | Ignored files, `tora_app`'s rights, migrate's limits | The deploy role and workflow logs (slice 3) |
| AC-10 | JSON logs kept 30 days | Emails (slice 4) |
| AC-11 | No changes on a second plan | The complete README (slice 4) |
| AC-12 | Backups are on | A tried restore (slice 4) |
| AC-13 | Yes | |
