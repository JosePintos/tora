package domain

import (
	"errors"
	"fmt"
	"time"
)

// Why a load is refused. Only the owner's private commands show these.
var (
	ErrNoEntries = errors.New("the file has no entries")
	ErrTooSmall  = errors.New("the file has fewer than 90% of the entries you have now")
	ErrOlder     = errors.New("the file is older than the data you have now")
	ErrNoReading = errors.New("fewer than half of the kanji in the file have a Japanese reading")
)

// ErrUnchanged stops a load of the version that is already there. It isn't a
// failure: the dictionary is as new as the file.
var ErrUnchanged = errors.New("the dictionary already has this version")

// CheckSize refuses a new version of the dictionary that lost too many entries,
// which more likely means a bad file than a real change. before is 0 when there
// is no dictionary yet.
func CheckSize(before, after int) error {
	if after == 0 {
		return ErrNoEntries
	}
	// Whole numbers, so exactly 90% passes.
	if after*10 < before*9 {
		return fmt.Errorf("%w: %d, and you have %d", ErrTooSmall, after, before)
	}
	return nil
}

// CheckReadings refuses a kanji file in which most kanji have no Japanese reading.
// In a good file almost all have one, so this means that its format changed and the
// readings were not found. Without them no word can be split.
func CheckReadings(kanji, withReading int) error {
	if withReading*2 < kanji {
		return fmt.Errorf("%w: %d of %d", ErrNoReading, withReading, kanji)
	}
	return nil
}

// CheckDate refuses a version that is older than the one from before. The same
// date passes, so a load can be repeated.
func CheckDate(before, after time.Time) error {
	if after.Before(before) {
		return fmt.Errorf("%w: %s, and you have %s", ErrOlder,
			after.Format(time.DateOnly), before.Format(time.DateOnly))
	}
	return nil
}

// AgeInDays counts the days in UTC from the date of the data to now. The time of
// day doesn't matter: data of yesterday is one day old from midnight on.
func AgeInDays(sourceDate, now time.Time) int {
	return int(startOfDay(now).Sub(startOfDay(sourceDate)) / (24 * time.Hour))
}

func startOfDay(t time.Time) time.Time {
	year, month, day := t.UTC().Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
