package mapper

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/model"
	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/google/uuid"
)

func TestToDomainRating(t *testing.T) {
	tests := map[model.Rating]domain.Rating{
		model.RatingAgain: domain.Again,
		model.RatingHard:  domain.Hard,
		model.RatingGood:  domain.Good,
		model.RatingEasy:  domain.Easy,
		"PERFECT":         0,
	}
	for in, want := range tests {
		if got := ToDomainRating(in); got != want {
			t.Errorf("ToDomainRating(%q) = %v, want %v", in, got, want)
		}
	}
	// Every GraphQL rating must map to a valid domain rating.
	for _, rating := range model.AllRating {
		if !ToDomainRating(rating).Valid() {
			t.Errorf("GraphQL rating %q has no domain rating", rating)
		}
	}
}

func TestToGraphQLCardSchedule(t *testing.T) {
	now := time.Date(2026, time.March, 2, 8, 30, 0, 0, time.UTC)
	schedule := domain.Schedule{
		UserID: uuid.New(), CardID: uuid.New(), State: domain.StateRelearning,
		Due: now.Add(10 * time.Minute), Reps: 7, Lapses: 2, LastReview: now,
	}

	got, err := ToGraphQLCardSchedule(schedule)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if got.CardID != schedule.CardID.String() || got.State != model.CardStateRelearning ||
		got.Due != "2026-03-02T08:40:00Z" || got.Reps != 7 || got.Lapses != 2 {
		t.Fatalf("unexpected mapping: %+v", got)
	}
	if got.LastReview == nil || *got.LastReview != "2026-03-02T08:30:00Z" {
		t.Fatalf("unexpected lastReview: %v", got.LastReview)
	}
}

func TestToGraphQLCardSchedule_KeepsSubsecondPrecision(t *testing.T) {
	now := time.Date(2026, time.March, 2, 8, 30, 0, 123456000, time.UTC)
	schedule := domain.Schedule{
		UserID: uuid.New(), CardID: uuid.New(), State: domain.StateReview,
		Due: now.Add(time.Hour), Reps: 1, LastReview: now,
	}

	got, err := ToGraphQLCardSchedule(schedule)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if got.Due != "2026-03-02T09:30:00.123456Z" {
		t.Fatalf("expected due with microseconds, got %s", got.Due)
	}
	if got.LastReview == nil || *got.LastReview != "2026-03-02T08:30:00.123456Z" {
		t.Fatalf("expected lastReview with microseconds, got %v", got.LastReview)
	}
}

func TestToGraphQLCardSchedule_NeverReviewed(t *testing.T) {
	got, err := ToGraphQLCardSchedule(domain.NewSchedule(uuid.New(), uuid.New(), time.Now()))
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if got.State != model.CardStateNew || got.LastReview != nil {
		t.Fatalf("expected a New schedule with no lastReview, got %+v", got)
	}
}

func TestToGraphQLCardSchedule_EveryStateMaps(t *testing.T) {
	for _, state := range []domain.State{domain.StateNew, domain.StateLearning, domain.StateReview, domain.StateRelearning} {
		got, err := ToGraphQLCardSchedule(domain.Schedule{State: state})
		if err != nil {
			t.Fatalf("state %v: unexpected error %v", state, err)
		}
		if !got.State.IsValid() {
			t.Fatalf("state %v mapped to invalid GraphQL state %q", state, got.State)
		}
	}
}

func TestToGraphQLCount(t *testing.T) {
	for _, n := range []int{0, 1, 42, math.MaxInt32} {
		got, err := ToGraphQLCount(n)
		if err != nil || int(got) != n {
			t.Errorf("ToGraphQLCount(%d): expected %d, got %d (err %v)", n, n, got, err)
		}
	}
}

func TestToGraphQLCount_RefusesToWrapAround(t *testing.T) {
	got, err := ToGraphQLCount(math.MaxInt32 + 1)
	if err == nil {
		t.Fatalf("expected an error for a count over 32 bits, got %d", got)
	}
}

func TestToGraphQLCardSchedule_ImpossibleValuesFail(t *testing.T) {
	tests := map[string]domain.Schedule{
		"unknown state":   {State: 42},
		"reps overflow":   {Reps: math.MaxInt32 + 1},
		"lapses overflow": {Lapses: math.MinInt32 - 1},
	}
	for name, schedule := range tests {
		if _, err := ToGraphQLCardSchedule(schedule); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestToGraphQLStudyStats(t *testing.T) {
	got, err := ToGraphQLStudyStats(domain.StudyStats{
		DueNow: 1, ReviewedToday: 2, StartedToday: 3,
		Cards: domain.CardsByState{New: 40, Learning: 5, Review: 6, Relearning: 7},
	})
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if got.DueNow != 1 || got.ReviewedToday != 2 || got.NewLeftToday != domain.NewCardsPerDay-3 {
		t.Errorf("unexpected counts: %+v", got)
	}
	if want := (model.CardsByState{New: 40, Learning: 5, Review: 6, Relearning: 7}); *got.CardsByState != want {
		t.Errorf("cards by state: got %+v, want %+v", *got.CardsByState, want)
	}
}

func TestToGraphQLStudyStats_Times(t *testing.T) {
	at := time.Date(2026, time.March, 2, 23, 59, 0, 0, time.UTC)
	seconds := func(n int32) *int32 { return &n }

	for name, tt := range map[string]struct {
		nextDue time.Time
		want    *int32
	}{
		"no card due later":               {time.Time{}, nil},
		"half a second":                   {at.Add(500 * time.Millisecond), seconds(1)},
		"100 years is capped, not failed": {at.AddDate(100, 0, 0), seconds(math.MaxInt32)},
	} {
		got, err := ToGraphQLStudyStats(domain.StudyStats{At: at, NextDue: tt.nextDue})
		if err != nil {
			t.Fatalf("%s: unexpected error %v", name, err)
		}
		if !reflect.DeepEqual(got.NextDueInSeconds, tt.want) {
			t.Errorf("%s: unexpected nextDueInSeconds %v", name, got.NextDueInSeconds)
		}
		if got.NewCardsResetInSeconds != 60 {
			t.Errorf("%s: newCardsResetInSeconds = %d, want 60", name, got.NewCardsResetInSeconds)
		}
	}
}

func TestToGraphQLStudyStats_RefusesToWrapAround(t *testing.T) {
	if got, err := ToGraphQLStudyStats(domain.StudyStats{DueNow: math.MaxInt32 + 1}); err == nil {
		t.Fatalf("expected an error for a count over 32 bits, got %+v", got)
	}
}
