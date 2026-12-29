package ports

import (
	"context"

	"github.com/google/uuid"
)

// ReviewAccess tells how well the user remembers a card.
type ReviewAccess interface {
	// InReview returns the cards that are in the Review state for this user. The
	// others are left out.
	InReview(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) (map[uuid.UUID]bool, error)
}
