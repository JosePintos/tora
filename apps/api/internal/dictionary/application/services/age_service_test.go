package services

import (
	"context"
	"errors"
	"testing"
	"time"
)

type mockDate struct {
	date *time.Time
	err  error
}

func (m mockDate) SourceDate(context.Context) (*time.Time, error) { return m.date, m.err }

// covers: spec 0009 AC-10
func TestAge(t *testing.T) {
	date := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	errDatabase := errors.New("database is down")
	clock := &manualClock{now: time.Date(2026, 12, 23, 6, 0, 0, 0, time.UTC)}

	got, err := NewAgeService(mockDate{date: &date}, clock).Age(context.Background())
	if err != nil || *got != (Age{SourceDate: date, Days: 22}) {
		t.Errorf("Age() = %+v, %v, want 22 days", got, err)
	}

	// Never an age of 0: the alarm would take that for a fresh dictionary.
	for _, tt := range []struct {
		name       string
		dictionary mockDate
		want       error
	}{
		{"no dictionary", mockDate{}, ErrNoDictionary},
		{"the database fails", mockDate{err: errDatabase}, errDatabase},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := NewAgeService(tt.dictionary, clock).Age(context.Background()); got != nil || !errors.Is(err, tt.want) {
				t.Errorf("Age() = %+v, %v, want %v", got, err, tt.want)
			}
		})
	}
}
