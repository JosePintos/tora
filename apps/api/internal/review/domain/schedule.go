package domain

import (
	"time"

	"github.com/google/uuid"
)

// State is where a card is in its learning lifecycle.
type State int8

const (
	// StateNew: never reviewed.
	StateNew State = iota
	// StateLearning: first seen recently; reviewed again within minutes.
	StateLearning
	// StateReview: learned; reviewed at intervals of days or more.
	StateReview
	// StateRelearning: forgotten during StateReview; back to short steps.
	StateRelearning
)

func (s State) String() string {
	switch s {
	case StateNew:
		return "new"
	case StateLearning:
		return "learning"
	case StateReview:
		return "review"
	case StateRelearning:
		return "relearning"
	default:
		return "invalid"
	}
}

// Schedule is one user's memory of one card and when to review it next.
//
// It's keyed by user and card, not by card alone, so that two learners of a
// shared deck each have their own (see docs/adrs/review-scheduling.md). The
// fields are the ones the scheduling algorithm needs to compute the next
// review; the domain doesn't interpret Stability and Difficulty itself.
type Schedule struct {
	UserID uuid.UUID
	CardID uuid.UUID
	State  State
	Due    time.Time

	// Stability is the number of days until recall probability drops to the
	// desired retention. Zero until the first review.
	Stability float64
	// Difficulty is how hard the card is for this user. Zero until the first review.
	Difficulty float64
	// StepsLeft is how many short (re)learning steps remain before the card
	// moves to StateReview.
	StepsLeft int

	Reps   int
	Lapses int
	// LastReview is zero until the first review.
	LastReview time.Time
}

// NewSchedule returns the schedule of a card the user has never reviewed: it is
// New and due immediately.
//
// It takes now instead of calling time.Now so that callers, and tests, control
// time through a Clock.
func NewSchedule(userID, cardID uuid.UUID, now time.Time) Schedule {
	return Schedule{
		UserID: userID,
		CardID: cardID,
		State:  StateNew,
		Due:    now,
	}
}

// IsDue reports whether the card should be reviewed at now. A card due exactly
// at now is due.
func (s Schedule) IsDue(now time.Time) bool {
	return !s.Due.After(now)
}
