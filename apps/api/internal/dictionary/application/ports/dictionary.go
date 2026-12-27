// Package ports holds what the dictionary's use cases need from outside.
package ports

import (
	"context"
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
}

// Found is the result of a search.
type Found struct {
	// SourceDate is the date of the data. Nil when no dictionary is loaded.
	SourceDate *time.Time
	Entries    []*domain.Entry
}

// EntrySource is a dictionary file that is being read.
type EntrySource interface {
	// Date is the day that this version of the dictionary was made.
	Date() time.Time
	// Next returns the next entry, or io.EOF after the last one. Any other error
	// means that the file can't be trusted.
	Next() (*domain.Entry, error)
}

// DictionaryStore changes the dictionary.
type DictionaryStore interface {
	// Replace swaps the whole dictionary for the one in source, in one
	// transaction. After any error the old data is still there, unchanged.
	Replace(ctx context.Context, source EntrySource, loadedAt time.Time) (Replaced, error)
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
}

// Clock tells the current time.
type Clock interface {
	Now() time.Time
}
