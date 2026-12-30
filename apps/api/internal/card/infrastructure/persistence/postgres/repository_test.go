package postgres

import (
	"context"
	"maps"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/card/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	testdb "github.com/JosePintos/tora/apps/api/test/database"
	"github.com/JosePintos/tora/apps/api/test/fixtures"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// created is when the cards of these tests were made.
var created = time.Date(2026, time.December, 28, 9, 0, 0, 0, time.UTC)

func createDeck(t *testing.T, queries *sqlc.Queries) uuid.UUID {
	t.Helper()

	user := fixtures.CreateUser(t, queries)
	deck, err := queries.CreateDeck(context.Background(), sqlc.CreateDeckParams{
		ID:        pgtype.UUID{Bytes: uuid.New(), Valid: true},
		OwnerID:   user.ID,
		Name:      "JLPT N5",
		CreatedAt: user.CreatedAt,
	})
	if err != nil {
		t.Fatalf("failed to create deck: %v", err)
	}
	return deck.ID.Bytes
}

func TestCreateAndListCards(t *testing.T) {
	db := testdb.New(t)
	queries := sqlc.New(db)
	repo := New(db)

	deckID := createDeck(t, queries)
	otherDeckID := createDeck(t, queries)

	first, err := domain.NewCard(deckID, "猫", "cat", created)
	if err != nil {
		t.Fatalf("failed to build card: %v", err)
	}
	second, err := domain.NewCard(deckID, "犬", "dog", created)
	if err != nil {
		t.Fatalf("failed to build card: %v", err)
	}
	// Cards built back to back can share a timestamp at Postgres' microsecond
	// precision; make the intended order explicit so the test isn't flaky.
	second.CreatedAt = first.CreatedAt.Add(time.Second)
	other, err := domain.NewCard(otherDeckID, "鳥", "bird", created)
	if err != nil {
		t.Fatalf("failed to build card: %v", err)
	}

	for _, card := range []*domain.Card{first, second, other} {
		if _, err := repo.Create(context.Background(), card, nil, domain.WordKanji{}); err != nil {
			t.Fatalf("failed to create card: %v", err)
		}
	}

	cards, err := repo.ListByDeck(context.Background(), deckID)
	if err != nil {
		t.Fatalf("failed to list cards: %v", err)
	}

	if len(cards) != 2 {
		t.Fatalf("expected 2 cards for the deck, got %d", len(cards))
	}
	if cards[0].ID != first.ID || cards[1].ID != second.ID {
		t.Fatalf("expected cards in creation order, got %v then %v", cards[0].Front, cards[1].Front)
	}
	if cards[0].Front != "猫" || cards[0].Back != "cat" || cards[0].DeckID != deckID {
		t.Fatalf("card fields not mapped correctly: %+v", cards[0])
	}
}

// covers: spec 0006 AC-6
func TestCreate_RequestID(t *testing.T) {
	db := testdb.New(t)
	queries := sqlc.New(db)
	repo := New(db)
	ctx := context.Background()

	create := func(t *testing.T, deckID uuid.UUID, front string, requestID *uuid.UUID) *domain.Card {
		t.Helper()
		card, err := domain.NewCard(deckID, front, "back", created)
		if err != nil {
			t.Fatalf("failed to build card: %v", err)
		}
		stored, err := repo.Create(ctx, card, requestID, domain.WordKanji{})
		if err != nil {
			t.Fatalf("failed to create card: %v", err)
		}
		return stored
	}
	expectCards := func(t *testing.T, deckID uuid.UUID, want int) {
		t.Helper()
		cards, err := repo.ListByDeck(ctx, deckID)
		if err != nil {
			t.Fatalf("failed to list cards: %v", err)
		}
		if len(cards) != want {
			t.Fatalf("expected %d cards in the deck, got %d", want, len(cards))
		}
	}

	t.Run("a repeat returns the first card and ignores its own text", func(t *testing.T) {
		deckID, requestID := createDeck(t, queries), uuid.New()
		first := create(t, deckID, "猫", &requestID)
		if repeat := create(t, deckID, "犬", &requestID); *repeat != *first {
			t.Fatalf("expected %+v, got %+v", first, repeat)
		}
		expectCards(t, deckID, 1)
	})

	t.Run("repeats at the same moment create one card", func(t *testing.T) {
		deckID, requestID := createDeck(t, queries), uuid.New()
		const requests = 8
		ids, errs := make([]uuid.UUID, requests), make([]error, requests)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := range requests {
			card, err := domain.NewCard(deckID, "猫", "cat", created)
			if err != nil {
				t.Fatalf("failed to build card: %v", err)
			}
			wg.Go(func() {
				<-start
				stored, err := repo.Create(ctx, card, &requestID, domain.WordKanji{})
				if err != nil {
					errs[i] = err
					return
				}
				ids[i] = stored.ID
			})
		}
		close(start)
		wg.Wait()

		for i := range requests {
			if errs[i] != nil {
				t.Fatalf("request %d failed: %v", i, errs[i])
			}
			if ids[i] != ids[0] {
				t.Fatalf("expected every reply to have card %v, got %v", ids[0], ids[i])
			}
		}
		expectCards(t, deckID, 1)
	})

	t.Run("the same ID in two decks creates two cards", func(t *testing.T) {
		deckA, deckB, requestID := createDeck(t, queries), createDeck(t, queries), uuid.New()
		a, b := create(t, deckA, "猫", &requestID), create(t, deckB, "猫", &requestID)
		if a.ID == b.ID || a.DeckID != deckA || b.DeckID != deckB {
			t.Fatalf("expected one card in each deck, got %+v and %+v", a, b)
		}
	})

	t.Run("cards without an ID never clash", func(t *testing.T) {
		deckID := createDeck(t, queries)
		create(t, deckID, "猫", nil)
		create(t, deckID, "猫", nil)
		expectCards(t, deckID, 2)
	})

	t.Run("a repeat after an edit returns the edited text", func(t *testing.T) {
		deckID, requestID := createDeck(t, queries), uuid.New()
		card := create(t, deckID, "猫", &requestID)
		if err := card.Edit("子猫", "kitten"); err != nil {
			t.Fatalf("failed to edit card: %v", err)
		}
		if stored, err := repo.Update(ctx, card, ports.Keep{}); err != nil || stored == nil {
			t.Fatalf("failed to update card: %v, %v", stored, err)
		}
		if repeat := create(t, deckID, "猫", &requestID); repeat.ID != card.ID || repeat.Front != "子猫" || repeat.Back != "kitten" {
			t.Fatalf("expected the edited card, got %+v", repeat)
		}
	})

	t.Run("a repeat after a delete creates the card again", func(t *testing.T) {
		deckID, requestID := createDeck(t, queries), uuid.New()
		first := create(t, deckID, "猫", &requestID)
		if found, err := repo.Delete(ctx, first.ID); err != nil || !found {
			t.Fatalf("failed to delete card: %v, %v", found, err)
		}
		if again := create(t, deckID, "猫", &requestID); again.ID == first.ID {
			t.Fatal("expected a new card, got the deleted one's ID")
		}
		expectCards(t, deckID, 1)
	})
}

func TestListByDeck_EmptyDeckReturnsEmptySlice(t *testing.T) {
	db := testdb.New(t)
	queries := sqlc.New(db)

	cards, err := New(db).ListByDeck(context.Background(), createDeck(t, queries))
	if err != nil {
		t.Fatalf("failed to list cards: %v", err)
	}
	if cards == nil || len(cards) != 0 {
		t.Fatalf("expected an empty, non-nil slice, got %#v", cards)
	}
}

func TestListByDecks(t *testing.T) {
	db := testdb.New(t)
	queries := sqlc.New(db)
	repo := New(db)

	deckA, deckB, otherDeck := createDeck(t, queries), createDeck(t, queries), createDeck(t, queries)

	a1, err := domain.NewCard(deckA, "a1", "back", created)
	if err != nil {
		t.Fatalf("failed to build card: %v", err)
	}
	a2, err := domain.NewCard(deckA, "a2", "back", created)
	if err != nil {
		t.Fatalf("failed to build card: %v", err)
	}
	a2.CreatedAt = a1.CreatedAt.Add(time.Second)
	b1, err := domain.NewCard(deckB, "b1", "back", created)
	if err != nil {
		t.Fatalf("failed to build card: %v", err)
	}
	other, err := domain.NewCard(otherDeck, "other", "back", created)
	if err != nil {
		t.Fatalf("failed to build card: %v", err)
	}
	for _, card := range []*domain.Card{a2, b1, a1, other} {
		if _, err := repo.Create(context.Background(), card, nil, domain.WordKanji{}); err != nil {
			t.Fatalf("failed to create card: %v", err)
		}
	}

	cards, err := repo.ListByDecks(context.Background(), []uuid.UUID{deckA, deckB})
	if err != nil {
		t.Fatalf("failed to list cards: %v", err)
	}

	byDeck := map[uuid.UUID][]string{}
	for _, card := range cards {
		byDeck[card.DeckID] = append(byDeck[card.DeckID], card.Front)
	}
	if len(cards) != 3 || len(byDeck[otherDeck]) != 0 {
		t.Fatalf("expected only the 3 cards of the requested decks, got %v", byDeck)
	}
	if got := byDeck[deckA]; len(got) != 2 || got[0] != "a1" || got[1] != "a2" {
		t.Fatalf("expected deck A's cards oldest first, got %v", got)
	}
}

func TestCountByDecks(t *testing.T) {
	db := testdb.New(t)
	queries := sqlc.New(db)
	repo := New(db)

	deckA, emptyDeck, otherDeck := createDeck(t, queries), createDeck(t, queries), createDeck(t, queries)
	for _, c := range []struct {
		deckID uuid.UUID
		front  string
	}{{deckA, "a1"}, {deckA, "a2"}, {deckA, "a3"}, {otherDeck, "other"}} {
		card, err := domain.NewCard(c.deckID, c.front, "back", created)
		if err != nil {
			t.Fatalf("failed to build card: %v", err)
		}
		if _, err := repo.Create(context.Background(), card, nil, domain.WordKanji{}); err != nil {
			t.Fatalf("failed to create card: %v", err)
		}
	}

	counts, err := repo.CountByDecks(context.Background(), []uuid.UUID{deckA, emptyDeck})
	if err != nil {
		t.Fatalf("failed to count cards: %v", err)
	}

	if counts[deckA] != 3 {
		t.Fatalf("expected 3 cards in deck A, got %d", counts[deckA])
	}
	if _, ok := counts[emptyDeck]; ok {
		t.Fatalf("expected a deck without cards to be left out, got %v", counts)
	}
	if _, ok := counts[otherDeck]; ok || len(counts) != 1 {
		t.Fatalf("expected only the requested decks, got %v", counts)
	}
}

func TestCountByDecks_NoDecks(t *testing.T) {
	db := testdb.New(t)
	repo := New(db)

	counts, err := repo.CountByDecks(context.Background(), []uuid.UUID{})
	if err != nil {
		t.Fatalf("failed to count cards: %v", err)
	}
	if len(counts) != 0 {
		t.Fatalf("expected no counts, got %v", counts)
	}
}

func TestGetByID(t *testing.T) {
	db := testdb.New(t)
	queries := sqlc.New(db)
	repo := New(db)

	card, err := domain.NewCard(createDeck(t, queries), "猫", "cat", created)
	if err != nil {
		t.Fatalf("failed to build card: %v", err)
	}
	if _, err := repo.Create(context.Background(), card, nil, domain.WordKanji{}); err != nil {
		t.Fatalf("failed to create card: %v", err)
	}

	got, err := repo.GetByID(context.Background(), card.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil || got.ID != card.ID || got.DeckID != card.DeckID || got.Front != card.Front || got.Back != card.Back {
		t.Fatalf("expected the stored card, got %+v", got)
	}

	missing, err := repo.GetByID(context.Background(), uuid.New())
	if err != nil || missing != nil {
		t.Fatalf("expected (nil, nil) for a missing card, got %+v, %v", missing, err)
	}
}

func TestListByIDs(t *testing.T) {
	db := testdb.New(t)
	queries := sqlc.New(db)
	repo := New(db)
	deckID := createDeck(t, queries)

	var ids []uuid.UUID
	for _, front := range []string{"猫", "犬", "鳥"} {
		card, err := domain.NewCard(deckID, front, "animal", created)
		if err != nil {
			t.Fatalf("failed to build card: %v", err)
		}
		if _, err := repo.Create(context.Background(), card, nil, domain.WordKanji{}); err != nil {
			t.Fatalf("failed to create card: %v", err)
		}
		ids = append(ids, card.ID)
	}

	got, err := repo.ListByIDs(context.Background(), []uuid.UUID{ids[0], ids[2], uuid.New()})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected the 2 existing cards and no error for the missing one, got %d", len(got))
	}
	for _, card := range got {
		if card.ID != ids[0] && card.ID != ids[2] {
			t.Fatalf("got a card that wasn't asked for: %+v", card)
		}
	}
}

// reviewCard stores a schedule and one log entry for the card, as answering it
// would.
func reviewCard(t *testing.T, queries *sqlc.Queries, userID, cardID pgtype.UUID) {
	t.Helper()
	now := pgtype.Timestamptz{Time: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Valid: true}
	if _, err := queries.InsertCardSchedule(context.Background(), sqlc.InsertCardScheduleParams{
		UserID: userID, CardID: cardID, State: "review", Due: now, Stability: 1, Difficulty: 5, Reps: 1, LastReview: now,
	}); err != nil {
		t.Fatalf("failed to create schedule: %v", err)
	}
	if err := queries.InsertReview(context.Background(), sqlc.InsertReviewParams{
		ID: pgtype.UUID{Bytes: uuid.New(), Valid: true}, UserID: userID, CardID: cardID,
		Rating: "good", ReviewedAt: now, PrevState: "new", PrevDue: now,
	}); err != nil {
		t.Fatalf("failed to create review: %v", err)
	}
}

func TestUpdateAndDeleteCard(t *testing.T) {
	db := testdb.New(t)
	queries := sqlc.New(db)
	repo := New(db)
	ctx := context.Background()

	deckID := createDeck(t, queries)
	learner := fixtures.CreateUser(t, queries).ID
	var cards [2]*domain.Card
	for i := range cards {
		card, err := domain.NewCard(deckID, "猫", "cat", created)
		if err != nil {
			t.Fatalf("failed to build card: %v", err)
		}
		if _, err := repo.Create(ctx, card, nil, domain.WordKanji{}); err != nil {
			t.Fatalf("failed to create card: %v", err)
		}
		reviewCard(t, queries, learner, pgtype.UUID{Bytes: card.ID, Valid: true})
		cards[i] = card
	}
	target, other := cards[0], cards[1]

	// history returns how many schedules and reviews the card has.
	history := func(cardID uuid.UUID) (schedules, reviews int) {
		t.Helper()
		if err := db.QueryRow(ctx, `SELECT
			(SELECT count(*) FROM card_schedules WHERE card_id = $1),
			(SELECT count(*) FROM reviews WHERE card_id = $1)`, pgtype.UUID{Bytes: cardID, Valid: true}).Scan(&schedules, &reviews); err != nil {
			t.Fatalf("failed to count history: %v", err)
		}
		return schedules, reviews
	}

	if err := target.Edit("犬", "dog"); err != nil {
		t.Fatalf("failed to edit card: %v", err)
	}
	if err := target.SetReading("いぬ"); err != nil {
		t.Fatalf("failed to set reading: %v", err)
	}
	stored, err := repo.Update(ctx, target, ports.Keep{})
	if err != nil || stored == nil {
		t.Fatalf("expected the card to be updated, got %v, %v", stored, err)
	}
	if got, err := repo.GetByID(ctx, target.ID); err != nil || got == nil || *got != *stored ||
		got.Front != "犬" || got.Back != "dog" || got.Reading != "いぬ" || got.DeckID != deckID {
		t.Fatalf("expected the edited card, got %+v, %v", got, err)
	}
	if got, err := repo.GetByID(ctx, other.ID); err != nil || got == nil || got.Front != "猫" {
		t.Fatalf("expected the other card to stay the same, got %+v, %v", got, err)
	}
	if schedules, reviews := history(target.ID); schedules != 1 || reviews != 1 {
		t.Fatalf("expected editing to keep the history, got %d schedules and %d reviews", schedules, reviews)
	}

	if found, err := repo.Delete(ctx, target.ID); err != nil || !found {
		t.Fatalf("expected the card to be deleted, got %v, %v", found, err)
	}
	if got, err := repo.GetByID(ctx, target.ID); err != nil || got != nil {
		t.Fatalf("expected the card to be gone, got %+v, %v", got, err)
	}
	if schedules, reviews := history(target.ID); schedules != 0 || reviews != 0 {
		t.Fatalf("expected deleting to remove the history, got %d schedules and %d reviews", schedules, reviews)
	}
	if schedules, reviews := history(other.ID); schedules != 1 || reviews != 1 {
		t.Fatalf("expected the other card's history to stay, got %d schedules and %d reviews", schedules, reviews)
	}

	if found, err := repo.Delete(ctx, target.ID); err != nil || found {
		t.Fatalf("expected a second delete to find nothing, got %v, %v", found, err)
	}
	if stored, err := repo.Update(ctx, target, ports.Keep{}); err != nil || stored != nil {
		t.Fatalf("expected updating a deleted card to find nothing, got %v, %v", stored, err)
	}
}

// covers: spec 0007 AC-3, AC-10
func TestUpdate_Reading(t *testing.T) {
	db := testdb.New(t)
	queries := sqlc.New(db)
	repo := New(db)
	ctx := context.Background()
	deckID := createDeck(t, queries)

	// create stores a card with the reading ねこ, and returns it as loaded.
	create := func(t *testing.T) *domain.Card {
		t.Helper()
		card, err := domain.NewCard(deckID, "猫", "cat", created)
		if err != nil {
			t.Fatalf("failed to build card: %v", err)
		}
		if err := card.SetReading("ねこ"); err != nil {
			t.Fatalf("failed to set reading: %v", err)
		}
		stored, err := repo.Create(ctx, card, nil, domain.WordKanji{})
		if err != nil {
			t.Fatalf("failed to create card: %v", err)
		}
		if stored.Reading != "ねこ" {
			t.Fatalf("expected the reading to be stored, got %q", stored.Reading)
		}
		return stored
	}
	update := func(t *testing.T, card *domain.Card, keepReading bool, want string) {
		t.Helper()
		stored, err := repo.Update(ctx, card, ports.Keep{Reading: keepReading, Sentence: true})
		if err != nil || stored == nil {
			t.Fatalf("failed to update card: %v, %v", stored, err)
		}
		if stored.Reading != want {
			t.Errorf("returned reading %q, want %q", stored.Reading, want)
		}
		if got, err := repo.GetByID(ctx, card.ID); err != nil || got == nil || got.Reading != want {
			t.Errorf("stored card %+v, %v, want reading %q", got, err, want)
		}
	}

	t.Run("a reading changed since the card was loaded is kept", func(t *testing.T) {
		loaded := create(t)
		newer := *loaded
		newer.Reading = "にゃんこ"
		update(t, &newer, false, "にゃんこ")

		update(t, loaded, true, "にゃんこ")
	})

	t.Run("keeping the reading still stores the new sides", func(t *testing.T) {
		card := create(t)
		if err := card.Edit("子猫", "kitten"); err != nil {
			t.Fatalf("failed to edit card: %v", err)
		}
		update(t, card, true, "ねこ")
		if got, err := repo.GetByID(ctx, card.ID); err != nil || got == nil || *got != *card {
			t.Errorf("stored card %+v, %v, want %+v", got, err, card)
		}
	})

	// covers: spec 0007 AC-12
	t.Run("a repeated create ignores its own reading", func(t *testing.T) {
		requestID := uuid.New()
		var replies []*domain.Card
		for _, reading := range []string{"ねこ", "にゃんこ", ""} {
			card, err := domain.NewCard(deckID, "猫", "cat", created)
			if err != nil {
				t.Fatalf("failed to build card: %v", err)
			}
			if err := card.SetReading(reading); err != nil {
				t.Fatalf("failed to set reading: %v", err)
			}
			stored, err := repo.Create(ctx, card, &requestID, domain.WordKanji{})
			if err != nil {
				t.Fatalf("failed to create card: %v", err)
			}
			replies = append(replies, stored)
		}
		for _, reply := range replies {
			if *reply != *replies[0] || reply.Reading != "ねこ" {
				t.Errorf("expected the first card, with the reading ねこ, got %+v", reply)
			}
		}
	})

	t.Run("an empty reading removes it", func(t *testing.T) {
		card := create(t)
		card.Reading = ""
		update(t, card, false, "")
	})
}

// covers: spec 0007 AC-11, spec 0014 AC-11. This is what the API version before the column does,
// and what the migration did to the cards that existed.
func TestCardInsertedWithoutOptionalTextsHasNone(t *testing.T) {
	db := testdb.New(t)
	queries := sqlc.New(db)
	ctx := context.Background()
	id := uuid.New()

	if _, err := db.Exec(ctx, `INSERT INTO cards (id, deck_id, front, back, created_at) VALUES ($1, $2, '猫', 'cat', now())`,
		pgtype.UUID{Bytes: id, Valid: true}, pgtype.UUID{Bytes: createDeck(t, queries), Valid: true}); err != nil {
		t.Fatalf("failed to insert card: %v", err)
	}
	if got, err := New(db).GetByID(ctx, id); err != nil || got == nil || got.Reading != "" || got.Sentence != "" {
		t.Fatalf("expected a card without a reading or a sentence, got %+v, %v", got, err)
	}
}

// covers: spec 0008 AC-13, AC-15, AC-16. The entry isn't in the dictionary, like
// after a load that removed it.
func TestCard_KeepsItsDictionaryEntry(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	queries := sqlc.New(db)
	repo := New(db)
	deckID, requestID, entryID := createDeck(t, queries), uuid.New(), int32(1373970)

	card, err := domain.NewCard(deckID, "世間", "world", created)
	if err != nil {
		t.Fatal(err)
	}
	card.DictionaryEntryID = &entryID
	check := func(name string, got *domain.Card, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got.ID != card.ID || got.DictionaryEntryID == nil || *got.DictionaryEntryID != entryID {
			t.Errorf("%s: got card %v with entry %v", name, got.ID, got.DictionaryEntryID)
		}
	}

	got, err := repo.Create(ctx, card, &requestID, domain.WordKanji{})
	check("create", got, err)

	repeat, err := domain.NewCard(deckID, "世間", "world", created)
	if err != nil {
		t.Fatal(err)
	}
	repeat.DictionaryEntryID = &entryID
	got, err = repo.Create(ctx, repeat, &requestID, domain.WordKanji{})
	check("the same request again", got, err)

	// As the service does: the card it loaded, with new texts.
	card.Back = "society"
	got, err = repo.Update(ctx, card, ports.Keep{Reading: true, Sentence: true})
	check("update", got, err)

	cards, err := repo.ListByDeck(ctx, deckID)
	if len(cards) != 1 {
		t.Fatalf("got %d cards, %v, want 1", len(cards), err)
	}
	check("list", cards[0], err)

	if deleted, err := repo.Delete(ctx, card.ID); err != nil || !deleted {
		t.Errorf("Delete() = %v, %v", deleted, err)
	}
}

// covers: spec 0009 AC-7. Over every deck, and so over every user.
func TestCountByEntry(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	queries := sqlc.New(db)
	repo := New(db)
	deckID, othersDeckID := createDeck(t, queries), createDeck(t, queries)
	first, second := int32(1373970), int32(5)

	if got, err := repo.CountByEntry(ctx); err != nil || len(got) != 0 {
		t.Errorf("without cards: %v, %v, want nothing", got, err)
	}
	for _, c := range []struct {
		deckID  uuid.UUID
		entryID *int32
	}{{deckID, &first}, {othersDeckID, &first}, {deckID, &second}, {deckID, nil}} {
		card, err := domain.NewCard(c.deckID, "世間", "world", created)
		if err != nil {
			t.Fatal(err)
		}
		card.DictionaryEntryID = c.entryID
		if _, err := repo.Create(ctx, card, nil, domain.WordKanji{}); err != nil {
			t.Fatal(err)
		}
	}

	got, err := repo.CountByEntry(ctx)
	if want := map[int32]int{first: 2, second: 1}; err != nil || !maps.Equal(got, want) {
		t.Errorf("CountByEntry() = %v, %v, want %v", got, err, want)
	}
}

// covers: spec 0008 AC-10
func TestListForWords(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	queries := sqlc.New(db)
	repo := New(db)
	deckID, secondDeckID, othersDeckID := createDeck(t, queries), createDeck(t, queries), createDeck(t, queries)
	wanted, other := int32(1373970), int32(5)

	for _, c := range []struct {
		deckID  uuid.UUID
		front   string
		entryID *int32
	}{
		{deckID, "linked", &wanted},
		{deckID, "世間", nil},
		{secondDeckID, "世間", &other},
		{deckID, "世間話", &other},
		{deckID, "せけん", nil},
		{othersDeckID, "世間", &wanted},
	} {
		card, err := domain.NewCard(c.deckID, c.front, "back", created)
		if err != nil {
			t.Fatal(err)
		}
		card.DictionaryEntryID = c.entryID
		if _, err := repo.Create(ctx, card, nil, domain.WordKanji{}); err != nil {
			t.Fatalf("failed to create card: %v", err)
		}
	}

	find := func(entryIDs []int32, fronts []string) []string {
		t.Helper()
		cards, err := repo.ListForWords(ctx, []uuid.UUID{deckID, secondDeckID}, entryIDs, fronts)
		if err != nil {
			t.Fatalf("failed to list cards: %v", err)
		}
		found := []string{}
		for _, card := range cards {
			if card.DeckID == othersDeckID {
				t.Error("found a card in a deck that wasn't asked for")
			}
			found = append(found, card.Front)
		}
		slices.Sort(found)
		return found
	}

	if got, want := find([]int32{wanted}, []string{"世間"}), []string{"linked", "世間", "世間"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := find([]int32{wanted}, nil); !slices.Equal(got, []string{"linked"}) {
		t.Errorf("without fronts: got %v, want only the linked card", got)
	}
}

// covers: spec 0014 AC-3, AC-10, AC-11, AC-12
func TestUpdate_Sentence(t *testing.T) {
	db := testdb.New(t)
	repo := New(db)
	ctx := context.Background()
	deckID := createDeck(t, sqlc.New(db))
	const reading, sentence = "ねこ", "猫がいる。"

	build := func(t *testing.T, sentence string) *domain.Card {
		t.Helper()
		card, err := domain.NewCard(deckID, "猫", "cat", created)
		if err != nil {
			t.Fatalf("failed to build card: %v", err)
		}
		card.Reading, card.Sentence = reading, sentence
		return card
	}
	// Each case loads a card, lets another request save newer texts, and then saves
	// what it loaded.
	for _, tt := range []struct {
		name                      string
		newer                     func(*domain.Card)
		change                    func(*domain.Card)
		keep                      ports.Keep
		wantReading, wantSentence string
	}{
		{
			"changing the reading keeps a newer sentence",
			func(c *domain.Card) { c.Sentence = "猫が寝ている。" },
			func(c *domain.Card) { c.Reading = "ネコ" },
			ports.Keep{Sentence: true}, "ネコ", "猫が寝ている。",
		},
		{
			"changing the sentence keeps a newer reading",
			func(c *domain.Card) { c.Reading = "にゃんこ" },
			func(c *domain.Card) { c.Sentence = "猫が寝ている。" },
			ports.Keep{Reading: true}, "にゃんこ", "猫が寝ている。",
		},
		{
			"a new front keeps the sentence",
			func(*domain.Card) {},
			func(c *domain.Card) { c.Front = "子猫" },
			ports.Keep{Reading: true, Sentence: true}, reading, sentence,
		},
		{
			"an empty sentence removes it",
			func(*domain.Card) {},
			func(c *domain.Card) { c.Sentence = "" },
			ports.Keep{Reading: true}, reading, "",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			loaded, err := repo.Create(ctx, build(t, sentence), nil, domain.WordKanji{})
			if err != nil || loaded.Sentence != sentence {
				t.Fatalf("Create() = %+v, %v, want the sentence %q", loaded, err, sentence)
			}
			newer := *loaded
			tt.newer(&newer)
			if _, err := repo.Update(ctx, &newer, ports.Keep{}); err != nil {
				t.Fatalf("failed to save the newer texts: %v", err)
			}
			tt.change(loaded)

			stored, err := repo.Update(ctx, loaded, tt.keep)

			if err != nil || stored == nil || stored.Front != loaded.Front || stored.Reading != tt.wantReading || stored.Sentence != tt.wantSentence {
				t.Fatalf("Update() = %+v, %v, want reading %q and sentence %q", stored, err, tt.wantReading, tt.wantSentence)
			}
			if got, err := repo.GetByID(ctx, loaded.ID); err != nil || got == nil || *got != *stored {
				t.Errorf("stored card %+v, %v, want %+v", got, err, stored)
			}
		})
	}

	t.Run("a repeated create ignores its own sentence", func(t *testing.T) {
		requestID := uuid.New()
		first, err := repo.Create(ctx, build(t, sentence), &requestID, domain.WordKanji{})
		if err != nil {
			t.Fatalf("failed to create card: %v", err)
		}
		for _, other := range []string{"猫が寝ている。", ""} {
			if got, err := repo.Create(ctx, build(t, other), &requestID, domain.WordKanji{}); err != nil || *got != *first {
				t.Errorf("repeat with %q: got %+v, %v, want the first card %+v", other, got, err, first)
			}
		}
	})
}
