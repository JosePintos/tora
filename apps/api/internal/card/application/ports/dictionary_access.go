package ports

import (
	"context"

	"github.com/JosePintos/tora/apps/api/internal/apperror"
)

// ErrEntryNotFound is returned when a new card names a dictionary entry that
// doesn't exist. It is invalid input and not a missing resource: the entry is a
// detail of the card, and NOT_FOUND would read as a missing deck.
var ErrEntryNotFound = apperror.New(apperror.Invalid,
	"this word is no longer in the dictionary, search for it again or remove the link")

// DictionaryAccess is what the card context needs to know about the dictionary.
type DictionaryAccess interface {
	// EnsureEntryExists returns nil if the dictionary has an entry with this
	// number, ErrEntryNotFound if it doesn't, or another error on failure.
	EnsureEntryExists(ctx context.Context, id int32) error
	// MissingEntries returns those of the ids that the dictionary doesn't have, in
	// no particular order.
	MissingEntries(ctx context.Context, ids []int32) ([]int32, error)
}
