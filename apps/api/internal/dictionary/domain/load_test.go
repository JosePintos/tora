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

// covers: spec 0010 AC-18
func TestCheckReadings(t *testing.T) {
	for _, tt := range []struct {
		name               string
		kanji, withReading int
		want               error
	}{
		{"all", 3, 3, nil},
		{"exactly half", 4, 2, nil},
		{"just under half", 5, 2, ErrNoReading},
		{"none", 13108, 0, ErrNoReading},
		// CheckSize refuses this one.
		{"an empty file", 0, 0, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := CheckReadings(tt.kanji, tt.withReading); !errors.Is(err, tt.want) {
				t.Errorf("CheckReadings(%d, %d) = %v, want %v", tt.kanji, tt.withReading, err, tt.want)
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

// covers: spec 0009 AC-10
func TestAgeInDays(t *testing.T) {
	date := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	tokyo := time.FixedZone("Tokyo", 9*60*60)

	for _, tt := range []struct {
		name string
		now  time.Time
		want int
	}{
		{"the same day", date.Add(23 * time.Hour), 0},
		{"just before midnight", time.Date(2026, 12, 1, 23, 59, 59, 999, time.UTC), 0},
		{"just after midnight", time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC), 1},
		{"21 days", time.Date(2026, 12, 22, 23, 59, 59, 0, time.UTC), 21},
		{"22 days", time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC), 22},
		{"another time zone still counts in UTC", time.Date(2026, 12, 2, 8, 0, 0, 0, tokyo), 0},
		{"made in a zone where tomorrow has started", date.Add(-time.Hour), -1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := AgeInDays(date, tt.now); got != tt.want {
				t.Errorf("AgeInDays() = %d, want %d", got, tt.want)
			}
		})
	}
}
