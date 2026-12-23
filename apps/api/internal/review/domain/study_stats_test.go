package domain

import "testing"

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
