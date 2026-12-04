package fsrs_test

import (
	"errors"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/apperror"
	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/JosePintos/tora/apps/api/internal/review/infrastructure/fsrs"
	"github.com/google/uuid"
)

// These tests check behaviour, not FSRS's exact numbers: those belong to the
// library and change between FSRS versions. What must hold is that results
// satisfy the domain's rules, and that the schedule moves the way spaced
// repetition should.

var jan1 = time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)

var allRatings = []domain.Rating{domain.Again, domain.Hard, domain.Good, domain.Easy}

func newSchedule() domain.Schedule {
	return domain.NewSchedule(uuid.New(), uuid.New(), jan1)
}

// answer rates the card at now and checks the result against the domain's
// rules, the way the service will.
func answer(t *testing.T, s *fsrs.Scheduler, before domain.Schedule, rating domain.Rating, now time.Time) domain.Schedule {
	t.Helper()
	after, err := s.Next(before, rating, now)
	if err != nil {
		t.Fatalf("rating %v at %v: unexpected error %v", rating, now, err)
	}
	if _, err := domain.NewReview(before, after, rating, now); err != nil {
		t.Fatalf("rating %v at %v: the result breaks a domain rule: %v", rating, now, err)
	}
	return after
}

func TestNext_EveryRatingSatisfiesTheDomainRules(t *testing.T) {
	s := fsrs.New()
	learned := answer(t, s, newSchedule(), domain.Easy, jan1)

	for _, start := range []domain.Schedule{newSchedule(), learned} {
		for _, rating := range allRatings {
			answer(t, s, start, rating, start.Due)
		}
	}
}

func TestNext_KeepsTheUserAndCard(t *testing.T) {
	before := newSchedule()

	after, err := fsrs.New().Next(before, domain.Good, jan1)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if after.UserID != before.UserID || after.CardID != before.CardID {
		t.Fatalf("expected user %v card %v, got user %v card %v", before.UserID, before.CardID, after.UserID, after.CardID)
	}
}

func TestNext_NewCard(t *testing.T) {
	s := fsrs.New()

	forgotten := answer(t, s, newSchedule(), domain.Again, jan1)
	if forgotten.State != domain.StateLearning || forgotten.Due.Sub(jan1) > time.Hour {
		t.Errorf("Again on a new card: expected Learning, due within minutes; got %v due in %v", forgotten.State, forgotten.Due.Sub(jan1))
	}

	easy := answer(t, s, newSchedule(), domain.Easy, jan1)
	if easy.State != domain.StateReview || easy.Due.Sub(jan1) < 24*time.Hour {
		t.Errorf("Easy on a new card: expected Review, due in a day or more; got %v due in %v", easy.State, easy.Due.Sub(jan1))
	}
	if easy.Stability <= 0 || easy.Difficulty <= 0 {
		t.Errorf("expected stability and difficulty after the first review, got %v and %v", easy.Stability, easy.Difficulty)
	}
}

func TestNext_IntervalsGrowWhenTheCardIsRemembered(t *testing.T) {
	s := fsrs.New()
	schedule := newSchedule()
	var intervals []time.Duration

	// Answer Good every time the card comes due, the way a diligent learner would.
	for range 8 {
		now := schedule.Due
		schedule = answer(t, s, schedule, domain.Good, now)
		intervals = append(intervals, schedule.Due.Sub(now))
	}

	if schedule.State != domain.StateReview {
		t.Fatalf("expected the card to reach Review, got %v", schedule.State)
	}
	if schedule.Lapses != 0 {
		t.Fatalf("expected no lapses when every answer is Good, got %d", schedule.Lapses)
	}
	last := intervals[len(intervals)-1]
	if last < 30*24*time.Hour {
		t.Errorf("expected the interval to reach a month or more after 8 good answers, got %v (all: %v)", last, intervals)
	}
	for i := 1; i < len(intervals); i++ {
		if intervals[i] < intervals[i-1] {
			t.Errorf("expected intervals never to shrink while every answer is Good, got %v", intervals)
			break
		}
	}
}

func TestNext_ForgettingALearnedCardIsALapse(t *testing.T) {
	s := fsrs.New()
	learned := answer(t, s, newSchedule(), domain.Easy, jan1)
	learned = answer(t, s, learned, domain.Good, learned.Due)

	forgotten := answer(t, s, learned, domain.Again, learned.Due)

	if forgotten.State != domain.StateRelearning {
		t.Errorf("expected Relearning, got %v", forgotten.State)
	}
	if forgotten.Lapses != learned.Lapses+1 {
		t.Errorf("expected lapses to go from %d to %d, got %d", learned.Lapses, learned.Lapses+1, forgotten.Lapses)
	}
	if forgotten.Stability >= learned.Stability {
		t.Errorf("expected forgetting to lower stability below %v, got %v", learned.Stability, forgotten.Stability)
	}
	if forgotten.Due.Sub(learned.Due) > time.Hour {
		t.Errorf("expected a forgotten card back within minutes, got %v", forgotten.Due.Sub(learned.Due))
	}
}

func TestNext_EasyIsScheduledLaterThanAgain(t *testing.T) {
	s := fsrs.New()
	learned := answer(t, s, newSchedule(), domain.Easy, jan1)
	learned = answer(t, s, learned, domain.Good, learned.Due)
	now := learned.Due

	again := answer(t, s, learned, domain.Again, now)
	easy := answer(t, s, learned, domain.Easy, now)

	if !easy.Due.After(again.Due) {
		t.Fatalf("expected Easy (due %v) later than Again (due %v)", easy.Due, again.Due)
	}
}

func TestNext_IsDeterministic(t *testing.T) {
	// Fuzz is seeded from the review itself, so retries and tests are repeatable.
	s := fsrs.New()
	learned := answer(t, s, newSchedule(), domain.Easy, jan1)

	first := answer(t, s, learned, domain.Good, learned.Due)
	second := answer(t, s, learned, domain.Good, learned.Due)

	if first != second {
		t.Fatalf("expected the same input to give the same schedule, got %+v and %+v", first, second)
	}
}

func TestNext_DueHasMicrosecondPrecision(t *testing.T) {
	s := fsrs.New()
	schedule := newSchedule()
	for range 5 {
		schedule = answer(t, s, schedule, domain.Good, schedule.Due)
		if !schedule.Due.Equal(schedule.Due.Truncate(time.Microsecond)) {
			t.Fatalf("expected due %v to fit the database's microsecond precision", schedule.Due)
		}
	}
}

func TestNext_InvalidRating(t *testing.T) {
	_, err := fsrs.New().Next(newSchedule(), 0, jan1)
	if !errors.Is(err, domain.ErrInvalidRating) {
		t.Fatalf("expected ErrInvalidRating, got %v", err)
	}
}

func TestNext_RejectsCorruptSchedules(t *testing.T) {
	learned := answer(t, fsrs.New(), newSchedule(), domain.Easy, jan1)

	tests := map[string]struct {
		schedule domain.Schedule
		now      time.Time
	}{
		"unknown state": {func() domain.Schedule {
			s := learned
			s.State = domain.StateRelearning + 1
			return s
		}(), learned.Due},
		"negative reps": {func() domain.Schedule {
			s := learned
			s.Reps = -1
			return s
		}(), learned.Due},
		"negative lapses": {func() domain.Schedule {
			s := learned
			s.Lapses = -1
			return s
		}(), learned.Due},
		"reviewed card without stability": {func() domain.Schedule {
			s := learned
			s.Stability = 0
			return s
		}(), learned.Due},
		"review before the last one": {learned, jan1.Add(-time.Hour)},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := fsrs.New().Next(tt.schedule, domain.Good, tt.now)
			if err == nil {
				t.Fatal("expected an error")
			}
			if apperror.KindOf(err) != apperror.Internal {
				t.Fatalf("a corrupt schedule is our bug, not the user's: expected Internal, got %v", apperror.KindOf(err))
			}
		})
	}
}
