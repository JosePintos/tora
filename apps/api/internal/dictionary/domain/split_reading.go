package domain

import (
	"strings"
	"unicode/utf8"
)

// MaxSplitKanji is the most different kanji that a word may have to be split.
const MaxSplitKanji = 20

// Part is a kanji of a word and how it sounds there, in hiragana.
type Part struct {
	// Kanji is the kanji itself. For the repeat mark 々, the one that it repeats.
	Kanji   string
	Reading string
}

// SplitReading finds how each kanji of a word sounds in it, in the order of the
// writing. readings holds what the kanji dictionary knows, by kanji.
//
// ok is false when the word can't be split, or when two splits are equally good:
// it never guesses. A word without kanji has no parts, and that is ok.
func SplitReading(writing, reading string, readings map[string]Kanji) (parts []Part, ok bool) {
	sound, ok := kanaOnly(reading)
	if !ok {
		return nil, false
	}
	s := splitter{sound: []rune(sound), done: map[[2]int]split{}}
	if !s.readWriting(writing) {
		return nil, false
	}
	if s.kanjiPlaces == 1 {
		return s.leftover()
	}
	if !s.findCandidates(readings) {
		return nil, false
	}
	best := s.best(0, 0)
	if !best.found || best.tied {
		return nil, false
	}
	parts = make([]Part, 0, s.kanjiPlaces)
	from := 0
	for at, current := range s.places {
		next := s.best(at, from).next
		if current.kanji != "" {
			parts = append(parts, Part{Kanji: current.kanji, Reading: string(s.sound[from:next])})
		}
		from = next
	}
	return parts, true
}

// place is one character of the writing.
type place struct {
	// kanji is empty for kana.
	kanji string
	// sounds are the kana that a character other than a kanji may stand for.
	sounds []rune
	// candidates are the possible sounds of a kanji, each with its cost.
	candidates map[string]int
	// longest is the length of the longest candidate, in kana.
	longest int
}

// split is the cheapest way to match the writing and the reading from one
// position in each to their ends.
type split struct {
	found bool
	// tied is true if another way costs the same.
	tied bool
	cost int
	// next is where the sound of the first character ends in the reading.
	next int
}

type splitter struct {
	sound       []rune
	places      []place
	kanjiPlaces int
	// done remembers the result for each position, so a long word can't take
	// exponential time.
	done map[[2]int]split
}

// readWriting sorts the characters into kana and kanji. It returns false for a
// writing with anything else.
func (s *splitter) readWriting(writing string) bool {
	characters := []rune(writing)
	isPlace := func(i int) bool { return i >= 0 && i < len(characters) && isKanjiPlace(characters[i]) }
	different := map[string]bool{}
	for i, character := range characters {
		switch {
		case character == repeatMark:
			if !isPlace(i - 1) {
				return false
			}
			s.places = append(s.places, place{kanji: s.places[i-1].kanji})
			s.kanjiPlaces++
		case isKanjiPlace(character):
			s.places = append(s.places, place{kanji: string(character)})
			s.kanjiPlaces++
			different[string(character)] = true
		default:
			kana, ok := kanaOnly(string(character))
			if !ok {
				return false
			}
			sounds := []rune(kana)
			// The small ke of 一ヶ月 is a counter, and sounds like none of its kana.
			if strings.ContainsRune("ヶヵケ", character) && isPlace(i-1) && isPlace(i+1) {
				sounds = append(sounds, 'か', 'が', 'こ')
			}
			s.places = append(s.places, place{sounds: sounds})
		}
	}
	return len(different) <= MaxSplitKanji
}

// leftover gives the only kanji what the kana around it leave over.
func (s *splitter) leftover() ([]Part, bool) {
	start, end := 0, len(s.sound)
	if end < len(s.places) {
		return nil, false
	}
	at := 0
	for ; s.places[at].kanji == ""; at++ {
		if !s.places[at].matches(s.sound[start]) {
			return nil, false
		}
		start++
	}
	for i := len(s.places) - 1; i > at; i-- {
		if !s.places[i].matches(s.sound[end-1]) {
			return nil, false
		}
		end--
	}
	return []Part{{Kanji: s.places[at].kanji, Reading: string(s.sound[start:end])}}, true
}

func (p place) matches(kana rune) bool {
	return strings.ContainsRune(string(p.sounds), kana)
}

// findCandidates returns false if a kanji has no reading that could match.
func (s *splitter) findCandidates(readings map[string]Kanji) bool {
	for i := range s.places {
		if s.places[i].kanji == "" {
			continue
		}
		candidates := readings[s.places[i].kanji].candidates()
		if len(candidates) == 0 {
			return false
		}
		s.places[i].candidates = withSoundChanges(candidates, i == 0, i == len(s.places)-1)
		for sound := range s.places[i].candidates {
			s.places[i].longest = max(s.places[i].longest, utf8.RuneCountInString(sound))
		}
	}
	return true
}

func (s *splitter) best(at, from int) split {
	if at == len(s.places) {
		return split{found: from == len(s.sound)}
	}
	key := [2]int{at, from}
	if known, ok := s.done[key]; ok {
		return known
	}

	var result split
	consider := func(next, cost int) {
		rest := s.best(at+1, next)
		if !rest.found {
			return
		}
		cost += rest.cost
		switch {
		case !result.found || cost < result.cost:
			result = split{found: true, tied: rest.tied, cost: cost, next: next}
		case cost == result.cost:
			// Each candidate is a different text, so this is another split.
			result.tied = true
		}
	}
	current := s.places[at]
	if current.kanji == "" {
		if from < len(s.sound) && current.matches(s.sound[from]) {
			consider(from+1, 0)
		}
	} else {
		// No further than a candidate can reach. The reading of a card may have 1,000
		// kana, and trying all the rest of it at each position would take far too long.
		for next := from + 1; next <= min(len(s.sound), from+current.longest); next++ {
			if cost, ok := current.candidates[string(s.sound[from:next])]; ok {
				consider(next, cost)
			}
		}
	}
	s.done[key] = result
	return result
}

// candidates returns the ways that a kanji can sound by itself, in hiragana, with
// what each one costs. The names in the kanji dictionary aren't among them,
// because they would match words by chance.
func (k Kanji) candidates() map[string]int {
	found := map[string]int{}
	for _, listed := range k.listedReadings() {
		for sound, cost := range listed.sounds {
			addCandidate(found, sound, cost)
		}
	}
	return found
}

// listedReading is one reading of the kanji dictionary.
type listedReading struct {
	// base is the part that belongs to the kanji, in hiragana: た for た.べる.
	base string
	kun  bool
	// ending is true for a kun'yomi that only ends a word, such as -び.
	ending bool
	// sounds are the ways that this reading can sound by itself, with what each one
	// costs.
	sounds map[string]int
}

// listedReadings returns the readings in the order of the file, the on'yomi first.
func (k Kanji) listedReadings() []listedReading {
	listed := make([]listedReading, 0, len(k.On)+len(k.Kun))
	for _, on := range k.On {
		base := cleanReading(on)
		sounds := map[string]int{}
		addCandidate(sounds, base, 0)
		listed = append(listed, listedReading{base: base, sounds: sounds})
	}
	for _, kun := range k.Kun {
		stem, ending, hasEnding := strings.Cut(cleanReading(kun), ".")
		sounds := map[string]int{}
		addCandidate(sounds, stem, 0)
		if hasEnding {
			whole := stem + ending
			addCandidate(sounds, whole, 1)
			for _, noun := range nounForms(whole) {
				addCandidate(sounds, noun, 1)
			}
		}
		listed = append(listed, listedReading{base: stem, kun: true, ending: strings.HasPrefix(kun, "-"), sounds: sounds})
	}
	return listed
}

// addCandidate keeps the lowest cost for each text. The kanji dictionary lists
// some readings twice, such as て and て-.
func addCandidate(candidates map[string]int, text string, cost int) {
	if text == "" {
		return
	}
	if known, ok := candidates[text]; !ok || cost < known {
		candidates[text] = cost
	}
}

func cleanReading(text string) string {
	return strings.Map(toHiragana, strings.ReplaceAll(text, "-", ""))
}

// nounEndings turns the last kana of a verb into the one of its noun.
var nounEndings = map[rune]string{
	'う': "い", 'く': "き", 'ぐ': "ぎ", 'す': "し", 'ず': "じ", 'つ': "ち", 'づ': "ぢ",
	'ぬ': "に", 'ふ': "ひ", 'ぶ': "び", 'ぷ': "ぴ", 'む': "み", 'る': "り",
}

// nounForms returns the nouns that a verb can become: 込む makes 込み, and 受ける
// makes 受け. It returns none for a reading that doesn't end like a verb.
func nounForms(verb string) []string {
	last, size := utf8.DecodeLastRuneInString(verb)
	ending, ok := nounEndings[last]
	if !ok {
		return nil
	}
	stem := strings.TrimSuffix(verb, string(last))
	if len(verb) == size {
		return nil
	}
	forms := []string{stem + ending}
	before, _ := utf8.DecodeLastRuneInString(stem)
	if last == 'る' && strings.ContainsRune("いきぎしじちぢにひびぴみりえけげせぜてでねへべぺめれ", before) {
		forms = append(forms, stem)
	}
	return forms
}

var (
	voiced = map[rune][]rune{
		'か': {'が'}, 'き': {'ぎ'}, 'く': {'ぐ'}, 'け': {'げ'}, 'こ': {'ご'},
		'さ': {'ざ'}, 'し': {'じ'}, 'す': {'ず'}, 'せ': {'ぜ'}, 'そ': {'ぞ'},
		'た': {'だ'}, 'ち': {'ぢ'}, 'つ': {'づ'}, 'て': {'で'}, 'と': {'ど'},
		'は': {'ば', 'ぱ'}, 'ひ': {'び', 'ぴ'}, 'ふ': {'ぶ', 'ぷ'}, 'へ': {'べ', 'ぺ'}, 'ほ': {'ぼ', 'ぽ'},
	}
	// shortened are the last sounds that can become っ before another sound.
	shortened = "つちくき"
)

// withSoundChanges adds what a sound can become inside a word: かみ is がみ in
// 手紙, and がく is がっ in 学校. Each change costs one more.
func withSoundChanges(candidates map[string]int, first, last bool) map[string]int {
	changed := make(map[string]int, len(candidates))
	for text, cost := range candidates {
		starts := map[string]int{text: cost}
		if !first {
			sound, size := utf8.DecodeRuneInString(text)
			for _, other := range voiced[sound] {
				starts[string(other)+text[size:]] = cost + 1
			}
		}
		for start, startCost := range starts {
			addCandidate(changed, start, startCost)
			end, size := utf8.DecodeLastRuneInString(start)
			if !last && len(start) > size && strings.ContainsRune(shortened, end) {
				addCandidate(changed, start[:len(start)-size]+"っ", startCost+1)
			}
		}
	}
	return changed
}
