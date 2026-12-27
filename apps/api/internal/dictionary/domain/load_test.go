package domain

import (
	"errors"
	"testing"
	"time"
)

// covers: spec 0008 AC-17
func TestCheckSize(t *testing.T) {
	for _, tt := range []struct {
		name          string
		before, after int
		want          error
	}{
		{"the first load", 0, 1, nil},
		{"more", 100, 101, nil},
		{"exactly 90%", 100, 90, nil},
		{"89%", 100, 89, ErrTooSmall},
		{"just under 90% of an uneven number", 219571, 197613, ErrTooSmall},
		{"just over 90% of an uneven number", 219571, 197614, nil},
		{"nothing, after something", 100, 0, ErrNoEntries},
		{"nothing, on the first load", 0, 0, ErrNoEntries},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := CheckSize(tt.before, tt.after); !errors.Is(err, tt.want) {
				t.Errorf("CheckSize(%d, %d) = %v, want %v", tt.before, tt.after, err, tt.want)
			}
		})
	}
}

// covers: spec 0008 AC-17
func TestCheckDate(t *testing.T) {
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		name  string
		after time.Time
		want  error
	}{
		{"newer", now.AddDate(0, 0, 1), nil},
		{"the same day", now, nil},
		{"a day older", now.AddDate(0, 0, -1), ErrOlder},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := CheckDate(now, tt.after); !errors.Is(err, tt.want) {
				t.Errorf("CheckDate() = %v, want %v", err, tt.want)
			}
		})
	}
}
