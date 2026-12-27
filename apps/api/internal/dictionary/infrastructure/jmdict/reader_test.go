package jmdict

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
	"github.com/JosePintos/tora/apps/api/test/dictionary"
)

func readAll(file io.Reader) (*Reader, map[int32]*domain.Entry, error) {
	reader, err := New(file)
	if err != nil {
		return nil, nil, err
	}
	entries := map[int32]*domain.Entry{}
	for {
		entry, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return reader, entries, nil
		}
		if err != nil {
			return nil, nil, err
		}
		entries[entry.ID] = entry
	}
}

func pack(t *testing.T, content []byte) []byte {
	t.Helper()
	var packed bytes.Buffer
	writer := gzip.NewWriter(&packed)
	if _, err := writer.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return packed.Bytes()
}

func sample(t *testing.T) []byte {
	t.Helper()
	content, err := io.ReadAll(dictionary.Sample())
	if err != nil {
		t.Fatal(err)
	}
	return content
}

// covers: spec 0008 AC-8, AC-16. With real entries, and the real top of the file.
func TestReader_Sample(t *testing.T) {
	for name, file := range map[string][]byte{"plain": sample(t), "gzip": pack(t, sample(t))} {
		t.Run(name, func(t *testing.T) {
			reader, entries, err := readAll(bytes.NewReader(file))
			if err != nil {
				t.Fatal(err)
			}
			if want := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC); !reader.Date().Equal(want) {
				t.Errorf("date = %v, want %v", reader.Date(), want)
			}
			// All of them, without the entry that describes the file.
			if len(entries) != 31 {
				t.Errorf("got %d entries, want 31", len(entries))
			}

			want := &domain.Entry{
				ID: 1002290,
				Writings: []domain.Writing{
					{Text: "お前", Common: true},
					{Text: "御前", Notes: []string{"rare kanji"}, Demoted: true},
				},
				Readings: []domain.Reading{{Text: "おまえ", Common: true}, {Text: "おまい"}},
				Meanings: []domain.Meaning{
					{
						WordTypes: []string{"pronoun"},
						Notes:     []string{"familiar", "used mostly by men", "formerly honorific, now very informal"},
						Glosses:   []string{"you"},
					},
					{
						WordTypes: []string{"noun"},
						Glosses:   []string{"before (a god, nobleman, etc.)", "in front of"},
						OnlyFor:   []string{"おまえ"},
					},
				},
			}
			if got := entries[want.ID]; !reflect.DeepEqual(got, want) {
				t.Errorf("お前 = %+v\nwant   %+v", got, want)
			}

			thanks := entries[1586820]
			if !thanks.Writings[2].SearchOnly || len(thanks.Writings[2].Notes) != 0 {
				t.Errorf("有りがとう = %+v, want search only, without a note", thanks.Writings[2])
			}
			if !thanks.Meanings[0].UsuallyKana || !slices.Contains(thanks.Meanings[0].Notes, "usually written in kana") {
				t.Errorf("ありがとう = %+v, want usually kana, with its note", thanks.Meanings[0])
			}
			if got := entries[1162130].Readings[1].OnlyWritings; !slices.Equal(got, []string{"一月"}) {
				t.Errorf("いちげつ is only for %v, want 一月", got)
			}
		})
	}
}

const top = `<?xml version="1.0"?>
<!DOCTYPE JMdict [
<!-- It's a comment > with a quote -->
<!ENTITY n "noun (common) (futsuumeishi)">
<!ENTITY zz "a code from the future">
<!ENTITY uk "word usually written using kana alone">
]>
<!-- JMdict created: 2026-12-01 -->
<JMdict>`

// covers: spec 0008 AC-8
func TestReader_Rules(t *testing.T) {
	_, entries, err := readAll(strings.NewReader(top + `
<entry><ent_seq>1</ent_seq><r_ele><reb>あ</reb><re_nokanji/></r_ele>
  <sense><pos>&n;</pos><gloss xml:lang="ger">nur Deutsch</gloss></sense>
  <sense><gloss>first</gloss><gloss xml:lang="eng">second &amp; third</gloss><gloss xml:lang="fre">un</gloss></sense>
  <sense><pos>&zz;</pos><field>&zz;</field><misc>&uk;</misc><s_inf>a note</s_inf><gloss>other</gloss></sense>
</entry>
<entry><ent_seq>2</ent_seq><r_ele><reb>い</reb></r_ele><sense><gloss xml:lang="ger">nur Deutsch</gloss></sense></entry>
<entry><ent_seq>3</ent_seq><k_ele><keb>胃</keb></k_ele><sense><gloss>no reading</gloss></sense></entry>
</JMdict>`))
	if err != nil {
		t.Fatal(err)
	}
	want := map[int32]*domain.Entry{1: {
		ID:       1,
		Readings: []domain.Reading{{Text: "あ", NoWriting: true}},
		Meanings: []domain.Meaning{
			// From the meaning before, although that one is left out.
			{WordTypes: []string{"noun"}, Glosses: []string{"first", "second & third"}},
			{
				WordTypes:   []string{"a code from the future"},
				Notes:       []string{"usually written in kana", "a code from the future", "a note"},
				UsuallyKana: true,
				Glosses:     []string{"other"},
			},
		},
	}}
	if !reflect.DeepEqual(entries, want) {
		t.Errorf("entries = %+v, want %+v", entries[1], want[1])
	}
}

// covers: spec 0008 AC-17
func TestReader_RefusesABadFile(t *testing.T) {
	whole := sample(t)
	packed := pack(t, whole)
	corrupt := slices.Clone(packed)
	corrupt[len(corrupt)-6] ^= 0xff // inside gzip's checksum
	const entry = `<entry><ent_seq>1</ent_seq><r_ele><reb>あ</reb></r_ele><sense><gloss>a</gloss></sense></entry>`

	for _, tt := range []struct {
		name string
		file []byte
		want error
	}{
		{"empty", nil, ErrNotJMdict},
		{"not XML", []byte("hello"), ErrNotJMdict},
		{"another XML file", []byte("<kanjidic2></kanjidic2>"), ErrNotJMdict},
		{"no entries", []byte(top + "</JMdict>"), ErrNotJMdict},
		{"no date", []byte(strings.Replace(top, "created", "made", 1) + entry + "</JMdict>"), ErrNoDate},
		{"cut off between entries", []byte(top + entry), ErrCutOff},
		{"cut off inside an entry", whole[:len(whole)-200], ErrCutOff},
		{"cut off when packed", packed[:len(packed)*9/10], ErrCutOff},
		{"cut off before the checksum", packed[:len(packed)-4], ErrCutOff},
		{"changed when packed", corrupt, gzip.ErrChecksum},
		{"an unknown code", []byte(top + strings.Replace(entry, "<gloss>", "<pos>&nope;</pos><gloss>", 1) + "</JMdict>"), nil},
		{"a number that is too large", []byte(top + strings.Replace(entry, ">1<", ">99999999999<", 1) + "</JMdict>"), nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := readAll(bytes.NewReader(tt.file))
			if err == nil || tt.want != nil && !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
		})
	}
}
