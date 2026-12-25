package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/google/uuid"
)

func TestStats_CountsForTheCallerNowAndSinceTheStartOfTheDay(t *testing.T) {
	d := newDeps()
	userID := uuid.New()
	counts := domain.StudyStats{NextDue: jan1.Add(time.Minute), DueNow: 4, ReviewedToday: 9, StartedToday: 3, Cards: domain.CardsByState{New: 30, Review: 6}}

	d.repo.GetStatsFn = func(_ context.Context, id uuid.UUID, now, startOfDay time.Time) (domain.StudyStats, error) {
		if id != userID {
			t.Errorf("expected the caller's stats, got user %v", id)
		}
		if !now.Equal(jan1) || !startOfDay.Equal(domain.StartOfDay(jan1)) {
			t.Errorf("expected the clock's time and its day, got %v and %v", now, startOfDay)
		}
		return counts, nil
	}

	got, err := d.service().Stats(context.Background(), userID)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	// The counts say which moment they describe: the one the repository was given.
	want := counts
	want.At = jan1
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestStats_RepositoryErrorIsPassedThrough(t *testing.T) {
	errDatabase := errors.New("connection refused")
	d := newDeps()
	d.repo.GetStatsFn = func(context.Context, uuid.UUID, time.Time, time.Time) (domain.StudyStats, error) {
		return domain.StudyStats{}, errDatabase
	}
	if _, err := d.service().Stats(context.Background(), uuid.New()); !errors.Is(err, errDatabase) {
		t.Fatalf("expected the repository error, got %v", err)
	}
}
