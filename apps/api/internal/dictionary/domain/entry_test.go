package domain

import (
	"fmt"
	"slices"
	"testing"
)

// covers: spec 0008 AC-16
func TestTerms(t *testing.T) {
	entry := &Entry{
		Writings: []Writing{{Text: "ネコ"}, {Text: "猫", Common: true}, {Text: "\x00"}},
		Readings: []Reading{{Text: "ねこ", Common: true}, {Text: " "}},
	}

	terms, skipped := entry.Terms()

	// ネコ and ねこ share a key, which is common because one of them is.
	if want := []Term{{"ねこ", true}, {"猫", true}}; !slices.Equal(terms, want) {
		t.Errorf("terms = %v, want %v", terms, want)
	}
	if skipped != 2 {
		t.Errorf("skipped = %d, want 2", skipped)
	}
}

func fronts(forms []Form) []string {
	var result []string
	for _, form := range forms {
		text := form.Front
		if form.Reading != "" {
			text += "/" + form.Reading
		}
		result = append(result, text)
	}
	return result
}

// covers: spec 0008 AC-8, AC-9
func TestForms(t *testing.T) {
	thanks := &Entry{
		Writings: []Writing{{Text: "有難う"}, {Text: "有り難う"}, {Text: "有りがとう", SearchOnly: true}},
		Readings: []Reading{{Text: "ありがとう", Common: true}},
		Meanings: []Meaning{{UsuallyKana: true}},
	}
	tomorrow := &Entry{
		Writings: []Writing{{Text: "明日", Common: true}},
		Readings: []Reading{{Text: "あした", Common: true}, {Text: "あす", Common: true}, {Text: "みょうにち", Common: true}},
		Meanings: []Meaning{{}, {UsuallyKana: true}},
	}
	month := &Entry{
		Writings: []Writing{{Text: "一月", Common: true}, {Text: "ひと月"}},
		Readings: []Reading{{Text: "ひとつき", Common: true}, {Text: "いちげつ", OnlyWritings: []string{"一月"}}},
		Meanings: []Meaning{{}},
	}
	potato := &Entry{
		Writings: []Writing{{Text: "ジャガ薯", Demoted: true}, {Text: "じゃが薯"}, {Text: "じゃが芋", Common: true}},
		Readings: []Reading{{Text: "じゃがいも", Common: true}, {Text: "ジャガイモ", NoWriting: true}},
		Meanings: []Meaning{{}},
	}

	for _, tt := range []struct {
		name  string
		entry *Entry
		key   string
		want  []string
	}{
		{"usually kana, found by reading", thanks, "ありがとう", []string{"ありがとう", "有難う/ありがとう", "有り難う/ありがとう"}},
		{"the writing you typed beats usually kana", thanks, "有り難う", []string{"有り難う/ありがとう", "ありがとう", "有難う/ありがとう"}},
		{"a search only writing finds the word but isn't offered", thanks, "有りがとう", []string{"ありがとう", "有難う/ありがとう", "有り難う/ありがとう"}},
		{"the reading you typed", tomorrow, "あす", []string{"明日/あす", "明日/あした", "明日/みょうにち", "あす", "あした", "みょうにち"}},
		{"only part of a word", tomorrow, "あ", []string{"明日/あした", "明日/あす", "明日/みょうにち", "あした", "あす", "みょうにち"}},
		{"a reading for one writing never joins another", month, "いちげつ", []string{"一月/いちげつ", "一月/ひとつき", "ひと月/ひとつき", "いちげつ", "ひとつき"}},
		{"common, ordinary, then demoted, and a reading without writing", potato, "じゃが", []string{"じゃが芋/じゃがいも", "じゃが薯/じゃがいも", "ジャガ薯/じゃがいも", "じゃがいも", "ジャガイモ"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := fronts(tt.entry.Forms(tt.key)); !slices.Equal(got, tt.want) {
				t.Errorf("Forms(%q) =\n%v, want\n%v", tt.key, got, tt.want)
			}
		})
	}
}

// covers: spec 0008 AC-10
func TestUsualFronts(t *testing.T) {
	writings := []Writing{{Text: "有り難う"}, {Text: "有難う", Demoted: true}, {Text: "有りがとう", SearchOnly: true}}
	readings := []Reading{{Text: "ありがとう"}, {Text: "ありがと", SearchOnly: true}}

	for _, tt := range []struct {
		name  string
		entry Entry
		want  []string
	}{
		{"usually written with kanji", Entry{Writings: writings, Readings: readings, Meanings: []Meaning{{}}}, []string{"有り難う", "有難う"}},
		{
			"usually in kana for a later meaning",
			Entry{Writings: writings, Readings: readings, Meanings: []Meaning{{}, {UsuallyKana: true}}},
			[]string{"有り難う", "有難う", "ありがとう"},
		},
		{"no writing", Entry{Readings: readings, Meanings: []Meaning{{}}}, []string{"ありがとう"}},
		{"only a writing for searching", Entry{Writings: writings[2:], Readings: readings, Meanings: []Meaning{{}}}, []string{"ありがとう"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.entry.UsualFronts(); !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestForms_NotesAndLimit(t *testing.T) {
	entry := &Entry{
		Writings: []Writing{{Text: "御前", Notes: []string{"rare kanji", "both"}}},
		Readings: []Reading{{Text: "おまえ", Common: true, Notes: []string{"both", "rare kana"}}},
	}
	forms := entry.Forms("おまえ")
	if want := []string{"rare kanji", "both", "rare kana"}; !slices.Equal(forms[0].Notes, want) {
		t.Errorf("notes = %v, want %v", forms[0].Notes, want)
	}
	// The flag of the writing, or of the reading for a front in kana.
	if forms[0].Common || !forms[1].Common {
		t.Errorf("common = %v, %v, want false, true", forms[0].Common, forms[1].Common)
	}

	for i := range 20 {
		entry.Readings = append(entry.Readings, Reading{Text: fmt.Sprint("よみ", i)})
	}
	if got := len(entry.Forms("おまえ")); got != MaxForms {
		t.Errorf("got %d forms, want %d", got, MaxForms)
	}
}

// covers: spec 0008 AC-9. A misspelled reading finds the word, but must never end
// up on a card, alone or next to a writing.
func TestForms_NeverOffersASearchOnlyReading(t *testing.T) {
	entry := &Entry{
		Writings: []Writing{{Text: "雰囲気", Common: true}},
		Readings: []Reading{{Text: "ふんいき", Common: true}, {Text: "ふいんき", SearchOnly: true}},
		Meanings: []Meaning{{}},
	}

	got := fronts(entry.Forms("ふいんき"))

	if want := []string{"雰囲気/ふんいき", "ふんいき"}; !slices.Equal(got, want) {
		t.Errorf("Forms() = %v, want %v", got, want)
	}
}
