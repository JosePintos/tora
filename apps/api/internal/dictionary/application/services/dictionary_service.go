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
	// KanjiSourceDate is the date of the kanji data. Nil when none is loaded.
	KanjiSourceDate *time.Time
	// Kanji are the kanji of all parts, each one once. One that the kanji
	// dictionary lacks has only its literal.
	Kanji []domain.Kanji
}

// Word is an entry with the ways to write it, best first for the search.
type Word struct {
	Entry *domain.Entry
	Forms []Form
}

// Form is one way to write a word, with how its kanji sound.
type Form struct {
	domain.Form
	// Parts is empty for a front without kanji. Nil when the word can't be split,
	// or no kanji data is loaded.
	Parts []domain.Part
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

		KanjiSourceDate: found.KanjiSourceDate,
	}
	for i, entry := range entries {
		result.Words[i] = Word{Entry: entry, Forms: splitForms(entry.Forms(key), found)}
	}
	result.Kanji = kanjiOf(result.Words, found.Kanji)
	return result, nil
}

func splitForms(forms []domain.Form, found ports.Found) []Form {
	split := make([]Form, len(forms))
	for i, form := range forms {
		split[i].Form = form
		switch {
		case found.KanjiSourceDate == nil:
		case form.Reading == "":
			split[i].Parts = []domain.Part{} // The front is kana.
		default:
			if parts, ok := domain.SplitReading(form.Front, form.Reading, found.Kanji); ok {
				split[i].Parts = parts
			}
		}
	}
	return split
}

// kanjiOf returns the kanji of all parts, in the order they first appear.
func kanjiOf(words []Word, known map[string]domain.Kanji) []domain.Kanji {
	var kanji []domain.Kanji
	seen := map[string]bool{}
	for _, word := range words {
		for _, form := range word.Forms {
			for _, part := range form.Parts {
				if seen[part.Kanji] {
					continue
				}
				seen[part.Kanji] = true
				found := known[part.Kanji]
				found.Literal = part.Kanji
				kanji = append(kanji, found)
			}
		}
	}
	return kanji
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
