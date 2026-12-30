# Domain

“Think like a language teacher”

## Main concepts

User

- email
- password
- name

Deck

- Cards
- visibility
- name
- description

Card

- front, back and reading: what it asks and what it answers
- an optional sentence where the learner met the word, shown only with the answer. A kanji card has none
- an optional link to the word or kanji it practises
- tags

There is one kind of card. A word and a kanji differ in what the card links to, not in the card (see "What you learn and how you practise it").

Word (dictionary)

- writing and reading
- meanings
- pitch
- its kanji, and the reading that each one has in this word

Kanji (dictionary)

- meanings
- readings, on'yomi and kun'yomi

GrammarPoint (later)

- example sentence
- patterns
- JLPT level

Story

- a mnemonic that the learner writes, about a kanji's meaning, one reading of a kanji, or a whole word

StudySession

- start
- end
- accuracy
- cards reviewd
- duration

Review

- Card
- result
- Time spent
- Reviewed at
- next review
- state

Progress

- goal note to motivate
- point
- grammar learned
- kanji learned
- days past
- current percentage reached

Report

- Reviews
- Progress

## What you learn and how you practise it

Built in features 17 to 23 of [the scope](scope/_root/scope.md). These are four separate concepts, because they change for different reasons:

| Concept | Example | Belongs to | Changes when |
|---|---|---|---|
| Dictionary content | 世間, its meanings and its kanji | Everyone, read-only | The source is updated |
| The learner's knowledge | Their stories, and the sentence where they met a word | One learner | They edit it. The sentence is stored on the word's card, so it goes when the card is deleted |
| Exercise (a card) | "See 世間, recall its reading and meaning" | One learner | They choose what to practise |
| Memory (a schedule and its reviews) | Due in 12 days | One learner | They answer |

- **One schedule for each thing you can forget separately.** A kanji and a word that uses it are two cards. The same question in another layout is still one.
- **One card for each kanji**, not one for each reading. It asks for the meaning, and for the reading in the word that brought it in. The words teach the other readings.
- **A card copies what it asks and answers**, and looks up the rest. A dictionary update never changes a card's text.

### Stories

All three are optional:

- **A kanji's meaning:** 間 is an interval.
- **One reading of a kanji:** 間 as けん has its own story, apart from 間 as かん or あいだ. All the learner's words with that kanji and reading share it.
- **A whole word:** why 世 and 間 together make 世間.

A story belongs to the dictionary reading, not to the exact sound in one word: 紙 sounds like がみ in 手紙, and uses the story of かみ. Nor does it belong to "on'yomi" or "kun'yomi", because 間 has two common on'yomi. A word made only of kanji doesn't always use on'yomi either: 手紙 (てがみ) uses kun'yomi, and 場所 (ばしょ) mixes both. Some words, such as 今日 (きょう), can't be split by kanji, so they have a story for the word and for the meaning of each kanji, but none for a reading. The app suggests the reading of each kanji, and the learner can correct it when they add the word, not later.

### The learning path

- Kanji come first. Saving 世間 offers cards for 世 and 間, placed before it. The learner can skip a kanji they know.
- Nothing is locked. The word can be studied before its kanji are learned.
- The answer of a word shows the word's story first. The story of a kanji shows too until that kanji is learned: its card's schedule is in the `Review` state, or the learner said that they know it. After that it is hidden, and one press shows all the hidden stories of the word. If the learner forgets the kanji, its story shows again.

## Initial Database Model

Entities: users, decks, cards, reviews, study_sessions, reports. Next, how do they relate to each other?

## Event Storming

> These become: domain events, audit logs, notifications later
> 

UserRegistered

LoggedIn

DeckCreated

CardAdded

StudyStarted

StudyFinished

CardReviewed

ReportGenerated