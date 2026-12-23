package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	"github.com/JosePintos/tora/apps/api/internal/review/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	testdb "github.com/JosePintos/tora/apps/api/test/database"
	"github.com/JosePintos/tora/apps/api/test/fixtures"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// createCards stores a user, a deck and n cards created one minute apart from
// jan1, and returns the user and card IDs, oldest first.
func createCards(t *testing.T, queries *sqlc.Queries, n int) (uuid.UUID, []uuid.UUID) {
	t.Helper()
	ctx := context.Background()

	user := fixtures.CreateUser(t, queries)
	deck, err := queries.CreateDeck(ctx, sqlc.CreateDeckParams{
		ID:        pgtype.UUID{Bytes: uuid.New(), Valid: true},
		OwnerID:   user.ID,
		Name:      "JLPT N5",
		CreatedAt: user.CreatedAt,
	})
	if err != nil {
		t.Fatalf("failed to create deck: %v", err)
	}

	cardIDs := make([]uuid.UUID, n)
	for i := range n {
		card, err := queries.CreateCard(ctx, sqlc.CreateCardParams{
			ID:        pgtype.UUID{Bytes: uuid.New(), Valid: true},
			DeckID:    deck.ID,
			Front:     "front",
			Back:      "back",
			CreatedAt: pgtype.Timestamptz{Time: jan1.Add(time.Duration(i) * time.Minute), Valid: true},
		})
		if err != nil {
			t.Fatalf("failed to create card: %v", err)
		}
		cardIDs[i] = card.ID.Bytes
	}
	return user.ID.Bytes, cardIDs
}

// review saves a first review of cardID at reviewedAt that makes it due at due.
func review(t *testing.T, repo *Repository, userID, cardID uuid.UUID, reviewedAt, due time.Time) {
	t.Helper()
	r, after := answer(t, domain.NewSchedule(userID, cardID, reviewedAt), domain.Good, reviewedAt)
	after.Due = due
	r, err := domain.NewReview(r.Before, after, domain.Good, reviewedAt)
	if err != nil {
		t.Fatalf("failed to build review: %v", err)
	}
	if err := repo.SaveReview(context.Background(), r, after); err != nil {
		t.Fatalf("failed to save review: %v", err)
	}
}

func cardIDsOf(schedules []domain.Schedule) []uuid.UUID {
	ids := make([]uuid.UUID, len(schedules))
	for i, s := range schedules {
		ids[i] = s.CardID
	}
	return ids
}

func TestListDue_PagesThroughDueSchedules(t *testing.T) {
	db := testdb.New(t)
	repo := New(db)
	ctx := context.Background()
	userID, cards := createCards(t, sqlc.New(db), 5)
	now := jan1.Add(10 * 24 * time.Hour)

	// Cards 0-2 are due (card 2 exactly at now), in reverse card order so the
	// result order can't come from insertion. Card 3 is due later; card 4 is New.
	review(t, repo, userID, cards[2], jan1, now)
	review(t, repo, userID, cards[1], jan1, now.Add(-time.Hour))
	review(t, repo, userID, cards[0], jan1, now.Add(-2*time.Hour))
	review(t, repo, userID, cards[3], jan1, now.Add(time.Hour))

	// Another user's due schedule must never appear.
	otherUser, otherCards := createCards(t, sqlc.New(db), 1)
	review(t, repo, otherUser, otherCards[0], jan1, now.Add(-3*time.Hour))

	first, err := repo.ListDue(ctx, userID, now, nil, 2)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if got := cardIDsOf(first); len(got) != 2 || got[0] != cards[0] || got[1] != cards[1] {
		t.Fatalf("expected cards 0 and 1, most overdue first, got %v", got)
	}

	last := first[1]
	second, err := repo.ListDue(ctx, userID, now, &ports.Position{Due: last.Due, CardID: last.CardID}, 2)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if got := cardIDsOf(second); len(got) != 1 || got[0] != cards[2] {
		t.Fatalf("expected only card 2 on the second page, got %v", got)
	}
	if second[0] != mustGetSchedule(t, repo, userID, cards[2]) {
		t.Fatalf("expected the full stored schedule, got %+v", second[0])
	}
}

func TestListDue_TiesAreOrderedByCardID(t *testing.T) {
	db := testdb.New(t)
	repo := New(db)
	userID, cards := createCards(t, sqlc.New(db), 3)
	now := jan1.Add(10 * 24 * time.Hour)
	due := now.Add(-time.Hour)
	for _, id := range cards {
		review(t, repo, userID, id, jan1, due)
	}

	// Pages of one: the cursor must step through equal due times by card ID,
	// never repeating or skipping a card.
	var seen []uuid.UUID
	var after *ports.Position
	for range 4 {
		page, err := repo.ListDue(context.Background(), userID, now, after, 1)
		if err != nil {
			t.Fatalf("unexpected error %v", err)
		}
		if len(page) == 0 {
			break
		}
		seen = append(seen, page[0].CardID)
		after = &ports.Position{Due: page[0].Due, CardID: page[0].CardID}
	}
	if len(seen) != 3 || seen[0] == seen[1] || seen[1] == seen[2] || seen[0] == seen[2] {
		t.Fatalf("expected each of the 3 cards once, got %v", seen)
	}
}

func TestListNew_PagesThroughUnreviewedCards(t *testing.T) {
	db := testdb.New(t)
	repo := New(db)
	ctx := context.Background()
	userID, cards := createCards(t, sqlc.New(db), 4)
	createCards(t, sqlc.New(db), 2) // another user's new cards

	// Card 1 has been reviewed, so it isn't New any more.
	review(t, repo, userID, cards[1], jan1, jan1.Add(24*time.Hour))

	first, err := repo.ListNew(ctx, userID, 10, nil, 2)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if got := cardIDsOf(first); len(got) != 2 || got[0] != cards[0] || got[1] != cards[2] {
		t.Fatalf("expected cards 0 and 2, oldest first, got %v", got)
	}
	if first[0] != domain.NewSchedule(userID, cards[0], jan1) {
		t.Fatalf("expected a New schedule due since the card was created, got %+v", first[0])
	}

	last := first[1]
	second, err := repo.ListNew(ctx, userID, 10, &ports.Position{Due: last.Due, CardID: last.CardID}, 2)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if got := cardIDsOf(second); len(got) != 1 || got[0] != cards[3] {
		t.Fatalf("expected only card 3 on the second page, got %v", got)
	}
}

func TestListNew_PagesStopAtMaxTotal(t *testing.T) {
	db := testdb.New(t)
	repo := New(db)
	ctx := context.Background()
	userID, cards := createCards(t, sqlc.New(db), 5)

	// 3 of the 5 cards are allowed, in pages of 2.
	first, err := repo.ListNew(ctx, userID, 3, nil, 2)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if got := cardIDsOf(first); len(got) != 2 || got[0] != cards[0] || got[1] != cards[1] {
		t.Fatalf("expected cards 0 and 1, got %v", got)
	}
	position := &ports.Position{Due: first[1].Due, CardID: first[1].CardID}

	second, err := repo.ListNew(ctx, userID, 3, position, 2)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if got := cardIDsOf(second); len(got) != 1 || got[0] != cards[2] {
		t.Fatalf("expected only card 2 before the total is reached, got %v", got)
	}

	// Answering card 0 between the pages uses up one of the 3, and card 0
	// leaves the list: the second page still ends at card 2.
	review(t, repo, userID, cards[0], jan1, jan1.Add(24*time.Hour))
	second, err = repo.ListNew(ctx, userID, 2, position, 2)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if got := cardIDsOf(second); len(got) != 1 || got[0] != cards[2] {
		t.Fatalf("expected the second page to still hold only card 2, got %v", got)
	}
}

func TestCountFirstReviewsSince(t *testing.T) {
	db := testdb.New(t)
	repo := New(db)
	ctx := context.Background()
	userID, cards := createCards(t, sqlc.New(db), 4)
	midnight := domain.StartOfDay(jan1).Add(24 * time.Hour)

	count := func(since time.Time) int {
		t.Helper()
		n, err := repo.CountFirstReviewsSince(ctx, userID, since)
		if err != nil {
			t.Fatalf("unexpected error %v", err)
		}
		return n
	}
	if got := count(midnight); got != 0 {
		t.Fatalf("expected 0 with an empty log, got %d", got)
	}

	// Card 0 was started the day before; cards 1 and 2 today, card 1 exactly at
	// midnight. Card 3 is never answered.
	review(t, repo, userID, cards[0], midnight.Add(-time.Microsecond), midnight)
	review(t, repo, userID, cards[1], midnight, midnight.Add(time.Hour))
	review(t, repo, userID, cards[2], midnight.Add(time.Minute), midnight.Add(time.Hour))

	// Second answers today, for a card started yesterday and one started today,
	// aren't first reviews.
	for _, id := range cards[:2] {
		r, after := answer(t, mustGetSchedule(t, repo, userID, id), domain.Again, midnight.Add(2*time.Hour))
		if err := repo.SaveReview(ctx, r, after); err != nil {
			t.Fatalf("failed to save second review: %v", err)
		}
	}

	// Another user's first review today must not count.
	otherUser, otherCards := createCards(t, sqlc.New(db), 1)
	review(t, repo, otherUser, otherCards[0], midnight.Add(time.Minute), midnight.Add(time.Hour))

	if got := count(midnight); got != 2 {
		t.Fatalf("expected the 2 cards started today, got %d", got)
	}
	if got := count(midnight.Add(24 * time.Hour)); got != 0 {
		t.Fatalf("expected the count to reset the next day, got %d", got)
	}

	// Deleting a card started today removes its reviews, so its place in the
	// daily limit is free again (docs/adrs/review-scheduling.md).
	if _, err := sqlc.New(db).DeleteCard(ctx, toUUID(cards[2])); err != nil {
		t.Fatalf("failed to delete card: %v", err)
	}
	if got := count(midnight); got != 1 {
		t.Fatalf("expected deleting a card started today to free its place, got %d", got)
	}
}
