# Rationale for 0008: look up a word and save it

## Context

Adding a word today means typing its front, its reading and its meaning, usually copied from a dictionary in another tab. That is slow, and typing mistakes end up in your memory. It is also why the scope measures this milestone by one question: do your next 50 words go into Tora, and not into Anki?

Forces that shape the design:

- **Words are ambiguous.** One sound can be many words, one word can have several writings, and one entry several meanings. Only you know which one you met.
- **Dictionary data belongs to everyone, cards belong to one learner.** `docs/domain.md` keeps them apart. A card copies its text, so a new dictionary version never changes what you study.
- **The data changes, and has a licence.** JMdict gets new versions all the time, drops and joins entries, and asks for credit and regular updates.
- **Production is small and closed.** The database is the smallest size, with 20 GB. The network has no internet access, and the API's database user can't change tables.
- **All users share 10 requests a second**, so a search on every key press would be costly.
- **Later features build on this.** Kanji cards, stories and word connections all need to know which word a card is about.

This spec assumes two things that exist already: sign in, and deck ownership through `DeckAccess`.

## Options considered

### Option 1: JMdict in your Postgres, JSON plus a table of search terms

Each entry is one JSON document. A second table lists each text that can find it.

**Pros**:
- One query with a normal index finds and sorts the words, and one row holds all there is to show.
- Replacing everything is simple, because only two tables change.
- No new service to run or pay for.

**Cons**:
- The database can't check the inside of the JSON.
- A question across entries, such as "all words with `間`", needs another table later.

### Option 2: JMdict in your Postgres, one table for each part

Writings, readings, meanings, glosses and notes each get a table, with the limits between them as links.

**Pros**:
- The database checks every part, and any question can be asked in SQL.

**Cons**:
- About 5 tables and several joins to show one word, and more to load each month.
- Nothing in this feature asks a question that needs it.

### Option 3: An online dictionary service

The API asks a public dictionary for each search.

**Pros**:
- No data to load or update, and the quickest start.

**Cons**:
- The API has no internet access. The usual way to give it some, a NAT gateway, costs more each month than the rest of the site together.
- Its limits, changes and outages become yours, and a card's link would depend on it.

### Option 4: The dictionary in the browser

The web app downloads a packed dictionary and searches it there.

**Pros**:
- Instant results that also work offline, with no load on the database.

**Cons**:
- A download of many megabytes on each device, also on a phone.
- The API can't check a link, and later features need the data on the server anyway.

## Rationale

Option 1 fits a small, closed production best. The scope had already settled on your own Postgres, and the network confirms it: Option 3 would need a paid way out to the internet. Between Options 1 and 2, the deciding point is how the data is used. An entry is always read whole and always replaced whole, so splitting it buys nothing yet. The one thing you do search for, the text of a word, has its own indexed table.

Smaller decisions, each with the runner up:

- **No foreign key from cards.** This goes against a project rule, on purpose. A load deletes and inserts every entry, so a foreign key would either block it or clear your links. The check when a card is saved keeps wrong numbers out. Runner up: keep removed entries forever and mark them as old.
- **One transaction for a load, with delete and copy.** Postgres keeps the old rows for readers until the commit (called MVCC, multiversion concurrency control). So there is no moment without a dictionary, and a failure needs no cleaning up. Runner up: new tables and a swap of names, which leaves no dead rows but must repeat the rights and indexes.
- **A range, not `LIKE`.** Both can use an index, but `LIKE` only when Postgres knows the text while it plans the query. With parameters it may not.
- **The forms are chosen in the domain.** Which writing to suggest is a rule about Japanese words. Kept in Go, it has fast tests, and another client gets the same answer.
- **Romaji stays in the browser.** The card search already turns it into kana there, so "neko" means the same in both boxes. Runner up: a second table of romaji rules in Go, which could disagree with the first.
- **The resolver joins the dictionary and the cards.** Neither context needs to know the other to answer "You have this word". It holds no rule, only two calls. Runner up: a DataLoader, which would need an entry's fronts packed into its key.
- **S3 through a gateway endpoint.** It is free and private. Putting the file in the image would tie each new dictionary to a deploy. Putting it in a migration would add tens of megabytes to git, and an applied migration can't change.
- **A role of its own for the operator.** One more role, but the API, which strangers can reach, gets no new rights.
- **Focus on Add card after filling.** The most common next step is to save. Runner up: focus on Front, which opens the keyboard on a phone and hides the form.
- **KANJIDIC2 waits for feature 19.** Its tables are best designed when something shows them.

What I couldn't confirm: you chose no web check, so the details of the JMdict file (its codes, its date comment, its size) and its licence come from my own knowledge. That is why the build starts by reading the real file, and why the licence text must be checked before you publish.
