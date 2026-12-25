package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	testdb "github.com/JosePintos/tora/apps/api/test/database"
	"github.com/google/uuid"
)

// getStats reads the stats at now, and fails unless they agree with what the
// study queue's own queries return at the same time.
func getStats(t *testing.T, repo *Repository, userID uuid.UUID, now time.Time) domain.StudyStats {
	t.Helper()
	ctx := context.Background()
	const everything = 1000

	stats, err := repo.GetStats(ctx, userID, now, domain.StartOfDay(now))
	if err != nil {
		t.Fatalf("failed to get stats: %v", err)
	}

	due, err := repo.ListDue(ctx, userID, now, nil, everything)
	if err != nil {
		t.Fatalf("failed to list due cards: %v", err)
	}
	if stats.DueNow != len(due) {
		t.Errorf("due now is %d, but the queue has %d due cards", stats.DueNow, len(due))
	}

	started, err := repo.CountFirstReviewsSince(ctx, userID, domain.StartOfDay(now))
	if err != nil {
		t.Fatalf("failed to count first reviews: %v", err)
	}
	if stats.StartedToday != started {
		t.Errorf("started today is %d, but the daily limit counts %d", stats.StartedToday, started)
	}

	offered := 0
	if left := domain.NewCardsLeft(started); left > 0 {
		unreviewed, err := repo.ListNew(ctx, userID, left, nil, everything)
		if err != nil {
			t.Fatalf("failed to list new cards: %v", err)
		}
		offered = len(unreviewed)
	}
	if stats.NewLeftToday() != offered {
		t.Errorf("new left today is %d, but the queue offers %d new cards", stats.NewLeftToday(), offered)
	}
	return stats
}

func TestGetStats_NoCards(t *testing.T) {
	db := testdb.New(t)
	userID, _ := createCards(t, sqlc.New(db), 0)

	if got := getStats(t, New(db), userID, jan1); got != (domain.StudyStats{}) {
		t.Fatalf("expected every count to be 0, got %+v", got)
	}
}

func TestGetStats_CountsTheUsersCardsAndTodaysAnswers(t *testing.T) {
	db := testdb.New(t)
	repo := New(db)
	ctx := context.Background()
	userID, cards := createCards(t, sqlc.New(db), 6)
	midnight := domain.StartOfDay(jan1).Add(24 * time.Hour)
	now := midnight.Add(9 * time.Hour)

	// Card 0 was started just before midnight, card 1 exactly at midnight and
	// card 2 later today. Cards 3 to 5 are never answered.
	review(t, repo, userID, cards[0], midnight.Add(-time.Microsecond), now.Add(time.Microsecond))
	review(t, repo, userID, cards[1], midnight, now) // due exactly now
	review(t, repo, userID, cards[2], midnight.Add(time.Hour), midnight.Add(2*time.Hour))

	// A second answer today to card 2: one more answer, not one more card. It
	// leaves the card in another state, due later.
	r, after := answer(t, mustGetSchedule(t, repo, userID, cards[2]), domain.Again, midnight.Add(3*time.Hour))
	after.State, after.Due = domain.StateRelearning, now.Add(time.Hour)
	if err := repo.SaveReview(ctx, r, after); err != nil {
		t.Fatalf("failed to save second review: %v", err)
	}

	// Another user's cards and answers must not count.
	otherUser, otherCards := createCards(t, sqlc.New(db), 3)
	review(t, repo, otherUser, otherCards[0], midnight.Add(time.Hour), midnight.Add(2*time.Hour))

	got := getStats(t, repo, userID, now)
	// Card 1 is due exactly now, so the next one is card 0.
	if want := now.Add(time.Microsecond); !got.NextDue.Equal(want) {
		t.Errorf("next due is %v, want %v", got.NextDue, want)
	}
	if got.DueNow != 1 || got.ReviewedToday != 3 || got.StartedToday != 2 {
		t.Errorf("expected 1 due, 3 answers and 2 cards started today, got %+v", got)
	}
	if got.Cards.New != 3 || got.Cards.Relearning != 1 || got.Cards.Learning+got.Cards.Review != 2 {
		t.Errorf("expected 3 new, 1 relearning and 2 other cards, got %+v", got.Cards)
	}

	// The next day today's counts start again. The cards stay.
	next := getStats(t, repo, userID, midnight.Add(24*time.Hour))
	if !next.NextDue.IsZero() {
		t.Errorf("every card is due, but the next one is due at %v", next.NextDue)
	}
	if next.ReviewedToday != 0 || next.StartedToday != 0 || next.DueNow != 3 || next.Cards != got.Cards {
		t.Errorf("unexpected stats on the next day: %+v", next)
	}
}

func TestGetStats_NextDueIsTheUsersEarliestInAnyState(t *testing.T) {
	db := testdb.New(t)
	repo := New(db)
	states := []domain.State{domain.StateReview, domain.StateLearning, domain.StateRelearning}
	userID, cards := createCards(t, sqlc.New(db), len(states)+1) // one is never answered

	// Another user's card comes back earlier.
	otherUser, otherCards := createCards(t, sqlc.New(db), 1)
	review(t, repo, otherUser, otherCards[0], jan1, jan1.Add(time.Minute))

	// Each card is due before the ones already there.
	for i, state := range states {
		due := jan1.Add(time.Duration(len(states)-i) * time.Hour)
		r, after := answer(t, domain.NewSchedule(userID, cards[i], jan1), domain.Good, jan1)
		after.State, after.Due = state, due
		if err := repo.SaveReview(context.Background(), r, after); err != nil {
			t.Fatalf("failed to save review: %v", err)
		}
		if got := getStats(t, repo, userID, jan1).NextDue; !got.Equal(due) {
			t.Errorf("state %v: next due is %v, want %v", state, got, due)
		}
	}
}

func TestGetStats_CountsEachState(t *testing.T) {
	db := testdb.New(t)
	repo := New(db)
	userID, cards := createCards(t, sqlc.New(db), 6)

	for i, state := range []domain.State{
		domain.StateLearning,
		domain.StateReview, domain.StateReview,
		domain.StateRelearning, domain.StateRelearning, domain.StateRelearning,
	} {
		r, after := answer(t, domain.NewSchedule(userID, cards[i], jan1), domain.Good, jan1)
		after.State = state
		if err := repo.SaveReview(context.Background(), r, after); err != nil {
			t.Fatalf("failed to save review: %v", err)
		}
	}

	got := getStats(t, repo, userID, jan1).Cards
	if want := (domain.CardsByState{Learning: 1, Review: 2, Relearning: 3}); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestGetStats_NewLeftStopsAtTheDailyLimit(t *testing.T) {
	db := testdb.New(t)
	repo := New(db)
	userID, cards := createCards(t, sqlc.New(db), domain.NewCardsPerDay+5)

	if got := getStats(t, repo, userID, jan1); got.NewLeftToday() != domain.NewCardsPerDay || got.Cards.New != len(cards) {
		t.Fatalf("expected the whole allowance and every card as New, got %d and %+v", got.NewLeftToday(), got.Cards)
	}

	for _, id := range cards[:domain.NewCardsPerDay] {
		review(t, repo, userID, id, jan1, jan1.Add(24*time.Hour))
	}
	if got := getStats(t, repo, userID, jan1); got.NewLeftToday() != 0 || got.Cards.New != 5 {
		t.Fatalf("expected none left today and 5 cards still New, got %d and %+v", got.NewLeftToday(), got.Cards)
	}
}

// Deleting a card deletes its schedule and reviews, so it leaves every count,
// and a card started today gives its place in the daily limit back.
func TestGetStats_DeletedCardLeavesEveryCount(t *testing.T) {
	db := testdb.New(t)
	repo := New(db)
	ctx := context.Background()
	userID, cards := createCards(t, sqlc.New(db), domain.NewCardsPerDay+2)
	review(t, repo, userID, cards[0], jan1, jan1)

	before := getStats(t, repo, userID, jan1)
	if before.DueNow != 1 || before.ReviewedToday != 1 || before.NewLeftToday() != domain.NewCardsPerDay-1 {
		t.Fatalf("unexpected stats before the delete: %+v", before)
	}

	if _, err := sqlc.New(db).DeleteCard(ctx, toUUID(cards[0])); err != nil {
		t.Fatalf("failed to delete card: %v", err)
	}

	got := getStats(t, repo, userID, jan1)
	want := domain.StudyStats{Cards: domain.CardsByState{New: domain.NewCardsPerDay + 1}}
	if got != want || got.NewLeftToday() != domain.NewCardsPerDay {
		t.Fatalf("got %+v with %d new left, want %+v with the whole allowance", got, got.NewLeftToday(), want)
	}
}
