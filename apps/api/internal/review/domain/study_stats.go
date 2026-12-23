package domain

// StudyStats is where one user stands at one moment: what is left to study and
// what was done today.
type StudyStats struct {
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
