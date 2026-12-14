package ports

import (
	"time"

	"github.com/JosePintos/tora/apps/api/internal/review/domain"
)

// Scheduler is the spaced-repetition algorithm: given a card's schedule and how
// the user rated it at now, it returns the next schedule.
//
// It decides intervals, stability and difficulty. It does not decide what makes
// a review valid; domain.NewReview checks the returned schedule against the
// rules that hold for any algorithm. The FSRS implementation lives in
// review/infrastructure/fsrs (see docs/adrs/review-scheduling.md).
type Scheduler interface {
	Next(current domain.Schedule, rating domain.Rating, now time.Time) (domain.Schedule, error)
}
