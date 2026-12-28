---
paths:
  - ".github/**"
  - "apps/api/go.mod"
  - "apps/api/.golangci.yml"
---

# CI and dependencies

`.github/workflows/api.yml` runs on pushes to `main` and on pull requests touching `apps/api/**`, `.github/scripts/**` (the deploy scripts, tested in `apps/api/test/deploy`), `apps/web/playwright.config.ts` (read by the test of `cmd/browserdb`) or the four files in `infrastructure/production` that the tests of `cmd/migrate` and `cmd/download` read (`alerts.tf`, `dictionary_update.asl.json`, `dictionary_update.tf`, `functions.tf`):

- **Lint:** golangci-lint v2 with `apps/api/.golangci.yml` (includes `go vet`, `errorlint`, `gosec`).
- **Test:** build, unit tests with `-race`, then integration tests with `-p 1` against a `postgres:17` service on port 5433.
- **Codegen drift:** fails if `go mod tidy -diff` reports changes or if `sqlc generate` plus `go tool gqlgen generate` changes any file.
- **Vulnerability check:** `govulncheck`, which fails only on reachable vulnerabilities.

`.github/workflows/web.yml` runs on pushes to `main` and on pull requests touching `apps/web/**`, the API's `.graphqls` schema files, `infrastructure/production/web.tf` or the root pnpm files: a frozen lockfile install, a check that `pnpm codegen` changes no file, then `pnpm lint`, `pnpm test` (Vitest) and `pnpm build` (`tsc -b` plus Vite) in one job. The pnpm version is pinned in the workflow because the repo has no `packageManager` field.

`.github/workflows/browser.yml` runs the browser test (`pnpm --filter web e2e`) on pushes to `main` and on pull requests touching `apps/web/**`, `apps/api/**`, `infrastructure/production/web.tf` or the root pnpm files. It has its own `postgres:17` service on port 5433 and never retries. After a failure, `browser-test-results` holds the recording for 7 days. Keep its pnpm and Node versions the same as in `web.yml`.

`.github/workflows/deploy.yml` calls all three, and its deploy job needs them to pass. Going back to an older version skips them.

Conventions:

- Pin third-party actions to a full commit SHA with the tag in a comment. Keep `permissions: contents: read` unless a job needs more.
- golangci-lint, govulncheck and sqlc versions are pinned as plain text in the workflow. Dependabot doesn't update them; change them deliberately and keep local tools on the same versions.
- Fix lint findings instead of silencing them. A `//nolint:<linter>` needs a reason in the comment.
- The `go` line in `go.mod` sets CI's Go version, and Dependabot doesn't raise it. Raise it when a Go security release ships (`govulncheck` reports when).
- Dependabot opens one grouped PR per week for each of Go modules, Actions, Docker base images and Terraform providers, after a 5-day cooldown (security updates skip it). Review major-version bumps of go-fsrs by hand: FSRS versions change the model. No workflow checks Terraform: run `terraform plan` on the branch of a provider update before merging it.
