package domain

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// covers: spec 0013 AC-9
func TestCheckOneKanji(t *testing.T) {
	if err := CheckOneKanji("間"); err != nil {
		t.Errorf("間: %v, want no error", err)
	}
	for _, text := range []string{"", "ま", "マ", "abc", "A", "々", "時間", "間 ", "間"[:1]} {
		if err := CheckOneKanji(text); !errors.Is(err, ErrNotOneKanji) {
			t.Errorf("%q: %v, want %v", text, err, ErrNotOneKanji)
		}
	}
}

// describeGroups writes each group as けん(story): 人間=げん 世間=けん, and then the others.
func describeGroups(page *KanjiPage) []string {
	line := func(title string, words []WordInGroup) string {
		for _, word := range words {
			title += " " + word.Front + "=" + strings.Join(word.Sounds, "+")
		}
		return title
	}
	var lines []string
	for _, group := range page.Readings {
		lines = append(lines, line(group.Base+"("+group.Story+"):", group.Words))
	}
	return append(lines, line("other:", page.OtherWords))
}

// covers: spec 0013 AC-3, AC-4, AC-5, AC-7
func TestNewKanjiPage_Groups(t *testing.T) {
	type word struct {
		front    string
		readings []Reading
	}
	in := func(front string, readings ...Reading) word { return word{front, readings} }
	as := func(base string, sounds ...string) Reading { return Reading{Base: base, Sounds: sounds} }
	for _, tt := range []struct {
		name    string
		words   []word
		stories map[string]string
		want    []string
	}{
		{"no words", nil, nil, []string{"other:"}},
		{
			"the most words first, and the newest word first in each",
			[]word{in("時間", as("かん", "かん")), in("人間", as("けん", "げん")), in("世間", as("けん", "けん"))},
			nil,
			[]string{"けん(): 人間=げん 世間=けん", "かん(): 時間=かん", "other:"},
		},
		{
			"ties follow the dictionary, and then the kana",
			[]word{in("a", as("わ", "わ")), in("b", as("ま", "ま")), in("c", as("あ", "あ")), in("d", as("かん", "かん"))},
			nil,
			[]string{"かん(): d=かん", "ま(): b=ま", "あ(): c=あ", "わ(): a=わ", "other:"},
		},
		{
			"a word with two readings is under both",
			[]word{in("間間", as("かん", "かん"), as("ま", "ま"))},
			nil,
			[]string{"かん(): 間間=かん", "ま(): 間間=ま", "other:"},
		},
		{
			"a reading that only has a story comes after those with words",
			[]word{in("間", as("ま", "ま"))},
			map[string]string{"かん": "time", "ま": "a room", "": "a gate"},
			[]string{"ま(a room): 間=ま", "かん(time):", "other:"},
		},
		{
			"words that nobody can tell",
			[]word{in("今間"), in("世間", as("けん", "けん")), in("昨間")},
			nil,
			[]string{"けん(): 世間=けん", "other: 今間= 昨間="},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			facts := KanjiFacts{BaseReadings: []string{"かん", "けん", "あいだ", "ま"}}
			var words WordsWithKanji
			for _, word := range tt.words {
				words.Words = append(words.Words, Word{Front: word.front})
				facts.InWords = append(facts.InWords, word.readings)
			}
			stories := map[Subject]string{{Kanji: "時", Reading: "じ"}: "must never show"}
			for reading, story := range tt.stories {
				stories[Subject{Kanji: "間", Reading: reading}] = story
			}

			page := NewKanjiPage("間", words, facts, stories, nil, nil)

			if got := describeGroups(page); !slices.Equal(got, tt.want) {
				t.Errorf("got  %v\nwant %v", got, tt.want)
			}
			if page.MeaningStory != tt.stories[""] {
				t.Errorf("the meaning has the story %q, want %q", page.MeaningStory, tt.stories[""])
			}
		})
	}
}

// covers: spec 0013 AC-8, AC-11
func TestProgress(t *testing.T) {
	card := uuid.New()
	for _, tt := range []struct {
		name     string
		owned    map[string]OwnedKanji
		inReview map[uuid.UUID]bool
		want     Progress
		wantCard *uuid.UUID
	}{
		{"never had a card", map[string]OwnedKanji{"世": {}}, nil, ProgressNoCard, nil},
		{"I know it", map[string]OwnedKanji{"間": {}}, nil, ProgressLearned, nil},
		{"in review", map[string]OwnedKanji{"間": {CardID: &card}}, map[uuid.UUID]bool{card: true}, ProgressLearned, &card},
		{"any other state", map[string]OwnedKanji{"間": {CardID: &card}}, map[uuid.UUID]bool{uuid.New(): true}, ProgressLearning, &card},
	} {
		t.Run(tt.name, func(t *testing.T) {
			page := NewKanjiPage("間", WordsWithKanji{}, KanjiFacts{}, nil, tt.owned, tt.inReview)
			if page.Progress != tt.want || page.KanjiCardID != tt.wantCard {
				t.Errorf("page: progress %v with the card %v, want %v with %v", page.Progress, page.KanjiCardID, tt.want, tt.wantCard)
			}
			list := NewKanjiList(KanjiInUse{Counts: []KanjiCount{{"間", 1}}, Owned: tt.owned}, tt.inReview)
			if got := list.Kanji[0]; got.Literal != "間" || got.Progress != tt.want {
				t.Errorf("list: %+v, want progress %v", got, tt.want)
			}
		})
	}
}

// covers: spec 0013 AC-11, AC-12, AC-16
func TestNewKanjiList(t *testing.T) {
	card := uuid.New()
	list := NewKanjiList(KanjiInUse{
		Counts: []KanjiCount{{"世", 1}, {"間", 3}, {"時", 1}, {"人", 3}},
		Owned:  map[string]OwnedKanji{"間": {CardID: &card}, "水": {}, "山": {CardID: &card}, "火": {}},
	}, nil)
	date := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	list.AddMeanings(&date, map[string]string{"間": "interval"})

	want := []ListedKanji{
		{"間", "interval", 3, ProgressLearning},
		{"人", "", 3, ProgressNoCard},
		{"世", "", 1, ProgressNoCard},
		{"時", "", 1, ProgressNoCard},
		{"山", "", 0, ProgressLearning},
		{"水", "", 0, ProgressLearned},
		{"火", "", 0, ProgressLearned},
	}
	if !slices.Equal(list.Kanji, want) || list.KanjiSourceDate != &date {
		t.Errorf("got  %+v\nwant %+v", list.Kanji, want)
	}
	if got := list.Literals(); !slices.Equal(got, []string{"間", "人", "世", "時", "山", "水", "火"}) {
		t.Errorf("Literals() = %v", got)
	}
}
