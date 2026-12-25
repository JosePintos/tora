package domain

import (
	"testing"
	"time"
)

func TestNewCardsLeft(t *testing.T) {
	tests := []struct{ startedToday, want int }{
		{0, 20},
		{3, 17},
		{19, 1},
		{20, 0},
		{22, 0}, // over the soft limit
	}
	for _, tt := range tests {
		if got := NewCardsLeft(tt.startedToday); got != tt.want {
			t.Errorf("NewCardsLeft(%d) = %d, want %d", tt.startedToday, got, tt.want)
		}
	}
}

func TestEndOfDay(t *testing.T) {
	midnight := time.Date(2026, time.March, 2, 0, 0, 0, 0, time.UTC)
	next := midnight.Add(24 * time.Hour)

	for name, tt := range map[string]struct{ now, want time.Time }{
		"midnight has its whole day left":    {midnight, next},
		"last microsecond of the day":        {next.Add(-time.Microsecond), next},
		"the UTC date counts, not the local": {next.Add(-time.Hour).In(time.FixedZone("JST", 9*60*60)), next},
	} {
		if got := EndOfDay(tt.now); !got.Equal(tt.want) {
			t.Errorf("%s: EndOfDay(%v) = %v, want %v", name, tt.now, got, tt.want)
		}
	}
}

func TestStartOfDay(t *testing.T) {
	midnight := time.Date(2026, time.March, 2, 0, 0, 0, 0, time.UTC)
	tokyo := time.FixedZone("JST", 9*60*60)

	tests := []struct {
		name string
		now  time.Time
		want time.Time
	}{
		{"midnight belongs to the day it starts", midnight, midnight},
		{"last microsecond of the day", midnight.Add(24*time.Hour - time.Microsecond), midnight},
		{"next midnight starts a new day", midnight.Add(24 * time.Hour), midnight.Add(24 * time.Hour)},
		{"the UTC date counts, not the local one", time.Date(2026, time.March, 3, 8, 0, 0, 0, tokyo), midnight},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StartOfDay(tt.now); !got.Equal(tt.want) {
				t.Errorf("StartOfDay(%v) = %v, want %v", tt.now, got, tt.want)
			}
		})
	}
}
