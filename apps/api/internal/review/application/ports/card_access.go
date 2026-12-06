package ports

import (
	"context"

	"github.com/JosePintos/tora/apps/api/internal/apperror"
	"github.com/google/uuid"
)

// ErrCardNotFound is returned when the card doesn't exist or the user can't
// review it. Both cases look the same, so card IDs of other users can't be
// probed.
var ErrCardNotFound = apperror.New(apperror.NotFound, "card not found")

// CardAccess is what the review context needs to know about cards. Cards and
// their ownership belong to the card context, so the review context asks
// through this port instead of depending on the card packages.
type CardAccess interface {
	// EnsureCanReview returns nil if userID may review cardID, ErrCardNotFound
	// if the card is missing or not the user's, or another error on failure.
	EnsureCanReview(ctx context.Context, userID, cardID uuid.UUID) error
}
