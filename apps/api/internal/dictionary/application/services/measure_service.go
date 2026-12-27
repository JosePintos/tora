package services

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
)

// ErrNoDictionary is returned by Measure when there is nothing to search.
var ErrNoDictionary = errors.New("no dictionary is loaded, so there is nothing to measure")

// measureRounds is how often each text is searched.
const measureRounds = 20

// measureTexts are the searches to time. They stay the same, so the results of
// two versions of the dictionary can be compared. One kana starts the most words,
// which makes it the slowest kind.
var measureTexts = [...]string{
	// One kana.
	"し", "か", "こ", "い", "あ", "た", "は", "き", "お", "せ",
	// Two kana.
	"こう", "しょ", "かん", "せい", "じょ", "けん", "たい", "しん", "とう", "はん", "いち", "おお", "ひと", "みず", "あい",
	// Whole words in kana.
	"たべる", "せかい", "ありがとう", "にほんご", "ともだち", "がっこう", "でんしゃ", "コーヒー", "テレビ", "きれい", "おもしろい", "わたし", "あした", "のみもの", "しんぶん",
	// With kanji.
	"食べる", "世間", "日本", "明日", "人", "大学", "時間", "行く", "新しい", "電話",
}

// MeasureService times searches on the dictionary that is loaded now. Like
// LoadService, only the owner's private commands use it.
type MeasureService struct {
	search *DictionaryService
	size   ports.DictionarySize
	clock  ports.Clock
}

func NewMeasureService(search *DictionaryService, size ports.DictionarySize, clock ports.Clock) *MeasureService {
	return &MeasureService{search: search, size: size, clock: clock}
}

// Measurement says how long the searches took.
type Measurement struct {
	Searches int
	// P50 and P95 are the times that 50 and 95 of 100 searches stay within.
	P50, P95, Max time.Duration
	// Slowest is the text of the search that took Max.
	Slowest string
	// Bytes is the size of the dictionary's tables, with their indexes.
	Bytes int64
}

// Measure runs every text through the real search, one after the other.
func (s *MeasureService) Measure(ctx context.Context) (*Measurement, error) {
	times := make([]time.Duration, 0, measureRounds*len(measureTexts))
	result := &Measurement{}
	// Whole rounds, not one text 20 times in a row, so that a text doesn't always
	// find its own data still in memory.
	for range measureRounds {
		for _, text := range measureTexts {
			start := s.clock.Now()
			found, err := s.search.Search(ctx, text)
			if err != nil {
				return nil, fmt.Errorf("search %q: %w", text, err)
			}
			took := s.clock.Now().Sub(start)

			if found.SourceDate == nil {
				return nil, ErrNoDictionary
			}
			if took > result.Max || result.Slowest == "" {
				result.Max, result.Slowest = took, text
			}
			times = append(times, took)
		}
	}

	bytes, err := s.size.Size(ctx)
	if err != nil {
		return nil, fmt.Errorf("measure tables: %w", err)
	}
	slices.Sort(times)
	result.Searches = len(times)
	result.P50 = percentile(times, 50)
	result.P95 = percentile(times, 95)
	result.Bytes = bytes
	return result, nil
}

// percentile returns the smallest time that at least percent of 100 stay within.
// The times must be sorted, and there must be at least one.
func percentile(sorted []time.Duration, percent int) time.Duration {
	return sorted[(len(sorted)*percent+99)/100-1]
}
