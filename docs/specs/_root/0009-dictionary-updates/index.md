# 0009. A dictionary that updates itself every week

**Date**: 2026-12-27
**Status**: Accepted

## Summary

Every Monday, AWS downloads the newest JMdict file and loads it, with no work for you. A small function with internet access saves the file in your bucket, and a second one inside your private network loads it with the safe loader you already have. You get an email if an update fails, or if the data gets older than 21 days for any reason. Cards never change, and you can start an update by hand with one command.

This spec covers scope feature 18. It changes these earlier rules:

| Earlier rule | What changes |
|---|---|
| [Spec 0008](../0008-look-up-and-save-word/index.md): you upload and load each file by hand | A weekly run does both. The steps by hand stay, for a file you choose yourself |
| Spec 0008, AC-19: only the operator function can read the bucket | The new `dictionary` function can too, but only the files under `updates/` |
| [Spec 0001](../0001-deploy-to-aws/index.md): three functions, all in the private network | Five functions. `download` is outside that network and has internet, but no database settings |
| `s3file` is used only by `cmd/migrate` | `cmd/download` uses it too. The API still never does |

## Requirements

**User stories**:
- As the learner, I want the dictionary to stay current, so that I find new words and corrected meanings.
- As the owner, I want updates to run without me, so that keeping to the licence doesn't depend on my memory.
- As the owner, I want to hear when updates stop working, so that I can fix them within the month.

**Acceptance criteria**:

The update
- **AC-1**: Every Monday at 12:00 UTC, an update downloads the newest JMdict file, saves it in the bucket, and loads it. Nobody has to do anything.
- **AC-2**: One command starts the same update at any time. You can see how each run of the last 90 days ended, and why.
- **AC-3**: If the file has the same date as the data you have, the update ends as a success, says `unchanged`, and rewrites nothing. The operator's `load_dictionary` still loads such a file again.
- **AC-4**: A failed step is tried up to three more times, after 10, 20 and 40 minutes. A file that the load refuses is not tried again, because the answer would be the same.

Safety
- **AC-5**: After a failed update, searches work with the old data. All checks of spec 0008, AC-17 apply, and a scheduled update can't switch any of them off.
- **AC-6**: The download uses only HTTPS, one fixed address, and at most 50 MB. It saves nothing if the reply is an error, is cut off, isn't a gzip file, or fails gzip's own check.
- **AC-7**: Cards never change. A card whose entry was removed or joined into another can still be listed, studied, edited and deleted. After a load, the result says how many cards point to an entry that is gone.
- **AC-8**: If only the cleanup or the card count fails after a load, the update is a success with a `warning`.

Hearing about it
- **AC-9**: When an update has used up its tries, was refused, or ran out of time, you get one email that points to the README. The README names the cause and the fix for each message.
- **AC-10**: You get an email when the data has been older than 21 days for two daily checks in a row, and within a few days when the daily check itself has stopped. Age counts in whole UTC days from the date inside the JMdict file.

Access and upkeep
- **AC-11**: Neither the schedule nor the workflow can call the operator or migrate functions. The download function has no database settings, and can only add files under `updates/`.
- **AC-12**: Files in the bucket are deleted after 90 days.
- **AC-13**: The deploy workflow updates both new functions with the others. A second `terraform plan` shows no changes, and the monthly cost doesn't visibly rise.

**Out of scope**: KANJIDIC2 (feature 19), linking a card to a new entry when its old one is gone, a page or table with the history of updates, downloading in the local command `cmd/dictionary`, and going back to an earlier version automatically.

## Decision

**Chosen option**: Option 1: a weekly workflow inside AWS.

EventBridge Scheduler (a timer) starts a Step Functions workflow (a service that runs steps in order), which calls a `download` function and then a `dictionary` function.

**Implementation skills**: `aws-step-functions` (`aws/agent-toolkit-for-aws`, `.claude/skills/aws-step-functions/`), for the workflow, its retries and `test-state` · `aws-serverless` (`aws/agent-toolkit-for-aws`, `.claude/skills/aws-serverless/`), only for the scheduler and Lambda · `terraform-style-guide` (`hashicorp/agent-skills`, `.claude/skills/terraform-style-guide/`) · `multi-stage-dockerfile` (`github/awesome-copilot`, `.claude/skills/multi-stage-dockerfile/`) · `github-actions-hardening` (`github/awesome-copilot`, `.claude/skills/github-actions-hardening/`), for the change in `deploy.yml`

## Rationale

Reasoning and options: see [rationale.md](rationale.md).

## Feature design

```text
Monday 12:00 UTC, or you
        |
   Step Functions: tora-production-dictionary-update
        |
        1. download  (internet, no database)       EDRDG -> bucket, updates/JMdict_e-2026-12-28.gz
        |
        2. dictionary: update_dictionary           bucket -> Postgres, in one transaction
           (private network, no internet)

Every day 06:00 UTC -> dictionary: check_dictionary_age -> log -> metric -> alarm
```

### Files

| Place | Change |
|---|---|
| `apps/api/internal/dictionary/domain/load.go` | `ErrUnchanged`, and `AgeInDays(sourceDate, now)` |
| `apps/api/internal/dictionary/application/` | `LoadOptions.SkipUnchanged`, `LoadResult.Unchanged`, new `DownloadService` and `AgeService`, and their ports |
| `apps/api/internal/dictionary/infrastructure/edrdg/` | New: fetches the file. The only place that knows its address |
| `apps/api/internal/dictionary/infrastructure/jmdict/` | Wraps every content error in `ErrNotJMdict` |
| `apps/api/internal/dictionary/infrastructure/s3file/` | New `Save`. Update its comment: `cmd/migrate` and `cmd/download` may import it |
| `apps/api/internal/dictionary/infrastructure/persistence/postgres/`, `sql/queries/dictionary.sql` | Read the stored date, and find which entry numbers are missing |
| `apps/api/internal/card/`, `sql/queries/cards.sql` | `CardService.CountCardsWithoutEntry`, and `MissingEntries` on the `DictionaryAccess` port |
| `apps/api/cmd/download/` | New: the Lambda program that downloads |
| `apps/api/cmd/migrate/` | A third mode, `DICTIONARY_ACTIONS`, with two actions. The card count in the result of a load |
| `apps/api/internal/platform/bootstrap/` | Wires `AgeService`. `cmd/download` wires `DownloadService` itself, because bootstrap must not import `s3file` |
| `apps/api/Dockerfile` | Builds `cmd/download` into the `migrate` image |
| `infrastructure/production/dictionary_update.tf`, `dictionary_update.asl.json` | New: both functions' roles, the workflow, the two schedules |
| `infrastructure/production/` | The functions, their log groups, the bucket's 90 day rule, two alarms, the deploy role, the new output `dictionary_update_arn` (the workflow's address), and two more names in `deploy_secrets` |
| `.github/workflows/deploy.yml` | Updates both functions |
| `infrastructure/README.md` | Start an update, read its result, fix each failure |

### Data model sketch

No change and no migration. `dictionary_source.source_date` already holds the date of the data, and `cards.dictionary_entry_id` the entry of a card. The history of runs lives in Step Functions for 90 days.

### Surface

| Function and action | Input | Result | Who may call it | Errors |
|---|---|---|---|---|
| `download` | none, any input is ignored | `file`, `bytes` | The workflow, and you | Not reachable, not HTTP 200, over 50 MB, damaged, could not save |
| `dictionary`, `update_dictionary` | `file` | `sourceDate`, `unchanged`, and after a load: `entries`, `terms`, `skipped`, `bytes`, `seconds`, `cardsWithoutEntry`, `warning` | The workflow, and you | `LoadRefused` for a file that breaks a rule. Any other error can be tried again |
| `dictionary`, `check_dictionary_age` | none | `sourceDate`, `ageDays` | The schedule, and you | No dictionary is loaded |
| `operator`, `load_dictionary` | as today | as today, plus `cardsWithoutEntry` | You | as today |

- **Modes of `cmd/migrate`**: with `DICTIONARY_ACTIONS=true` only the two dictionary actions work, and an empty event is refused. It must never fall through to applying migrations. `OPERATOR_ACTIONS` and the default stay as they are. If both settings are on, refuse to start.
- `update_dictionary` refuses `allowSmaller` and `allowOlder` with a clear message, and doesn't ignore them. To use them, call the operator.
- **`LoadRefused`** wraps `ErrTooSmall`, `ErrOlder`, `ErrNoEntries`, `ErrNotJMdict`, `ErrNoDate` and `ErrCutOff`. Step Functions sees a Go error by the name of its outermost type, so it needs a type of its own, and nothing may wrap it again. Prove the name with a test of the reply. `ErrLoadRunning` is not a refusal: trying again helps.
- **Every content error is a refusal.** Today, broken XML in the middle of a file or an entry number that isn't a number matches none of these. Let `jmdict` wrap each of them in `ErrNotJMdict`. A duplicate entry number fails in Postgres and is tried again like any other error, which is accepted because it is so unlikely.

### Download

`DownloadService.Download(ctx)` fetches the file, checks it, names it and saves it.

- **Address**: a constant in `edrdg`. From memory it is `https://www.edrdg.org/pub/Nihongo/JMdict_e.gz`. **Check it first.** If EDRDG offers the file only over plain HTTP, stop and come back to this spec: that was decided on purpose.
- **Redirects**: follow one only to HTTPS on the same host. Go's client would also follow one to plain HTTP.
- **Limits**: read at most 50 MB, and fail at one byte more, so a file that is too large is never cut and saved. Allow 4 minutes in all. The `User-Agent` is `Tora dictionary update`, with no personal details.
- **Check**: hold the file in memory, and unpack it once to nowhere. That proves gzip's checksum, so a damaged download is tried again while a new try can still help. Stop if it unpacks to more than 500 MB. The rules about JMdict stay in the load.
- **Name**: `updates/JMdict_e-<UTC day>.gz`, with the day from a `Clock`. A second run on the same day replaces the file, which is fine: a save to S3 is all or nothing.

### Load

- **Read first, then parse.** `loadDictionary` in `cmd/migrate` reads the whole file from S3 into memory, at most 50 MB, before it calls `jmdict.New`. Today it parses while it downloads, so a dropped connection looks like a file that is cut off. Afterwards it is an ordinary error, which is tried again. This holds for both load actions.
- `LoadService` gives the store a date rule. With `SkipUnchanged`, an equal date returns `domain.ErrUnchanged`. The store then rolls back before it deletes anything, and the service turns that into a result with `Unchanged: true`, not an error. An older date is still refused.
- `update_dictionary` sets `SkipUnchanged`. The operator and `cmd/dictionary` don't.
- **The card count** runs after the commit, in `cmd/migrate`, for both load actions. `CardService.CountCardsWithoutEntry(ctx)` reads how many cards each entry number has, asks `DictionaryAccess.MissingEntries(ctx, ids)` which numbers are gone, and adds up their cards. That way the dictionary context still knows nothing about cards. It counts over all users and returns only a number, so never offer it in GraphQL.
- `cardsWithoutEntry` shows `0` when no card is affected. Leave it out only if the count failed or nothing was loaded, so use a pointer in Go.
- If the count fails, add the reason to `warning`, which holds both reasons if the cleanup failed too.
- **Leave time to report.** The cleanup and the count stop one minute before the function's own deadline (`ctx.Deadline()`), and end as a `warning`. Otherwise the function could time out after the commit, and the next try would say `unchanged` and lose the warning.

### Workflow

`dictionary_update.asl.json` is a Standard workflow in JSONata, filled in with `templatefile`.

| State | Calls | Time limit | Tries again |
|---|---|---|---|
| `Download` | `download`, and passes on `file` | 330 s (the function has 300 s) | `States.ALL`: 3 times, after 600 s, doubling |
| `Load` | `dictionary` with `update_dictionary` and that `file` | 930 s (the function has 900 s) | `LoadRefused`: never. `States.ALL`: 3 times, after 600 s, doubling |

- **Functions**: `download` has 256 MB and 300 s, `dictionary` 512 MB and 900 s, like the operator. Both use the `migrate` image. `download` overrides its start command with `image_config { entry_point = ["/download"] }`, or it would start `/migrate`.
- The whole workflow has 4 hours. The slowest possible run needs about 3 hours and 45 minutes.
- Two updates at once are harmless. The lock of spec 0008 makes one wait for its next try, which then finds the same date and ends as `unchanged`.
- Its input isn't used, so the start command needs none.

### Schedules and alarms

| What | Setting |
|---|---|
| Weekly update | EventBridge Scheduler, `cron(0 12 ? * MON *)`, UTC, no flexible window |
| Daily check | EventBridge Scheduler, `cron(0 6 * * ? *)`, UTC, calls `dictionary` with `check_dictionary_age` |
| `dictionary-update-failed` alarm | `FILL(failed, 0) + FILL(timedOut, 0)`, from `ExecutionsFailed` and `ExecutionsTimedOut` in `AWS/States` with the workflow's `StateMachineArn`. Sum, 300 s, 1 period of 1, 1 or more. No data is fine |
| `dictionary-age` alarm | `DictionaryAgeDays` in `Tora/Production`: the maximum of each day (86,400 s) is above 21, for 2 periods of 2. **No data counts as bad**, so a check that stopped also emails you |

- `check_dictionary_age` writes one plain JSON line to standard output, `{"dictionaryAgeDays":3}`. Don't use Go's `log` package, which puts the time in front. A log metric filter with the pattern `{ $.dictionaryAgeDays = * }` and the value `$.dictionaryAgeDays` turns it into the metric. Give it no default value, which would hide a check that stopped. The function can't send a metric itself, because it has no route to CloudWatch.
- Without a dictionary it returns an error and writes no age, so the alarm treats it as a stopped check. AWS may wait longer than two days before missing data counts, so measure it once.
- Both alarms use the existing email topic. The update alarm goes back to normal by itself, so next week's failure emails you again.

### Security model

| Role | May do |
|---|---|
| `download` | Write its logs, and `s3:PutObject` on `updates/*` of the dictionary bucket |
| `dictionary` | Join the private network, write its logs, and `s3:GetObject` on `updates/*` |
| Workflow | `lambda:InvokeFunction` on `download` and `dictionary` only |
| Scheduler | `states:StartExecution` on this workflow, and `lambda:InvokeFunction` on `dictionary`. Its trust policy names your account, so no other account can use it |
| Deploy | Also `lambda:GetFunction` and `lambda:UpdateFunctionCode` on both new functions. It can't call them |

- `dictionary` signs in as the database owner, like the operator. The code limits it to two actions. A database user of its own would be tighter, and was left out on purpose.
- The file decides what every user reads, and EDRDG publishes no checksum that this design relies on. HTTPS protects the way here, not EDRDG itself. Meanings are shown as text, never as HTML, so a bad file can show wrong words but can't run code.
- No personal data is downloaded, sent or logged.

### Value sourcing

| Action | Value produced or displayed | Source |
|---|---|---|
| Download | The file | The fixed address in `edrdg` |
| Download | `file`, the name | The UTC day of a `Clock`, under `updates/` |
| Download | The bucket | `DICTIONARY_BUCKET`, from Terraform |
| Load | Which file | The `file` in the result of `Download` |
| Load | `sourceDate` | The comment in the file |
| Load | `unchanged` | That date equals `dictionary_source.source_date`, read inside the transaction |
| Load | `cardsWithoutEntry` | `cards.dictionary_entry_id`, compared with `dictionary_entries.id` after the commit |
| Load | `warning` | A failed cleanup, a failed card count, or both |
| Age check | `ageDays` | The UTC day of a `Clock` minus `dictionary_source.source_date` |
| Age alarm | 21 days | A Terraform local |
| Update alarm | That a run failed | Step Functions' own metrics |
| README | Which workflow to start | The output `dictionary_update_arn`, for `aws stepfunctions start-execution` and `list-executions` |
| README | How a run ended, and why | `aws stepfunctions describe-execution` with the run's address from `list-executions`. It returns the result, or the error and its cause |

### Key invariants

- Only a load changes the dictionary, and it changes all of it or nothing.
- An update never changes a card.
- No function has both internet access and database settings.
- A scheduled update never switches off a check.
- The API image holds no S3 library and no download code.

### Configuration required

- `DICTIONARY_ACTIONS`: on `dictionary` only. Turns on its two actions.
- `DICTIONARY_BUCKET`: now also on `download` and `dictionary`.
- `DATABASE_URL`: the owner's, on `dictionary`. Never on `download`.
- GitHub secrets `DOWNLOAD_FUNCTION` and `DICTIONARY_FUNCTION`, from the `deploy_secrets` output.

### Critical test scenarios

Domain and services:
- The same date with `SkipUnchanged` gives `Unchanged` and no error. Without it, it loads. An older date is refused both ways, verifies **AC-3**, **AC-5**
- Age at the same day, at 21 and 22 days, and just before and after midnight UTC, verifies **AC-10**
- Two cards on one missing entry count as 2. A card without a link never counts, verifies **AC-7**

Download, against a local test server:
- HTTP 404 and 500, a reply that is cut off, one byte over the limit, a web page in place of gzip, a wrong checksum, a file that unpacks to too much, and a redirect to plain HTTP: each fails, and nothing is saved, verifies **AC-6**

Against a real Postgres:
- An unchanged file leaves every row, and `loaded_at`, as they were, verifies **AC-3**
- After a load that drops an entry, its cards are still there with their number, and the count is right, verifies **AC-7**

`cmd/migrate`:
- With `DICTIONARY_ACTIONS`: `create_user`, `force` and an empty event are refused, and nothing is migrated. `allowSmaller` is refused, verifies **AC-5**, **AC-11**
- Each refused file, also one with broken XML in the middle, gives a reply with the error type `LoadRefused`. A connection to S3 that drops halfway doesn't, verifies **AC-4**
- A failed card count, and one that runs out of time, give a result with a warning. No affected cards gives `0`, verifies **AC-7**, **AC-8**

Workflow, with `aws stepfunctions test-state` and made up replies:
- `Load` receives the name that `Download` returned. `LoadRefused` ends the run at once, and another error is tried again, verifies **AC-1**, **AC-4**

In production:
- Start it twice by hand: the first loads or is unchanged, and the second is `unchanged`, verifies **AC-2**, **AC-3**
- Start the `dictionary` function with a file that doesn't exist: it fails, and searches still work, verifies **AC-5**
- Set both alarms to `ALARM` for a test: both emails arrive, verifies **AC-9**, **AC-10**
- Turn off the daily schedule and write down after how many days the email arrives, then turn it on again, verifies **AC-10**
- The simulator in IAM refuses the scheduler and the workflow on `operator` and `migrate`, verifies **AC-11**
- The bucket shows its 90 day rule, both new functions run the commit you deployed, and a second `terraform plan` shows no changes, verifies **AC-12**, **AC-13**

## Migration plan

**Strategy**: no data to move. The steps by hand keep working all along, so they are the way back.

**Phases**:
1. Set `image_tag` in `terraform.tfvars` to the commit that was deployed last. The two new functions start from that image, and only the last 10 are kept.
2. Apply Terraform. Do this and the next two steps on one day, and not shortly before Monday 12:00 UTC: until the deploy, the new functions still run the old image and only answer with an error.
3. Save the GitHub secrets again, now 10 names, and deploy.
4. Run the daily check once, then start an update by hand and read its result. The age alarm may email you once before it has two days of data.
5. On the first Monday after, check that the run started by itself.

**Rollback**: turn off both schedules (`state = "DISABLED"`), and load by hand as today. Turn off the age alarm too, or it will email you. To go back to older data, use the operator with an earlier file and `allowOlder`. The next weekly run replaces it again, so turn off the schedule first.

**Risks**: the facts about AWS and EDRDG below come from memory, so slice 1 proves the ones the design rests on.

## Build plan

The order follows Tracer Bullet: one file from EDRDG to Postgres through the real workflow first, started by hand. Then the rules, then the parts that work without you.

**Slice 1: one update, started by hand**
1. [x] Prove the address: HTTPS, the size, the redirects, and that `jmdict` reads the file. Stop if there is no HTTPS, satisfies **AC-6**
2. [x] Add `edrdg`, `s3file.Save`, `DownloadService` with all its checks, and `cmd/download` in the `migrate` image, satisfies **AC-1**, **AC-6**
3. [x] Add the `DICTIONARY_ACTIONS` mode with `update_dictionary`, satisfies **AC-1**, **AC-5**, **AC-11**
4. [x] Add both functions, their roles and log groups, and the workflow without retries to Terraform. Add both to the deploy workflow, its role and its secrets, satisfies **AC-1**, **AC-2**, **AC-11**, **AC-13**

**Slice 2: the rules of an update**

5. [x] Add `SkipUnchanged` and the `unchanged` result, satisfies **AC-3**
6. [x] Read the file before parsing it, mark every content error as a refusal, add `LoadRefused`, and add the retries to the workflow, satisfies **AC-4**, **AC-5**
7. [x] Add `CountCardsWithoutEntry` and the combined `warning` to both load actions, satisfies **AC-7**, **AC-8**

**Slice 3: without you**

8. [x] Add `AgeService`, `check_dictionary_age` and its metric, satisfies **AC-10**
9. [x] Add both schedules, both alarms and the 90 day rule, satisfies **AC-1**, **AC-9**, **AC-10**, **AC-12**
10. [x] Update `infrastructure/README.md`: start an update, read a result, a table of failures, the two new emails, and the number of functions and secrets, satisfies **AC-2**, **AC-9**
11. [x] Release with the migration plan above, and watch the first Monday, satisfies **AC-1**, **AC-2**, **AC-9**, **AC-11**, **AC-12**, **AC-13**

## Consequences

**Positive**:
- The dictionary stays within the licence's month without anyone remembering it.
- Three missed weeks still leave about a week to fix the cause.
- The function that meets the internet can't touch the database, and the schedule can't create accounts.

**Negative / tradeoffs**:
- AWS gets two functions, a workflow, two schedules, four roles and two alarms more. That is a lot of parts for one file a week.
- The update rests on EDRDG's address and format. A change there stops updates until you fix it.
- A wrong meaning in JMdict reaches your users within a week, without anyone looking at it first.
- Most weeks rewrite about 200 MB for a few changed words, which also makes backups larger.
- You hear about a failed step only after its last try, more than an hour later.
- The alarm says that something failed, not what. You look that up with one command.
- CI checks only what the Go tests read from the workflow file and Terraform: the names they share with the code, the retries and the time limits. `terraform plan` and `test-state` are yours to run.

**Neutral**:
- Files you upload by hand are also deleted after 90 days.
- The age alarm goes back to normal up to a day after a good update.

## Follow-up

- [ ] When feature 19 is designed, decide if KANJIDIC2 joins this workflow as a second file
- [ ] Consider a database user that can change only the dictionary tables, if `dictionary` ever gets more to do
- [ ] If `cardsWithoutEntry` grows, consider a way to link those cards again
- [ ] After the build, `/sync` updates `AGENTS.md`: the skills `aws-step-functions` and `aws-serverless`, and `s3file` in `cmd/download`
- [ ] You chose to reconnect the `aws-mcp` server. Once it works, `/sync` can add it to `AGENTS.md`
