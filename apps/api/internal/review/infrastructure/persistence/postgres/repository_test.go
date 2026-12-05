package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	testdb "github.com/JosePintos/tora/apps/api/test/database"
	"github.com/JosePintos/tora/apps/api/test/fixtures"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// createCard stores a user, a deck and a card, and returns the user and card IDs.
func createCard(t *testing.T, queries *sqlc.Queries) (userID, cardID uuid.UUID) {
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
	card, err := queries.CreateCard(ctx, sqlc.CreateCardParams{
		ID:        pgtype.UUID{Bytes: uuid.New(), Valid: true},
		DeckID:    deck.ID,
		Front:     "猫",
		Back:      "cat",
		CreatedAt: user.CreatedAt,
	})
	if err != nil {
		t.Fatalf("failed to create card: %v", err)
	}
	return user.ID.Bytes, card.ID.Bytes
}

// answer builds the review and next schedule an algorithm would produce for
// before at now. The repository doesn't care which algorithm made them.
func answer(t *testing.T, before domain.Schedule, rating domain.Rating, now time.Time) (*domain.Review, domain.Schedule) {
	t.Helper()
	after := before
	after.State = domain.StateReview
	after.Stability = before.Stability + 1
	after.Difficulty = 5
	after.Reps++
	after.LastReview = now
	after.Due = now.Add(24 * time.Hour)

	review, err := domain.NewReview(before, after, rating, now)
	if err != nil {
		t.Fatalf("failed to build review: %v", err)
	}
	return review, after
}

func mustGetSchedule(t *testing.T, repo *Repository, userID, cardID uuid.UUID) domain.Schedule {
	t.Helper()
	s, err := repo.GetSchedule(context.Background(), userID, cardID)
	if err != nil {
		t.Fatalf("failed to get schedule: %v", err)
	}
	if s == nil {
		t.Fatal("expected a schedule, got none")
	}
	return *s
}

func mustListReviews(t *testing.T, repo *Repository, userID, cardID uuid.UUID) []*domain.Review {
	t.Helper()
	reviews, err := repo.ListReviews(context.Background(), userID, cardID)
	if err != nil {
		t.Fatalf("failed to list reviews: %v", err)
	}
	return reviews
}

func TestGetSchedule_NeverReviewed(t *testing.T) {
	db := testdb.New(t)
	repo := New(db)
	userID, cardID := createCard(t, sqlc.New(db))

	s, err := repo.GetSchedule(context.Background(), userID, cardID)
	if err != nil || s != nil {
		t.Fatalf("expected (nil, nil) for a card never reviewed, got %v, %v", s, err)
	}
}

func TestSaveReview_FirstAndSecondReview(t *testing.T) {
	db := testdb.New(t)
	repo := New(db)
	ctx := context.Background()
	userID, cardID := createCard(t, sqlc.New(db))

	first, afterFirst := answer(t, domain.NewSchedule(userID, cardID, jan1), domain.Good, jan1)
	if err := repo.SaveReview(ctx, first, afterFirst); err != nil {
		t.Fatalf("first review: unexpected error %v", err)
	}
	if got := mustGetSchedule(t, repo, userID, cardID); got != afterFirst {
		t.Fatalf("expected the stored schedule to round-trip:\n got  %+v\n want %+v", got, afterFirst)
	}

	second, afterSecond := answer(t, afterFirst, domain.Easy, afterFirst.Due)
	if err := repo.SaveReview(ctx, second, afterSecond); err != nil {
		t.Fatalf("second review: unexpected error %v", err)
	}
	if got := mustGetSchedule(t, repo, userID, cardID); got != afterSecond {
		t.Fatalf("expected the second review to update the schedule:\n got  %+v\n want %+v", got, afterSecond)
	}

	reviews := mustListReviews(t, repo, userID, cardID)
	if len(reviews) != 2 || *reviews[0] != *first || *reviews[1] != *second {
		t.Fatalf("expected both reviews in the log, oldest first, got %+v", reviews)
	}
}

func TestSaveReview_ConcurrentFirstReviews(t *testing.T) {
	// Two devices answer a new card at the same time. Both computed their answer
	// from the New schedule; only the first save may win.
	db := testdb.New(t)
	repo := New(db)
	ctx := context.Background()
	userID, cardID := createCard(t, sqlc.New(db))
	newCard := domain.NewSchedule(userID, cardID, jan1)

	phone, afterPhone := answer(t, newCard, domain.Again, jan1)
	laptop, afterLaptop := answer(t, newCard, domain.Easy, jan1.Add(time.Second))

	if err := repo.SaveReview(ctx, phone, afterPhone); err != nil {
		t.Fatalf("phone: unexpected error %v", err)
	}
	if err := repo.SaveReview(ctx, laptop, afterLaptop); !errors.Is(err, domain.ErrReviewConflict) {
		t.Fatalf("laptop: expected ErrReviewConflict, got %v", err)
	}

	if got := mustGetSchedule(t, repo, userID, cardID); got != afterPhone {
		t.Fatalf("expected the first answer's schedule to stay, got %+v", got)
	}
	if reviews := mustListReviews(t, repo, userID, cardID); len(reviews) != 1 || reviews[0].ID != phone.ID {
		t.Fatalf("expected only the first answer in the log, got %+v", reviews)
	}
}

func TestSaveReview_StaleScheduleIsAConflict(t *testing.T) {
	// The lost update: a second device answers from a schedule that has since
	// changed. Without the compare-and-set, its answer would overwrite the first.
	db := testdb.New(t)
	repo := New(db)
	ctx := context.Background()
	userID, cardID := createCard(t, sqlc.New(db))

	first, afterFirst := answer(t, domain.NewSchedule(userID, cardID, jan1), domain.Good, jan1)
	if err := repo.SaveReview(ctx, first, afterFirst); err != nil {
		t.Fatalf("unexpected error %v", err)
	}

	now := afterFirst.Due
	phone, afterPhone := answer(t, afterFirst, domain.Again, now)
	laptop, afterLaptop := answer(t, afterFirst, domain.Good, now.Add(time.Second)) // same, now stale, schedule

	if err := repo.SaveReview(ctx, phone, afterPhone); err != nil {
		t.Fatalf("phone: unexpected error %v", err)
	}
	if err := repo.SaveReview(ctx, laptop, afterLaptop); !errors.Is(err, domain.ErrReviewConflict) {
		t.Fatalf("laptop: expected ErrReviewConflict, got %v", err)
	}

	if got := mustGetSchedule(t, repo, userID, cardID); got != afterPhone {
		t.Fatalf("expected the phone's answer to stay, got %+v", got)
	}
	if reviews := mustListReviews(t, repo, userID, cardID); len(reviews) != 2 {
		t.Fatalf("expected 2 reviews in the log, got %d", len(reviews))
	}
}

func TestSaveReview_IsAtomic(t *testing.T) {
	// If writing the log fails after the schedule was updated, the schedule
	// update must be rolled back too. A duplicate review ID makes the log
	// insert fail on its primary key.
	db := testdb.New(t)
	repo := New(db)
	ctx := context.Background()
	userID, cardID := createCard(t, sqlc.New(db))

	first, afterFirst := answer(t, domain.NewSchedule(userID, cardID, jan1), domain.Good, jan1)
	if err := repo.SaveReview(ctx, first, afterFirst); err != nil {
		t.Fatalf("unexpected error %v", err)
	}

	second, afterSecond := answer(t, afterFirst, domain.Good, afterFirst.Due)
	second.ID = first.ID

	if err := repo.SaveReview(ctx, second, afterSecond); err == nil {
		t.Fatal("expected the duplicate review ID to fail")
	}
	if got := mustGetSchedule(t, repo, userID, cardID); got != afterFirst {
		t.Fatalf("expected the schedule update to be rolled back, got %+v", got)
	}
	if reviews := mustListReviews(t, repo, userID, cardID); len(reviews) != 1 {
		t.Fatalf("expected 1 review in the log, got %d", len(reviews))
	}
}

func TestSchedulesArePerUser(t *testing.T) {
	db := testdb.New(t)
	repo := New(db)
	queries := sqlc.New(db)
	userID, cardID := createCard(t, queries)
	otherUser := fixtures.CreateUser(t, queries)

	review, after := answer(t, domain.NewSchedule(userID, cardID, jan1), domain.Good, jan1)
	if err := repo.SaveReview(context.Background(), review, after); err != nil {
		t.Fatalf("unexpected error %v", err)
	}

	s, err := repo.GetSchedule(context.Background(), otherUser.ID.Bytes, cardID)
	if err != nil || s != nil {
		t.Fatalf("expected another user to have no schedule for the card, got %v, %v", s, err)
	}
}
