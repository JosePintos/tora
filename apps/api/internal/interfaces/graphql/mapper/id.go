package mapper

import (
	"strconv"

	"github.com/JosePintos/tora/apps/api/internal/apperror"
	"github.com/google/uuid"
)

// ErrInvalidID is returned when a GraphQL ID argument is not valid.
var ErrInvalidID = apperror.New(apperror.Invalid, "invalid id")

// ParseID converts a GraphQL ID (a string on the wire) into a UUID.
func ParseID(id string) (uuid.UUID, error) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return uuid.Nil, ErrInvalidID
	}
	return parsed, nil
}

// ParseEntryID converts the ID of a dictionary entry, which is a whole number
// above 0 and not a UUID.
func ParseEntryID(id string) (int32, error) {
	parsed, err := strconv.ParseInt(id, 10, 32)
	if err != nil || parsed < 1 {
		return 0, ErrInvalidID
	}
	return int32(parsed), nil
}
