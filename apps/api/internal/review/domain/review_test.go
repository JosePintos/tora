package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/apperror"
	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/google/uuid"
)

// A fixed point in time keeps every test deterministic.
var jan1 = time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)

func TestRating_Valid(t *testing.T) {
	tests := []struct {
		rating domain.Rating
		valid  bool
		name   string
	}{
		{0, false, "invalid"}, // the zero value is not a rating
		{domain.Again, true, "again"},
		{domain.Hard, true, "hard"},
		{domain.Good, true, "good"},
		{domain.Easy, true, "easy"},
		{domain.Easy + 1, false, "invalid"},
	}
	for _, tt := range tests {
		if got := tt.rating.Valid(); got != tt.valid {
			t.Errorf("Rating(%d).Valid() = %v, want %v", tt.rating, got, tt.valid)
		}
		if got := tt.rating.String(); got != tt.name {
			t.Errorf("Rating(%d).String() = %q, want %q", tt.rating, got, tt.name)
		}
	}
}

func TestInvalidRatingIsAClientError(t *testing.T) {
	if got := apperror.KindOf(domain.ErrInvalidRating); got != apperror.Invalid {
		t.Fatalf("expected ErrInvalidRating to be Invalid, got %v", got)
	}
}

func TestReviewConflictIsAConflict(t *testing.T) {
	// Clients get CONFLICT and can reload the card; it isn't a server error.
	if got := apperror.KindOf(domain.ErrReviewConflict); got != apperror.Conflict {
		t.Fatalf("expected ErrReviewConflict to be Conflict, got %v", got)
	}
}

func TestNewSchedule_IsNewAndDueImmediately(t *testing.T) {
	userID, cardID := uuid.New(), uuid.New()

	s := domain.NewSchedule(userID, cardID, jan1)

	if s.UserID != userID || s.CardID != cardID {
		t.Fatalf("expected the schedule of user %v card %v, got user %v card %v", userID, cardID, s.UserID, s.CardID)
	}
	if s.State != domain.StateNew || s.Reps != 0 || s.Lapses != 0 || !s.LastReview.IsZero() {
		t.Fatalf("expected an unreviewed New schedule, got %+v", s)
	}
	if !s.IsDue(jan1) {
		t.Fatal("expected a new card to be due immediately")
	}
}

func TestSchedule_IsDue(t *testing.T) {
	s := domain.Schedule{Due: jan1}

	if s.IsDue(jan1.Add(-time.Second)) {
		t.Error("expected a card not to be due before its due time")
	}
	if !s.IsDue(jan1) {
		t.Error("expected a card to be due exactly at its due time")
	}
	if !s.IsDue(jan1.Add(time.Hour)) {
		t.Error("expected an overdue card to be due")
	}
}

// answered returns what a well-behaved algorithm could return for before
// reviewed at now: reps up by one, last review now, due in the future.
func answered(before domain.Schedule, now time.Time) domain.Schedule {
	after := before
	after.State = domain.StateLearning
	after.Reps++
	after.LastReview = now
	after.Due = now.Add(10 * time.Minute)
	return after
}

func TestNewReview_RecordsTheAnswer(t *testing.T) {
	before := domain.NewSchedule(uuid.New(), uuid.New(), jan1)
	now := jan1.Add(time.Hour)

	review, err := domain.NewReview(before, answered(before, now), domain.Good, now)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if review.ID == uuid.Nil {
		t.Error("expected the review to get an ID")
	}
	if review.UserID != before.UserID || review.CardID != before.CardID {
		t.Errorf("expected the review to belong to the schedule's user and card, got %+v", review)
	}
	if review.Rating != domain.Good || !review.ReviewedAt.Equal(now) {
		t.Errorf("expected a good rating at %v, got %v at %v", now, review.Rating, review.ReviewedAt)
	}
	if review.Before != before {
		t.Errorf("expected the review to keep the schedule before the answer, got %+v", review.Before)
	}
}

func TestNewReview_InvalidRating(t *testing.T) {
	before := domain.NewSchedule(uuid.New(), uuid.New(), jan1)

	for _, rating := range []domain.Rating{0, domain.Easy + 1} {
		review, err := domain.NewReview(before, answered(before, jan1), rating, jan1)
		if !errors.Is(err, domain.ErrInvalidRating) {
			t.Errorf("rating %d: expected ErrInvalidRating, got %v", rating, err)
		}
		if review != nil {
			t.Errorf("rating %d: expected no review, got %+v", rating, review)
		}
	}
}

func TestNewReview_RejectsInconsistentSchedules(t *testing.T) {
	// The previous review happened on Jan 1; this one happens an hour later.
	before := domain.Schedule{
		UserID:     uuid.New(),
		CardID:     uuid.New(),
		State:      domain.StateReview,
		Due:        jan1.Add(time.Hour),
		Reps:       3,
		LastReview: jan1,
	}
	now := jan1.Add(time.Hour)

	tests := []struct {
		name  string
		now   time.Time
		after func() domain.Schedule
	}{
		{"another card", now, func() domain.Schedule {
			a := answered(before, now)
			a.CardID = uuid.New()
			return a
		}},
		{"another user", now, func() domain.Schedule {
			a := answered(before, now)
			a.UserID = uuid.New()
			return a
		}},
		{"reps not counted", now, func() domain.Schedule {
			a := answered(before, now)
			a.Reps = before.Reps
			return a
		}},
		{"reps counted twice", now, func() domain.Schedule {
			a := answered(before, now)
			a.Reps = before.Reps + 2
			return a
		}},
		{"last review not updated", now, func() domain.Schedule {
			a := answered(before, now)
			a.LastReview = before.LastReview
			return a
		}},
		{"due in the past", now, func() domain.Schedule {
			a := answered(before, now)
			a.Due = now.Add(-time.Second)
			return a
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			review, err := domain.NewReview(before, tt.after(), domain.Good, tt.now)

			if !errors.Is(err, domain.ErrInconsistentReview) {
				t.Fatalf("expected ErrInconsistentReview, got %v", err)
			}
			if apperror.KindOf(err) != apperror.Internal {
				t.Fatalf("expected an internal error (not the user's fault), got %v", apperror.KindOf(err))
			}
			if review != nil {
				t.Fatalf("expected no review, got %+v", review)
			}
		})
	}
}

func TestNewReview_EarlierThanPreviousReviewIsAConflict(t *testing.T) {
	// Another answer was saved a millisecond after the time we read: a race,
	// not a bug, so the client gets a conflict it can retry.
	before := domain.NewSchedule(uuid.New(), uuid.New(), jan1)
	before.LastReview = jan1.Add(time.Millisecond)
	before.Reps = 1
	now := jan1

	review, err := domain.NewReview(before, answered(before, now), domain.Good, now)

	if !errors.Is(err, domain.ErrReviewConflict) {
		t.Fatalf("expected ErrReviewConflict, got %v", err)
	}
	if errors.Is(err, domain.ErrInconsistentReview) {
		t.Fatalf("expected a conflict, not an inconsistent review, got %v", err)
	}
	if apperror.KindOf(err) != apperror.Conflict {
		t.Fatalf("expected a conflict kind, got %v", apperror.KindOf(err))
	}
	if review != nil {
		t.Fatalf("expected no review, got %+v", review)
	}
}

func TestNewReview_DueExactlyNowIsAllowed(t *testing.T) {
	// "Again" with no learning steps brings the card back immediately.
	before := domain.NewSchedule(uuid.New(), uuid.New(), jan1)
	after := answered(before, jan1)
	after.Due = jan1

	if _, err := domain.NewReview(before, after, domain.Again, jan1); err != nil {
		t.Fatalf("expected a card due right now to be accepted, got %v", err)
	}
}
