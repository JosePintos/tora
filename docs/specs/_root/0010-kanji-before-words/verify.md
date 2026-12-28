# Verify: Kanji before words · spec 0010 · updated 2026-12-28
_Steps derived from spec 0010 acceptance criteria. `/check verify` runs these; `/test` locks the durable ones. No box is ticked yet. Where the build already measured something, the step says what it found._

## Prepare

- [ ] From `apps/api`, apply the migrations, and load both files with `go run ./cmd/dictionary <JMdict_e.gz>` and `go run ./cmd/dictionary -kanji <kanjidic2.xml.gz>`. Start the API and the web app, and sign in as a new user with one deck

## In the form

- [ ] Find `せけん`, press **Use this word** on `世間` → `世` with `せ` and `間` with `けん`, both on **Learn**, each with at most three meanings. Focus is on **Add card** → AC-1
- [ ] Press Enter → "Added 世間 and its new kanji." The list has `世`, `間` and `世間` → AC-1, AC-8, AC-11
- [ ] Use a word with a new kanji, choose **I know it** and save → no card for it. Use another word with it → "You know it." → AC-2, AC-3
- [ ] Press **Learn it after all** → focus is in the meaning box. Save → the kanji has a card → AC-3
- [ ] Use `世界` → `世` says "You have it.", and its reading can still change → AC-3, AC-9
- [ ] Use `今日` → "今日 can't be split by its kanji." It saves alone → AC-4
- [ ] Use `水` → no kanji section. Save it, then use `水曜日` → it offers `水` → AC-5
- [ ] Use a word with a kanji that has no English meaning → its reading and "No meaning in the dictionary", without a choice → AC-6
- [ ] Correct a reading, change Front, and change it back → the correction is there. Empty Front and type the word again → no kanji → AC-7
- [ ] Use a word, then another, then **Undo** → the first word with its kanji. **Remove link** → no kanji → AC-7

## Saving

- [ ] `go test -p 1 ./internal/card/infrastructure/persistence/postgres` → order in Study, two saves at the same moment, a repeated request, and a failure at the last kanji → AC-8, AC-9, AC-10
- [ ] Empty the reading of a kanji and save → its card has no reading. Type `abc` as a reading → the save is refused, and nothing is added → AC-8, AC-10

## Afterwards

- [ ] Open Study → `世`, `間`, then `世間`. "in 世間" is under the kanji before the answer, and the answer has the reading and the meaning → AC-8, AC-12
- [ ] The card list shows "in 世間" too → AC-12
- [ ] Delete the card `世`, then use `世界` → it offers `世` again. Delete a word → its kanji cards stay → AC-13
- [ ] Edit a kanji card → Front can't change and says why. Reading and Back can. `updateCard` with another front → `BAD_USER_INPUT` → AC-14
- [ ] Add a card by hand → as before. With empty kanji tables, use a word → no kanji and no message → AC-15
- [ ] With only the kanji card `水`, search `水` → no "You have this word". As another user → every kanji is new → AC-16

## Data

- [ ] `go run ./cmd/dictionary -check-splits` → at least 90%, and at least 98 of the 100 examples are right when you read them. The build found 97.6% (13,981 of 14,326). Claude read the 100 examples and found no mistake; a second look by you is worth it → AC-17
- [ ] `go test ./cmd/download ./cmd/migrate -count=1` → the four steps, their retries and time limits, and refused files → AC-18
- [ ] Search `apps/api/test/dictionary/kanjidic2_sample.xml` and the table `dictionary_kanji` for `skip` → nothing → AC-18
- [ ] The kanji section has the line "Kanji: KANJIDIC2 by EDRDG, CC BY-SA 4.0" with the date, and About names KANJIDIC2 → AC-19

## Quality

- [ ] `pnpm --filter web e2e` → the keyboard path from the search to Study, at 375px, with the accessibility checks → AC-12, AC-19, AC-21

## Where each value comes from

- [ ] Search, `parts` → `SplitReading` of the form, with the readings in `dictionary_kanji.content`
- [ ] Search, `meanings` → the first three in `dictionary_kanji.content`
- [ ] Search, `status` → `learner_kanji` of the signed in user: no row, a row with a card, a row without
- [ ] Search, `kanjiSourceDate` → `dictionary_kanji_source.source_date`, or null without a row
- [ ] Form, meaning box → `meanings` joined with `; `
- [ ] Form, date in the credit → `kanjiSourceDate`
- [ ] Form, "can't be split" → `parts` is null and `kanjiSourceDate` isn't
- [ ] Save, deck of the kanji cards → the deck of the word
- [ ] Save, reading of the kanji card → its first reading in the word that isn't empty
- [ ] Save, `kanji_word` → the front of the word, trimmed
- [ ] Save, `position` in `card_kanji` → the place of the kanji in the front, from 0
- [ ] Save, `created_at` → the clock, and 1 microsecond earlier for each kanji, counted from the last one
- [ ] Message, "and its new kanji" → at least one kanji was sent with `LEARN`
- [ ] Study and card list, "in 世間" → `cards.kanji_word`, sent as `inWord`
- [ ] Quality check, which words are common → the `common` flag of the writing in `dictionary_entries.content`

## Release

Follow the migration plan in the spec: deploy first, then Terraform, and not shortly before Monday 12:00 UTC.

- [ ] `terraform -chdir=infrastructure/production plan` after the deploy → it changes the workflow and the text of one alarm. It replaces and destroys nothing → AC-18
- [ ] Test `LoadKanji` with `aws stepfunctions test-state`, a made up reply and the variable `words` → the output has `words` and `kanji`. The build didn't run this, because it needs your AWS account → AC-18
- [ ] Start an update by hand → `SUCCEEDED`, with `words` and `kanji` in the output → AC-18
- [ ] `operator '{"action":"measure_dictionary"}'` → `p95Ms` under 100. On the development machine it was 8 → AC-20
