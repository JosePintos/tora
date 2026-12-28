# Verify: Dictionary updates · spec 0009 · updated 2026-12-27
_Steps derived from spec 0009 acceptance criteria. `/check verify` runs these; `/test` locks the durable ones. The AWS steps have not been run yet: they belong to the release (build plan task 11)._

## Before the release

- [x] Download from the real address with the real code, and read the file with `jmdict` → HTTPS, 10.6 MB, 219,573 entries, dated 2026-12-27 → AC-6
- [x] From `apps/api`: the unit, Postgres, end to end and deploy script tests → pass → AC-3 to AC-8, AC-10, AC-11
- [x] Start `/download` in the arm64 image without a bucket, and `/migrate` with both modes on → both refuse to start → AC-11
- [ ] Load the real file twice with `cmd/dictionary` → both loads work, because only the update skips the same date → AC-3

## Release

Follow `infrastructure/README.md`, "Turn it on". The commands below are for Git Bash, with the setup from "Before you start".

- [ ] `terraform -chdir=infrastructure/production plan` → adds the two functions, the workflow, two schedules, two alarms and the 90 day rule. It replaces and destroys nothing → AC-13
- [ ] Deploy → "Update the functions that share the migrate image" passes for all four functions → AC-13
- [ ] `terraform -chdir=infrastructure/production plan` again → no changes → AC-13

## The workflow, with made up replies

These call no function. Load the definition first:

```bash
UPDATE=$(terraform -chdir=infrastructure/production output -raw dictionary_update_arn)
DEFINITION=$(aws stepfunctions describe-state-machine --state-machine-arn "$UPDATE" --query definition --output text)
state() { aws stepfunctions test-state --definition "$DEFINITION" --inspection-level DEBUG "$@"; }
```

- [ ] `state --state-name Download --input '{}' --mock '{"result":"{\"StatusCode\":200,\"Payload\":{\"file\":\"updates/a.gz\",\"bytes\":1}}","fieldValidationMode":"NONE"}'` → the output is `{"file":"updates/a.gz"}` and the next state is `Load` → AC-1
- [ ] `state --state-name Load --input '{"file":"updates/a.gz"}' --mock '{"errorOutput":{"error":"LoadRefused","cause":"too small"}}'` → `FAILED`, without a new try → AC-4
- [ ] The same with the error `errorString` → `RETRIABLE`, after 600 seconds → AC-4

## In production

- [ ] Start an update by hand → `SUCCEEDED`, with the date of the file, and `cardsWithoutEntry` also when it is 0 → AC-1, AC-2, AC-7
- [ ] Start it again → `"unchanged":true`, and no other counts → AC-2, AC-3
- [ ] Look in the bucket → `updates/JMdict_e-<today in UTC>.gz`. In the evening in Buenos Aires that is already tomorrow's date → AC-1
- [ ] Call `dictionary` with `update_dictionary` and `updates/missing.gz` → an error, and "Find a word" still works → AC-5
- [ ] Call `dictionary` with `{}`, with `create_user` and with `"allowOlder":true` → three errors, and `operator '{"action":"status"}'` shows the same version as before → AC-5, AC-11
- [ ] Study, edit and delete a card whose entry is gone → all work → AC-7
- [ ] Call `check_dictionary_age` → `ageDays` is today in UTC minus `sourceDate`. The metric `DictionaryAgeDays` in `Tora/Production` shows the same number a few minutes later → AC-10
- [ ] Set both new alarms to `ALARM` (README, "Alerts") → two emails that name the README → AC-9, AC-10
- [ ] Turn off the daily schedule, and write down after how many days the email arrives: ____ days. Turn it on again → AC-10
- [ ] In the IAM policy simulator, `lambda:InvokeFunction` on `operator` and `migrate` → denied for the roles `scheduler` and `dictionary-update` → AC-11
- [ ] In the settings of `download` → `DICTIONARY_BUCKET` only, and no VPC → AC-11
- [ ] `aws s3api get-bucket-lifecycle-configuration` for the bucket → every file expires after 90 days → AC-12
- [ ] On the first Monday after 12:00 UTC → a run that you didn't start → AC-1
- [ ] After a month, compare the bill → no visible rise → AC-13

## Acceptance-criteria coverage

- AC-1 the workflow, the name of the file, the first Monday · AC-2 the two updates by hand · AC-3 the second update, and tests · AC-4 the made up replies, and tests · AC-5 the missing file and the refused options · AC-6 the real download, and tests · AC-7 `cardsWithoutEntry`, the card without an entry, and tests · AC-8 tests only · AC-9 the alarm emails · AC-10 the age, its metric, and the schedule turned off · AC-11 the refused calls, the simulator, the settings of `download` · AC-12 the 90 day rule · AC-13 both plans, the deploy, the bill
