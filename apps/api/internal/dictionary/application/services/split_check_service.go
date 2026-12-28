package services

import (
	"context"
	"errors"
	"math/rand/v2"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
)

// splitSamples is how many random splits a person checks by eye.
const splitSamples = 100

// ErrNoKanji is returned when no kanji are loaded, so no word can be split.
var ErrNoKanji = errors.New("no kanji are loaded: load a KANJIDIC2 file first")

// SplitCheckService measures how well the splitting rules work on the dictionary
// that is loaded now. Only the owner's local command uses it.
type SplitCheckService struct {
	content ports.DictionaryContent
}

func NewSplitCheckService(content ports.DictionaryContent) *SplitCheckService {
	return &SplitCheckService{content: content}
}

// SplitCheck says how many common writings split.
type SplitCheck struct {
	// All counts the common writings with kanji, and Several only those with two or
	// more.
	All, Several SplitShare
	// Samples are random splits of the writings in Several. The same data gives the
	// same samples.
	Samples []CheckedSplit
	// Failed are all common writings that didn't split.
	Failed []CheckedSplit
}

// SplitShare is a part of a total.
type SplitShare struct{ Split, Total int }

func (s *SplitShare) add(split bool) {
	s.Total++
	if split {
		s.Split++
	}
}

// Percent returns 0 if there is nothing to count.
func (s SplitShare) Percent() float64 {
	if s.Total == 0 {
		return 0
	}
	return 100 * float64(s.Split) / float64(s.Total)
}

// CheckedSplit is a writing with its reading. Parts is empty if it didn't split.
type CheckedSplit struct {
	Writing, Reading string
	Parts            []domain.Part
}

// Check counts each common writing once, with the first reading that a card could
// get for it.
func (s *SplitCheckService) Check(ctx context.Context) (*SplitCheck, error) {
	kanji, err := s.content.AllKanji(ctx)
	if err != nil {
		return nil, err
	}
	if len(kanji) == 0 {
		return nil, ErrNoKanji
	}

	result := &SplitCheck{}
	var splits []CheckedSplit
	err = s.content.EachEntry(ctx, func(entry *domain.Entry) error {
		for _, writing := range entry.Writings {
			places := domain.CountKanjiPlaces(writing.Text)
			reading, ok := entry.FirstReading(writing)
			if !writing.Common || writing.SearchOnly || places == 0 || !ok {
				continue
			}
			parts, split := domain.SplitReading(writing.Text, reading, kanji)
			checked := CheckedSplit{Writing: writing.Text, Reading: reading, Parts: parts}
			result.All.add(split)
			if places > 1 {
				result.Several.add(split)
				if split {
					splits = append(splits, checked)
				}
			}
			if !split {
				result.Failed = append(result.Failed, checked)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// A fixed seed, so a person can check the list and look at it again later.
	random := rand.New(rand.NewPCG(10, 17)) //nolint:gosec // G404: picks samples, protects nothing
	random.Shuffle(len(splits), func(i, j int) { splits[i], splits[j] = splits[j], splits[i] })
	result.Samples = splits[:min(len(splits), splitSamples)]
	return result, nil
}
