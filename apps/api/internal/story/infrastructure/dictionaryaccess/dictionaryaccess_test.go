package dictionaryaccess

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	dictionaryservices "github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	dictionarydomain "github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
	"github.com/JosePintos/tora/apps/api/internal/story/domain"
)

type mockDictionary struct {
	ExplainWordFn   func(front, reading string, known []dictionarydomain.Part) (*dictionaryservices.WordExplanation, error)
	ExplainKanjiFn  func(literal string, words []dictionaryservices.WordOfKanji) (*dictionaryservices.KanjiExplanation, error)
	KanjiMeaningsFn func(literals []string) (*time.Time, map[string]string, error)
}

func (m mockDictionary) ExplainKanji(_ context.Context, literal string, words []dictionaryservices.WordOfKanji) (*dictionaryservices.KanjiExplanation, error) {
	return m.ExplainKanjiFn(literal, words)
}

func (m mockDictionary) KanjiMeanings(_ context.Context, literals []string) (*time.Time, map[string]string, error) {
	return m.KanjiMeaningsFn(literals)
}

// covers: spec 0013 AC-1, AC-3, AC-17
func TestExplainKanji(t *testing.T) {
	date := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	adapter := New(mockDictionary{ExplainKanjiFn: func(literal string, words []dictionaryservices.WordOfKanji) (*dictionaryservices.KanjiExplanation, error) {
		wantWords := []dictionaryservices.WordOfKanji{{Front: "人間", Reading: "にんげん", Sounds: []string{"げん"}}, {Front: "間"}}
		if literal != "間" || !reflect.DeepEqual(words, wantWords) {
			t.Errorf("asked about %s and %+v, want 間 and %+v", literal, words, wantWords)
		}
		return &dictionaryservices.KanjiExplanation{
			KanjiSourceDate: &date, Meanings: []string{"interval"}, On: []string{"ケン"}, Kun: []string{"ま"}, BaseReadings: []string{"けん", "ま"},
			InWords: [][]dictionaryservices.ExplainedReading{{{Base: "けん", Sounds: []string{"げん"}}}, nil},
		}, nil
	}})
	got, err := adapter.ExplainKanji(context.Background(), "間", []domain.Word{
		{Front: "人間", Reading: "にんげん", Back: "human", StoredSounds: []string{"げん"}}, {Front: "間"},
	})
	want := domain.KanjiFacts{
		SourceDate: &date, Meanings: []string{"interval"}, On: []string{"ケン"}, Kun: []string{"ま"}, BaseReadings: []string{"けん", "ま"},
		InWords: [][]domain.Reading{{{Base: "けん", Sounds: []string{"げん"}}}, {}},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("ExplainKanji() = %+v, %v, want %+v", got, err, want)
	}

	errDatabase := errors.New("connection refused")
	broken := New(mockDictionary{ExplainKanjiFn: func(string, []dictionaryservices.WordOfKanji) (*dictionaryservices.KanjiExplanation, error) {
		return nil, errDatabase
	}})
	if _, err := broken.ExplainKanji(context.Background(), "間", nil); !errors.Is(err, errDatabase) {
		t.Errorf("ExplainKanji() = %v, want %v", err, errDatabase)
	}
}

func (m mockDictionary) ExplainWord(_ context.Context, front, reading string, known []dictionarydomain.Part) (*dictionaryservices.WordExplanation, error) {
	return m.ExplainWordFn(front, reading, known)
}

// covers: spec 0011 AC-2, AC-4, AC-9
func TestExplain(t *testing.T) {
	date := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	adapter := New(mockDictionary{ExplainWordFn: func(front, reading string, known []dictionarydomain.Part) (*dictionaryservices.WordExplanation, error) {
		wantKnown := []dictionarydomain.Part{{Kanji: "手", Reading: "て"}, {Kanji: "紙", Reading: "がみ"}}
		if front != "手紙" || reading != "てがみ" || !reflect.DeepEqual(known, wantKnown) {
			t.Errorf("asked about %s, %s and %v, want 手紙, てがみ and %v", front, reading, known, wantKnown)
		}
		return &dictionaryservices.WordExplanation{KanjiSourceDate: &date, Kanji: []dictionaryservices.ExplainedKanji{
			{Literal: "手"},
			{Literal: "紙", Meanings: []string{"paper"}, Readings: []dictionaryservices.ExplainedReading{{Base: "かみ", Sounds: []string{"がみ"}}}},
		}}, nil
	}})

	got, err := adapter.Explain(context.Background(), domain.Card{
		Front:   "手紙",
		Reading: "てがみ",
		Sounds:  []domain.Sound{{Kanji: "手", Text: "て"}, {Kanji: "紙", Text: "がみ"}},
	})
	want := &domain.Page{KanjiSourceDate: &date, Kanji: []domain.Kanji{
		{Literal: "手", Readings: []domain.Reading{}},
		{Literal: "紙", Meanings: []string{"paper"}, Readings: []domain.Reading{{Base: "かみ", Sounds: []string{"がみ"}}}},
	}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Explain() = %+v, %v, want %+v", got, err, want)
	}
}

func TestExplain_Failure(t *testing.T) {
	errDatabase := errors.New("connection refused")
	adapter := New(mockDictionary{ExplainWordFn: func(string, string, []dictionarydomain.Part) (*dictionaryservices.WordExplanation, error) {
		return nil, errDatabase
	}})
	if got, err := adapter.Explain(context.Background(), domain.Card{Front: "紙"}); got != nil || !errors.Is(err, errDatabase) {
		t.Errorf("Explain() = %v, %v, want %v", got, err, errDatabase)
	}
}

// covers: spec 0013 AC-12, AC-16
func TestKanjiMeanings(t *testing.T) {
	date := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	want, errDatabase := map[string]string{"間": "interval"}, errors.New("connection refused")
	for _, wantErr := range []error{nil, errDatabase} {
		adapter := New(mockDictionary{KanjiMeaningsFn: func(literals []string) (*time.Time, map[string]string, error) {
			if !reflect.DeepEqual(literals, []string{"間", "鬱"}) {
				t.Errorf("asked about %v, want 間 and 鬱", literals)
			}
			return &date, want, wantErr
		}})
		gotDate, got, err := adapter.KanjiMeanings(context.Background(), []string{"間", "鬱"})
		if gotDate != &date || !reflect.DeepEqual(got, want) || !errors.Is(err, wantErr) {
			t.Errorf("KanjiMeanings() = %v, %v, %v, want %v, %v, %v", gotDate, got, err, date, want, wantErr)
		}
	}
}
