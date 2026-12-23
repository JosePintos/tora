package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	"github.com/JosePintos/tora/apps/api/internal/review/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	testdb "github.com/JosePintos/tora/apps/api/test/database"
	"github.com/JosePintos/tora/apps/api/test/fixtures"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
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
	// If writing the log fails, the schedule must not change either. A duplicate
	// review ID makes the log insert fail on its primary key. The other half, a
	// failed schedule write rolling back the log, is what the conflict tests
	// above check when they count the reviews.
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
		t.Fatalf("expected the schedule to stay as it was, got %+v", got)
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

// waitForBlockedQueries returns once n connections to the test database wait for
// a lock, so a test can order transactions without sleeping blindly.
func waitForBlockedQueries(t *testing.T, db *pgxpool.Pool, n int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for {
		var blocked int
		err := db.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&blocked)
		if err != nil {
			t.Fatalf("expected %d queries waiting for a lock, got %d: %v", n, blocked, err)
		}
		if blocked >= n {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// The card is deleted while an answer to it is being saved. The delete locks
// the card first and its schedule second (the cascade). SaveReview must lock in
// the same order: the other way round, each would hold what the other needs,
// and Postgres would kill one of them with a deadlock error.
func TestSaveReview_CardDeletedMeanwhile(t *testing.T) {
	for _, tt := range []struct {
		name     string
		reviewed bool
	}{
		{"first review", false},
		{"later review", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			db := testdb.New(t)
			repo := New(db)
			ctx := context.Background()
			userID, cardID := createCard(t, sqlc.New(db))

			before, now := domain.NewSchedule(userID, cardID, jan1), jan1
			if tt.reviewed {
				first, after := answer(t, before, domain.Good, now)
				if err := repo.SaveReview(ctx, first, after); err != nil {
					t.Fatalf("first review: unexpected error %v", err)
				}
				before, now = after, after.Due
			}
			review, after := answer(t, before, domain.Good, now)

			tx, err := db.Begin(ctx)
			if err != nil {
				t.Fatalf("failed to begin: %v", err)
			}
			defer func() { _ = tx.Rollback(ctx) }()
			// The first thing a DELETE does is take this lock. Taking it on its own
			// opens the window between locking the card and cascading.
			if _, err := tx.Exec(ctx, `SELECT id FROM cards WHERE id = $1 FOR UPDATE`, toUUID(cardID)); err != nil {
				t.Fatalf("failed to lock the card: %v", err)
			}

			saved := make(chan error, 1)
			go func() { saved <- repo.SaveReview(ctx, review, after) }()
			waitForBlockedQueries(t, db, 1)

			if _, err := tx.Exec(ctx, `DELETE FROM cards WHERE id = $1`, toUUID(cardID)); err != nil {
				t.Fatalf("expected the delete to go through, got %v", err)
			}
			if err := tx.Commit(ctx); err != nil {
				t.Fatalf("failed to commit the delete: %v", err)
			}

			if err := <-saved; !errors.Is(err, ports.ErrCardNotFound) {
				t.Fatalf("expected ErrCardNotFound, got %v", err)
			}
			if reviews := mustListReviews(t, repo, userID, cardID); len(reviews) != 0 {
				t.Fatalf("expected no reviews left, got %d", len(reviews))
			}
		})
	}
}

// The other order: the answer has locked the card when the delete arrives. The
// delete waits for the answer, then removes what the answer just wrote.
func TestSaveReview_CardDeletedJustAfter(t *testing.T) {
	db := testdb.New(t)
	repo := New(db)
	ctx := context.Background()
	userID, cardID := createCard(t, sqlc.New(db))
	first, afterFirst := answer(t, domain.NewSchedule(userID, cardID, jan1), domain.Good, jan1)
	if err := repo.SaveReview(ctx, first, afterFirst); err != nil {
		t.Fatalf("first review: unexpected error %v", err)
	}
	second, afterSecond := answer(t, afterFirst, domain.Good, afterFirst.Due)

	// Holding the schedule pauses the answer halfway: it has written its log row,
	// which locks the card, and waits to update the schedule.
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatalf("failed to begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT 1 FROM card_schedules WHERE card_id = $1 FOR UPDATE`, toUUID(cardID)); err != nil {
		t.Fatalf("failed to lock the schedule: %v", err)
	}

	saved, deleted := make(chan error, 1), make(chan error, 1)
	go func() { saved <- repo.SaveReview(ctx, second, afterSecond) }()
	waitForBlockedQueries(t, db, 1)
	go func() {
		_, err := db.Exec(ctx, `DELETE FROM cards WHERE id = $1`, toUUID(cardID))
		deleted <- err
	}()
	waitForBlockedQueries(t, db, 2)
	if err := tx.Rollback(ctx); err != nil {
		t.Fatalf("failed to release the schedule: %v", err)
	}

	if err := <-saved; err != nil {
		t.Fatalf("expected the answer to be saved, got %v", err)
	}
	if err := <-deleted; err != nil {
		t.Fatalf("expected the delete to go through, got %v", err)
	}
	if s, err := repo.GetSchedule(ctx, userID, cardID); err != nil || s != nil {
		t.Fatalf("expected no schedule left, got %+v, %v", s, err)
	}
	if reviews := mustListReviews(t, repo, userID, cardID); len(reviews) != 0 {
		t.Fatalf("expected no reviews left, got %d", len(reviews))
	}
}
