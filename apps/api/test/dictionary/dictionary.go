// Package dictionary holds a small sample of the real JMdict file, for tests.
// README.md has its licence.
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
