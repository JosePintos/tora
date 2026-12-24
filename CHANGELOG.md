# Changelog

Notable changes to Tora, for the people who work on it or use its API. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). It starts with the move to AWS. For anything older, see the Git history.

Tora has no version numbers yet, so everything is listed under Unreleased, even when it is already live.

## [Unreleased]

### Added

- Tora can run on AWS, with the web app and the API behind one HTTPS address. Terraform describes everything, and [infrastructure/README.md](infrastructure/README.md) takes you from an empty account to a running site ([spec 0001](docs/specs/_root/0001-deploy-to-aws/index.md)).
- A Deploy button in GitHub Actions. It runs the checks and the migrations, switches users to the new API, and goes back by itself if the site check fails. The same button can return to an earlier API version. It doesn't undo the web files or the database.
- A limit on failed logins. Within 15 minutes, the 11th for one username or the 31st from one IP address gets the new error code `RATE_LIMITED`. Unknown usernames are treated the same way.
- Private commands, for the owner only: create an account, count the rows in each table, and check or repair the migration version.
- Emails for internal errors, failed API calls, a nearly full database disk, and spending above $15 a month.
- Settings: `REGISTRATION_ENABLED` opens sign up, and `ORIGIN_SECRET` makes the API refuse requests that skip CloudFront.

### Changed

- **Your local setup needs two steps:**
  - Add `REGISTRATION_ENABLED=true` to your `.env`. Without it, `register` answers `FORBIDDEN`.
  - Apply migration `000008`. Without its table, every login fails.
- With `APP_ENV=production`, the API writes its logs as JSON. It refuses to start when a required setting is missing or a secret has fewer than 32 characters.
- One request can hold at most two `login` or `register` calls. Before, about 500 copies fitted.
- The web app shows a readable message when the server is busy or can't be reached.

### Fixed

- Signing in with a username that contains a null character no longer causes an internal error. It gets the same answer as any unknown username.

### Security

- Password guessing is now slowed down by the login limit above, also when the guesses arrive at the same time.
- In production, the API's database user can read and change rows, but it can't change tables.
