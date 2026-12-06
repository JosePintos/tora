# Known gaps

Acknowledged problems that aren't addressed yet. Don't fix one as a side effect of unrelated work, but mention it when it's relevant. Remove an entry once it's resolved.

- **No rate limiting or lockout on `login`**, so passwords can be brute-forced. `register` also reveals whether a username exists through `CONFLICT`. That's a common trade-off for usernames, but it means enumeration protection on `login` alone isn't complete.
- **Split validation:** username length and password rules live in `UserService` instead of the user domain (the empty-username rule is already shared through `domain.ErrEmptyUsername`).
- **Unclassified gqlgen errors:** errors from gqlgen's own argument unmarshalling (for example a malformed custom scalar) reach the error presenter without a kind and are reported as `INTERNAL_SERVER_ERROR`. This doesn't matter while every input is a `String`, but it will once custom scalars are added.
- **No pagination:** `decks`, `cards` and `Deck.cards` return every row. Add cursor pagination (`docs/attributes.md`) before lists can grow large. Limiting cards *per deck* inside the batched query needs a window function (`ROW_NUMBER() OVER (PARTITION BY deck_id ...)`) or a `LATERAL` join, not a plain `LIMIT`.
- **All-or-nothing batches:** if any deck in a `Deck.cards` batch, or any card in a `ScheduledCard.card` batch, isn't owned by the caller, the whole batch fails with `NOT_FOUND`. That can't happen today, because only the caller's own decks and cards are reachable.
- **`newCards` sorts all of a user's cards:** no index covers "cards of decks owned by X, by `created_at`", so each page sorts every card the user owns (keyset pagination still avoids reading earlier pages twice). Fine for thousands of cards; at larger scale, denormalize `owner_id` onto `cards` with an index on `(owner_id, created_at, id)`.
- **No update or delete for decks and cards.** `DeckRepository.Update` and `Delete` still panic.
- **`time.Now()` in domains:** the `user`, `deck` and `card` domains call it directly, so timestamps can't be controlled in tests. The `review` context uses a `Clock` port; move the others to it when they're next changed.
- **Richer card types:** `docs/domain.md` describes vocabulary, kanji and grammar cards; only front/back cards exist. Add them when a feature needs them.
