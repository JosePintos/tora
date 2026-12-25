# 0004. A browser test of the study loop

**Date**: 2026-12-24
**Status**: In Progress

## Summary

One automated test opens the built web app in a real browser (Chromium), signs in, studies two cards with the keyboard and reaches the summary. It uses the real API and a real Postgres. A small local server stands in for CloudFront and reads its security headers from the production Terraform file, so the test and production can't drift apart. It also checks accessibility in light and dark mode, and it must pass before a deploy.

This spec covers scope feature 11.

## Requirements

**User stories**:
- As the developer, I want one test through the whole product so that a change in one part can't quietly break studying.
- As the developer, I want production's security rules in the test so that a blocked font or style is found before users see it.
- As the learner, I want every screen I use to stay readable and usable with a keyboard.

**Acceptance criteria**:
- **AC-1**: The test signs in through the form, opens Study from the deck list, studies two cards with only Space and number keys, and reaches a summary that shows 2 answers with the right ratings.
- **AC-2**: The browser runs the output of `pnpm build`. Every request reaches the real API and a real Postgres. Nothing is faked, neither the network nor the clock.
- **AC-3**: Every response carries the security headers written in `infrastructure/production/web.tf`. Changing them there changes the test, with no second copy to edit. A header setting the test doesn't understand stops the run with a clear message.
- **AC-4**: Page addresses and `/query` are handled by the CloudFront rules in the same file. A missing file fails and never returns the app's page.
- **AC-5**: The API runs with `APP_ENV=production`, and accepts requests only because the site server adds the origin secret and the visitor address.
- **AC-6**: The test fails on any security policy block, uncaught script error, console error, failed request, response with status 400 or above, or GraphQL error (these usually come with status 200), even if the page looks right.
- **AC-7**: The test fails if the serif Japanese font doesn't load on the study page.
- **AC-8**: An automated check finds no WCAG 2.2 A or AA violation in five states: sign in, decks, card front, answer shown, and summary. Each is checked in light and in dark mode. No rule or element is excluded.
- **AC-9**: `pnpm --filter web e2e` does everything on Windows and Linux: build, database, servers, test and stopping the servers. It needs only Go, Node, the Playwright browser and the `postgres-test` container. It never touches the `tora` or `tora_test` databases.
- **AC-10**: The test runs in CI when the web app, the API or `web.tf` changes, and a deploy can't start its deploy job unless it passes. A failure is not retried, and its recording is kept for 7 days.

**Out of scope**: sign up, deck and card forms, phone sizes, Firefox and WebKit, screenshots compared pixel by pixel, waiting for a card to come due (the API test in feature 6 covers it), and running against the live site.

## Decision

**Chosen option**: Option 1: Playwright, with a small Node server that reads `web.tf`.

Playwright drives Chromium against the built app, served by our own server that applies production's headers and address rules, in front of the compiled API and a fresh database.

**Implementation skills**: `playwright-best-practices` (`currents-dev/playwright-best-practices-skill`, `.claude/skills/playwright-best-practices/`) · `github-actions-hardening` (`github/awesome-copilot`, `.claude/skills/github-actions-hardening/`)

This spec wins where the first skill differs: no retries, no page objects for one test, and no allowed console errors.

## Rationale

Reasoning and options: see [rationale.md](rationale.md).

## Feature design

### How the parts connect

```
Chromium -> site server 127.0.0.1:4300 -> apps/web/dist
                    |
                    +-- /query -> API 127.0.0.1:4301 -> Postgres localhost:5433, tora_browser
```

### Files

| File | Owns |
|---|---|
| `apps/web/e2e/study.e2e.ts` | The one test of the flow |
| `apps/web/e2e/browserProblems.e2e.ts` | Causes one problem of each kind in a real browser, to prove that the list in `browserProblems.ts` can fill |
| `apps/web/e2e/learner.ts` | Creates the user, deck and cards through the API |
| `apps/web/e2e/browserProblems.ts` | Collects everything in AC-6 |
| `apps/web/e2e/accessibility.ts` | Runs axe (the accessibility checker) in both colour modes |
| `apps/web/e2e/site.ts` | The site server. Uses only Node's own modules |
| `apps/web/e2e/site.test.ts` | Runs the site server against a fake API. Run by Vitest |
| `apps/web/e2e/webTf.ts` | Pure functions that take the text of `web.tf`, check what is attached, and return the headers and the two CloudFront functions. No Node imports |
| `apps/web/e2e/webTf.test.ts` | Its unit tests, run by Vitest |
| `apps/web/e2e/databaseAddress.test.ts` | Compares the two database addresses when the web side changes. Run by Vitest |
| `apps/web/e2e/prepare.ts` | Runs `cmd/browserdb` and builds the API |
| `apps/web/playwright.config.ts` | Ports, servers, settings |
| `apps/web/tsconfig.e2e.json` | Type checks `e2e/` and `playwright.config.ts`, as part of `tsc -b`. Same as `tsconfig.node.json`, with its own `tsBuildInfoFile`, `DOM` added to `lib` (for `document.fonts`) and `vite/client` added to `types` (for `?raw` imports). Add it to `references` in `tsconfig.json` |
| `apps/api/cmd/browserdb/main.go` | Drops, creates and migrates `tora_browser` |
| `apps/api/cmd/browserdb/main_test.go` | Checks that both its addresses are local, and compares the database address when the API side changes |
| `.github/workflows/browser.yml` | The CI job |

`src/pageAddress.test.ts` finds the CloudFront function with a regular expression of its own. Change it to use `webTf.ts`, so only one place reads that file. Its check that `page_address` is attached moves there too.

### Data model sketch

No schema change. Each run creates this in an empty database:

| Data | Value |
|---|---|
| User | `browser-` plus a random ID, with a random password |
| Deck | "Browser test" |
| Card 1 | `猫`, `cat` |
| Card 2 | `水`, `water` |

Create the cards one after the other. `newCards` returns the oldest first, so their order is known.

### `cmd/browserdb`

- The address is a constant: user and password `postgres`, `localhost:5433`, database `tora_browser`, `sslmode=disable`. Those are the public values in `docker-compose.yml`. It reads no setting and no `.env`, so it can't be pointed at another database.
- Connect to the `postgres` database there, run `DROP DATABASE IF EXISTS tora_browser WITH (FORCE)`, then `CREATE DATABASE`. Apply `migrations.FS` with golang-migrate, as `dbadmin` does.
- Don't call `dbadmin.Migrate`. It creates the user `tora_app`, which belongs to the whole Postgres server, and the `dbadmin` tests fail if another database still uses it.
- If it can't connect, name the fix: `docker compose up -d postgres-test`.

### The API process

- `prepare.ts` builds it with `go build -o tmp/browser-api ./cmd/server` in `apps/api` (with `.exe` on Windows). `tmp/` is already ignored by git. Don't use `go run`: stopping it on Windows can leave the server running.
- Start it with `apps/api/tmp` as its working directory. The server loads `.env` from the folder it starts in, and yours must not leak into the test.
- Its database address is the one in `cmd/browserdb`. Keep the two constants the same, with a comment in both. A test on each side compares them, because neither side's workflow runs for both files.

### The site server

It copies what CloudFront does with a request, in this order:

1. The path is exactly `/query`: run the `viewer_ip` function from `web.tf`, set `X-Origin-Secret` (replacing any value sent), and forward the request and its body to the API. Pass the method, the other headers and the reply through. Don't forward `Host`.
2. Anything else: run the `page_address` function from `web.tf`, then serve that file from `dist`. Answer 403 to any method other than GET and HEAD. Stop if `allowed_methods` in `web.tf` changes, for pages or for `/query`, because this server is written for the current ones.
3. A missing file returns 403, as the private bucket does, never the app's page.
4. Every response gets the security headers, also errors and `/query`. They replace any with the same name.

Give the functions what CloudFront gives them: `event.request.uri` without the query string, `event.request.headers` as `{ 'x-name': { value } }` with names in lower case, and `event.viewer.ip` from the connection. Then use the request that the function returns.

Rules for it:
- Stop at once with a clear message if `dist/index.html` is missing. Playwright counts a 403 as ready.
- Listen on `127.0.0.1` only, and refuse a path that leaves `dist`.
- Send the right `Content-Type` for each file type in the build. `nosniff` makes the browser refuse scripts and styles without it.
- If the API can't be reached, answer 502.

**Reading `web.tf`**: find the resource `aws_cloudfront_response_headers_policy` `main`. Ignore its `name`, which is only a label. Turn each block inside `security_headers_config` into its header:

| Block | Header |
|---|---|
| `content_security_policy` | `Content-Security-Policy` |
| `content_type_options` | `X-Content-Type-Options: nosniff` |
| `frame_options` | `X-Frame-Options` |
| `referrer_policy` | `Referrer-Policy` |
| `strict_transport_security` | `Strict-Transport-Security`, from its `max-age` |

Throw an error for a missing resource or function, any other block or setting in the policy, `override` other than `true`, or a header value that is not a plain value (such as a Terraform variable). Never skip one. A test that quietly drops a header is worse than none.

**Check what is attached too.** A rule that exists but is no longer used protects nobody. Read the cache behaviours of `aws_cloudfront_distribution` `main`, and throw unless all of this holds:

- `default_cache_behavior` has `page_address` as its only function, and the `main` headers policy.
- There is exactly one `ordered_cache_behavior`. Its `path_pattern` is `/query`, its only function is `viewer_ip`, and it has the same headers policy.
- Both functions run on `viewer-request`.

The site server is written for exactly this setup. A new behaviour in Terraform means that the server needs a change as well.

### The test

One `test`, with a `test.step` for each part, so a failure names it:

1. **Prepare.** Through the site's `/query`: register, log in, create the deck, create both cards. Fail on any GraphQL error.
2. **Sign in.** Open `/study`, and expect the sign in form at that address. This proves the page rule. Check accessibility. Open `/decks`, fill in the form and press Enter.
3. **Decks.** Expect the deck with 2 cards. Check accessibility. Follow "Study now".
4. **First card.** Expect "0 answered, 2 left", the front `猫`, and focus on Show answer. Wait for the font. Check accessibility. Press Space, expect the answer to have focus, check accessibility, and press 3 (Good).
5. **Second card.** Expect "1 answered", the front `水`, and focus on Show answer. Press Space, then 4 (Easy).
6. **Summary.** Expect the heading "Session summary" with focus, "2 answers", Good 1, Easy 1, Again 0, Hard 0, and "Next card in about N minutes." for any N. Check accessibility.

After the test, also when a step failed, an `afterEach` prints the list from `browserProblems.ts` and expects it to be empty. Checked only at the end, a blocked font would show up as "the font didn't load", with the reason missing.

- **The 300 ms guard:** `StudyCard` ignores ratings for 300 ms after the answer shows. The answer gets focus right after that time starts, so wait for its focus, then wait 350 ms. This is the only fixed wait, and it needs a comment. Don't press again and again until it works: a second press could rate the next card.
- **The font:** poll `document.fonts` for a "Noto Serif JP" face whose status is `loaded`. Don't use `document.fonts.check()`, which also returns true for a font the page doesn't have.
- **Find elements** by role, label or visible text, as in the other web tests. Two have none of their own: for the answer, expect the focused element (`:focus`) to have the text `cat`. For the ratings, find the `dl` row whose `dt` is "Good" and expect its `dd` to be 1.
- **Problems:** listen in a `beforeEach`, before the first page opens, to `console` (type `error`), `pageerror`, `requestfailed`, and `response` with status 400 or above. Also read each reply to `/query`, and list its `errors`. Before looking at the list, wait until those replies are read. Chromium reports security policy blocks as console errors. Print each with its address. This flow cancels no request, so allow no exceptions.

### Accessibility check

- Use `@axe-core/playwright` with the tags `wcag2a`, `wcag2aa`, `wcag21a`, `wcag21aa` and `wcag22aa`.
- For each state, check in light, switch with `page.emulateMedia`, check in dark, then switch back.
- Use soft assertions (they record a failure and let the test go on), so one run lists the problems of every state. Print the rule, the element and the help text.
- Never turn on `bypassCSP`. It would switch off what this test exists to check. If the checker itself is blocked, stop and find out why.
- **If it finds a problem in an existing screen:** fix it in this feature when it is small, such as a label or a colour. If the fix would redesign the screen, stop and ask, because features 12 to 14 may already cover it.

### Playwright settings

- Chromium only, one worker, `retries: 0`, `forbidOnly` in CI, 60 seconds for the test.
- `testMatch: '**/*.e2e.ts'`. Vitest looks for `*.test.ts` and `*.spec.ts`, so neither tool runs the other's files.
- `trace: 'retain-on-failure'` and a screenshot on failure, in `test-results/`. Ignore that folder in git and ESLint.
- `baseURL` is `http://127.0.0.1:4300`.
- `webServer` starts both servers:

  | Server | Command | Folder | Ready when this answers |
  |---|---|---|---|
  | API | `.\browser-api.exe` on Windows, `./browser-api` elsewhere | `apps/api/tmp` | `http://127.0.0.1:4301/health` |
  | Site | `node e2e/site.ts` | `apps/web` | `http://127.0.0.1:4300/` |

- Keep the commands relative, because the path of this repo has a space in it on your machine.
- Set `stdout: 'pipe'` for both. Playwright hides normal output by default, and the API writes its errors there.
- Set `reuseExistingServer: false`, so a used port fails clearly instead of testing an old build.
- Workers load the config again and get other random secrets. That is harmless, because only the main process starts the servers. The test must never read those secrets.
- Playwright starts `webServer` before `globalSetup`, so the database can't be prepared there. The script does it first: `"e2e": "pnpm build && node e2e/prepare.ts && playwright test"`. Node 24 runs these TypeScript files directly.

### Interface surface

No GraphQL or API change.

| Surface | Inputs | Result | Access | Key errors |
|---|---|---|---|---|
| `pnpm --filter web e2e` | none | Exit code, and a recording on failure | Your machine and CI | Postgres not running, port in use, browser not installed |
| `go run ./cmd/browserdb` | none | An empty, migrated `tora_browser` | Local Postgres only | Can't connect |
| Site server `/query` | Any request | The API's reply plus the headers | `127.0.0.1` only | 502 when the API is down |
| Site server, other paths | GET, HEAD | A file from `dist` plus the headers | `127.0.0.1` only | 403 for a missing file or another method |

The test calls these existing operations directly: `register`, `login`, `createDeck`, `createCard`.

### Value sourcing

| Action | Value | Source |
|---|---|---|
| Serve a page | Security headers | `aws_cloudfront_response_headers_policy.main` in `web.tf` |
| Serve a page | Which file an address gets | The `page_address` function in `web.tf` |
| Forward `/query` | `X-Viewer-IP` | The `viewer_ip` function, given the address of the connection |
| Forward `/query` | `X-Origin-Secret` | Random for each run, made in `playwright.config.ts` and passed to both servers |
| Start the API | `JWT_SECRET` | Random for each run, made in the same place |
| Start the API | `DATABASE_URL` | The constant that matches `cmd/browserdb` |
| Prepare | Username and password | Random, made in the test |
| Prepare | Token, deck ID | Replies of `login` and `createDeck` |
| Study | "2 left" | `studyStats`: two new cards, within the daily limit of 20 |
| Summary | Good 1, Easy 1 | The keys the test pressed |
| Summary | Next card in minutes | The first card's `due` from the API. Only the text's shape is checked, because time passes |
| Failure | What went wrong | The problem list, the axe results and Playwright's recording |

### Key invariants

- No copy of a production header or address rule exists outside `web.tf`.
- Nothing from the test is imported by the app, and the app has no switch for tests.
- No exceptions, no excluded rules, no retries. Fix the cause instead.
- `cmd/browserdb` can only ever drop `tora_browser` on this machine.

### Security model

- Secrets are random for each run and passed as environment variables. Nothing is written to a file or committed.
- The site server listens only on this machine. The API listens on every network interface, as it does in development, but refuses requests without the origin secret. Windows may ask once to allow it through the firewall. You can refuse.
- Recordings are public on GitHub. They hold a made up user, a throwaway password and a token signed with a secret that no longer exists.
- The workflow has `contents: read` and no repository secrets. Checkout uses `persist-credentials: false`, and actions are pinned to a commit.
- No personal data and no compliance scope.

### Configuration required

Set by `playwright.config.ts`. You don't add any of these:

- API: `APP_ENV=production`, `PORT=4301`, `DATABASE_URL`, `JWT_SECRET`, `ORIGIN_SECRET` (both at least 32 characters), `REGISTRATION_ENABLED=true`
- Site: `SITE_PORT=4300`, `API_URL=http://127.0.0.1:4301`, `ORIGIN_SECRET`

Production keeps registration closed. The test opens it only to create its user.

### CI

`browser.yml`, one job on `ubuntu-latest` with a 15 minute limit:

- **Runs on** pushes to `main` and pull requests that touch `apps/web/**`, `apps/api/**`, `infrastructure/production/web.tf`, `package.json`, `pnpm-lock.yaml`, `pnpm-workspace.yaml` or the workflow itself. Also `workflow_call`.
- **Postgres** 17 as a service on port 5433, as in `api.yml`.
- **Steps:** checkout, pnpm, Node 24, Go from `go.mod`, frozen install, `playwright install --with-deps --only-shell chromium`, `pnpm --filter web e2e`. Then, only on failure, upload `test-results/` for 7 days.
- **Same pins** as the other workflows, and a concurrency group that starts with `browser-`.
- **Don't cache the browser.** Restoring it takes about as long as downloading it.
- In `deploy.yml`, add a `browser-checks` job beside `api-checks`, with the same `needs` and `if`, and add it to the `needs` of `deploy`.

### Critical test scenarios

- The whole flow passes on Windows and in CI, verifies **AC-1**, **AC-2**, **AC-9**, **AC-10**
- Unit: `webTf.ts` returns the five headers and both functions from the real file, verifies **AC-3**, **AC-4**
- Unit: a detached headers policy, a detached function, another `path_pattern` and an extra behaviour each throw, verifies **AC-3**, **AC-4**
- Unit: an unknown header block, a Terraform variable as a value, and a missing function each throw, verifies **AC-3**

A test that has never failed proves little. Break each of these on purpose, see the test fail for the right reason, then undo it:

- Set `style-src 'none'` in the policy in `web.tf`: a security policy block, verifies **AC-3**, **AC-6**
- Set `font-src 'none'` there: a block, and the font never loads, verifies **AC-6**, **AC-7**
- Remove the rewrite from `page_address`: opening `/study` fails, verifies **AC-4**
- Give the two servers different origin secrets: 403 on `/query` in the first step, verifies **AC-5**
- Add a `console.error` to the study page: the flow passes and the test still fails, verifies **AC-6**
- Make the muted text colour too pale, only in dark mode: a contrast violation in dark mode, verifies **AC-8**
- Make key 3 send Hard: the summary is wrong, verifies **AC-1**
- Stop Postgres: a message that names the command to run, verifies **AC-9**

## Build plan

Tracer Bullet: first the thinnest test through every real part, then the checks, then CI.

**Slice 1: one thread through everything**
1. [x] Add `cmd/browserdb`, satisfies **AC-9**
2. [x] Write `webTf.ts` with its unit tests, and use it in `pageAddress.test.ts`, satisfies **AC-3**, **AC-4**
3. [x] Write the site server, satisfies **AC-3**, **AC-4**, **AC-5**
4. [x] Add Playwright, its config, `tsconfig.e2e.json`, `prepare.ts` and the `e2e` script, satisfies **AC-2**, **AC-5**, **AC-9**
5. [x] Write the test: prepare, sign in, study two cards, summary, satisfies **AC-1**, **AC-2**

**Slice 2: the checks**

6. [x] Collect browser problems and check the font, satisfies **AC-6**, **AC-7**
7. [x] Add the accessibility check, and fix the small problems it finds, satisfies **AC-8**

**Slice 3: CI**

8. [x] Add `browser.yml`, and require it in `deploy.yml`, satisfies **AC-10**
9. [x] Break it on purpose, as listed above, satisfies **AC-1**, **AC-3** to **AC-9**

## Consequences

**Positive**:
- The checks done by hand for feature 10 now run on every change.
- A change to the security policy in Terraform is tested before anyone applies it.
- Features 12 to 15 can add a step instead of a new setup.

**Negative / tradeoffs**:
- You own a small server and a small reader of `web.tf`. An unusual edit there can stop the test until you teach it the new form.
- Pull requests that touch the web app or the API get one more job, and so does each deploy.
- One flaky run blocks a deploy, because nothing is retried.
- The test depends on the wording and labels of the pages, so features 12 and 13 must update it.
- Automated checks find only part of all accessibility problems. A screen reader and a person are still needed.

**Neutral**:
- These parts of production are not covered: HTTPS, HTTP/2, compression, cache headers, API Gateway's request limit, Lambda and the limited database user. `check-site.sh` and the Go tests cover some of them.
- The browser ignores `Strict-Transport-Security` over plain HTTP. The header is sent but proves nothing here.
- A run on your machine replaces `apps/web/dist`.

## Follow-up

- [ ] Dependabot doesn't watch the npm packages. Playwright and axe would grow old, along with everything else in `apps/web`. Consider adding the `npm` ecosystem to `.github/dependabot.yml`
- [x] `web.yml` now also runs when only `web.tf` changes, because the unit tests read it
- [ ] After the build, update `apps/web/AGENTS.md` (the `e2e` command, `e2e/`, the no exceptions rule, the skill), `.claude/rules/ci.md` (`browser.yml`) and `.claude/rules/testing.md`. `/sync` owns this
- [ ] Record the MCP servers for Playwright and axe as declined, so they aren't offered again. `/sync` owns this
- [ ] A test at 375px wide, and one in WebKit (close to Safari on iPhone), are the next useful additions once this one is stable
