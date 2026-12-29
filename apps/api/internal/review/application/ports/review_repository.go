package ports

import (
	"context"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/google/uuid"
)

// ReviewRepository stores schedules and the review log.
type ReviewRepository interface {
	// GetSchedule returns the user's schedule for a card, or (nil, nil) if the
	// user has never reviewed it. The caller treats that as a New schedule.
	GetSchedule(ctx context.Context, userID, cardID uuid.UUID) (*domain.Schedule, error)

	// ListStates returns the state of each of these cards for the user. Cards that
	// the user has never reviewed are left out.
	ListStates(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) (map[uuid.UUID]domain.State, error)

	// SaveReview appends review to the log and stores after as the card's
	// schedule, atomically: either both are saved or neither is.
	//
	// It saves only if the stored schedule is still review.Before (optimistic
	// concurrency). If another review was saved in between, it saves nothing
	// and returns domain.ErrReviewConflict. If the card was deleted in between, it
	// saves nothing and returns ErrCardNotFound.
	SaveReview(ctx context.Context, review *domain.Review, after domain.Schedule) error

	// ListReviews returns the user's reviews of a card, oldest first.
	ListReviews(ctx context.Context, userID, cardID uuid.UUID) ([]*domain.Review, error)

	// ListDue returns up to limit of the user's schedules that are due at now,
	// ordered by (Due, CardID), starting strictly after `after` (nil for the
	// first page).
	ListDue(ctx context.Context, userID uuid.UUID, now time.Time, after *Position, limit int) ([]domain.Schedule, error)

	// CountFirstReviewsSince returns how many cards the user reviewed for the
	// first time at or after since, according to the review log.
	CountFirstReviewsSince(ctx context.Context, userID uuid.UUID, since time.Time) (int, error)

	// ListNew returns up to limit of the user's cards that have never been
	// reviewed, as New schedules whose Due is the card's creation time, ordered
	// by (Due, CardID), starting strictly after `after` (nil for the first page).
	//
	// Only the first maxTotal of those cards exist for this list: paging to the
	// end returns at most maxTotal cards, whatever the page size.
	ListNew(ctx context.Context, userID uuid.UUID, maxTotal int, after *Position, limit int) ([]domain.Schedule, error)

	// GetStats returns the user's study counts, all taken at one moment: cards
	// due at now, reviews made at or after startOfDay, and cards by state. They
	// follow the same rules as ListDue, CountFirstReviewsSince and ListNew.
	// NextDue is the earliest due time after now. At is left for the caller,
	// who knows the time.
	GetStats(ctx context.Context, userID uuid.UUID, now, startOfDay time.Time) (domain.StudyStats, error)
}

// Position is a place in a list of schedules ordered by (Due, CardID). It's
// what a pagination cursor stands for: the next page starts strictly after it.
// CardID breaks ties between schedules due at the same instant.
type Position struct {
	Due    time.Time
	CardID uuid.UUID
}
