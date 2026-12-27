package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
)

type mockSize struct{ err error }

func (m mockSize) Size(context.Context) (int64, error) { return 7, m.err }

// manualClock moves only when a search moves it.
type manualClock struct{ now time.Time }

func (c *manualClock) Now() time.Time { return c.now }

// covers: spec 0008 AC-20
func TestMeasure(t *testing.T) {
	clock := &manualClock{now: time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)}
	searches := map[string]int{}
	repository := &mockRepository{SearchFn: func(_ context.Context, key string, _ int) (ports.Found, error) {
		searches[key]++
		// 940 searches take 1 ms, 40 take 5 ms, and 20 take 9 ms.
		switch key {
		case "し":
			clock.now = clock.now.Add(9 * time.Millisecond)
		case "こう", "食べる":
			clock.now = clock.now.Add(5 * time.Millisecond)
		default:
			clock.now = clock.now.Add(time.Millisecond)
		}
		return ports.Found{SourceDate: &clock.now}, nil
	}}

	got, err := NewMeasureService(NewDictionaryService(repository), mockSize{}, clock).Measure(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	want := Measurement{Searches: 1000, P50: time.Millisecond, P95: 5 * time.Millisecond, Max: 9 * time.Millisecond, Slowest: "し", Bytes: 7}
	if *got != want {
		t.Errorf("Measure() = %+v, want %+v", *got, want)
	}
	// Two texts with the same key would count one search twice.
	if len(searches) != 50 {
		t.Errorf("searched for %d keys, want 50", len(searches))
	}
	for key, times := range searches {
		if times != 20 {
			t.Errorf("searched %d times for %q, want 20", times, key)
		}
	}
}

func TestMeasure_Failure(t *testing.T) {
	errDatabase := errors.New("database is down")
	now := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)

	for _, tt := range []struct {
		name    string
		found   ports.Found
		search  error
		size    error
		wantErr error
	}{
		{name: "no dictionary", wantErr: ErrNoDictionary},
		{name: "the search fails", search: errDatabase, wantErr: errDatabase},
		{name: "the size fails", found: ports.Found{SourceDate: &now}, size: errDatabase, wantErr: errDatabase},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repository := &mockRepository{SearchFn: func(context.Context, string, int) (ports.Found, error) {
				return tt.found, tt.search
			}}
			service := NewMeasureService(NewDictionaryService(repository), mockSize{err: tt.size}, &manualClock{now: now})
			if got, err := service.Measure(context.Background()); got != nil || !errors.Is(err, tt.wantErr) {
				t.Errorf("Measure() = %+v, %v, want %v", got, err, tt.wantErr)
			}
		})
	}
}

func TestPercentile(t *testing.T) {
	for _, tt := range []struct {
		count, percent int
		want           time.Duration
	}{{1, 50, 1}, {1, 95, 1}, {20, 50, 10}, {20, 95, 19}, {21, 95, 20}, {100, 95, 95}} {
		times := make([]time.Duration, tt.count)
		for i := range times {
			times[i] = time.Duration(i + 1)
		}
		if got := percentile(times, tt.percent); got != tt.want {
			t.Errorf("percentile of 1 to %d at %d = %d, want %d", tt.count, tt.percent, got, tt.want)
		}
	}
}

// The texts must be what a person could type.
func TestMeasureTexts(t *testing.T) {
	for _, text := range measureTexts {
		if key, err := domain.SearchKey(text); err != nil || key == "" {
			t.Errorf("SearchKey(%q) = %q, %v", text, key, err)
		}
	}
}
