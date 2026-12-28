# Verify: Kanji before words · spec 0010 · updated 2026-12-28
_Steps derived from spec 0010 acceptance criteria. `/check verify` runs these; `/test` locks the durable ones. Verified on 2026-12-28, locally and in production. Where a step measured something, it says what it found._

## Prepare

- [x] From `apps/api`, apply the migrations, and load both files with `go run ./cmd/dictionary <JMdict_e.gz>` and `go run ./cmd/dictionary -kanji <kanjidic2.xml.gz>`. Start the API and the web app, and sign in as a new user with one deck

## In the form

- [x] Find `せけん`, press **Use this word** on `世間` → `世` with `せ` and `間` with `けん`, both on **Learn**, each with at most three meanings. Focus is on **Add card** → AC-1
- [x] Press Enter → "Added 世間 with its kanji." The list has `世`, `間` and `世間` → AC-1, AC-8, AC-11
- [x] Use a word with a new kanji, choose **I know it** and save → no card for it. Use another word with it → "You know it." → AC-2, AC-3
- [x] Press **Learn it after all** → focus is in the meaning box. Save → the kanji has a card → AC-3
- [x] Use `世界` → `世` says "You have it.", and its reading can still change → AC-3, AC-9
- [x] Use `今日` → "今日 can't be split by its kanji." It saves alone → AC-4
- [x] Use `水` → no kanji section. Save it, then use `水曜日` → it offers `水` → AC-5
- [x] Use a word with a kanji that has no English meaning → its reading and "No meaning in the dictionary", without a choice → AC-6
- [x] Correct a reading, change Front, and change it back → the correction is there. Empty Front and type the word again → no kanji → AC-7
- [x] Use a word, then another, then **Undo** → the first word with its kanji. **Remove link** → no kanji → AC-7

## Saving

- [x] `go test -p 1 ./internal/card/infrastructure/persistence/postgres` → order in Study, two saves at the same moment, a repeated request, and a failure at the last kanji → AC-8, AC-9, AC-10
- [x] Empty the reading of a kanji and save → its card has no reading. Type `abc` as a reading → the save is refused, and nothing is added → AC-8, AC-10

## Afterwards

- [x] Open Study → `世`, `間`, then `世間`. "in 世間" is under the kanji before the answer, and the answer has the reading and the meaning → AC-8, AC-12
- [x] The card list shows "in 世間" too → AC-12
- [x] Delete the card `世`, then use `世界` → it offers `世` again. Delete a word → its kanji cards stay → AC-13
- [x] Edit a kanji card → Front can't change and says why. Reading and Back can. `updateCard` with another front → `BAD_USER_INPUT` → AC-14
- [x] Add a card by hand → as before. With empty kanji tables, use a word → no kanji and no message → AC-15
- [x] With only the kanji card `水`, search `水` → no "You have this word". As another user → every kanji is new → AC-16

## Data

- [x] `go run ./cmd/dictionary -check-splits` → at least 90%, and at least 98 of the 100 examples are right when you read them. The build found 97.6% (13,981 of 14,326). Claude read the 100 examples and found no mistake; a second look by you is worth it → AC-17
- [x] `go test ./cmd/download ./cmd/migrate -count=1` → the four steps, their retries and time limits, and refused files → AC-18
- [x] Search `apps/api/test/dictionary/kanjidic2_sample.xml` and the table `dictionary_kanji` for SKIP codes → none. The word `skip` itself is there: in the comments at the top of the sample, and in English meanings such as "to skip" → AC-18
- [x] The kanji section has the line "Kanji: KANJIDIC2 by EDRDG, CC BY-SA 4.0" with the date, and About names KANJIDIC2 → AC-19

## Quality

- [x] `pnpm --filter web e2e` → the keyboard path from the search to Study, at 375px, with the accessibility checks → AC-12, AC-19, AC-21

## Where each value comes from

- [x] Search, `parts` → `SplitReading` of the form, with the readings in `dictionary_kanji.content`
- [x] Search, `meanings` → the first three in `dictionary_kanji.content`
- [x] Search, `status` → `learner_kanji` of the signed in user: no row, a row with a card, a row without
- [x] Search, `kanjiSourceDate` → `dictionary_kanji_source.source_date`, or null without a row
- [x] Form, meaning box → `meanings` joined with `; `
- [x] Form, date in the credit → `kanjiSourceDate`
- [x] Form, "can't be split" → `parts` is null and `kanjiSourceDate` isn't
- [x] Save, deck of the kanji cards → the deck of the word
- [x] Save, reading of the kanji card → its first reading in the word that isn't empty
- [x] Save, `kanji_word` → the front of the word, trimmed
- [x] Save, `position` in `card_kanji` → the place of the kanji in the front, from 0
- [x] Save, `created_at` → the clock, and 1 microsecond earlier for each kanji, counted from the last one
- [x] Message, "with its kanji" → at least one kanji was sent with `LEARN`
- [x] Study and card list, "in 世間" → `cards.kanji_word`, sent as `inWord`
- [x] Quality check, which words are common → the `common` flag of the writing in `dictionary_entries.content`

## Release

Follow the migration plan in the spec: deploy first, then Terraform, and not shortly before Monday 12:00 UTC.

- [x] `terraform -chdir=infrastructure/production plan` after the deploy → 3 to change: the workflow, the text of one alarm, and the policy of the schedules. The policy shows `(known after apply)` only because it names the workflow, and its text stays the same. It replaces and destroys nothing. After the apply, a new plan shows no changes → AC-18
- [x] Test `LoadKanji` with `aws stepfunctions test-state`, a made up reply and the variable `words` → the output has `words` and `kanji`. Done on the live workflow after the apply → AC-18
- [x] Start an update by hand → `SUCCEEDED`, with `words` and `kanji` in the output. Found: the words unchanged, and 13,108 kanji of 2026-12-28 in 4.6 seconds → AC-18
- [x] `operator '{"action":"measure_dictionary"}'` → `p95Ms` under 100. On the development machine it was 8. In production, over 1,000 searches: `p50Ms` 7.5, `p95Ms` 16.0, `maxMs` 57.7 (the slowest was `し`), and `bytes` 417,775,616 → AC-20
