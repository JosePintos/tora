# 0001. Deploy Tora to AWS on Lambda and RDS

**Date**: 2026-12-23
**Status**: Accepted

## Summary

Tora goes online on AWS for about $14 a month. The Go API runs on Lambda (code that runs only when a request arrives), the data lives in a managed Postgres database, and the web app is served from the same HTTPS address. Public registration stays closed until account deletion exists, you create your own account with a private command, and repeated wrong passwords are blocked for 15 minutes. You describe the infrastructure in Terraform (infrastructure written as code) and ship new versions with a button in GitHub.

## Requirements

**User stories**:
- As the learner, I want to study from any device so that I am not tied to my computer.
- As the owner, I want to ship a release, or go back to an earlier API version, with one button so that deploying is routine.
- As the owner, I want to hear about errors and rising cost so that nothing goes wrong in silence.

**Acceptance criteria**:
- **AC-1**: From another device, over HTTPS, you can sign in, create a deck and a card, study it, and see matching stats. The web app and `/query` share one origin.
- **AC-2**: The API and the database can't be reached around CloudFront. The database has no public address, and a `/query` request sent straight to API Gateway gets HTTP 403.
- **AC-3**: With registration closed, `register` returns `FORBIDDEN` with "registration is closed" and creates nothing. If the setting is missing, registration is closed. You can still create your own account with a private command.
- **AC-4**: Within one 15 minute window, the 11th failed login for a username, or the 31st from one IP address, returns `RATE_LIMITED` without checking the password. It works again when the window ends. Attempts refused by the username limit don't count against the IP address.
- **AC-5**: Failed attempts are counted the same for usernames that exist and ones that don't, so the limit reveals nothing. A successful login doesn't use up the allowance.
- **AC-6**: Parallel guesses can't pass the limit, and a caller can't change the IP address they are counted under by sending their own headers.
- **AC-7**: Migrations run as a deploy step before the new API goes live. If they fail, the deploy stops and the old version keeps serving.
- **AC-8**: If the check after a deploy fails, the API returns to the previous version by itself and the workflow is marked failed. You can also go back to a chosen API version later, from the same button.
- **AC-9**: No secret, account ID or alert email is in the repository, an image layer, or the public workflow logs. The deploy workflow can't call the private operator commands. The API's database user can't change tables.
- **AC-10**: Production logs are JSON, kept 30 days in CloudWatch. Internal errors, a nearly full database disk, and spending above $15 a month each send you an email.
- **AC-11**: The infrastructure can be created again from the code in `infrastructure/` by following its README. A second `terraform plan` right after shows no changes.
- **AC-12**: The database keeps 7 days of backups, and one restore has been tried for real.
- **AC-13**: In production, the API refuses to start when a required setting is missing or a secret is shorter than 32 characters.

## Decision

**Chosen option**: Option 1: Lambda with RDS.

Run the existing Go server as an arm64 container image on Lambda, behind API Gateway and CloudFront, with RDS Postgres 17 in a private network, all in `us-east-1`. (basis: the $15 limit, AWS prices checked on 2026-12-23)

**Implementation skills**: `terraform-style-guide` (`hashicorp/agent-skills`, `.claude/skills/terraform-style-guide/`) · `connecting-lambda-to-api-gateway` (`aws/agent-toolkit-for-aws`, `.claude/skills/connecting-lambda-to-api-gateway/`; it covers REST APIs, this spec uses an HTTP API, so take only its permission and throttling advice) · `multi-stage-dockerfile` (`github/awesome-copilot`, `.claude/skills/multi-stage-dockerfile/`) · `github-actions-hardening` (`github/awesome-copilot`, `.claude/skills/github-actions-hardening/`)

## Rationale

Reasoning and options: see [rationale.md](rationale.md).

## Feature design

### Request path

```
Browser ──HTTPS──> CloudFront (generated address)
                     ├── /*      ──> S3 bucket, private (web files)
                     └── /query  ──> API Gateway HTTP API ──> Lambda "live" alias ──> RDS Postgres 17
                                                               (private network, no internet access)
GitHub Actions ──> migrate Lambda ──> RDS Postgres 17
```

### Data model sketch

One new table, added as migration `000008_create_login_attempts`:

| Column | Type | Rules |
|---|---|---|
| `key` | TEXT | Primary key. SHA-256 (hex) of `username:<name>` or `ip:<address>` |
| `window_started_at` | TIMESTAMPTZ | Required. Indexed, for cleanup |
| `failures` | INTEGER | Required, `CHECK (failures > 0)` |

It has no foreign key to `users` on purpose, because it also counts names that don't exist. The name is hashed exactly as typed, because usernames are matched exactly today. The hash gives keys a fixed size. It does not make IP addresses anonymous, because there are few enough to guess.

### Login limiter

The rule lives in the `user` context: the policy (10, 30, 15 minutes) in `domain`, a `LoginAttempts` port in `application/ports`, and a Postgres adapter. The service gets the time from a `Clock` port.

The origin middleware puts the visitor's IP address in the request context. The `login` resolver copies it into a new `LoginCommand.ClientIP` field.

`Login` runs these steps in this order:

1. **Count the IP address.** One SQL upsert (insert or update in one step) adds 1 and returns the new count. An expired window restarts at 1. Over 30: return `ErrTooManyLoginAttempts`, and don't touch the username count.
2. **Count the username** the same way. Over 10: take 1 back from the IP row, then return the same error.
3. **Check the password** exactly as today, including the dummy hash for unknown names.
4. **On success**, delete the username row and take 1 back from the IP row (delete it if it would reach 0). If this cleanup fails, the login fails with `INTERNAL_SERVER_ERROR` and the user tries again. Never clear the whole IP row: an attacker with their own account could reset it.

Counting first closes the race where parallel guesses all pass a check before any is recorded. The stored count stops at the limit plus 1. A blocked attempt never extends the window. Step 1 also deletes up to 100 expired rows, skipping locked ones.

If the database fails, the login fails with `INTERNAL_SERVER_ERROR`. The limiter never lets a login through because it could not count.

### API surface

| Endpoint | Method | Key inputs | Key outputs | Auth | Key errors |
|---|---|---|---|---|---|
| `/query` `login` | POST | `username`, `password` (unchanged) | `token` | public | `UNAUTHENTICATED`, new `RATE_LIMITED` |
| `/query` `register` | POST | `username`, `password` (unchanged) | user | public | new use of `FORBIDDEN` when closed, checked before anything else |
| `/query` everything else | POST | unchanged | unchanged | bearer | unchanged |
| migrate Lambda | invoke | none | `{"version": 8}` | deploy role, or you | function error, which stops the deploy |
| operator Lambda `status` | invoke | none | schema version, and whether a migration failed halfway | you only | function error |
| operator Lambda `force` | invoke | `version` | the new version | you only | function error |
| operator Lambda `verify` | invoke | optional `host` | row count per table | you only | function error |
| operator Lambda `create_user` | invoke | `username`, `password` | user ID | you only | taken name, or a broken username or password rule |

The operator Lambda runs the same image as migrate, with `OPERATOR_ACTIONS=true`. Without that setting, only migrating is allowed. `verify` accepts only hosts ending in `.us-east-1.rds.amazonaws.com`, so the owner password never goes anywhere else. `create_user` reuses `UserService.Create` and its rules. The registration switch lives in a new `UserService.Register`, which the `register` resolver calls. Send the password from a temporary file, not on the command line, and delete the file afterwards.

**Contract change:** a new kind `apperror.RateLimited` maps to the new code `RATE_LIMITED`, with the message "too many sign in attempts, try again in a few minutes". No existing code changes.

API Gateway exposes only `POST /query`, so `/health` stays internal. Throttling is 10 requests a second with a burst of 20. Its own 429 and 5xx replies are not GraphQL, so `apps/web/src/api/graphql.ts` should treat a reply with a failed status and no `errors` list as "too many requests" (429) or "could not reach the server" (the rest).

### Value sourcing

| Action | Value produced or displayed | Source |
|---|---|---|
| Count by IP | The visitor's IP address | `X-Viewer-IP`, which a CloudFront Function overwrites from `event.viewer.ip` on every `/query` request. IPv6 is cut to its /64 network. Locally: the connection's address |
| Trust the header | Proof the request came through CloudFront | `X-Origin-Secret`, added by CloudFront, compared with `ORIGIN_SECRET` in constant time |
| Limiter window | Current time | `Clock` port |
| `register` | Open or closed | `REGISTRATION_ENABLED`, from Terraform variable `registration_enabled` (default `false`) |
| API database access | `DATABASE_URL` | Terraform: `postgres://tora_app:<app password>@<RDS address>:5432/tora?sslmode=verify-full&sslrootcert=/certs/rds.pem&pool_max_conns=2` |
| Migrate and operator database access | `DATABASE_URL` | Terraform: `postgres://tora_owner:<owner password>@<RDS address>:5432/tora?sslmode=verify-full&sslrootcert=/certs/rds.pem` (no pool setting, the migration driver rejects it) |
| First Terraform apply | Image to start from | Required variable `image_tag`, the commit SHA you pushed by hand |
| Terraform state location | Bucket name | An output of `bootstrap` with a random suffix, passed with `-backend-config=backend.hcl`, which git ignores |
| Create the app database user | Its password | `APP_DB_PASSWORD` on the migrate Lambda |
| Deploy | Image to run | The git commit SHA, used as the tag for both images |
| Automatic undo | Previous version | The version the `live` alias pointed to, read before the switch |
| Undo by hand | Version to go back to | Workflow input `rollback_to_version` |
| Deploy workflow | Account ID, role, bucket, distribution, function names, site address | Terraform outputs, saved by you as GitHub `production` environment **secrets**. GitHub hides secrets in logs, but not variables |
| Alerts | Email address | Terraform variable `alert_email`, in a `terraform.tfvars` that git ignores |

### Compute

- **One Dockerfile, two targets.** `api` holds the server plus the AWS Lambda Web Adapter (a helper that turns Lambda events into normal HTTP). `migrate` holds a new `cmd/migrate` built on `aws-lambda-go`, with the SQL files embedded. They are separate because the adapter would also take over the migrate function. Both are built from one commit with one tag.
- Cross compile Go for arm64, use a small base image with no shell, and pin base images and the adapter by digest. Build with `--provenance=false`, which Lambda requires.
- `.dockerignore` must exclude `.env*`, `tmp/` and `.git`.
- API: 1024 MB, 20 second timeout, readiness check on `/health`. Lambda gives CPU in proportion to memory, and password hashing needs CPU. Migrate and operator: 512 MB, 5 minute timeout.
- Set `pool_max_conns=2` in the API's `DATABASE_URL`, because each Lambda copy handles one request at a time.
- `api_reserved_concurrency` is a Terraform variable, unset at first. AWS keeps 100 units free for the account and gives new accounts a lower quota, so reserving may fail. Set it to 10 once your quota allows.

### Database

- RDS Postgres 17, `db.t4g.micro`, one zone, 20 GB gp3, encrypted, not public, disk growth off to keep cost fixed.
- 7 day backups with restore to a point in time, deletion protection, and a final snapshot.
- Two private subnets in two zones, no NAT gateway and no internet route. Only the three Lambdas (API, migrate, operator) can reach port 5432.
- Connections use `sslmode=verify-full` with the AWS certificate bundle, committed at `apps/api/certs/` and copied to `/certs/rds.pem` in both images. It is public, not a secret.
- Migrations use golang-migrate's `postgres` driver, as the tests do, with the `iofs` source for embedded files.
- **Two users.** The migrate and operator Lambdas sign in as the owner, `tora_owner`. The API signs in as `tora_app`, which can only select, insert, update and delete rows, and has no access to `schema_migrations`.
- After applying migrations, the migrate Lambda creates `tora_app` if it is missing, sets its password, grants its rights on all tables (default privileges cover future ones), then revokes `schema_migrations`. Every run is safe to repeat. This stays out of the SQL migrations, because it needs a secret and would affect local and test databases.

### Web hosting

- A private S3 bucket that only this CloudFront distribution can read.
- Files under `assets/` are cached for a year, because their names contain a hash. `index.html` is never cached.
- `/query` has caching off and uses the managed `AllViewerExceptHostHeader` policy, so your bearer token reaches the API.
- Don't add custom error pages. They apply to the whole distribution and would hide `/query` errors. A CloudFront Function on the default behaviour serves `index.html` for page addresses instead ([spec 0002](../0002-web-pages-and-data-layer/index.md)).
- Security headers include HSTS and a Content Security Policy of `default-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'`. This matters because the token lives in `localStorage`, where an injected script could read it.

### Terraform

- `infrastructure/bootstrap/`: the state bucket (private, encrypted, versioned) and the two image repositories, which keep the last 10 images. Its own state stays on your laptop and holds no secrets.
- `infrastructure/production/`: everything else, with state in that bucket and `use_lockfile = true`.
- You apply from your laptop. Terraform ignores the image and the alias version, because the deploy workflow owns them.
- Changes to Lambda settings, including `registration_enabled`, reach users only after `terraform apply` **and** a deploy, because the alias points to a fixed version.
- **First setup, in this order:**
  1. Create the four Parameter Store values.
  2. Apply `bootstrap`. Copy the bucket name into `backend.hcl`.
  3. Build and push both images by hand, tagged with the commit SHA.
  4. Apply `production` with that `image_tag`. The API function uses `publish = true`, and `live` starts at that first version. That is safe, because it connects to the database only when first called.
  5. Confirm the alert email subscription that AWS sends you.
  6. Invoke migrate, upload the web files, and load the site.
  7. Save the outputs as GitHub environment secrets.
- Git ignores `.terraform/`, `*.tfstate*`, `*.tfvars` and `backend.hcl`. It keeps `.terraform.lock.hcl`.

### Deploy workflow

`.github/workflows/deploy.yml` starts by hand, from `main` only, through a GitHub `production` environment whose deployment branches are limited to `main`. One deploy runs at a time, and a running deploy is never cancelled.

1. Run the API and web checks by calling `api.yml` and `web.yml` (add `workflow_call` to both).
2. Build and push both images, tagged with the commit SHA.
3. Update the migrate and operator Lambdas, wait with `aws lambda wait function-updated-v2`, then invoke migrate. Retry only when AWS reports throttling. Check `FunctionError` in the reply, because the AWS CLI exits with success even when the function fails.
4. Update the API function, wait the same way, publish a new version, and note the version `live` points to. Move `live` to the new one.
5. Check the site through CloudFront: `/` returns the page, and a login with a random unknown username returns `UNAUTHENTICATED`. That proves the whole path including the database, with no test account. Try up to 3 times, with a 30 second limit each, so one slow start doesn't undo a good release.
6. If the check fails, move `live` back and fail the job.
7. Upload web assets, then `index.html`, then clear `index.html` from the CloudFront cache. If this step fails, run the deploy again. The new API must therefore work with the previous web app.

**Going back later:** with `rollback_to_version` filled in, the workflow only moves `live` to that version and runs the check. The web files and the database stay as they are.

**Trap:** `api.yml` and `web.yml` name their concurrency group with `github.workflow`, which becomes the caller's name when called. Both would share one group and cancel each other. Change them to `api-${{ github.workflow }}-${{ github.ref }}` and `web-${{ github.workflow }}-${{ github.ref }}`. Keep `github.workflow`, or a normal CI run on `main` could cancel a deploy's checks.

GitHub signs in through OIDC (short lived credentials, no stored AWS key). The role trusts only this repository's `production` environment and can only push these two images, update the three functions, invoke only migrate, move the alias, write the web bucket, and clear this distribution's cache.

### Observability

- `APP_ENV=production` logs JSON at info level. Otherwise logs stay as text at debug level.
- `main` stops printing "no .env file found" when the file is simply missing.
- Log groups for the API, the migrate and operator functions, and API Gateway access, 30 days each.
- Alarms, all by email: any log line with level `ERROR` or any failed API invocation within 5 minutes, and less than 2 GB of free database disk.
- A $15 monthly budget that emails you when actual or forecast spending passes 100%. Exclude credits, or the starting credits would hide the real cost.

### Key invariants

- A login attempt is counted before its password is checked.
- `X-Viewer-IP` is trusted only after the origin secret matches. In production, a missing or invalid IP address gets HTTP 403.
- Registration is open only when the setting is exactly `true`.
- With `APP_ENV=production`, the API needs `DATABASE_URL`, `JWT_SECRET` and `ORIGIN_SECRET`. The two secrets need at least 32 characters.
- Every migration must also work with the previous API version, because undoing a deploy never undoes the database. Remove a column in a later release than the code that stops using it (the expand and contract pattern).
- The server never applies migrations. The migrate function only moves forward. `force` only corrects the recorded version after a failed migration, once you have checked the database.

### Security model

- **Public:** the web files, `login`, and `register` when open. Everything else needs the bearer token, and ownership rules are unchanged.
- **Origin check:** `/query` needs the origin secret whenever `ORIGIN_SECRET` is set. `/health` is exempt, because the adapter calls it.
- **Deploy role limits:** it can't call the operator function, but it can ship code that later runs with owner rights. So protect the `production` environment and `main` as you would the database.
- **Personal data:** usernames and hashed IP addresses. Limiter rows are removed after they expire, as new attempts arrive. Never log passwords, tokens or request bodies.
- **Terraform state holds secrets**, so only you can read that bucket. The deploy role can't.
- **The repository and its workflow logs are public.** Keep the values above in environment secrets and never print Terraform output there.

### Configuration required

Before you start: an AWS account that you create yourself, on the **Paid plan**. AWS says the Free plan suspends the account after 6 months or when credits run out, then erases it 90 days later. Credits still apply after you upgrade. Turn on multi factor sign in for the root user, and use a separate identity for daily work. You also need the Terraform and AWS command line tools.

| Name | Where | Purpose |
|---|---|---|
| `APP_ENV` | API | `production` turns on JSON logs and strict setting checks |
| `DATABASE_URL` | API, migrate, operator | Connection string for `tora_app` on the API, and for `tora_owner` on the other two |
| `JWT_SECRET` | API | Signs tokens. Changing it signs everyone out |
| `ORIGIN_SECRET` | API, CloudFront | Proves a request came through CloudFront. Unset locally |
| `REGISTRATION_ENABLED` | API | Opens `register`. Local `.env` files need `true` |
| `OPERATOR_ACTIONS` | operator | Turns on the private commands |
| `APP_DB_PASSWORD` | migrate | Password to set for `tora_app` |

You create four encrypted values in Parameter Store by hand, once: `/tora/production/jwt-secret`, `origin-secret`, `db-owner-password` and `db-app-password` (same prefix). Use `openssl rand -hex 32` for each, so they are safe inside a connection string.

### Critical test scenarios

- Happy path: the full study loop from a phone, verifies **AC-1**
- Limits: the 10th wrong password returns `UNAUTHENTICATED` and the 11th `RATE_LIMITED`, for a real and an unknown username alike. Moving the clock 15 minutes unblocks it, verifies **AC-4**, **AC-5**
- Many usernames from one IP address stop at 30, and that block adds nothing to the next username's count, verifies **AC-4**
- 50 parallel wrong logins against real Postgres: at most 10 reach the password check, verifies **AC-6**
- A made up `X-Viewer-IP` sent through CloudFront is overwritten, and one sent to API Gateway gets 403, verifies **AC-2**, **AC-6**
- A successful login clears the username count but keeps earlier IP failures, verifies **AC-5**
- `register` with the setting unset, `false` and `true`, and `create_user` while closed, verifies **AC-3**
- The deploy role is refused when it calls the operator function, verifies **AC-9**
- A broken migration in a test against the local database makes the migrate function report an error, verifies **AC-7**
- A forced check failure moves the alias back, and `rollback_to_version` moves it to a chosen version, verifies **AC-8**
- `tora_app` gets SQLSTATE 42501 (not enough rights) on `CREATE TABLE`, `DROP TABLE`, and reading `schema_migrations`, verifies **AC-9**
- Production settings with a missing or short secret stop the server, verifies **AC-13**

## Build plan

The order follows Tracer Bullet: get one thin thread live first, then thicken it. The site is reachable from slice 1, but registration is closed and there are no accounts to attack. You create your account, with the private command, only after the limiter is live.

**Slice 1: one request through the whole path**
1. [x] Add strict production settings and JSON logs, satisfies **AC-10**, **AC-13**
2. [x] Add `UserService.Register` with the registration switch, the settings and the API README, satisfies **AC-3**
3. [x] Add the origin check middleware and client IP lookup, satisfies **AC-2**, **AC-6**
4. [x] Write the Dockerfile, `.dockerignore` and `cmd/migrate`, including the `tora_app` setup and the operator actions, satisfies **AC-7**, **AC-9**
5. [x] Write `infrastructure/bootstrap`, and extend `.gitignore`, satisfies **AC-9**, **AC-11**
6. [x] Write `infrastructure/production`: network, RDS, the three Lambdas, API Gateway, S3 and CloudFront, satisfies **AC-2**, **AC-11**, **AC-12**
7. [x] Follow "First setup" above until the site loads, satisfies **AC-1**

**Slice 2: protect login**

8. [x] Add migration `000008`, its queries, and regenerate sqlc, satisfies **AC-4**
9. [x] Add the limiter policy, port, Postgres adapter and `Login` steps, satisfies **AC-4**, **AC-5**, **AC-6**
10. [x] Add the `RATE_LIMITED` kind and code, and update `docs/adrs/error-kinds.md`, satisfies **AC-4**
11. [x] Handle API Gateway's 429 and 5xx replies in the web client, satisfies **AC-1**, **AC-4**

**Slice 3: ship with a button**

12. [x] Add the GitHub sign in role to Terraform and create the `production` environment, satisfies **AC-9**
13. [x] Make `api.yml` and `web.yml` callable, with fixed concurrency prefixes, satisfies **AC-7**
14. [x] Write `deploy.yml` with migrate, check, automatic undo and `rollback_to_version`, satisfies **AC-7**, **AC-8**
15. [x] Deploy with the button, create your account with `create_user`, confirm `register` is refused, and run the full loop from another device, satisfies **AC-1**, **AC-3**

**Slice 4: run it with confidence**

16. [x] Add the budget, alarms and email alerts, then test each alarm with `aws cloudwatch set-alarm-state` and check the budget settings by eye, satisfies **AC-10**
17. [x] Restore a backup to a temporary database, naming the same subnet group and security group. Compare `verify` on both, then delete the copy, satisfies **AC-12**
18. [x] Write `infrastructure/README.md`: setup from zero, create a user, open or close registration, change each secret, fix a failed migration with `status` and `force`, go back to a version, restore a backup, and tear everything down, satisfies **AC-11**, **AC-12**
19. [x] Update `docs/known-gaps.md` (remove the login limit part, keep the `register` name leak, add the new limits below), and extend Dependabot to Docker and Terraform, satisfies **AC-4**, **AC-11**

## Consequences

**Positive**:
- About $14 a month, with no server to patch and backups that run themselves.
- The Go server stays a normal HTTP server, so moving to containers later needs no code change.
- Login guessing falls to about 960 tries a day per username.

**Negative / tradeoffs**:
- The first request after a quiet spell is slower, because Lambda has to start a copy. Measure it before paying to fix it.
- The estimate sits about $1 under your limit. Tax or a price change can pass it.
- Someone who knows your username can block your sign in for 15 minutes at a time. Sessions already open keep working.
- One database in one zone means a zone outage or maintenance takes the site down.
- Secrets sit in the Terraform state and in the Lambda settings. Anyone with admin rights on the AWS account can read them.
- The API can't call the internet. A future feature that must (for example AI quizzes) needs paid networking or a different layout.
- Undoing a deploy also brings back the old version's settings. Once registration has been opened, going back can reopen or close it, so check `register` after any undo.
- Changing the origin secret or a database password breaks the site until the next deploy finishes. An older version won't work after that, so don't go back past a secret change. The README should give the exact order.
- Anyone who finds the API Gateway address gets 403, but still uses up the shared limit of 10 requests a second and could slow the site for you.

**Neutral**:
- The API gains `aws-lambda-go`, used only by `cmd/migrate`. The operator Lambda costs nothing while unused.
- Local `.env` files need `REGISTRATION_ENABLED=true`, or `register` stops working in development.
- Tokens still last 24 hours and can't be cancelled one by one.

## Follow-up

- [ ] Build account deletion (already on the scope's Deferred list) before you open registration to others. Limit `register` by IP address at the same time.
- [ ] Consider CloudFront's $0 plan, which adds firewall rules and rate limits by IP. Its docs say accounts using the Free Tier don't qualify, so check once your credits end.
- [ ] Revisit Lambda Web Functions when they support Go. They could replace the adapter and API Gateway.
- [ ] Connect the HashiCorp Terraform MCP server before slice 1, so resource names match the current AWS provider: `claude mcp add terraform -s user -t stdio -- docker run -i --rm hashicorp/terraform-mcp-server`
- [ ] The conventions of `terraform-style-guide`, `connecting-lambda-to-api-gateway` and `multi-stage-dockerfile` are not captured yet. They belong in a new `infrastructure/AGENTS.md`, and `github-actions-hardening` in `.claude/rules/ci.md`.
- [ ] Record the connected MCP server in the root `AGENTS.md`.
