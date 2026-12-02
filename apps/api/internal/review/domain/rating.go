package domain

import "github.com/JosePintos/tora/apps/api/internal/apperror"

var ErrInvalidRating = apperror.New(apperror.Invalid, "rating must be again, hard, good or easy")

// Rating is how well the user recalled a card.
type Rating int8

const (
	// Again: forgotten. The card goes back into (re)learning.
	Again Rating = iota + 1
	// Hard: recalled, with serious difficulty.
	Hard
	// Good: recalled after some thought.
	Good
	// Easy: recalled immediately.
	Easy
)

// Valid reports whether r is one of the four ratings. The zero value is not
// valid, so a rating that was never set can't be mistaken for a real answer.
func (r Rating) Valid() bool {
	return r >= Again && r <= Easy
}

func (r Rating) String() string {
	switch r {
	case Again:
		return "again"
	case Hard:
		return "hard"
	case Good:
		return "good"
	case Easy:
		return "easy"
	default:
		return "invalid"
	}
}
