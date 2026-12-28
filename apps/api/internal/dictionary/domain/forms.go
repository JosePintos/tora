package domain

import (
	"cmp"
	"slices"
)

// MaxForms is the most ways to write a word that Forms offers. A few words have
// dozens, almost all of them rare.
const MaxForms = 12

// Form is one way to write a word on a card.
type Form struct {
	Front string
	// Reading is in kana. Empty when the front already is.
	Reading string
	Common  bool
	Notes   []string
}

// candidate is a form with what its place in the order depends on.
type candidate struct {
	Form
	matchesWriting bool
	preferredKind  bool
	matchesReading bool
	rarity         int
	commonReading  bool
}

// Forms returns the ways to write the word on a card, best first for a search
// with this key, and at most MaxForms.
func (e *Entry) Forms(key string) []Form {
	// What you typed tells which writing you met only if it isn't all kana.
	typedWriting := !allKana(key)
	// Only the first meaning counts, because it is the one you most likely want.
	usuallyKana := len(e.Meanings) > 0 && e.Meanings[0].UsuallyKana
	has := func(text string) bool {
		textKey, err := SearchKey(text)
		return err == nil && textKey == key
	}

	var candidates []candidate
	for _, writing := range e.Writings {
		if writing.SearchOnly {
			continue
		}
		for _, reading := range e.Readings {
			if reading.SearchOnly || !reading.fits(writing) {
				continue
			}
			candidates = append(candidates, candidate{
				Form: Form{
					Front:   writing.Text,
					Reading: reading.Text,
					Common:  writing.Common,
					Notes:   joinNotes(writing.Notes, reading.Notes),
				},
				matchesWriting: typedWriting && has(writing.Text),
				preferredKind:  !usuallyKana,
				matchesReading: has(reading.Text),
				rarity:         rarity(writing.Common, writing.Demoted),
				commonReading:  reading.Common,
			})
		}
	}
	for _, reading := range e.Readings {
		if reading.SearchOnly {
			continue
		}
		candidates = append(candidates, candidate{
			Form: Form{
				Front:  reading.Text,
				Common: reading.Common,
				Notes:  joinNotes(reading.Notes),
			},
			matchesWriting: typedWriting && has(reading.Text),
			preferredKind:  usuallyKana,
			matchesReading: has(reading.Text),
			rarity:         rarity(reading.Common, reading.Demoted),
			commonReading:  reading.Common,
		})
	}

	// Each rule only breaks a tie of those before it. The sort is stable, so the
	// last rule is the order in the dictionary.
	slices.SortStableFunc(candidates, func(a, b candidate) int {
		return cmp.Or(
			trueFirst(a.matchesWriting, b.matchesWriting),
			trueFirst(a.preferredKind, b.preferredKind),
			trueFirst(a.matchesReading, b.matchesReading),
			cmp.Compare(a.rarity, b.rarity),
			trueFirst(a.commonReading, b.commonReading),
		)
	})

	forms := make([]Form, 0, min(len(candidates), MaxForms))
	for _, c := range candidates[:min(len(candidates), MaxForms)] {
		forms = append(forms, c.Form)
	}
	return forms
}

// UsualFronts returns the fronts that a card for this word most likely has: its
// writings, and its readings only if the word is also usually written in kana.
// Otherwise a card in kana would match every word that sounds like it.
func (e *Entry) UsualFronts() []string {
	var fronts []string
	for _, writing := range e.Writings {
		if !writing.SearchOnly {
			fronts = append(fronts, writing.Text)
		}
	}
	// Any meaning counts here, not only the first: you may have met another one.
	usuallyKana := slices.ContainsFunc(e.Meanings, func(m Meaning) bool { return m.UsuallyKana })
	if len(fronts) > 0 && !usuallyKana {
		return fronts
	}
	for _, reading := range e.Readings {
		if !reading.SearchOnly {
			fronts = append(fronts, reading.Text)
		}
	}
	return fronts
}

// FirstReading returns the first reading that a card with this writing can have.
func (e *Entry) FirstReading(writing Writing) (string, bool) {
	for _, reading := range e.Readings {
		if !reading.SearchOnly && reading.fits(writing) {
			return reading.Text, true
		}
	}
	return "", false
}

func (r Reading) fits(writing Writing) bool {
	if r.NoWriting {
		return false
	}
	return len(r.OnlyWritings) == 0 || slices.Contains(r.OnlyWritings, writing.Text)
}

// rarity puts common first, then ordinary, then demoted.
func rarity(common, demoted bool) int {
	switch {
	case common:
		return 0
	case demoted:
		return 2
	default:
		return 1
	}
}

func trueFirst(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return -1
	default:
		return 1
	}
}

// joinNotes returns the notes of each list in order, each one once.
func joinNotes(lists ...[]string) []string {
	notes := []string{}
	for _, note := range slices.Concat(lists...) {
		if !slices.Contains(notes, note) {
			notes = append(notes, note)
		}
	}
	return notes
}
