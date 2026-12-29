package domain

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// covers: spec 0012 AC-6, AC-8
func TestPage_AddLearned(t *testing.T) {
	card := uuid.New()
	for _, tt := range []struct {
		name     string
		owned    map[string]OwnedKanji
		inReview map[uuid.UUID]bool
		want     bool
	}{
		{"a kanji that never had a card", nil, nil, false},
		{"I know it", map[string]OwnedKanji{"世": {}}, nil, true},
		{"a card that is new, in learning or in relearning", map[string]OwnedKanji{"世": {CardID: &card}}, nil, false},
		{"a card in review", map[string]OwnedKanji{"世": {CardID: &card}}, map[uuid.UUID]bool{card: true}, true},
		{"only another card in review", map[string]OwnedKanji{"世": {CardID: &card}}, map[uuid.UUID]bool{uuid.New(): true}, false},
		{"only another kanji known", map[string]OwnedKanji{"間": {}}, nil, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			page := &Page{Kanji: []Kanji{{Literal: "世"}}}
			page.AddLearned(tt.owned, tt.inReview)
			if got := page.Kanji[0].Learned; got != tt.want {
				t.Errorf("Learned = %v, want %v", got, tt.want)
			}
		})
	}
}

// Each kanji of a word follows its own card, wherever it stands in the front.
//
// covers: spec 0012 AC-3, AC-6
func TestPage_AddLearned_EachKanjiOnItsOwn(t *testing.T) {
	inReview, forgotten := uuid.New(), uuid.New()
	page := &Page{Kanji: []Kanji{{Literal: "一"}, {Literal: "期"}, {Literal: "会"}, {Literal: "社"}}}

	page.AddLearned(map[string]OwnedKanji{
		"期": {CardID: &inReview}, "会": {CardID: &forgotten}, "社": {},
	}, map[uuid.UUID]bool{inReview: true})

	want := map[string]bool{"一": false, "期": true, "会": false, "社": true}
	for _, kanji := range page.Kanji {
		if kanji.Learned != want[kanji.Literal] {
			t.Errorf("%s: Learned = %v, want %v", kanji.Literal, kanji.Learned, want[kanji.Literal])
		}
	}
	if got := page.Literals(); !slices.Equal(got, []string{"一", "期", "会", "社"}) {
		t.Errorf("Literals() = %v, want the order of the front", got)
	}
}
