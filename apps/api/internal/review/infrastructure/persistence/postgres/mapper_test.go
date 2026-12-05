package postgres

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/google/uuid"
)

// These tests need no database: they check the mapping on its own, so a
// mistake shows up here rather than as a confusing integration failure.

var jan1 = time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)

func reviewedSchedule() domain.Schedule {
	return domain.Schedule{
		UserID:     uuid.New(),
		CardID:     uuid.New(),
		State:      domain.StateReview,
		Due:        jan1.Add(48 * time.Hour),
		Stability:  2.3,
		Difficulty: 5.1,
		StepsLeft:  0,
		Reps:       3,
		Lapses:     1,
		LastReview: jan1,
	}
}

// asRow is what Postgres would return for the inserted parameters.
func asRow(p sqlc.InsertCardScheduleParams) sqlc.CardSchedule {
	return sqlc.CardSchedule(p)
}

func TestScheduleMapping_RoundTrip(t *testing.T) {
	for state := range stateNames {
		original := reviewedSchedule()
		original.State = state

		params, err := scheduleToDB(original)
		if err != nil {
			t.Fatalf("%v: unexpected error %v", state, err)
		}
		back, err := scheduleToDomain(asRow(params))
		if err != nil {
			t.Fatalf("%v: unexpected error %v", state, err)
		}
		if back != original {
			t.Fatalf("%v: round trip changed the schedule:\n got  %+v\n want %+v", state, back, original)
		}
	}
}

func TestScheduleMapping_StoresStatesByName(t *testing.T) {
	s := reviewedSchedule()
	s.State = domain.StateRelearning

	params, err := scheduleToDB(s)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if params.State != "relearning" {
		t.Fatalf("expected the state stored as %q, got %q", "relearning", params.State)
	}
}

func TestScheduleMapping_NeverReviewedIsNull(t *testing.T) {
	params, err := scheduleToDB(domain.NewSchedule(uuid.New(), uuid.New(), jan1))
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if params.LastReview.Valid {
		t.Fatalf("expected no last review to be stored as NULL, got %v", params.LastReview.Time)
	}
	if back := fromTimestamp(params.LastReview); !back.IsZero() {
		t.Fatalf("expected NULL to read back as the zero time, got %v", back)
	}
}

func TestReviewMapping_RoundTrip(t *testing.T) {
	before := domain.NewSchedule(uuid.New(), uuid.New(), jan1)
	original := &domain.Review{
		ID:         uuid.New(),
		UserID:     before.UserID,
		CardID:     before.CardID,
		Rating:     domain.Hard,
		ReviewedAt: jan1.Add(time.Hour),
		Before:     before,
	}

	params, err := reviewToDB(original)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	back, err := reviewToDomain(sqlc.Review(params))
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if *back != *original {
		t.Fatalf("round trip changed the review:\n got  %+v\n want %+v", *back, *original)
	}
}

func TestMapping_RejectsValuesTheDatabaseCantHold(t *testing.T) {
	unknownState := reviewedSchedule()
	unknownState.State = domain.StateRelearning + 1

	tooManyReps := reviewedSchedule()
	tooManyReps.Reps = math.MaxInt32 + 1

	for name, s := range map[string]domain.Schedule{"unknown state": unknownState, "reps over int32": tooManyReps} {
		if _, err := scheduleToDB(s); !errors.Is(err, errUnmappable) {
			t.Errorf("%s: expected errUnmappable, got %v", name, err)
		}
	}

	if _, err := reviewToDB(&domain.Review{Rating: 0}); !errors.Is(err, errUnmappable) {
		t.Errorf("invalid rating: expected errUnmappable, got %v", err)
	}
	if _, err := stateFromDB("forgotten"); !errors.Is(err, errUnmappable) {
		t.Errorf("unknown stored state: expected errUnmappable, got %v", err)
	}
	if _, err := ratingFromDB("meh"); !errors.Is(err, errUnmappable) {
		t.Errorf("unknown stored rating: expected errUnmappable, got %v", err)
	}
}
