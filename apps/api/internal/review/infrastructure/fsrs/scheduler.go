// Package fsrs implements the review context's Scheduler port with the FSRS
// algorithm, using github.com/open-spaced-repetition/go-fsrs.
//
// This is the only package that imports go-fsrs. It translates between the
// domain's types and the library's, so the domain, the database schema and the
// rest of the application never depend on the library's names or versions.
package fsrs

import (
	"errors"
	"fmt"
	"math"
	"time"

	gofsrs "github.com/open-spaced-repetition/go-fsrs/v4"

	"github.com/JosePintos/tora/apps/api/internal/review/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/review/domain"
)

// DesiredRetention is the probability of recall FSRS aims for when it schedules
// a review: a card comes back when the user is predicted to remember it 90% of
// the time. Higher values mean more reviews; the workload grows steeply as it
// approaches 1.
const DesiredRetention = 0.9

var _ ports.Scheduler = (*Scheduler)(nil)

var errOutOfRange = errors.New("value out of range")

// Scheduler schedules reviews with FSRS.
type Scheduler struct {
	algorithm *gofsrs.FSRS
}

// New returns a Scheduler with FSRS's default parameters (the same for every
// user), DesiredRetention, and interval fuzzing.
func New() *Scheduler {
	params := gofsrs.DefaultParam()
	params.RequestRetention = DesiredRetention
	// Fuzz spreads intervals by a few percent, so cards learned on the same day
	// don't keep falling due on the same day. go-fsrs leaves it off by default.
	// The randomness is seeded from the review itself, so the same input always
	// gives the same output.
	params.EnableFuzz = true
	return &Scheduler{algorithm: gofsrs.NewFSRS(params)}
}

// Next implements ports.Scheduler.
func (s *Scheduler) Next(current domain.Schedule, rating domain.Rating, now time.Time) (domain.Schedule, error) {
	grade, err := toGrade(rating)
	if err != nil {
		return domain.Schedule{}, err
	}
	card, err := toCard(current)
	if err != nil {
		return domain.Schedule{}, fmt.Errorf("fsrs: card %s: %w", current.CardID, err)
	}

	info, err := s.algorithm.Next(card, now, grade)
	if err != nil {
		return domain.Schedule{}, fmt.Errorf("fsrs: schedule card %s: %w", current.CardID, err)
	}

	next, err := fromCard(info.Card)
	if err != nil {
		return domain.Schedule{}, fmt.Errorf("fsrs: card %s: %w", current.CardID, err)
	}
	next.UserID = current.UserID
	next.CardID = current.CardID
	return next, nil
}

func toGrade(r domain.Rating) (gofsrs.Rating, error) {
	switch r {
	case domain.Again:
		return gofsrs.Again, nil
	case domain.Hard:
		return gofsrs.Hard, nil
	case domain.Good:
		return gofsrs.Good, nil
	case domain.Easy:
		return gofsrs.Easy, nil
	default:
		return 0, domain.ErrInvalidRating
	}
}

func toCard(s domain.Schedule) (gofsrs.Card, error) {
	state, err := toState(s.State)
	if err != nil {
		return gofsrs.Card{}, err
	}
	reps, err := toUint(s.Reps)
	if err != nil {
		return gofsrs.Card{}, fmt.Errorf("reps: %w", err)
	}
	lapses, err := toUint(s.Lapses)
	if err != nil {
		return gofsrs.Card{}, fmt.Errorf("lapses: %w", err)
	}
	return gofsrs.Card{
		Due:            s.Due,
		Stability:      s.Stability,
		Difficulty:     s.Difficulty,
		Reps:           reps,
		Lapses:         lapses,
		State:          state,
		LastReview:     s.LastReview,
		RemainingSteps: s.StepsLeft,
	}, nil
}

func fromCard(c gofsrs.Card) (domain.Schedule, error) {
	state, err := fromState(c.State)
	if err != nil {
		return domain.Schedule{}, err
	}
	reps, err := toInt(c.Reps)
	if err != nil {
		return domain.Schedule{}, fmt.Errorf("reps: %w", err)
	}
	lapses, err := toInt(c.Lapses)
	if err != nil {
		return domain.Schedule{}, fmt.Errorf("lapses: %w", err)
	}
	return domain.Schedule{
		State: state,
		// Postgres stores microseconds. Intervals are computed in floating-point
		// minutes and days, so drop anything finer than the database keeps.
		Due:        c.Due.Truncate(time.Microsecond),
		Stability:  c.Stability,
		Difficulty: c.Difficulty,
		StepsLeft:  c.RemainingSteps,
		Reps:       reps,
		Lapses:     lapses,
		LastReview: c.LastReview,
	}, nil
}

// The library's State values happen to match ours today. They're mapped
// explicitly anyway, so a renumbering in either package can't silently turn
// one state into another.

func toState(s domain.State) (gofsrs.State, error) {
	switch s {
	case domain.StateNew:
		return gofsrs.New, nil
	case domain.StateLearning:
		return gofsrs.Learning, nil
	case domain.StateReview:
		return gofsrs.Review, nil
	case domain.StateRelearning:
		return gofsrs.Relearning, nil
	default:
		return 0, fmt.Errorf("state %d: %w", s, errOutOfRange)
	}
}

func fromState(s gofsrs.State) (domain.State, error) {
	switch s {
	case gofsrs.New:
		return domain.StateNew, nil
	case gofsrs.Learning:
		return domain.StateLearning, nil
	case gofsrs.Review:
		return domain.StateReview, nil
	case gofsrs.Relearning:
		return domain.StateRelearning, nil
	default:
		return 0, fmt.Errorf("state %d: %w", s, errOutOfRange)
	}
}

// toUint and toInt convert counters between the domain's int and the library's
// uint64. A plain conversion would silently wrap a negative number into a huge
// one (gosec G115), so out-of-range values are errors instead.

func toUint(n int) (uint64, error) {
	if n < 0 {
		return 0, fmt.Errorf("%d: %w", n, errOutOfRange)
	}
	return uint64(n), nil
}

func toInt(n uint64) (int, error) {
	if n > math.MaxInt {
		return 0, fmt.Errorf("%d: %w", n, errOutOfRange)
	}
	return int(n), nil
}
