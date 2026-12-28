package kanjidic

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
	"github.com/JosePintos/tora/apps/api/test/dictionary"
)

func sample(t *testing.T) string {
	t.Helper()
	content, err := io.ReadAll(dictionary.KanjiSample())
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func pack(t *testing.T, content string) string {
	t.Helper()
	var packed bytes.Buffer
	writer := gzip.NewWriter(&packed)
	if _, err := io.WriteString(writer, content); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return packed.String()
}

func readAll(file string) (kanji map[string]*domain.Kanji, date time.Time, err error) {
	reader, err := New(strings.NewReader(file))
	if err != nil {
		return nil, time.Time{}, err
	}
	kanji = map[string]*domain.Kanji{}
	for {
		next, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return kanji, reader.Date(), nil
		}
		if err != nil {
			return nil, time.Time{}, err
		}
		kanji[next.Literal] = next
	}
}

// covers: spec 0010 AC-18
func TestReader_Sample(t *testing.T) {
	for name, file := range map[string]string{"plain": sample(t), "gzip": pack(t, sample(t))} {
		t.Run(name, func(t *testing.T) {
			kanji, date, err := readAll(file)
			if err != nil {
				t.Fatal(err)
			}
			if want := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC); !date.Equal(want) || len(kanji) != 20 {
				t.Errorf("got %d kanji of %v, want 20 of %v", len(kanji), date, want)
			}
			// Only Japanese readings and English meanings.
			want := &domain.Kanji{
				Literal:  "世",
				On:       []string{"セイ", "セ", "ソウ"},
				Kun:      []string{"よ"},
				Meanings: []string{"generation", "world", "society", "public"},
			}
			if got := kanji["世"]; !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
			if got := kanji["乁"]; got == nil || len(got.Meanings) != 0 {
				t.Errorf("got %+v, want 乁 without meanings", got)
			}
		})
	}
}

// covers: spec 0010 AC-18
func TestReader_BadFiles(t *testing.T) {
	whole := sample(t)
	packed := pack(t, whole)
	for _, tt := range []struct {
		name, file string
		want       error
	}{
		{"empty", "", ErrNotKanjidic},
		{"a web page", "<html><body>Not found</body></html>", ErrNotKanjidic},
		{"another dictionary", "<JMdict></JMdict>", ErrNotKanjidic},
		{"no header", "<kanjidic2><character><literal>世</literal></character></kanjidic2>", ErrNoDate},
		{"no kanji and no header", "<kanjidic2></kanjidic2>", ErrNoDate},
		{"no date", strings.Replace(whole, "2026-12-28", "", 1), ErrNoDate},
		{"cut off before the header", "<kanjidic2>", ErrCutOff},
		{"cut off inside the header", "<kanjidic2><header><date_of_creation>2026-12-28", ErrCutOff},
		{"cut off between two kanji", whole[:strings.LastIndex(whole, "<character>")], ErrCutOff},
		{"cut off inside a kanji", whole[:len(whole)-60], ErrCutOff},
		{"packed and cut off", packed[:len(packed)-20], ErrCutOff},
		{"two characters", strings.Replace(whole, "<literal>世<", "<literal>世間<", 1), ErrNotKanjidic},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := readAll(tt.file); !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
		})
	}
}

// The SKIP codes have terms of their own that forbid commercial use.
//
// covers: spec 0010 AC-18
func TestReader_SampleHasNoSkipCodes(t *testing.T) {
	if _, entries, _ := strings.Cut(sample(t), "</header>"); strings.Contains(entries, "skip") {
		t.Error("the sample holds SKIP codes")
	}
}

// covers: spec 0010 AC-6, AC-18. What the sample doesn't show in one kanji.
func TestReader_KeepsOnlyWhatToraUses(t *testing.T) {
	kanji, _, err := readAll(`<?xml version="1.0"?><!DOCTYPE kanjidic2 []><kanjidic2>
<header><file_version>4</file_version><date_of_creation> 2026-12-28 </date_of_creation></header>
<character><literal>世</literal>
<query_code><q_code qc_type="skip">4-5-1</q_code></query_code>
<reading_meaning>
<rmgroup><reading r_type="pinyin">shi4</reading><reading r_type="ja_on"> セイ </reading><reading r_type="ja_kun"> </reading>
<meaning>generation</meaning><meaning m_lang="fr">monde</meaning><meaning m_lang="en">world</meaning><meaning> </meaning></rmgroup>
<rmgroup><reading r_type="ja_kun">よ</reading><meaning>society</meaning></rmgroup>
<nanori>とし</nanori></reading_meaning></character></kanjidic2>`)
	want := &domain.Kanji{Literal: "世", On: []string{"セイ"}, Kun: []string{"よ"}, Meanings: []string{"generation", "world", "society"}}
	if err != nil || !reflect.DeepEqual(kanji["世"], want) {
		t.Errorf("got %+v, %v, want %+v", kanji["世"], err, want)
	}
}

// covers: spec 0010 AC-18
func TestReader_DamagedContent(t *testing.T) {
	const top = "<kanjidic2><header><date_of_creation>2026-12-28</date_of_creation></header>"
	// The last 8 bytes of a gzip file are its checksum and its size.
	packed := []byte(pack(t, sample(t)))
	packed[len(packed)-8] ^= 0xff

	for name, file := range map[string]string{
		"a wrong checksum":         string(packed),
		"a broken gzip header":     "\x1f\x8b\x00\x00\x00\x00\x00\x00\x00\x00",
		"an unexpected tag":        top + "<entry></entry></kanjidic2>",
		"tags that don't match":    top + "<character><literal>世</character></kanjidic2>",
		"kana in place of a kanji": top + "<character><literal>せ</literal></character></kanjidic2>",
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, err := readAll(file); !errors.Is(err, ErrNotKanjidic) {
				t.Errorf("error = %v, want %v", err, ErrNotKanjidic)
			}
		})
	}
}
