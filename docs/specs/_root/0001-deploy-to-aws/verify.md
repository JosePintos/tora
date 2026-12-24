# Verify: Deploy to AWS · spec 0001 · updated 2026-12-23

_Steps derived from spec 0001 acceptance criteria. `/check verify` runs these; `/test` locks the durable ones._

This covers **slice 1** (one request through the whole path), **slice 2** (protect login), **slice 3** (ship with a button) and **slice 4** (run it with confidence), each at the end of its list. The AWS steps need the first setup in [infrastructure/README.md](../../../../infrastructure/README.md), whose step 7 defines `$SITE`, `$DIRECT` and `$LOGIN`.

## UI / manual

- [x] Open the site address on another device → the sign in page loads over HTTPS, with no Content Security Policy errors in the browser console → AC-1
- [x] Try to sign up on the site → "registration is closed", and `verify` still counts 0 users → AC-3
- [x] In the RDS console, open `tora-production` → "Publicly accessible" is No, and backups are kept 7 days → AC-2, AC-12
- [x] In CloudWatch, open `/aws/lambda/tora-production-api` → the server's lines are JSON, and the group keeps 30 days → AC-10
- [x] On the site, enter a wrong password 11 times for one username → the first 10 say "invalid username or password", the 11th says "too many sign in attempts, try again in a few minutes" → AC-4

Slice 3, after "Connect GitHub" in the README:

- [x] Run the Deploy workflow from a branch other than `main` → it fails at "Only main can be deployed" → AC-9
- [x] Run it from `main` → every step is green, migrate replies `{"version":8}`, and the summary names the new and the previous version → AC-7
- [x] Read that run's log signed out of GitHub → no password, database address with a password, or account ID, and `***` in place of the secrets → AC-9
- [x] Force a failed check: on GitHub, set the `SITE_URL` secret to `https://example.com` and deploy → the run is marked failed, "Go back to the previous version" ran, and `live` points to the version from before. Put the secret back with step 3 of "Connect GitHub" → AC-8
- [x] Run it with `rollback_to_version` set to an earlier version → only "Go back" runs, and `live` points to that version. Deploy again afterwards → AC-8
- [x] Run it with `rollback_to_version` set to `abc` → it fails at "The version is a number", and nothing changes → AC-8
- [x] Create your account as the README says, then sign up on the site → "registration is closed" → AC-3
- [x] From another device: sign in, create a deck and a card, study it → the stats match → AC-1

Slice 4, after an apply with `alert_email` set:

- [x] Accept the message from AWS Notifications → `aws sns get-subscription-attributes` on the subscription shows `"PendingConfirmation": "false"` → AC-10
- [x] Run "Test that the emails arrive" in the README → three emails, one for each alarm → AC-10
- [x] In the Billing console, open the budget `tora-production-monthly` → $15 a month, credits left out, and an email above 100% for both actual and forecast spending → AC-10
- [x] Follow "Rehearse it" in the README → `verify` gives the same counts on the copy and on the real database, `login_attempts` aside, and the copy is gone afterwards → AC-12
- [x] Read the README from the top as if you had an empty AWS account → no step needs something that an earlier step didn't give you → AC-11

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

- [x] Invoke `tora-production-migrate` with `{}` → `{"version":8}` → AC-7
- [x] Send `$LOGIN` to `"$SITE/query"` 11 times → 10 times `UNAUTHENTICATED`, then `RATE_LIMITED`, for a username that doesn't exist → AC-4, AC-5
- [x] Right after that, send 21 logins with a different username each and a different made up `X-Viewer-IP` each → the first 20 get `UNAUTHENTICATED` and the 21st `RATE_LIMITED`, because all 31 count under your real address → AC-6
- [x] Wait 15 minutes and send `$LOGIN` again → `UNAUTHENTICATED` → AC-4

Slice 3:

- [x] `aws lambda get-alias --function-name tora-production-api --name live --query FunctionVersion` after each deploy, forced failure and rollback above → the expected version → AC-8
- [x] `aws iam simulate-principal-policy` for the `tora-production-deploy` role → `lambda:InvokeFunction` is allowed on migrate and denied on operator → AC-9
- [x] `terraform -chdir=infrastructure/production plan` right after a deploy → "No changes", because the workflow owns the image and the alias → AC-11

Slice 4:

- [x] `terraform -chdir=infrastructure/production plan` after the email is confirmed → "No changes" → AC-11
- [x] `git grep -nE 'alert_email *= *"[^"%]'` → prints nothing, so the address isn't in the repository → AC-9

### Local (from `apps/api`)

- [x] `go test ./internal/platform/config ./internal/platform/logger` → pass: strict production settings, registration open only for exactly `true`, JSON logs → AC-3, AC-10, AC-13
- [x] `go test ./internal/interfaces/graphql/origin ./internal/platform/server` → pass: 403 without the secret or a valid address, IPv6 cut to /64, `/health` exempt → AC-2, AC-6
- [x] `go test ./internal/user/application/services ./cmd/migrate` → pass: closed registration touches nothing, and migrate refuses every operator action → AC-3, AC-9
- [x] `go test ./internal/platform/dbadmin` (needs `postgres-test`) → pass: a broken migration reports an error, and `tora_app` gets 42501 on table changes and `schema_migrations` → AC-7, AC-9
- [x] `go test ./internal/user/domain ./internal/user/application/services` → pass: the 11th and 31st are refused without a password check, the same for unknown usernames, a success keeps earlier failures of the address, moving the clock 15 minutes unblocks, and a database failure refuses the login → AC-4, AC-5
- [x] `go test ./internal/user/infrastructure/persistence/postgres` (needs `postgres-test`) → pass: of 50 parallel guesses, exactly 10 for one username and 30 from one address reach the password check → AC-6
- [x] `go test -run TestRouter_LoginRateLimited ./internal/platform/server` → pass: `RATE_LIMITED`, counted under CloudFront's address and not `X-Forwarded-For` → AC-4, AC-6
- [x] From `apps/web`, `corepack pnpm test` → pass: API Gateway's 429 and 5xx replies get a readable message → AC-1, AC-4
- [x] `go test -run TestNew_LogsServerErrorsAtErrorLevel ./internal/platform/server` → pass: errors from Go's own HTTP server are JSON at level `ERROR`, so the alarm sees them → AC-10

## Acceptance criteria coverage

| Criterion | Covered here | Still to come |
|---|---|---|
| AC-1 | Yes | |
| AC-2 | Yes | |
| AC-3 | Yes | |
| AC-4, AC-5 | Yes | |
| AC-6 | Yes | |
| AC-7 | Yes, except stopping a real deploy: the script that decides it was tested with a fake AWS CLI | |
| AC-8 | Yes | |
| AC-9 | Yes | |
| AC-10 | Yes | |
| AC-11 | Yes, by reading: nobody has rebuilt it in an empty account | |
| AC-12 | Yes | |
| AC-13 | Yes | |
