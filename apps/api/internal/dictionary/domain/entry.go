// Package domain holds the rules of the dictionary: what an entry is, how a word
// is found, and how to write it on a card. It knows nothing about users, decks
// or cards.
package domain

// Entry is one word of the dictionary: the ways to write it, the ways to read
// it, and what it means.
type Entry struct {
	// ID is the dictionary's own number for the word, which stays the same from
	// one version of the data to the next.
	ID       int32
	Writings []Writing
	Readings []Reading
	Meanings []Meaning
}

// Writing is one way to write a word that isn't only kana.
type Writing struct {
	Text   string
	Common bool
	// Notes say when this writing is unusual, in plain English.
	Notes []string
	// SearchOnly marks a misspelling, or a form so rare that it is there only so
	// people can find the word. Never suggest it.
	SearchOnly bool
	// Demoted marks a rare, outdated or irregular writing.
	Demoted bool
}

// Reading is one way to read a word, in kana.
type Reading struct {
	Text       string
	Common     bool
	Notes      []string
	SearchOnly bool
	Demoted    bool
	// NoWriting is true when the reading doesn't belong to any of the writings.
	NoWriting bool
	// OnlyWritings limits the reading to these writings. Empty: it fits all.
	OnlyWritings []string
}

// Meaning is one sense of a word.
type Meaning struct {
	WordTypes []string
	Notes     []string
	// UsuallyKana is true when the word is usually written in kana for this
	// meaning.
	UsuallyKana bool
	// Glosses are the English texts, at least one.
	Glosses []string
	// OnlyFor limits the meaning to these writings or readings. Empty: it fits all.
	OnlyFor []string
}

// Term is a text that finds an entry.
type Term struct {
	Key string
	// Common is true if any writing or reading with this key is common.
	Common bool
}

// Terms returns the terms that find the entry, each key once, and how many of
// its writings and readings can't become a key.
func (e *Entry) Terms() (terms []Term, skipped int) {
	position := make(map[string]int, len(e.Writings)+len(e.Readings))
	add := func(text string, common bool) {
		key, err := SearchKey(text)
		if err != nil || key == "" {
			skipped++
			return
		}
		if i, ok := position[key]; ok {
			terms[i].Common = terms[i].Common || common
			return
		}
		position[key] = len(terms)
		terms = append(terms, Term{Key: key, Common: common})
	}
	for _, writing := range e.Writings {
		add(writing.Text, writing.Common)
	}
	for _, reading := range e.Readings {
		add(reading.Text, reading.Common)
	}
	return terms, skipped
}
