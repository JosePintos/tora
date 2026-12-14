package domain

import (
	"errors"
	"fmt"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/apperror"
	"github.com/google/uuid"
)

// ErrReviewConflict means the card's schedule changed between reading it and
// saving the answer, typically because the same card was answered on another
// device at the same time. The answer is not saved; the client should reload
// the card and answer again.
var ErrReviewConflict = apperror.New(apperror.Conflict, "this card was just reviewed elsewhere; reload it and answer again")

// ErrInconsistentReview means a review would break the schedule's invariants.
// It is never the user's fault: the scheduling algorithm returned a bad
// schedule. It has no kind, so clients see an internal error and the details
// are logged.
var ErrInconsistentReview = errors.New("inconsistent review")

// Review is one answer in the append-only review log.
//
// It keeps the schedule as it was before the answer. That is enough to undo the
// answer, and, together with the rating and time, to replay the whole history
// with a different algorithm or with parameters trained for this user.
type Review struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	CardID     uuid.UUID
	Rating     Rating
	ReviewedAt time.Time
	Before     Schedule
}

// NewReview records that the user rated a card at now, which moved its
// schedule from before to after.
//
// The scheduling algorithm decides intervals, stability and difficulty. This
// constructor enforces the rules that hold whatever the algorithm:
//   - the rating is one of the four ratings;
//   - both schedules belong to the same user and card;
//   - reviews happen in order: now is not before the previous review;
//   - the answer is counted: reps go up by exactly one and the last review is now;
//   - the card comes back in the future, never in the past.
func NewReview(before, after Schedule, rating Rating, now time.Time) (*Review, error) {
	if !rating.Valid() {
		return nil, ErrInvalidRating
	}

	switch {
	case after.UserID != before.UserID || after.CardID != before.CardID:
		return nil, fmt.Errorf("%w: schedule changed from user %s card %s to user %s card %s",
			ErrInconsistentReview, before.UserID, before.CardID, after.UserID, after.CardID)
	case now.Before(before.LastReview):
		// Another answer for this card was saved with a later time than ours.
		// That happens when two answers race: the service reads the clock
		// before loading the schedule, or two instances' clocks differ by a
		// few milliseconds. It is the same situation as a failed optimistic
		// save, so the client gets the same retryable conflict.
		return nil, fmt.Errorf("%w: reviewed at %s, before the previous review at %s",
			ErrReviewConflict, now, before.LastReview)
	case after.Reps != before.Reps+1:
		return nil, fmt.Errorf("%w: reps went from %d to %d", ErrInconsistentReview, before.Reps, after.Reps)
	case !after.LastReview.Equal(now):
		return nil, fmt.Errorf("%w: last review is %s, want %s", ErrInconsistentReview, after.LastReview, now)
	case after.Due.Before(now):
		return nil, fmt.Errorf("%w: due %s is before the review at %s", ErrInconsistentReview, after.Due, now)
	}

	return &Review{
		ID:         uuid.New(),
		UserID:     before.UserID,
		CardID:     before.CardID,
		Rating:     rating,
		ReviewedAt: now,
		Before:     before,
	}, nil
}
