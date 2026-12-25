package services

import (
	"context"

	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/google/uuid"
)

// Stats returns the user's study counts for now and for today. They match what
// ListDue and ListNew would return at the same moment.
func (s *ReviewService) Stats(ctx context.Context, userID uuid.UUID) (domain.StudyStats, error) {
	// Read the clock once: a second reading could fall on the next day.
	now := s.clock.Now()
	stats, err := s.reviewRepository.GetStats(ctx, userID, now, domain.StartOfDay(now))
	if err != nil {
		return domain.StudyStats{}, err
	}
	stats.At = now
	return stats, nil
}
