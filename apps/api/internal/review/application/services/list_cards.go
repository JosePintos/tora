package services

import (
	"context"

	"github.com/JosePintos/tora/apps/api/internal/apperror"
	"github.com/JosePintos/tora/apps/api/internal/review/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/google/uuid"
)

// MaxPageSize is the most schedules one page may hold. It bounds the work of
// one request; the GraphQL complexity limit is sized so a full page fits.
const MaxPageSize = 50

var ErrInvalidPageSize = apperror.New(apperror.Invalid, "page size must be between 1 and 50")

// Page is one page of a list of schedules.
type Page struct {
	Schedules []domain.Schedule
	// HasNextPage reports whether more schedules follow the last one.
	HasNextPage bool
}

// ListDue returns a page of the user's cards that are due now and have been
// reviewed before, the most overdue first. after is the position of the
// previous page's last schedule, or nil for the first page.
func (s *ReviewService) ListDue(ctx context.Context, userID uuid.UUID, after *ports.Position, first int) (Page, error) {
	if first < 1 || first > MaxPageSize {
		return Page{}, ErrInvalidPageSize
	}
	// Ask for one more than the page holds: if it comes back, there's a next
	// page. That avoids a separate COUNT query.
	schedules, err := s.reviewRepository.ListDue(ctx, userID, s.clock.Now(), after, first+1)
	if err != nil {
		return Page{}, err
	}
	return toPage(schedules, first), nil
}

// ListNew returns a page of the user's cards that have never been reviewed,
// the oldest first. after works as in ListDue.
func (s *ReviewService) ListNew(ctx context.Context, userID uuid.UUID, after *ports.Position, first int) (Page, error) {
	if first < 1 || first > MaxPageSize {
		return Page{}, ErrInvalidPageSize
	}
	schedules, err := s.reviewRepository.ListNew(ctx, userID, after, first+1)
	if err != nil {
		return Page{}, err
	}
	return toPage(schedules, first), nil
}

func toPage(schedules []domain.Schedule, first int) Page {
	if len(schedules) > first {
		return Page{Schedules: schedules[:first], HasNextPage: true}
	}
	return Page{Schedules: schedules}
}
