package domain

import (
	"errors"
	"testing"
)

// covers: spec 0008 AC-2
func TestSearchKey(t *testing.T) {
	for _, tt := range []struct{ name, text, want string }{
		{"hiragana", "たべる", "たべる"},
		{"katakana", "タベル", "たべる"},
		{"half width katakana", "ﾀﾍﾞﾙ", "たべる"},
		{"spaces, also the wide one", " た べ　る ", "たべる"},
		{"kanji stay", "食べる", "食べる"},
		{"the long vowel mark stays", "コーヒー", "こーひー"},
		{"wide letters and upper case", "ＣＤ", "cd"},
		{"repetition marks", "ヽヾ", "ゝゞ"},
		{"the ends of the katakana range", "ァヶ", "ぁゖ"},
		{"only spaces", " 　", ""},
		{"wildcards are ordinary text", "%_", "%_"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SearchKey(tt.text)
			if err != nil || got != tt.want {
				t.Errorf("SearchKey(%q) = %q, %v, want %q", tt.text, got, err, tt.want)
			}
		})
	}
}

func TestSearchKey_RefusesWhatPostgresCannotStore(t *testing.T) {
	for name, text := range map[string]string{
		"null":              "た\x00べる",
		"line break":        "た\nべる",
		"delete":            "た\x7f",
		"not valid as text": "た\xff",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := SearchKey(text); !errors.Is(err, ErrBadSearch) {
				t.Errorf("SearchKey() error = %v, want %v", err, ErrBadSearch)
			}
		})
	}
}
