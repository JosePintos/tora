package domain

import (
	"slices"
	"testing"
)

// The repeat mark is a place with a kanji, but never a kanji of its own.
//
// covers: spec 0010 AC-4
func TestKanjiOfAText(t *testing.T) {
	for _, tt := range []struct {
		text   string
		kanji  []string
		places int
	}{
		{"", nil, 0},
		{"カップ", nil, 0},
		{"食べる", []string{"食"}, 1},
		{"人々", []string{"人"}, 2},
		{"日曜日", []string{"日", "曜"}, 3},
		{"ＣＤ化", []string{"化"}, 1},
	} {
		if got := KanjiIn(tt.text); !slices.Equal(got, tt.kanji) {
			t.Errorf("KanjiIn(%q) = %v, want %v", tt.text, got, tt.kanji)
		}
		if got := CountKanjiPlaces(tt.text); got != tt.places {
			t.Errorf("CountKanjiPlaces(%q) = %d, want %d", tt.text, got, tt.places)
		}
	}
}

// covers: spec 0010 AC-1, AC-6
func TestFirstMeanings(t *testing.T) {
	for _, tt := range []struct{ meanings, want []string }{
		{nil, nil},
		{[]string{"a", "b", "c"}, []string{"a", "b", "c"}},
		{[]string{"a", "b", "c", "d"}, []string{"a", "b", "c"}},
	} {
		if got := (Kanji{Meanings: tt.meanings}).FirstMeanings(); !slices.Equal(got, tt.want) {
			t.Errorf("FirstMeanings() of %v = %v, want %v", tt.meanings, got, tt.want)
		}
	}
}

// covers: spec 0013 AC-1, AC-4
func TestReadingTexts(t *testing.T) {
	kanji := Kanji{
		On:  []string{"カン", "ケン", "カン"},
		Kun: []string{"た.べる", "-び", "て", "て-", "-づ.ける", "た.べる"},
	}
	if got, want := kanji.OnTexts(), []string{"カン", "ケン"}; !slices.Equal(got, want) {
		t.Errorf("OnTexts() = %v, want %v", got, want)
	}
	if got, want := kanji.KunTexts(), []string{"た(べる)", "び", "て", "づ(ける)"}; !slices.Equal(got, want) {
		t.Errorf("KunTexts() = %v, want %v", got, want)
	}
	if got, want := kanji.BaseReadings(), []string{"かん", "けん", "た", "び", "て", "づ"}; !slices.Equal(got, want) {
		t.Errorf("BaseReadings() = %v, want %v", got, want)
	}
	if got := (Kanji{}).KunTexts(); len(got) != 0 {
		t.Errorf("without readings: %v, want none", got)
	}
}

// covers: spec 0010 AC-17. The check must split the reading that a card would get.
func TestFirstReading(t *testing.T) {
	entry := &Entry{Readings: []Reading{
		{Text: "まちがい", SearchOnly: true},
		{Text: "だけ", NoWriting: true},
		{Text: "せかい", OnlyWritings: []string{"世界"}},
		{Text: "せけん"},
	}}
	for writing, want := range map[string]string{"世界": "せかい", "世間": "せけん"} {
		if got, ok := entry.FirstReading(Writing{Text: writing}); !ok || got != want {
			t.Errorf("FirstReading(%s) = %q, %v, want %q", writing, got, ok, want)
		}
	}
	entry.Readings = entry.Readings[:3]
	if got, ok := entry.FirstReading(Writing{Text: "世間"}); ok || got != "" {
		t.Errorf("FirstReading() = %q, %v, want none", got, ok)
	}
}
