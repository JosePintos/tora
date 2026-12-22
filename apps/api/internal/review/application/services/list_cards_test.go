package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/review/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/google/uuid"
)

// schedules returns n schedules due one minute apart, starting at jan1.
func schedules(userID uuid.UUID, n int) []domain.Schedule {
	result := make([]domain.Schedule, n)
	for i := range result {
		result[i] = domain.NewSchedule(userID, uuid.New(), jan1.Add(time.Duration(i)*time.Minute))
	}
	return result
}

func TestListDue_AsksForOneExtraRowToDetectTheNextPage(t *testing.T) {
	d := newDeps()
	userID := uuid.New()
	after := &ports.Position{Due: jan1, CardID: uuid.New()}

	var gotNow time.Time
	var gotAfter *ports.Position
	var gotLimit int
	d.repo.ListDueFn = func(_ context.Context, id uuid.UUID, now time.Time, a *ports.Position, limit int) ([]domain.Schedule, error) {
		if id != userID {
			t.Fatalf("expected the caller's schedules, got user %v", id)
		}
		gotNow, gotAfter, gotLimit = now, a, limit
		return schedules(userID, limit), nil // more rows exist
	}

	page, err := d.service().ListDue(context.Background(), userID, after, 3)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if gotLimit != 4 || gotAfter != after || !gotNow.Equal(jan1) {
		t.Fatalf("expected limit 4, the cursor and the clock's time, got %d, %v, %v", gotLimit, gotAfter, gotNow)
	}
	if len(page.Schedules) != 3 || !page.HasNextPage {
		t.Fatalf("expected a full page of 3 with a next page, got %d (next %v)", len(page.Schedules), page.HasNextPage)
	}
}

func TestListDue_LastPage(t *testing.T) {
	d := newDeps()
	d.repo.ListDueFn = func(_ context.Context, userID uuid.UUID, _ time.Time, _ *ports.Position, _ int) ([]domain.Schedule, error) {
		return schedules(userID, 3), nil // exactly a page, no extra row
	}

	page, err := d.service().ListDue(context.Background(), uuid.New(), nil, 3)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if len(page.Schedules) != 3 || page.HasNextPage {
		t.Fatalf("expected 3 schedules and no next page, got %d (next %v)", len(page.Schedules), page.HasNextPage)
	}
}

func TestListNew_Pages(t *testing.T) {
	d := newDeps()
	var gotLimit int
	d.repo.ListNewFn = func(_ context.Context, userID uuid.UUID, _ int, _ *ports.Position, limit int) ([]domain.Schedule, error) {
		gotLimit = limit
		return schedules(userID, 2), nil
	}

	page, err := d.service().ListNew(context.Background(), uuid.New(), nil, 5)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if gotLimit != 6 || len(page.Schedules) != 2 || page.HasNextPage {
		t.Fatalf("expected limit 6 and a last page of 2, got limit %d, %d schedules (next %v)", gotLimit, len(page.Schedules), page.HasNextPage)
	}
}

func TestListNew_IsLimitedToWhatIsLeftToday(t *testing.T) {
	d := newDeps()
	userID := uuid.New()
	after := &ports.Position{Due: jan1, CardID: uuid.New()}

	var gotSince time.Time
	d.repo.CountFirstFn = func(_ context.Context, id uuid.UUID, since time.Time) (int, error) {
		if id != userID {
			t.Fatalf("expected the caller's reviews to be counted, got user %v", id)
		}
		gotSince = since
		return 3, nil
	}
	var gotMaxTotal int
	var gotAfter *ports.Position
	d.repo.ListNewFn = func(_ context.Context, _ uuid.UUID, maxTotal int, a *ports.Position, _ int) ([]domain.Schedule, error) {
		gotMaxTotal, gotAfter = maxTotal, a
		return nil, nil
	}

	if _, err := d.service().ListNew(context.Background(), userID, after, 50); err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if want := domain.StartOfDay(jan1); !gotSince.Equal(want) {
		t.Fatalf("expected reviews to be counted since %v, got %v", want, gotSince)
	}
	if gotMaxTotal != 17 || gotAfter != after {
		t.Fatalf("expected 17 cards left and the cursor, got %d and %v", gotMaxTotal, gotAfter)
	}
}

func TestListNew_AtOrOverTheLimitReturnsAnEmptyLastPage(t *testing.T) {
	for _, started := range []int{domain.NewCardsPerDay, domain.NewCardsPerDay + 2} {
		d := newDeps()
		d.repo.CountFirstFn = func(context.Context, uuid.UUID, time.Time) (int, error) { return started, nil }

		page, err := d.service().ListNew(context.Background(), uuid.New(), nil, 10)
		if err != nil {
			t.Fatalf("started %d: unexpected error %v", started, err)
		}
		if len(page.Schedules) != 0 || page.HasNextPage {
			t.Errorf("started %d: expected an empty last page, got %d (next %v)", started, len(page.Schedules), page.HasNextPage)
		}
		if d.repo.ListCalls != 0 {
			t.Errorf("started %d: expected no list query, got %d", started, d.repo.ListCalls)
		}
	}
}

func TestListNew_AllowanceComesBackTheNextUTCDay(t *testing.T) {
	d := newDeps()
	midnight := domain.StartOfDay(jan1).Add(24 * time.Hour)
	// The whole allowance was used on January 1.
	d.repo.CountFirstFn = func(_ context.Context, _ uuid.UUID, since time.Time) (int, error) {
		if jan1.Before(since) {
			return 0, nil
		}
		return domain.NewCardsPerDay, nil
	}
	d.repo.ListNewFn = func(_ context.Context, userID uuid.UUID, maxTotal int, _ *ports.Position, limit int) ([]domain.Schedule, error) {
		return schedules(userID, min(maxTotal, limit)), nil
	}

	for _, tt := range []struct {
		name string
		now  time.Time
		want int
	}{
		{"last microsecond of the day", midnight.Add(-time.Microsecond), 0},
		{"midnight UTC", midnight, domain.NewCardsPerDay},
	} {
		t.Run(tt.name, func(t *testing.T) {
			d.clock.now = tt.now

			page, err := d.service().ListNew(context.Background(), uuid.New(), nil, MaxPageSize)
			if err != nil {
				t.Fatalf("unexpected error %v", err)
			}
			if len(page.Schedules) != tt.want || page.HasNextPage {
				t.Fatalf("expected %d cards and no next page, got %d (next %v)", tt.want, len(page.Schedules), page.HasNextPage)
			}
		})
	}
}

func TestListDue_IgnoresTheDailyLimit(t *testing.T) {
	d := newDeps()
	d.repo.CountFirstFn = func(context.Context, uuid.UUID, time.Time) (int, error) { return domain.NewCardsPerDay, nil }
	d.repo.ListDueFn = func(_ context.Context, userID uuid.UUID, _ time.Time, _ *ports.Position, limit int) ([]domain.Schedule, error) {
		return schedules(userID, limit), nil
	}

	page, err := d.service().ListDue(context.Background(), uuid.New(), nil, MaxPageSize)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if len(page.Schedules) != MaxPageSize || !page.HasNextPage || d.repo.CountCalls != 0 {
		t.Fatalf("expected a full page without counting new cards, got %d (next %v, %d counts)", len(page.Schedules), page.HasNextPage, d.repo.CountCalls)
	}
}

func TestList_InvalidPageSizeIsRejectedBeforeQuerying(t *testing.T) {
	for _, first := range []int{-1, 0, MaxPageSize + 1} {
		d := newDeps()
		if _, err := d.service().ListDue(context.Background(), uuid.New(), nil, first); !errors.Is(err, ErrInvalidPageSize) {
			t.Errorf("ListDue(first=%d): expected ErrInvalidPageSize, got %v", first, err)
		}
		if _, err := d.service().ListNew(context.Background(), uuid.New(), nil, first); !errors.Is(err, ErrInvalidPageSize) {
			t.Errorf("ListNew(first=%d): expected ErrInvalidPageSize, got %v", first, err)
		}
		if queries := d.repo.ListCalls + d.repo.CountCalls; queries != 0 {
			t.Errorf("first=%d: expected no query, got %d", first, queries)
		}
	}
}

func TestList_RepositoryErrorsArePassedThrough(t *testing.T) {
	errDatabase := errors.New("connection refused")
	d := newDeps()
	d.repo.ListDueFn = func(context.Context, uuid.UUID, time.Time, *ports.Position, int) ([]domain.Schedule, error) {
		return nil, errDatabase
	}
	d.repo.ListNewFn = func(context.Context, uuid.UUID, int, *ports.Position, int) ([]domain.Schedule, error) {
		return nil, errDatabase
	}

	if _, err := d.service().ListDue(context.Background(), uuid.New(), nil, 10); !errors.Is(err, errDatabase) {
		t.Errorf("ListDue: expected the repository error, got %v", err)
	}
	if _, err := d.service().ListNew(context.Background(), uuid.New(), nil, 10); !errors.Is(err, errDatabase) {
		t.Errorf("ListNew: expected the repository error, got %v", err)
	}

	d.repo.ListNewFn = nil
	d.repo.CountFirstFn = func(context.Context, uuid.UUID, time.Time) (int, error) { return 0, errDatabase }
	if _, err := d.service().ListNew(context.Background(), uuid.New(), nil, 10); !errors.Is(err, errDatabase) {
		t.Errorf("ListNew: expected the counting error, got %v", err)
	}
}
