# Review, feature/browser-test, 2026-12-25

**Reviewed by**: Claude Sonnet (author on Claude Opus, as reported by the owner)
**Scope**: 28 hand written files, branch vs `main` (merge base `4fc2aac`), committed and uncommitted. The vendored docs in `.claude/skills/playwright-best-practices/` were not reviewed. `pnpm-lock.yaml` was checked only for new dependencies (`@axe-core/playwright`, `@playwright/test`, `playwright`, `playwright-core`, `axe-core`). `rationale.md` was not read.
**Verdict**: Changes requested

## Summary
The change adds a real browser test of the study loop, a small server that copies CloudFront using rules read from `web.tf`, a command that recreates a test database, and a CI job that deploys now wait for. The design is careful and the failure cases are mostly well thought out. Two problems should be fixed before merge. The reader of `web.tf` can silently skip part of the CloudFront distribution. The unit tests keep their own copy of production header values, so a normal header change passes the pull request and then blocks the deploy.

## Major

### 🟠 A value written on several lines ends a block early, and the rest is skipped, `apps/web/e2e/webTf.ts:180`
**Problem**: The reader opens a new block only for `name {`. A line such as `tags = {` is stored as a setting whose value is `{` (line 199). The closing `}` of those tags is then read as the end of the whole resource. Everything after it is never read.

I ran `readSiteRules` on edited copies of the real file text, held in memory. With multiline `tags` placed after the cache behaviours, followed by a `custom_error_response` block, it accepted the file. With the same tags followed by a second `ordered_cache_behavior`, it also accepted it. Without the tags, the error page is refused as expected.

The headers policy is safe from this, because it lists what is allowed and refuses `tags`. The distribution has no such list.

**Why it matters**: This is a false pass. A custom error page or a new behaviour would reach production while the test stays green. The spec says to throw on anything outside the expected setup, and the file header says the reader throws on forms it does not understand. Tags are a very common thing to add in Terraform.

**Suggested fix**: Make `readBlock` refuse any value that opens something it does not close on the same line (ends in `{`, `[` or `(`). If you want to allow tags, read them as a block instead. Add a test with tags followed by an error page.

### 🟠 The unit tests copy production header values, `apps/web/e2e/webTf.test.ts:47`
**Problem**: The tests edit the real `web.tf` by searching for its current values: `"DENY"` (lines 47, 113, 114), `access_control_max_age_sec = 31536000` (line 109), and in `apps/web/e2e/site.test.ts:202` `"DENY"` again. The `edited` helper fails when the text is missing.

**Why it matters**: AC-3 says that changing a header in `web.tf` changes the test, with no second copy to edit. Today, changing the frame option or the max age fails these tests. `browser.yml` does not run Vitest, and `web.yml` does not run when only `web.tf` changes. So the pull request is green, and the failure appears in the deploy (which calls `web.yml`) or in the next unrelated web pull request.

**Suggested fix**: Run the mutation tests on a small sample `web.tf` text kept in the test, or match the setting name and replace whatever value it has. Keep the real file only for the checks that do not depend on values. Also consider adding `web.tf` to the paths of `web.yml` (the spec already lists this as a follow up).

## Minor

### 🟡 API errors with status 200 are not caught, `apps/web/e2e/browserProblems.ts:12`
**Problem**: GraphQL reports most errors with HTTP status 200. The listeners see console errors, page errors, failed requests and statuses of 400 or above. The app does not write to the console (no `console.` call in `src/`). So a failing background query, for example the study counts in the header after an answer, is caught only if it changes text that the test checks.

**Why it matters**: AC-6 is met as written, but the test can pass while the API logs an internal error.

**Suggested fix**: In the collector, also read `/query` replies and list any that have an `errors` field. This flow expects none. Update the spec list to match.

### 🟡 The check that the two database addresses match can be skipped, `apps/api/cmd/browserdb/main_test.go:42`
**Problem**: The Go test reads `apps/web/playwright.config.ts`. `api.yml` does not run when only that file changes. Also, as far as I know, Go's test cache ignores changes to files outside the module, so a cached pass can be reused (I did not try this). If `DATABASE_URL` in the config were changed to `tora_test`, the browser test would still pass and write its user there.

**Why it matters**: AC-9 says the test never touches `tora` or `tora_test`, and this test is the only guard on the web side.

**Suggested fix**: Check the address from the web side, for example in a Vitest test that reads `main.go`, or in `playwright.config.ts` itself. Vitest in `web.yml` runs on every change to the config.

### 🟡 Some refusals of the reader have no test, `apps/web/e2e/webTf.ts:97`
**Problem**: Nothing tests the refusal of `lambda_function_association`, of `${` or `%{` inside function code (line 110), of code that is not written in place (line 109), or of a heredoc with no closing marker (line 194).

**Why it matters**: These are the guards against a false pass. A later refactor could drop one and nothing would notice. The main guards are well covered, so this is not rated higher.

**Suggested fix**: Add one case for each to the existing tables.

## Nits
- ⚪ `apps/web/e2e/site.ts:76`, the allowed methods GET and HEAD are written here and not read from `allowed_methods`. A change to the methods of `/query` in `web.tf` (for example removing POST) would not be noticed either.
- ⚪ `apps/api/cmd/browserdb/main_test.go:28`, the test checks host and path but not the query part, where settings such as `host=` can override the address.
- ⚪ `docs/specs/_root/0004-browser-test/index.md:61`, the spec still describes one test. `browserProblems.e2e.ts` and `site.test.ts` are not in its file table.
- ⚪ `apps/api/cmd/browserdb/main_test.go`, `apps/web/e2e/browserProblems.e2e.ts` and `apps/web/e2e/site.test.ts` are still untracked. Commit them before merging. The CI runs on GitHub cannot have included them.

## Strengths
- `browserProblems.e2e.ts` causes one real problem of each kind, including a real block by the security policy. It proves the empty problem list means something.
- `site.ts` serves only from a list of built files. This rules out path traversal (reading files outside `dist`) and keeps names case sensitive on Windows. `site.test.ts` checks this, along with header and secret replacement.
- `browserdb` uses fixed local addresses and reads no setting or `.env`, so the drop cannot be pointed elsewhere by the environment.
- The workflow has read only permission, no secrets, pinned actions and no retries. `deploy.yml` adds the job to `needs` without giving it secrets or AWS access. A rollback still skips it.
- Failures are collected in `afterEach` and accessibility uses soft assertions, so one run shows the real cause and every state.

## Test coverage
Good for the reader and the site server. The browser flow, `accessibility.ts`, `prepare.ts` and the database work of `browserdb` are covered only by the browser test itself. The gaps are in the findings above.

Against the spec: AC-1, AC-2, AC-5, AC-6, AC-7, AC-8 and AC-10 look met from reading the code. AC-3 is weakened by the hard coded values. AC-3 and AC-4 are weakened by the early block end. AC-9 looks met, with the address guard note above.

Checks I ran:
- `tsc --noEmit` for `tsconfig.e2e.json` and `tsconfig.app.json`: passed.
- `eslint .` in `apps/web`: passed.
- `vitest run` in `apps/web`: 15 files and 257 tests passed.
- `go vet ./cmd/browserdb` and `go test ./cmd/browserdb`: passed (the test result was cached).
- The in memory probe of `readSiteRules` described above.
- `gh run list` for this branch: the Web, Browser and API runs on the pull request show success.

Not run: the Playwright test, the build, any database or server start by hand (the Vitest suite starts `site.ts` with a fake API on local ports), the other Go tests, golangci-lint, govulncheck, and a deploy.
