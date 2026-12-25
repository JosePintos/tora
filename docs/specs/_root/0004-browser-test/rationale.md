# 0004. Rationale: a browser test of the study loop

The build spec is in [index.md](index.md). This file records why.

## Context

Tora has two kinds of automated test, and a gap between them. The web tests run in jsdom (a pretend browser) with a fake network. The full loop test in feature 6 uses the real API and Postgres but never opens the web app. Nothing checks that the two halves work together, or that the built app works under production's rules.

The gap is real. Production sends a security policy that allows only the site's own files. A font embedded in the CSS, or a style added by a library, works in development and breaks after a deploy. For feature 10 this was checked by hand, with a build, the headers and 20 manual steps. Nobody will repeat that for every change.

These forces shape the choice:

- **The production rules live in Terraform.** CloudFront's headers and address rules are in `web.tf`. A copy would drift, and then the test would check the wrong thing.
- **Ratings use keys and focus.** Simulated key events skip the browser behaviour that matters here, such as Space pressing a focused button.
- **One developer on Windows, CI on Linux.** The same command must work on both.
- **The local test database is shared.** The Go tests empty `tora_test` when they finish, and the `dbadmin` tests delete a user that belongs to the whole server.
- **The web pages will change soon.** Features 12 to 15 rebuild sign in, home and card forms.
- **The repository is public**, and so is anything CI uploads.

If nothing changes, the first sign of a broken study loop is a learner who can't study.

## Options considered

### Option 1: Playwright, with a small Node server that reads `web.tf`

Playwright drives Chromium. A small server applies the headers and CloudFront functions read from Terraform, and forwards `/query` to the compiled API.

**Pros**:
- Real key presses, automatic waiting, and a recording of each failure.
- One source for the production rules. A change in Terraform reaches the test by itself.
- No new service to run, and the same command on Windows and Linux.

**Cons**:
- You own the server and the code that reads Terraform.
- It copies CloudFront's behaviour, so details can differ.

### Option 2: Playwright, with Vite's preview server

A Vite plugin adds the headers and rules to `vite preview`.

**Pros**:
- Less code: files, content types and forwarding already exist.

**Cons**:
- Vite's own fallback returns the app for a missing file, which hides the mistake that `page_address` guards against. It must be switched off and kept off across updates.
- Test behaviour ends up in the config that builds the app.

### Option 3: Playwright, with Caddy or nginx in Docker

A real web server in a container, set up by a config file.

**Pros**:
- Proven software, and no server code of your own.

**Cons**:
- The headers are copied, or generated from Terraform by yet another script.
- It can't run the CloudFront functions, so those rules are written twice.
- Reaching the API on the host from a container differs between Windows and Linux.

### Option 4: Extend the Go test with a browser library

`chromedp` opens the app from `apps/api/test`, with the existing database helper and movable clock.

**Pros**:
- It could move time forward and see a card come due.
- One test setup instead of two.

**Cons**:
- No recording of failures, less automatic waiting, and no official axe package.
- The test of the web app would live in the API, away from the code that breaks it.

## Rationale

Option 1 fits the strongest force: the rules live in Terraform and must not be copied. `pageAddress.test.ts` already runs a CloudFront function read from `web.tf`, so this extends a pattern that works here. Vite's preview server is the runner up. It saves some code, but its helpful defaults are what this test must not have. The cost of Option 1 is code to maintain, which is why the reader fails loudly on anything it doesn't know.

Playwright wins over Cypress mainly on keys: it sends real ones, and this is a keyboard test. Option 4's movable clock is tempting, but the API test already covers cards coming due.

Smaller calls, with the runner up for each:

- **Test data through the API, not the forms.** It uses the real rules and skips screens that will change. Runner up: `cmd/seed`, which has a fixed user and refuses anything but a development setup.
- **A database of its own, dropped on each run.** The Go tests can run at the same time, and an edited migration never leaves an old schema behind. Runner up: keep it and only migrate.
- **A constant address in `cmd/browserdb`.** A command that drops a database is safest when it can't be pointed elsewhere. Runner up: reading `DATABASE_URL` with the checks of `cmd/seed`, which is more code and can still be wrong.
- **The owner as database user.** `tora_app` would be closer to production, but a leftover database that uses it breaks the `dbadmin` tests, which already check its rights. Runner up: `tora_app` with cleanup after each run.
- **`APP_ENV=production`.** The origin check and the strict settings check get tested for free. Runner up: development settings.
- **A compiled server, not the Docker image.** The image is built for arm64, so CI would test a different one anyway. Runner up: the image, once something in it matters to the web app.
- **Good, then Easy.** Good brings the first card back in about 10 minutes, so the summary has a message to check. Easy sends the second away for days. Again would bring one back after a minute, in the middle of a slow run.
- **One fixed wait of 350 ms.** The guard counts real time, and the app must not have a switch for tests. Runner up: Playwright's fake clock, which would also change the timers and dates the summary depends on.
- **Chromium only.** The first browser finds most problems. Runner up: adding WebKit, which is the next step and not the first.
- **No retries.** With one test, a retry mostly hides a real timing problem. Runner up: one retry, reported as flaky.
- **A workflow of its own.** It depends on both halves of the repo, and neither existing workflow runs for both. Runner up: a job in `web.yml`, which would then run every web check for each API change.
