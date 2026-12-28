# Rationale for 0010: kanji before words

## Context

Today you can save a word, but nothing helps you learn what it is made of. `世間` is one picture to memorize, and `世界` is another. `docs/domain.md` says that kanji come first, that each kanji has one card, and that nothing is locked. This feature makes that real.

Forces that shape the design:

- **Adding a word must stay fast.** The milestone is judged by whether your next 50 words go into Tora. Today it takes two presses, and each extra step costs.
- **The dictionary doesn't say which part of a reading belongs to which kanji.** JMdict has `世間` and `せけん`, but not `せ` and `けん`. Sounds also change inside words: `かみ` becomes `がみ` in `手紙`. Some words, such as `今日`, have no answer at all.
- **A card has no owner, only a deck.** The rule of one card for each kanji covers all your decks, so the `cards` table alone can't enforce it.
- **Study order comes from the review context**, which must not change for this.
- **Later features build on it.** Stories and shared kanji need to know how each kanji sounds in each word.
- **The licence** asks for credit on every screen that shows the data, and for an update at least once a month.

It assumes what exists already: sign in, deck ownership, and the dictionary of specs 0008 and 0009.

## Options considered

### Option 1: Our own rules on KANJIDIC2, saved with the word

A pure function matches the word's kana against the readings of its kanji. The search returns the parts, and `createCard` saves everything in one transaction.

**Pros**:
- One new file, from the host you already use (basis: spec 0009).
- The rules are ordinary Go with fast tests, and feature 20 needs the same knowledge of sound changes.
- One request means one order, one transaction and one request ID (basis: idempotency keys).

**Cons**:
- You maintain the rules, and nobody knows how well they do until they are measured.
- Each search does more work, also for words you don't use.

### Option 2: The ready made list, JmdictFurigana, saved with the word

A project on GitHub publishes the split of each word every month. You would load it as a third file.

**Pros**:
- No rules to write, and a long life of corrections by others.
- It knows words such as `大人買い`, where only a part can be split.

**Cons**:
- It adds a second host and format to the weekly update. Your download refuses redirects to other hosts on purpose, and GitHub probably uses one for release files.
- Its page says that it solved 177,770 of 234,814 words, and that results aren't fully accurate.
- You still need KANJIDIC2 for the meanings.
- Its licence is described in two ways, MIT in one place and CC BY-SA in another.

### Option 3: The word first, then its kanji in a second step

The word saves as today. A panel then offers its kanji, each one its own `createCard`.

**Pros**:
- The form and the API stay as they are.
- Nothing extra for a learner who doesn't want kanji cards.

**Cons**:
- The kanji are created after the word, so Study needs a new ordering rule.
- A lost connection can leave some of the cards, and the learner must notice.

## Rationale

Option 1 wins on the flow and on what it leaves behind. Saving in one request is what makes the order free: `newCards` already sorts by creation time, so a difference of one microsecond is enough, and the review context doesn't change (basis: `docs/adrs/review-scheduling.md`). Option 3 would give that up to save a small amount of work in the form.

Between Options 1 and 2 the deciding point is what each adds to operate. The list would be a second outside project that your weekly update depends on, and you would still write rules for sound changes in feature 20. The risk of Option 1 is quality, so the spec puts a number on it (AC-17) and measures it in the third task, before anything is built on top. If it fails, Option 2 is the way back, and only the source of `parts` changes.

Smaller decisions, each with the runner up:

- **A table for the learner's kanji.** Its primary key makes "one card for each kanji" a fact of the database, not a hope of the code. Runner up: an owner on each card with a unique index, a much larger change to an old table.
- **Claim the row, then make the card.** The insert that changes nothing takes a lock, so the second tab waits and then sees the first one's card. Runner up: insert the card and undo it on a conflict, which is harder to read.
- **Never guess.** Two equally good splits give none. A missing offer costs a little, but a wrong reading ends up in your memory. Runner up: take the first one.
- **Only one kanji in the word needs no dictionary.** What the kana leave over must be its reading. This makes words such as `食べる` safe, whatever KANJIDIC2 lists.
- **The parts needn't add up.** The check would block exactly the odd words where you know better. Runner up: a warning, which would need the rules a second time in the browser.
- **Kanji with the search results.** The form is complete at once, so a quick second Enter still saves. Runner up: ask when you press **Use this word**, which is lighter but makes that Enter wait.
- **The front of a kanji card is fixed.** With another front, Tora would count a kanji as covered that you never study.
- **A clock in the card context.** The order depends on exact times now, so tests must control them (basis: `.claude/rules/go-backend.md`).
- **Raise the query limit, and two prices with it.** The limit alone would let more searches and more `studyStats` into one request than today. Runner up: smaller pages, which breaks the public API.
- **Two more steps in one workflow, words first.** A kanji failure can't hold back the words. Runner up: a second workflow, with its own schedule, alarm and roles for a file of 1.5 MB.
- **No age alarm for kanji.** It could raise false alarms if the date rarely changes, and a stopped workflow is noticed already.
- **Readings of a word go away when its front changes.** They describe the old writing. Runner up: keep them, which would leave readings for kanji that are no longer there.

What I couldn't confirm: the inside of KANJIDIC2 (its date and how English meanings are marked) comes from memory, because only the headers of the file were checked. That is why the build starts there. How well the rules do is unknown until task 3.

## Cross check

A second model read the draft on 2026-12-28. The transaction, the locks, the order of the cards and the deploy order held up. It found 13 open points, and you chose to apply all the recommended fixes. The main ones: when two splits really differ, sound changes for the whole `は` row, the credit in the form, the way back after a release, and the 90% of AC-17, which now counts only words with two or more kanji. Words with one kanji split almost by themselves and would have hidden a weak result.
