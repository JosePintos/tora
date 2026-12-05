package ports

import (
	"context"

	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/google/uuid"
)

// ReviewRepository stores schedules and the review log.
type ReviewRepository interface {
	// GetSchedule returns the user's schedule for a card, or (nil, nil) if the
	// user has never reviewed it. The caller treats that as a New schedule.
	GetSchedule(ctx context.Context, userID, cardID uuid.UUID) (*domain.Schedule, error)

	// SaveReview appends review to the log and stores after as the card's
	// schedule, atomically: either both are saved or neither is.
	//
	// It saves only if the stored schedule is still review.Before (optimistic
	// concurrency). If another review was saved in between, it saves nothing
	// and returns domain.ErrReviewConflict.
	SaveReview(ctx context.Context, review *domain.Review, after domain.Schedule) error

	// ListReviews returns the user's reviews of a card, oldest first.
	ListReviews(ctx context.Context, userID, cardID uuid.UUID) ([]*domain.Review, error)
}
