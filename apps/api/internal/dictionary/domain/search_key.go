package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/JosePintos/tora/apps/api/internal/apperror"
	"golang.org/x/text/unicode/norm"
)

// MaxSearchLength is the most characters that the key of a search may have. No
// word is that long, so a longer text can only be a mistake.
const MaxSearchLength = 100

var (
	ErrEmptySearch = apperror.New(apperror.Invalid, "type a word to search for")
	ErrBadSearch   = apperror.New(apperror.Invalid, "search text must be up to 100 characters, without control characters")
)

// SearchKey makes texts comparable: different ways to type the same word get the
// same key. It is the only function that makes one, for the words in the
// dictionary and for what a user types, so the two can't drift apart.
//
// It refuses control characters, because Postgres can't store the null character.
// It has no rule about length: only a search has one.
func SearchKey(text string) (string, error) {
	if !utf8.ValidString(text) || strings.ContainsFunc(text, unicode.IsControl) {
		return "", ErrBadSearch
	}
	// Joins full and half width: ﾀﾍﾞﾙ and タベル, ＣＤ and CD.
	text = strings.ToLower(norm.NFKC.String(text))
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return toHiragana(r)
	}, text), nil
}

// katakanaOffset is how far each katakana is from its hiragana in Unicode.
const katakanaOffset = 0x60

// toHiragana leaves the long vowel mark ー as it is, like searchKey in the web
// client.
func toHiragana(r rune) rune {
	if r >= 'ァ' && r <= 'ヶ' || r == 'ヽ' || r == 'ヾ' {
		return r - katakanaOffset
	}
	return r
}

// allKana reports whether a key holds nothing but kana. Katakana is already
// hiragana in a key, except for a few old letters that have none.
func allKana(key string) bool {
	return !strings.ContainsFunc(key, func(r rune) bool {
		return !unicode.In(r, unicode.Hiragana, unicode.Katakana) && r != 'ー'
	})
}
