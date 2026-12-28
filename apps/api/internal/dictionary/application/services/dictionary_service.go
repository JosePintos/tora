// Package services holds the use cases of the dictionary.
package services

import (
	"context"
	"time"
	"unicode/utf8"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
)

// MaxSearchResults is the most words that one search returns.
const MaxSearchResults = 20

// DictionaryService finds words. The dictionary is the same for everyone, so it
// knows nothing about users.
type DictionaryService struct {
	repository ports.DictionaryRepository
}

func NewDictionaryService(repository ports.DictionaryRepository) *DictionaryService {
	return &DictionaryService{repository: repository}
}

// SearchResult is what a search found, best match first.
type SearchResult struct {
	// SourceDate is the date of the data. Nil when no dictionary is loaded.
	SourceDate *time.Time
	// HasMore is true when more words match than the ones in Words.
	HasMore bool
	Words   []Word
}

// Word is an entry with the ways to write it, best first for the search.
type Word struct {
	Entry *domain.Entry
	Forms []domain.Form
}

// Search finds the words that text is, or starts.
func (s *DictionaryService) Search(ctx context.Context, text string) (*SearchResult, error) {
	key, err := domain.SearchKey(text)
	if err != nil {
		return nil, err
	}
	if key == "" {
		return nil, domain.ErrEmptySearch
	}
	if utf8.RuneCountInString(key) > domain.MaxSearchLength {
		return nil, domain.ErrBadSearch
	}

	// One more than we return tells whether there are more.
	found, err := s.repository.Search(ctx, key, MaxSearchResults+1)
	if err != nil {
		return nil, err
	}
	entries := found.Entries[:min(len(found.Entries), MaxSearchResults)]
	result := &SearchResult{
		SourceDate: found.SourceDate,
		HasMore:    len(found.Entries) > MaxSearchResults,
		Words:      make([]Word, len(entries)),
	}
	for i, entry := range entries {
		result.Words[i] = Word{Entry: entry, Forms: entry.Forms(key)}
	}
	return result, nil
}

// EntryExists tells whether the dictionary has an entry with this number now. A
// later version of the data may not have it.
func (s *DictionaryService) EntryExists(ctx context.Context, id int32) (bool, error) {
	return s.repository.EntryExists(ctx, id)
}

// MissingEntries returns those of the ids that the dictionary doesn't have now.
func (s *DictionaryService) MissingEntries(ctx context.Context, ids []int32) ([]int32, error) {
	return s.repository.MissingEntries(ctx, ids)
}
