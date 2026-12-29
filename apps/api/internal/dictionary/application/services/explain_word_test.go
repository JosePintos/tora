package services

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
)

var kanjiDate = time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)

// explainer has kanji data when date is given.
func explainer(date *time.Time) *DictionaryService {
	data := map[string]domain.Kanji{
		"世": {On: []string{"セイ", "セ"}, Kun: []string{"よ"}, Meanings: []string{"generation", "world", "society", "public"}},
		"間": {On: []string{"カン", "ケン"}, Kun: []string{"あいだ", "ま"}, Meanings: []string{"interval"}},
		"人": {On: []string{"ジン", "ニン"}, Kun: []string{"ひと", "-り"}},
		"今": {On: []string{"コン"}, Kun: []string{"いま"}, Meanings: []string{"now"}},
		"日": {On: []string{"ニチ", "ジツ"}, Kun: []string{"ひ", "-び", "-か"}, Meanings: []string{"day"}},
		"曜": {On: []string{"ヨウ"}},
		"食": {Kun: []string{"た.べる"}},
	}
	return NewDictionaryService(&mockRepository{FindKanjiFn: func(_ context.Context, literals []string) (*time.Time, map[string]domain.Kanji, error) {
		if date == nil {
			return nil, nil, nil
		}
		found := map[string]domain.Kanji{}
		for _, literal := range literals {
			if kanji, ok := data[literal]; ok {
				found[literal] = kanji
			}
		}
		return date, found, nil
	}})
}

// describe writes each kanji as 日[にち=にち ひ=び], with every base and its sounds.
func describe(explanation *WordExplanation) string {
	var kanji []string
	for _, k := range explanation.Kanji {
		var readings []string
		for _, r := range k.Readings {
			readings = append(readings, r.Base+"="+strings.Join(r.Sounds, "+"))
		}
		kanji = append(kanji, k.Literal+"["+strings.Join(readings, " ")+"]")
	}
	return strings.Join(kanji, " ")
}

// covers: spec 0011 AC-2, AC-4, AC-5
func TestExplainWord(t *testing.T) {
	part := func(kanji, reading string) domain.Part { return domain.Part{Kanji: kanji, Reading: reading} }
	many := strings.Repeat("か", MaxBaseReadingLength)
	for _, tt := range []struct {
		name, front, reading string
		known                []domain.Part
		want                 string
	}{
		{"split", "世間", "せけん", nil, "世[せ=せ] 間[けん=けん]"},
		{"a typed reading in half width", "世間", "ｾｹﾝ", nil, "世[せ=せ] 間[けん=けん]"},
		{"two readings of one kanji", "日曜日", "にちようび", nil, "日[にち=にち ひ=び] 曜[よう=よう]"},
		{"two sounds of one reading", "人々", "ひとびと", nil, "人[ひと=ひと+びと]"},
		{"the same sound twice", "日日", "ひひ", nil, "日[ひ=ひ]"},
		{"stored sounds win over the split", "世間", "せけん", []domain.Part{part("世", "よ"), part("間", "マ")}, "世[よ=よ] 間[ま=ま]"},
		{"only one is stored", "世間", "せけん", []domain.Part{part("世", "よ")}, "世[よ=よ] 間[けん=けん]"},
		{"a stored sound with a comma", "世間", "せけん", []domain.Part{part("世", "せ、よ")}, "世[] 間[けん=けん]"},
		{"can't be split", "今日", "きょう", nil, "今[] 日[]"},
		{"no reading", "世間", "", nil, "世[] 間[]"},
		{"kana", "カップ", "カップ", nil, ""},
		{"a kanji that the data lacks", "鬱", "うつ", nil, "鬱[うつ=うつ]"},
		{"an ending", "食べる", "たべる", nil, "食[た=た]"},
		{"the longest base", "鬱", many, nil, "鬱[" + many + "=" + many + "]"},
		{"a base that is too long", "鬱", many + "か", nil, "鬱[]"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := explainer(&kanjiDate).ExplainWord(context.Background(), tt.front, tt.reading, tt.known)
			if err != nil || got.KanjiSourceDate != &kanjiDate {
				t.Fatalf("ExplainWord() = %+v, %v", got, err)
			}
			if describe(got) != tt.want {
				t.Errorf("got %s, want %s", describe(got), tt.want)
			}
		})
	}
}

// covers: spec 0011 AC-9, AC-18
func TestExplainWord_Meanings(t *testing.T) {
	got, err := explainer(&kanjiDate).ExplainWord(context.Background(), "世間", "", nil)
	if err != nil || !slices.Equal(got.Kanji[0].Meanings, []string{"generation", "world", "society"}) {
		t.Errorf("got %+v, %v, want the first three meanings", got, err)
	}

	without, err := explainer(nil).ExplainWord(context.Background(), "世間", "せけん", []domain.Part{{Kanji: "世", Reading: "せ"}})
	if err != nil || without.KanjiSourceDate != nil || describe(without) != "世[] 間[]" || without.Kanji[0].Meanings != nil {
		t.Errorf("without kanji data: got %+v, %v, want only the kanji", without, err)
	}
}

// covers: spec 0011 AC-7
func TestExplainWord_TooManyKanji(t *testing.T) {
	var front strings.Builder
	for i := range domain.MaxSplitKanji {
		fmt.Fprint(&front, string(rune('一'+i)))
	}
	for text, want := range map[string]int{front.String(): 20, front.String() + "一": 20, front.String() + "人": 0} {
		got, err := explainer(&kanjiDate).ExplainWord(context.Background(), text, "", nil)
		if err != nil || len(got.Kanji) != want {
			t.Errorf("%s: got %d kanji, %v, want %d", text, len(got.Kanji), err, want)
		}
	}
}

func TestExplainWord_Failure(t *testing.T) {
	errDatabase := errors.New("connection refused")
	service := NewDictionaryService(&mockRepository{FindKanjiFn: func(context.Context, []string) (*time.Time, map[string]domain.Kanji, error) {
		return nil, nil, errDatabase
	}})
	if got, err := service.ExplainWord(context.Background(), "世間", "", nil); got != nil || !errors.Is(err, errDatabase) {
		t.Errorf("ExplainWord() = %v, %v, want %v", got, err, errDatabase)
	}
}
