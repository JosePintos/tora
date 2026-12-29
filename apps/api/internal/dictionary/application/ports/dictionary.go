// Package ports holds what the dictionary's use cases need from outside.
package ports

import (
	"context"
	"errors"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
)

// DictionaryRepository reads the dictionary.
type DictionaryRepository interface {
	// Search returns up to limit entries with a term that starts with key: exact
	// matches first, then common words, then shorter ones. The entries and the
	// date come from one version of the dictionary, also while a load runs.
	Search(ctx context.Context, key string, limit int) (Found, error)
	EntryExists(ctx context.Context, id int32) (bool, error)
	// MissingEntries returns those of the ids that no entry has, in no particular
	// order.
	MissingEntries(ctx context.Context, ids []int32) ([]int32, error)
	// FindKanji returns the date of the kanji data, or nil when none is loaded, and
	// those of the kanji that the data has, by literal. Both come from one version of
	// the data, also while a load runs.
	FindKanji(ctx context.Context, literals []string) (sourceDate *time.Time, kanji map[string]domain.Kanji, err error)
}

// Found is the result of a search.
type Found struct {
	// SourceDate is the date of the data. Nil when no dictionary is loaded.
	SourceDate *time.Time
	Entries    []*domain.Entry
	// KanjiSourceDate is the date of the kanji data. Nil when none is loaded.
	KanjiSourceDate *time.Time
	// Kanji holds the kanji of the writings in Entries, by literal. One that the
	// kanji dictionary lacks is missing here.
	Kanji map[string]domain.Kanji
}

// EntrySource is a dictionary file that is being read.
type EntrySource interface {
	// Date is the day that this version of the dictionary was made.
	Date() time.Time
	// Next returns the next entry, or io.EOF after the last one. Any other error
	// means that the file can't be trusted.
	Next() (*domain.Entry, error)
}

// ErrLoadRunning is returned by Replace while another load runs.
var ErrLoadRunning = errors.New("a load is already running")

// DictionaryStore changes the dictionary.
type DictionaryStore interface {
	// Replace swaps the whole dictionary for the one in source, in one
	// transaction, if accept agrees. After any error the old data is still there,
	// unchanged. Only one load runs at a time: a second one gets ErrLoadRunning.
	//
	// The cleanup after the load stops TimeToReport before ctx ends. By then the
	// new data is saved, and the caller must still be able to say so.
	Replace(ctx context.Context, source EntrySource, loadedAt time.Time, accept Accept) (Replaced, error)
}

// KanjiSource is a kanji dictionary file that is being read.
type KanjiSource interface {
	// Date is the day that this version of the file was made.
	Date() time.Time
	// Next returns the next kanji, or io.EOF after the last one. Any other error
	// means that the file can't be trusted.
	Next() (*domain.Kanji, error)
}

// KanjiStore changes the kanji dictionary.
type KanjiStore interface {
	// ReplaceKanji swaps all kanji for those in source, and returns how many there
	// are now. Like DictionaryStore.Replace, it runs in one transaction, asks
	// accept, changes nothing on an error, and refuses a second load at the same
	// time with ErrLoadRunning. The words don't change.
	ReplaceKanji(ctx context.Context, source KanjiSource, loadedAt time.Time, accept Accept) (kanji int, err error)
}

// DictionaryContent reads all the data that is loaded, to check its quality.
type DictionaryContent interface {
	// AllKanji returns every kanji, by literal.
	AllKanji(ctx context.Context) (map[string]domain.Kanji, error)
	// EachEntry calls use for every entry, in the order of their numbers, until it
	// returns an error.
	EachEntry(ctx context.Context, use func(*domain.Entry) error) error
}

// TimeToReport is what the work after a load leaves of the caller's time.
const TimeToReport = time.Minute

// Accept decides whether a new version may replace the one from before. The
// store calls both functions inside its transaction, and an error from either
// undoes the load.
type Accept struct {
	// Date is called before the file is read, unless there is no dictionary yet.
	Date func(before, after time.Time) error
	// Size is called with the number of entries, once the whole file is read.
	Size func(before, after int) error
}

// Replaced says what a load stored.
type Replaced struct {
	Entries int
	Terms   int
	// Skipped counts the terms that can't become a search key, and the entries
	// left without any term.
	Skipped int
	// Bytes is the size of the dictionary's tables, with their indexes.
	Bytes int64
	// Warning says what went wrong after the new data was saved. The load still
	// counts. Nil when nothing did.
	Warning error
}

// DictionarySize tells how much disk the dictionary takes.
type DictionarySize interface {
	// Size returns the bytes of the dictionary's tables, with their indexes.
	Size(ctx context.Context) (int64, error)
}

// DictionaryDate tells which version of the dictionary is loaded.
type DictionaryDate interface {
	// SourceDate returns the date of the data, or nil when no dictionary is loaded.
	SourceDate(ctx context.Context) (*time.Time, error)
}

// DictionaryPublisher offers the newest dictionary file.
type DictionaryPublisher interface {
	// Fetch returns the file as it was published. It fails if the file has more
	// than maxBytes, or didn't arrive whole.
	Fetch(ctx context.Context, maxBytes int64) ([]byte, error)
}

// DictionaryFiles keeps the files that a load can read.
type DictionaryFiles interface {
	// Save stores the whole file or nothing, and replaces one with the same name.
	Save(ctx context.Context, name string, content []byte) error
}

// Clock tells the current time.
type Clock interface {
	Now() time.Time
}
