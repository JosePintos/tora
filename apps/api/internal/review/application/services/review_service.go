package services

import (
	"context"

	"github.com/JosePintos/tora/apps/api/internal/review/application/commands"
	"github.com/JosePintos/tora/apps/api/internal/review/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/review/domain"
)

type ReviewService struct {
	reviewRepository ports.ReviewRepository
	scheduler        ports.Scheduler
	cardAccess       ports.CardAccess
	clock            ports.Clock
}

func NewReviewService(
	reviewRepository ports.ReviewRepository,
	scheduler ports.Scheduler,
	cardAccess ports.CardAccess,
	clock ports.Clock,
) *ReviewService {
	return &ReviewService{
		reviewRepository: reviewRepository,
		scheduler:        scheduler,
		cardAccess:       cardAccess,
		clock:            clock,
	}
}

// Answer records the user's rating of a card and returns the card's new
// schedule, which says when to review it next.
//
// It fails with:
//   - domain.ErrInvalidRating for a rating that isn't one of the four;
//   - ports.ErrCardNotFound if the card is missing, not the user's, or deleted
//     while the answer was being saved;
//   - domain.ErrReviewConflict if the card was answered elsewhere in between.
//
// A card can be answered before it is due. FSRS accounts for the shorter
// elapsed time, so an early review counts for less.
func (s *ReviewService) Answer(ctx context.Context, cmd commands.AnswerCardCommand) (domain.Schedule, error) {
	// Reject bad input before touching anything else.
	if !cmd.Rating.Valid() {
		return domain.Schedule{}, domain.ErrInvalidRating
	}

	if err := s.cardAccess.EnsureCanReview(ctx, cmd.UserID, cmd.CardID); err != nil {
		return domain.Schedule{}, err
	}

	// Read the clock once, so the schedule, the review and the next due date
	// all agree on what "now" is.
	now := s.clock.Now()

	stored, err := s.reviewRepository.GetSchedule(ctx, cmd.UserID, cmd.CardID)
	if err != nil {
		return domain.Schedule{}, err
	}
	before := domain.NewSchedule(cmd.UserID, cmd.CardID, now)
	if stored != nil {
		before = *stored
	}

	after, err := s.scheduler.Next(before, cmd.Rating, now)
	if err != nil {
		return domain.Schedule{}, err
	}

	review, err := domain.NewReview(before, after, cmd.Rating, now)
	if err != nil {
		return domain.Schedule{}, err
	}

	if err := s.reviewRepository.SaveReview(ctx, review, after); err != nil {
		return domain.Schedule{}, err
	}

	return after, nil
}
