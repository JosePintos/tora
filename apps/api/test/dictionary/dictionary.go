// Package dictionary holds small samples of the real JMdict and KANJIDIC2 files, for
// tests. README.md has their licence.
package dictionary

import (
	"bytes"
	_ "embed"
	"io"
)

//go:embed JMdict_sample.xml
var sample []byte

// Sample opens the sample file: 31 words, copied unchanged from JMdict, with the
// file's own top and its last entry, which only describes the file.
func Sample() io.Reader { return bytes.NewReader(sample) }

//go:embed kanjidic2_sample.xml
var kanjiSample []byte

// KanjiSample opens the sample of KANJIDIC2: 20 kanji, without their SKIP codes.
func KanjiSample() io.Reader { return bytes.NewReader(kanjiSample) }
