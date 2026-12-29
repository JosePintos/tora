package domain

import (
	"errors"
	"strings"
	"testing"
)

// covers: spec 0011 AC-12
func TestCleanStory(t *testing.T) {
	longest := strings.Repeat("あ", MaxStoryLength)
	for _, tt := range []struct {
		name, text, want string
		err              error
	}{
		{"keeps the lines inside", "a\n\nb", "a\n\nb", nil},
		{"trims Japanese spaces too", "\u3000 a \u3000\n", "a", nil},
		{"only spaces", " \u3000\n\t", "", nil},
		{"the longest, in characters and not bytes", longest, longest, nil},
		{"counts after trimming", "  " + longest + "\n", longest, nil},
		{"one character too many", longest + "a", "", ErrStoryTooLong},
		{"a null character inside", "a\x00b", "", ErrStoryCharacter},
		{"only a null character", "\x00", "", ErrStoryCharacter},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := CleanStory(tt.text); got != tt.want || !errors.Is(err, tt.err) {
				t.Errorf("CleanStory() = %q, %v, want %q, %v", got, err, tt.want, tt.err)
			}
		})
	}
}

// covers: spec 0011 AC-16
func TestNewSubject(t *testing.T) {
	text := func(s string) *string { return &s }
	for _, tt := range []struct {
		name    string
		reading *string
		want    Subject
		err     error
	}{
		{"no reading is the meaning", nil, Subject{Kanji: "紙"}, nil},
		{"a reading", text("かみ"), Subject{Kanji: "紙", Reading: "かみ"}, nil},
		{"an empty reading is not the meaning", text(""), Subject{}, ErrNoReading},
		{"a null character", text("か\x00み"), Subject{}, ErrReadingCharacter},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := NewSubject("紙", tt.reading); got != tt.want || !errors.Is(err, tt.err) {
				t.Errorf("NewSubject() = %+v, %v, want %+v, %v", got, err, tt.want, tt.err)
			}
		})
	}
}
