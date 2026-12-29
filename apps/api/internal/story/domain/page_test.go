package domain

import "testing"

// covers: spec 0011 AC-16
func TestCard_HasKanji(t *testing.T) {
	card := Card{Front: "時々食べるABC"}
	for _, tt := range []struct {
		name, text string
		want       bool
	}{
		{"a kanji of the front", "食", true},
		{"a kanji that isn't there", "紙", false},
		{"the repeat mark, which stands for another kanji", "々", false},
		{"kana of the front", "べ", false},
		{"a letter of the front", "A", false},
		{"two characters of the front", "時々", false},
		{"nothing", "", false},
		{"half a character", "食"[:1], false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := card.HasKanji(tt.text); got != tt.want {
				t.Errorf("HasKanji(%q) = %v, want %v", tt.text, got, tt.want)
			}
		})
	}
}

// A story may be saved only where the page has a place for it.
//
// covers: spec 0011 AC-8, AC-16
func TestPage_Has(t *testing.T) {
	newPage := func() *Page {
		return &Page{Kanji: []Kanji{
			{Literal: "時", Readings: []Reading{{Base: "じ", Sounds: []string{"じ"}}}},
			{Literal: "間", Readings: []Reading{{Base: "かん", Sounds: []string{"かん"}}}},
		}}
	}
	stories := map[Subject]string{{Kanji: "間", Reading: "けん"}: "world"}

	word, kanjiCard := newPage(), newPage()
	word.AddStories(Card{}, stories)
	kanjiCard.AddStories(Card{IsKanjiCard: true}, stories)

	for _, tt := range []struct {
		name            string
		subject         Subject
		word, kanjiCard bool
	}{
		{"a meaning", Subject{Kanji: "間"}, true, true},
		{"a reading of the front", Subject{Kanji: "間", Reading: "かん"}, true, true},
		{"a reading of the other kanji", Subject{Kanji: "間", Reading: "じ"}, false, false},
		{"a reading with a story, that the front doesn't use", Subject{Kanji: "間", Reading: "けん"}, false, true},
		{"the same reading under another kanji", Subject{Kanji: "時", Reading: "けん"}, false, false},
		{"another kanji", Subject{Kanji: "紙"}, false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := word.Has(tt.subject); got != tt.word {
				t.Errorf("on a word: Has() = %v, want %v", got, tt.word)
			}
			if got := kanjiCard.Has(tt.subject); got != tt.kanjiCard {
				t.Errorf("on a kanji card: Has() = %v, want %v", got, tt.kanjiCard)
			}
		})
	}
}
