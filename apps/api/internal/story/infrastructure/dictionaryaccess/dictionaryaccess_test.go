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
	ExplainWordFn func(front, reading string, known []dictionarydomain.Part) (*dictionaryservices.WordExplanation, error)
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
