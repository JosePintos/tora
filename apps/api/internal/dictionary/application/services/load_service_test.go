package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
)

type mockStore struct {
	ReplaceFn func(source ports.EntrySource, loadedAt time.Time, accept ports.Accept) (ports.Replaced, error)
}

func (m *mockStore) Replace(_ context.Context, source ports.EntrySource, loadedAt time.Time, accept ports.Accept) (ports.Replaced, error) {
	return m.ReplaceFn(source, loadedAt, accept)
}

// datedSource is a file that only has a date.
type datedSource struct {
	ports.EntrySource
	date time.Time
}

func (s datedSource) Date() time.Time { return s.date }

// steppingClock moves one minute each time it is read.
type steppingClock struct{ now time.Time }

func (c *steppingClock) Now() time.Time {
	now := c.now
	c.now = now.Add(time.Minute)
	return now
}

// covers: spec 0008 AC-17. Each option lets in only its own case.
func TestLoad_Options(t *testing.T) {
	today := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	yesterday := today.AddDate(0, 0, -1)

	for _, tt := range []struct {
		name                  string
		options               LoadOptions
		older, smaller, empty error
	}{
		{"none", LoadOptions{}, domain.ErrOlder, domain.ErrTooSmall, domain.ErrNoEntries},
		{"allow smaller", LoadOptions{AllowSmaller: true}, domain.ErrOlder, nil, domain.ErrNoEntries},
		{"allow older", LoadOptions{AllowOlder: true}, nil, domain.ErrTooSmall, domain.ErrNoEntries},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var accept ports.Accept
			store := &mockStore{ReplaceFn: func(_ ports.EntrySource, _ time.Time, given ports.Accept) (ports.Replaced, error) {
				accept = given
				return ports.Replaced{}, nil
			}}
			service := NewLoadService(store, &steppingClock{now: today})
			if _, err := service.Load(context.Background(), datedSource{date: today}, tt.options); err != nil {
				t.Fatal(err)
			}

			if err := accept.Date(today, yesterday); !errors.Is(err, tt.older) {
				t.Errorf("an older file: %v, want %v", err, tt.older)
			}
			if err := accept.Size(100, 89); !errors.Is(err, tt.smaller) {
				t.Errorf("a file with 89%%: %v, want %v", err, tt.smaller)
			}
			if err := accept.Size(100, 0); !errors.Is(err, tt.empty) {
				t.Errorf("an empty file: %v, want %v", err, tt.empty)
			}
		})
	}
}

// covers: spec 0008 AC-16
func TestLoad_Result(t *testing.T) {
	start := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	date := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	want := ports.Replaced{Entries: 3, Terms: 5, Skipped: 1, Bytes: 7, Warning: errors.New("not cleaned up")}
	store := &mockStore{ReplaceFn: func(_ ports.EntrySource, loadedAt time.Time, _ ports.Accept) (ports.Replaced, error) {
		if !loadedAt.Equal(start) {
			t.Errorf("loadedAt = %v, want %v", loadedAt, start)
		}
		return want, nil
	}}

	got, err := NewLoadService(store, &steppingClock{now: start}).Load(context.Background(), datedSource{date: date}, LoadOptions{})

	if err != nil || got.Replaced != want || !got.SourceDate.Equal(date) || got.Duration != time.Minute {
		t.Errorf("Load() = %+v, %v", got, err)
	}
}

func TestLoad_Failure(t *testing.T) {
	store := &mockStore{ReplaceFn: func(ports.EntrySource, time.Time, ports.Accept) (ports.Replaced, error) {
		return ports.Replaced{}, ports.ErrLoadRunning
	}}
	service := NewLoadService(store, &steppingClock{})
	if result, err := service.Load(context.Background(), datedSource{}, LoadOptions{}); result != nil || !errors.Is(err, ports.ErrLoadRunning) {
		t.Errorf("Load() = %+v, %v, want %v", result, err, ports.ErrLoadRunning)
	}
}

// covers: spec 0009 AC-3, AC-5
func TestLoad_SkipUnchanged(t *testing.T) {
	today := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)

	for _, tt := range []struct {
		name          string
		skip          bool
		loaded        time.Time
		wantUnchanged bool
		wantErr       error
	}{
		{"the same date is skipped", true, today, true, nil},
		{"the same date loads without the option", false, today, false, nil},
		{"a newer file loads", true, today.AddDate(0, 0, -1), false, nil},
		{"an older file is refused", true, today.AddDate(0, 0, 1), false, domain.ErrOlder},
		{"an older file is refused without the option", false, today.AddDate(0, 0, 1), false, domain.ErrOlder},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// Like the real store: it asks first, and an error stops the load.
			store := &mockStore{ReplaceFn: func(source ports.EntrySource, _ time.Time, accept ports.Accept) (ports.Replaced, error) {
				if err := accept.Date(tt.loaded, source.Date()); err != nil {
					return ports.Replaced{}, err
				}
				return ports.Replaced{Entries: 3}, nil
			}}

			got, err := NewLoadService(store, &steppingClock{now: today}).Load(
				context.Background(), datedSource{date: today}, LoadOptions{SkipUnchanged: tt.skip})

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Load() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if got.Unchanged != tt.wantUnchanged || !got.SourceDate.Equal(today) || (got.Entries == 0) != tt.wantUnchanged {
				t.Errorf("Load() = %+v, want unchanged = %v", got, tt.wantUnchanged)
			}
		})
	}
}
