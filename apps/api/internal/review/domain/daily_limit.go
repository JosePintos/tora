package domain

import "time"

// NewCardsPerDay is how many cards a user can start each day. Every new card
// brings several reviews over the following days, so starting a whole deck at
// once would bury the user in reviews a week later.
const NewCardsPerDay = 20

// NewCardsLeft returns how many more cards the user can start today, having
// already started startedToday. It's never negative: the limit is soft, so
// startedToday can be over it (see docs/adrs/review-scheduling.md).
func NewCardsLeft(startedToday int) int {
	return max(0, NewCardsPerDay-startedToday)
}

// StartOfDay returns when the study day containing now began. A study day is a
// UTC calendar day for every user, whatever their time zone.
func StartOfDay(now time.Time) time.Time {
	year, month, day := now.UTC().Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// EndOfDay returns when the study day containing now ends, which is when the
// next one begins. The daily limit starts again then.
func EndOfDay(now time.Time) time.Time {
	return StartOfDay(now).AddDate(0, 0, 1)
}
