# Verify: Dictionary updates · spec 0009 · updated 2026-12-28
_Steps derived from spec 0009 acceptance criteria. `/check verify` runs these; `/test` locks the durable ones. The release is done. Three boxes are open. Two checks need more time: how long the age alarm takes when the daily check stops, and the bill after a month. The third, the plan before the release, is no longer possible._

## Before the release

- [x] Download from the real address with the real code, and read the file with `jmdict` → HTTPS, 10.6 MB, 219,573 entries, dated 2026-12-27 → AC-6
- [x] From `apps/api`: the unit, Postgres, end to end and deploy script tests → pass → AC-3 to AC-8, AC-10, AC-11
- [x] Start `/download` in the arm64 image without a bucket, and `/migrate` with both modes on → both refuse to start → AC-11
- [x] Load the real file twice with `cmd/dictionary` → both loads work, because only the update skips the same date → AC-3

## Release

Follow `infrastructure/README.md`, "Turn it on". The commands below are for Git Bash, with the setup from "Before you start".

- [ ] `terraform -chdir=infrastructure/production plan` → adds the two functions, the workflow, two schedules, two alarms and the 90 day rule. It replaces and destroys nothing. Not checked, and no longer possible: the release is done → AC-13
- [x] Deploy → "Update the functions that share the migrate image" passes for all four functions → AC-13
- [x] `terraform -chdir=infrastructure/production plan` again → no changes → AC-13

## The workflow, with made up replies

These call no function. Load the definition first:

```bash
UPDATE=$(terraform -chdir=infrastructure/production output -raw dictionary_update_arn)
DEFINITION=$(aws stepfunctions describe-state-machine --state-machine-arn "$UPDATE" --query definition --output text)
state() { aws stepfunctions test-state --definition "$DEFINITION" --inspection-level DEBUG "$@"; }
```

- [x] `state --state-name Download --input '{}' --mock '{"result":"{\"StatusCode\":200,\"Payload\":{\"file\":\"updates/a.gz\",\"bytes\":1}}","fieldValidationMode":"NONE"}'` → the output is `{"file":"updates/a.gz"}` and the next state is `Load` → AC-1
- [x] `state --state-name Load --input '{"file":"updates/a.gz"}' --mock '{"errorOutput":{"error":"LoadRefused","cause":"too small"}}'` → `FAILED`, without a new try → AC-4
- [x] The same with the error `errorString` → `RETRIABLE`, after 600 seconds → AC-4

## In production

- [x] Start an update by hand → `SUCCEEDED`, with the date of the file. Done on 2026-12-27 → AC-2
- [x] Start an update when its file is already loaded → `"unchanged":true`, and no other counts. The same run by hand showed this, so there was no second one → AC-2, AC-3
- [x] An update that loads a new file → its counts, and `cardsWithoutEntry` also when it is 0. Seen in the scheduled run of 2026-12-28, not by hand: 219,578 entries in 70 seconds, `cardsWithoutEntry` 0 → AC-1, AC-7
- [x] Look in the bucket → `updates/JMdict_e-<today in UTC>.gz`. In the evening in Buenos Aires that is already tomorrow's date → AC-1
- [x] Call `dictionary` with `update_dictionary` and `updates/missing.gz` → an error, and "Find a word" still works. In production, searches were checked with `measure_dictionary`, not on the page → AC-5
- [x] Call `dictionary` with `{}`, with `create_user` and with `"allowOlder":true` → three errors, and `operator '{"action":"status"}'` shows the same version as before → AC-5, AC-11
- [x] Study, edit and delete a card whose entry is gone → all work. Done locally with the real file, less one entry: no card in production has lost its entry → AC-7
- [x] Call `check_dictionary_age` → `ageDays` is today in UTC minus `sourceDate`. The metric `DictionaryAgeDays` in `Tora/Production` shows the same number a few minutes later → AC-10
- [x] Set both new alarms to `ALARM` (README, "Alerts") → two emails that name the README. Both arrived. The age alarm went off by itself, before it had data → AC-9, AC-10
- [ ] Turn off the daily schedule, and write down after how many days the email arrives: ____ days. Turn it on again → AC-10
- [x] In the IAM policy simulator, `lambda:InvokeFunction` on `operator` and `migrate` → denied for the roles `scheduler` and `dictionary-update` → AC-11
- [x] In the settings of `download` → `DICTIONARY_BUCKET` only, and no VPC → AC-11
- [x] `aws s3api get-bucket-lifecycle-configuration` for the bucket → every file expires after 90 days → AC-12
- [x] On the first Monday after 12:00 UTC → a run that you didn't start. Started 2026-12-28 at 12:00:37 UTC, `SUCCEEDED` → AC-1
- [ ] After a month, compare the bill → no visible rise → AC-13

## Acceptance-criteria coverage

- AC-1 the workflow, the name of the file, the first Monday · AC-2 the update by hand · AC-3 the same update, and tests · AC-4 the made up replies, and tests · AC-5 the missing file and the refused options · AC-6 the real download, and tests · AC-7 `cardsWithoutEntry`, the card without an entry, and tests · AC-8 tests only · AC-9 the alarm emails · AC-10 the age, its metric, and the schedule turned off · AC-11 the refused calls, the simulator, the settings of `download` · AC-12 the 90 day rule · AC-13 the plan after the release, the deploy, the bill
