package services

import (
	"context"

	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/google/uuid"
)

// CardStates returns the user's state of each of the cards, in one query. Every card
// asked for is in the result: one without a schedule of this user is New, also if it
// doesn't exist or isn't theirs.
func (s *ReviewService) CardStates(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) (map[uuid.UUID]domain.State, error) {
	states := make(map[uuid.UUID]domain.State, len(cardIDs))
	if len(cardIDs) == 0 {
		return states, nil
	}
	stored, err := s.reviewRepository.ListStates(ctx, userID, cardIDs)
	if err != nil {
		return nil, err
	}
	for _, id := range cardIDs {
		states[id] = stored[id] // StateNew when it isn't there
	}
	return states, nil
}
