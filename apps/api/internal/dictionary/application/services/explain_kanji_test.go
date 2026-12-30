package services

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
)

// The page of a kanji and the Stories page of a word must agree.
//
// covers: spec 0013 AC-3, AC-5, AC-17
func TestExplainKanji_AgreesWithExplainWord(t *testing.T) {
	var many strings.Builder
	for i := range domain.MaxSplitKanji {
		many.WriteRune('一' + rune(i))
	}
	service := explainer(&kanjiDate)
	for _, tt := range []struct {
		kanji, front, reading string
		sounds                []string
		want                  []ExplainedReading
	}{
		{"間", "世間", "せけん", nil, []ExplainedReading{{"けん", []string{"けん"}}}},
		{"間", "人間", "にんげん", nil, []ExplainedReading{{"けん", []string{"げん"}}}},
		{"間", "時間", "じかん", nil, nil}, // The test data lacks 時.
		{"日", "日曜日", "にちようび", nil, []ExplainedReading{{"にち", []string{"にち"}}, {"ひ", []string{"び"}}}},
		{"人", "人々", "ひとびと", nil, []ExplainedReading{{"ひと", []string{"ひと", "びと"}}}},
		{"今", "今日", "きょう", nil, nil},
		{"間", "世間", "せけん", []string{"マ"}, []ExplainedReading{{"ま", []string{"ま"}}}},
		{"間", "世間", "せけん", []string{"け、ん"}, nil},
		{"人", many.String() + "人", "ひと", []string{"ひと"}, nil},
	} {
		t.Run(tt.front+" "+strings.Join(tt.sounds, ""), func(t *testing.T) {
			got, err := service.ExplainKanji(context.Background(), tt.kanji, []WordOfKanji{{tt.front, tt.reading, tt.sounds}})
			if err != nil || !reflect.DeepEqual(got.InWords, [][]ExplainedReading{tt.want}) {
				t.Errorf("ExplainKanji() = %+v, %v, want %v", got, err, tt.want)
			}

			var known []domain.Part
			for _, sound := range tt.sounds {
				known = append(known, domain.Part{Kanji: tt.kanji, Reading: sound})
			}
			word, err := service.ExplainWord(context.Background(), tt.front, tt.reading, known)
			if err != nil {
				t.Fatal(err)
			}
			var onStoriesPage []ExplainedReading
			for _, kanji := range word.Kanji {
				if kanji.Literal == tt.kanji {
					onStoriesPage = kanji.Readings
				}
			}
			if !reflect.DeepEqual(onStoriesPage, got.InWords[0]) {
				t.Errorf("the Stories page has %v, and the page of the kanji %v", onStoriesPage, got.InWords[0])
			}
		})
	}
}

// covers: spec 0013 AC-1, AC-16
func TestExplainKanji_Facts(t *testing.T) {
	got, err := explainer(&kanjiDate).ExplainKanji(context.Background(), "世", nil)
	want := &KanjiExplanation{
		KanjiSourceDate: &kanjiDate,
		Meanings:        []string{"generation", "world", "society"},
		On:              []string{"セイ", "セ"},
		Kun:             []string{"よ"},
		BaseReadings:    []string{"せい", "せ", "よ"},
		InWords:         [][]ExplainedReading{},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("ExplainKanji() = %+v, %v, want %+v", got, err, want)
	}

	without, err := explainer(nil).ExplainKanji(context.Background(), "世", []WordOfKanji{{"世間", "せけん", []string{"せ"}}})
	if err != nil || !reflect.DeepEqual(without, &KanjiExplanation{InWords: [][]ExplainedReading{nil}}) {
		t.Errorf("without kanji data: got %+v, %v, want nothing about any word", without, err)
	}
}

// One query for each word would be an N+1.
//
// covers: spec 0013 AC-18
func TestExplainKanji_ReadsOnce(t *testing.T) {
	for _, count := range []int{0, 3, 200} {
		var asked [][]string
		service := NewDictionaryService(&mockRepository{FindKanjiFn: func(_ context.Context, literals []string) (*time.Time, map[string]domain.Kanji, error) {
			asked = append(asked, literals)
			return &kanjiDate, nil, nil
		}})
		words := []WordOfKanji{{Front: "人間", Sounds: []string{"げん"}}} // Needs no split, so no 人.
		for range count {
			words = append(words, WordOfKanji{Front: "世間", Reading: "せけん"})
		}
		got, err := service.ExplainKanji(context.Background(), "間", words)
		if err != nil || len(got.InWords) != count+1 {
			t.Fatalf("%d words: got %+v, %v", count, got, err)
		}
		want := []string{"間"}
		if count > 0 {
			want = append(want, "世")
		}
		if len(asked) != 1 || !slices.Equal(asked[0], want) {
			t.Errorf("%d words: asked for %v, want once for %v", count, asked, want)
		}
	}
}

// covers: spec 0013 AC-12, AC-16
func TestKanjiMeanings(t *testing.T) {
	date, meanings, err := explainer(&kanjiDate).KanjiMeanings(context.Background(), []string{"世", "人", "鬱"})
	if want := map[string]string{"世": "generation"}; err != nil || date != &kanjiDate || !reflect.DeepEqual(meanings, want) {
		t.Errorf("KanjiMeanings() = %v, %v, %v, want %v", date, meanings, err, want)
	}
	if date, meanings, err := explainer(nil).KanjiMeanings(context.Background(), []string{"世"}); err != nil || date != nil || len(meanings) != 0 {
		t.Errorf("without kanji data: %v, %v, %v, want nothing", date, meanings, err)
	}
}

func TestExplainKanji_Failure(t *testing.T) {
	errDatabase := errors.New("connection refused")
	service := NewDictionaryService(&mockRepository{FindKanjiFn: func(context.Context, []string) (*time.Time, map[string]domain.Kanji, error) {
		return nil, nil, errDatabase
	}})
	if got, err := service.ExplainKanji(context.Background(), "世", nil); got != nil || !errors.Is(err, errDatabase) {
		t.Errorf("ExplainKanji() = %v, %v, want %v", got, err, errDatabase)
	}
	if _, _, err := service.KanjiMeanings(context.Background(), []string{"世"}); !errors.Is(err, errDatabase) {
		t.Errorf("KanjiMeanings() error = %v, want %v", err, errDatabase)
	}

	gone, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := explainer(&kanjiDate).ExplainKanji(gone, "間", []WordOfKanji{{Front: "世間", Reading: "せけん"}}); !errors.Is(err, context.Canceled) {
		t.Errorf("after the client left: %v, want %v", err, context.Canceled)
	}
}

// A word without readings must not move those of the words after it.
//
// covers: spec 0013 AC-3, AC-5
func TestExplainKanji_SeveralWordsKeepTheirPlaces(t *testing.T) {
	var pasted strings.Builder
	for i := range domain.MaxSplitKanji {
		pasted.WriteRune('一' + rune(i))
	}
	got, err := explainer(&kanjiDate).ExplainKanji(context.Background(), "間", []WordOfKanji{
		{Front: pasted.String() + "間", Reading: "ま"},
		{Front: "人間", Reading: "にんげん"},
		{Front: "今間", Reading: "きょう"},
		{Front: "間", Reading: "ま"},
		{Front: "世間", Reading: "せけん", Sounds: []string{"けん"}},
	})
	want := [][]ExplainedReading{
		nil,
		{{"けん", []string{"げん"}}},
		nil,
		{{"ま", []string{"ま"}}},
		{{"けん", []string{"けん"}}},
	}
	if err != nil || !reflect.DeepEqual(got.InWords, want) {
		t.Errorf("ExplainKanji() = %+v, %v, want %v", got, err, want)
	}
}
