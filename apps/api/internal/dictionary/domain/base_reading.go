package domain

import (
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// BaseReading answers which reading of the dictionary a sound of the kanji comes
// from, in hiragana: かみ for the がみ of 手紙, and た for the た of 食べる. A sound
// that no reading explains is its own base.
//
// It allows every change of sound, because it doesn't know the place in the word. The
// reading that explains the sound at the lowest cost wins, and then the one that comes
// first in the file.
func BaseReading(kanji Kanji, sound string) string {
	sound = strings.Map(toHiragana, sound)
	listed := kanji.listedReadings()
	best, lowest := -1, 0
	for i, reading := range listed {
		cost, ok := withSoundChanges(reading.sounds, false, false)[sound]
		if ok && (best < 0 || cost < lowest) {
			best, lowest = i, cost
		}
	}
	if best < 0 {
		return sound
	}
	if !listed[best].ending {
		return listed[best].base
	}
	// 日 has both ひ and -び. They are one reading, or 日曜日 would have a story for び.
	for _, other := range listed {
		if other.kun && isVoicedForm(listed[best].base, other.base) {
			return other.base
		}
	}
	return listed[best].base
}

// isVoicedForm tells whether text is original with a voiced first sound: び for ひ.
func isVoicedForm(text, original string) bool {
	first, size := utf8.DecodeRuneInString(original)
	for _, other := range voiced[first] {
		if text == string(other)+original[size:] {
			return true
		}
	}
	return false
}

// KanaSound writes a sound in hiragana, also one in katakana of half width. It returns
// false for a text with anything but kana.
func KanaSound(text string) (string, bool) {
	return kanaOnly(norm.NFKC.String(text))
}
