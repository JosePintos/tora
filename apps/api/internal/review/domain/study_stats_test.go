package domain

import (
	"testing"
	"time"
)

var noon = time.Date(2026, time.March, 2, 12, 0, 0, 0, time.UTC)

func TestStudyStats_NextDueInSeconds(t *testing.T) {
	tests := []struct {
		name string
		wait time.Duration
		want int
	}{
		{"whole seconds stay as they are", 8 * time.Minute, 480},
		{"half a second rounds up", 500 * time.Millisecond, 1},
		{"a microsecond over rounds up", time.Minute + time.Microsecond, 61},
		{"100 years", 36500 * 24 * time.Hour, 36500 * 86400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := StudyStats{At: noon, NextDue: noon.Add(tt.wait)}.NextDueInSeconds()
			if !ok || got != tt.want {
				t.Errorf("got %d, %t, want %d, true", got, ok, tt.want)
			}
		})
	}
}

func TestStudyStats_NextDueInSeconds_None(t *testing.T) {
	if got, ok := (StudyStats{At: noon}).NextDueInSeconds(); ok || got != 0 {
		t.Errorf("got %d, %t, want 0, false", got, ok)
	}
}

func TestStudyStats_NewCardsResetInSeconds(t *testing.T) {
	midnight := StartOfDay(noon)
	for name, tt := range map[string]struct {
		at   time.Time
		want int
	}{
		"at midnight UTC":        {midnight, 86400},
		"at noon":                {noon, 43200},
		"one second before":      {midnight.Add(-time.Second), 1},
		"one microsecond before": {midnight.Add(-time.Microsecond), 1},
	} {
		if got := (StudyStats{At: tt.at}).NewCardsResetInSeconds(); got != tt.want {
			t.Errorf("%s: got %d, want %d", name, got, tt.want)
		}
	}
}

func TestStudyStats_NewLeftToday(t *testing.T) {
	tests := []struct {
		name     string
		newCards int
		started  int
		want     int
	}{
		{"no new cards", 0, 0, 0},
		{"fewer new cards than the allowance", 5, 0, 5},
		{"as many new cards as the allowance", 17, 3, 17},
		{"more new cards than the allowance", 100, 3, NewCardsPerDay - 3},
		{"limit reached", 100, NewCardsPerDay, 0},
		{"over the soft limit", 100, NewCardsPerDay + 2, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stats := StudyStats{StartedToday: tt.started, Cards: CardsByState{New: tt.newCards}}
			if got := stats.NewLeftToday(); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}
