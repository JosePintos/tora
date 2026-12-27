package jmdict

import "strings"

// plainLabels turns JMdict's codes into short labels. A code that isn't here gets
// the description from the file, so a new code never stops a load. Only codes
// whose description is long, or needs Japanese grammar terms, are listed.
//
// The labels are stored with each entry, so a change here needs a new load.
var plainLabels = map[string]string{
	// Word types.
	"adj-f":     "used before a noun",
	"adj-i":     "i-adjective",
	"adj-ix":    "i-adjective (like いい)",
	"adj-kari":  "old adjective (kari)",
	"adj-ku":    "old adjective (ku)",
	"adj-na":    "na-adjective",
	"adj-nari":  "old na-adjective",
	"adj-no":    "noun used with の",
	"adj-pn":    "used only before a noun",
	"adj-shiku": "old adjective (shiku)",
	"adj-t":     "adjective with たる",
	"adv":       "adverb",
	"adv-to":    "adverb with と",
	"aux":       "auxiliary",
	"cop":       "copula",
	"exp":       "expression",
	"int":       "interjection",
	"n":         "noun",
	"n-adv":     "noun used as an adverb",
	"n-pref":    "noun used as a prefix",
	"n-suf":     "noun used as a suffix",
	"n-t":       "noun of time",
	"num":       "number",
	"v1":        "ichidan verb",
	"v1-s":      "ichidan verb (like くれる)",
	"v5aru":     "godan verb (like くださる)",
	"v5b":       "godan verb",
	"v5g":       "godan verb",
	"v5k":       "godan verb",
	"v5k-s":     "godan verb (like 行く)",
	"v5m":       "godan verb",
	"v5n":       "godan verb",
	"v5r":       "godan verb",
	"v5r-i":     "godan verb (irregular)",
	"v5s":       "godan verb",
	"v5t":       "godan verb",
	"v5u":       "godan verb",
	"v5u-s":     "godan verb (like 問う)",
	"vi":        "intransitive verb",
	"vk":        "irregular verb (来る)",
	"vs":        "noun used with する",
	"vs-c":      "old verb (す)",
	"vs-i":      "verb with する",
	"vs-s":      "verb with する (irregular)",
	"vt":        "transitive verb",
	"vz":        "ichidan verb (ずる)",

	// Writings and readings.
	"ateji": "kanji used for their sound",
	"gikun": "special reading of the whole word",
	"iK":    "irregular kanji",
	"ik":    "irregular kana",
	"io":    "irregular kana ending",
	"oK":    "outdated kanji",
	"ok":    "outdated kana",
	"rK":    "rare kanji",
	"rk":    "rare kana",

	// Usage.
	"X":      "vulgar",
	"abbr":   "abbreviation",
	"dated":  "dated",
	"fam":    "familiar",
	"fem":    "used mostly by women",
	"form":   "formal or literary",
	"hist":   "historical",
	"hon":    "honorific",
	"hum":    "humble",
	"id":     "idiom",
	"joc":    "humorous",
	"male":   "used mostly by men",
	"obs":    "obsolete",
	"on-mim": "sound or mimetic word",
	"poet":   "poetic",
	"pol":    "polite",
	"rare":   "rare",
	"uk":     "usually written in kana",
	"vulg":   "vulgar",
	"yoji":   "four-character idiom",
}

// plainLabel returns the short label for a code, if there is one.
func plainLabel(code string) (string, bool) {
	// Dozens of codes, one for each ending of a verb that no one uses any more.
	switch {
	case strings.HasPrefix(code, "v2"):
		return "old verb (nidan)", true
	case strings.HasPrefix(code, "v4"):
		return "old verb (yodan)", true
	}
	label, ok := plainLabels[code]
	return label, ok
}
