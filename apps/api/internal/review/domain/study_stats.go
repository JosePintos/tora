package domain

import "time"

// StudyStats is where one user stands at one moment: what is left to study and
// what was done today.
type StudyStats struct {
	// At is the moment these counts describe.
	At time.Time
	// NextDue is when the next reviewed card becomes due: the earliest due time
	// after At, whatever the card's state. The zero time means there is none.
	NextDue time.Time
	// DueNow is how many reviewed cards are due again.
	DueNow int
	// ReviewedToday is how many answers the user gave today. A card answered
	// three times counts three times.
	ReviewedToday int
	// StartedToday is how many cards the user reviewed for the first time today.
	StartedToday int
	// Cards counts all of the user's cards.
	Cards CardsByState
}

// CardsByState is how many cards are in each state. New counts the cards that
// have no schedule yet.
type CardsByState struct {
	New        int
	Learning   int
	Review     int
	Relearning int
}

// NewLeftToday returns how many new cards the user can still study today: what
// is left of the daily limit, or every new card if there are fewer.
func (s StudyStats) NewLeftToday() int {
	return min(NewCardsLeft(s.StartedToday), s.Cards.New)
}

// NextDueInSeconds returns how long after At the next card becomes due, and
// false when no reviewed card is due later.
func (s StudyStats) NextDueInSeconds() (seconds int, ok bool) {
	if s.NextDue.IsZero() {
		return 0, false
	}
	return secondsUp(s.NextDue.Sub(s.At)), true
}

// NewCardsResetInSeconds returns how long after At the daily limit of new cards
// starts again.
func (s StudyStats) NewCardsResetInSeconds() int {
	return secondsUp(EndOfDay(s.At).Sub(s.At))
}

// secondsUp converts to whole seconds, rounding up: whoever waits that long is
// never too early.
func secondsUp(d time.Duration) int {
	seconds := d / time.Second
	if d%time.Second > 0 {
		seconds++
	}
	return int(seconds)
}
