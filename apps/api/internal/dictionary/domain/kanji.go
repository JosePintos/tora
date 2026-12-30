package domain

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxMeanings is how many meanings of a kanji are offered for a card.
const MaxMeanings = 3

// repeatMark stands for the kanji before it, as in 人々.
const repeatMark = '々'

// Kanji is one character of the kanji dictionary, with its texts as they are in
// the file.
type Kanji struct {
	Literal string
	// On holds the readings that came from Chinese, in katakana.
	On []string
	// Kun holds the Japanese readings, in hiragana. A dot comes before the part
	// that is written in kana (はな.し), and a dash marks where other text joins.
	Kun []string
	// Meanings are in English. Some kanji have none.
	Meanings []string
}

// FirstMeanings returns the meanings to offer for a card, at most MaxMeanings.
func (k Kanji) FirstMeanings() []string {
	return k.Meanings[:min(len(k.Meanings), MaxMeanings)]
}

// OnTexts returns the on'yomi to show, in katakana as in the file, each one once.
func (k Kanji) OnTexts() []string { return readingTexts(k.On) }

// KunTexts returns the kun'yomi to show, each one once. The part that is written in kana
// is in brackets: た(べる).
func (k Kanji) KunTexts() []string { return readingTexts(k.Kun) }

// readingTexts leaves out the repeats that appear without the dashes, such as て and て-.
func readingTexts(readings []string) []string {
	var texts []string
	for _, reading := range readings {
		text, ending, hasEnding := strings.Cut(strings.ReplaceAll(reading, "-", ""), ".")
		if hasEnding {
			text += "(" + ending + ")"
		}
		if text != "" && !slices.Contains(texts, text) {
			texts = append(texts, text)
		}
	}
	return texts
}

// BaseReadings returns the different readings that BaseReading can choose from, in
// hiragana and in the order of the file.
func (k Kanji) BaseReadings() []string {
	var bases []string
	for _, listed := range k.listedReadings() {
		if listed.base != "" && !slices.Contains(bases, listed.base) {
			bases = append(bases, listed.base)
		}
	}
	return bases
}

// IsKanji reports whether the text is exactly one kanji. The repeat mark isn't
// one, because it only stands for another.
func IsKanji(text string) bool {
	r, size := utf8.DecodeRuneInString(text)
	return size > 0 && size == len(text) && r != repeatMark && isKanjiPlace(r)
}

// KanjiIn returns the different kanji of a text, in the order they first appear.
func KanjiIn(text string) []string {
	var found []string
	seen := map[rune]bool{}
	for _, r := range text {
		if isKanjiPlace(r) && r != repeatMark && !seen[r] {
			seen[r] = true
			found = append(found, string(r))
		}
	}
	return found
}

// CountKanjiPlaces counts the characters of a text that stand for a kanji, the
// repeat mark included.
func CountKanjiPlaces(text string) int {
	count := 0
	for _, r := range text {
		if isKanjiPlace(r) {
			count++
		}
	}
	return count
}

// isKanjiPlace also accepts the repeat mark, which Unicode counts as Han.
func isKanjiPlace(r rune) bool { return unicode.Is(unicode.Han, r) }

// kanaOnly turns katakana into hiragana, and reports whether nothing but kana is
// left.
func kanaOnly(text string) (string, bool) {
	text = strings.Map(toHiragana, text)
	return text, text != "" && allKana(text)
}
