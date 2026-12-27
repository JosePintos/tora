package postgres

import (
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/infrastructure/jmdict"
	"github.com/JosePintos/tora/apps/api/test/database"
	"github.com/JosePintos/tora/apps/api/test/dictionary"
)

var (
	ctx      = context.Background()
	date     = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	loadedAt = time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
)

// source gives entries, and then err, or io.EOF without one.
type source struct {
	entries []*domain.Entry
	err     error
	// before runs before the last entry.
	before func()
}

func (s *source) Date() time.Time { return date }

func (s *source) Next() (*domain.Entry, error) {
	if len(s.entries) == 0 {
		if s.err != nil {
			return nil, s.err
		}
		return nil, io.EOF
	}
	if len(s.entries) == 1 && s.before != nil {
		s.before()
	}
	entry := s.entries[0]
	s.entries = s.entries[1:]
	return entry, nil
}

func word(id int32, common bool, reading string) *domain.Entry {
	return &domain.Entry{
		ID:       id,
		Readings: []domain.Reading{{Text: reading, Common: common}},
		Meanings: []domain.Meaning{{Glosses: []string{"a word"}}},
	}
}

func load(t *testing.T, repository *Repository, entries ...*domain.Entry) ports.Replaced {
	t.Helper()
	replaced, err := repository.Replace(ctx, &source{entries: entries}, loadedAt)
	if err != nil {
		t.Fatalf("Replace() error = %v", err)
	}
	return replaced
}

func search(t *testing.T, repository *Repository, key string, limit int) []int32 {
	t.Helper()
	found, err := repository.Search(ctx, key, limit)
	if err != nil {
		t.Fatalf("Search(%q) error = %v", key, err)
	}
	var ids []int32
	for _, entry := range found.Entries {
		ids = append(ids, entry.ID)
	}
	return ids
}

// covers: spec 0008 AC-3, AC-4
func TestSearch_Order(t *testing.T) {
	repository := New(database.New(t))
	load(t, repository,
		word(1, false, "たべるひと"),
		word(2, true, "たべるもの"),
		word(3, false, "たべる"),
		word(4, true, "たべる"),
		word(5, true, "たべるな"),
		word(6, false, "たべるな"),
		word(7, true, "たべるね"),
		word(8, true, "ひとたべる"),
		word(9, true, "たべ"),
	)

	// Exact and common, exact, then those that start with it: common ones from the
	// shortest, then the others. The number breaks a tie.
	if got, want := search(t, repository, "たべる", 21), []int32{4, 3, 5, 7, 2, 6, 1}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := search(t, repository, "たべる", 3), []int32{4, 3, 5}; !slices.Equal(got, want) {
		t.Errorf("with a limit of 3: got %v, want %v", got, want)
	}
}

func TestSearch_WildcardsMatchOnlyThemselves(t *testing.T) {
	repository := New(database.New(t))
	load(t, repository, word(1, true, "あ"), word(2, true, "%い"), word(3, true, "_う"))

	for key, want := range map[string][]int32{"%": {2}, "_": {3}, `\`: nil} {
		if got := search(t, repository, key, 21); !slices.Equal(got, want) {
			t.Errorf("%q: got %v, want %v", key, got, want)
		}
	}
}

func TestSearch_NoDictionary(t *testing.T) {
	found, err := New(database.New(t)).Search(ctx, "あ", 21)
	if err != nil || found.SourceDate != nil || found.Entries != nil {
		t.Errorf("Search() = %+v, %v, want nothing", found, err)
	}
}

// covers: spec 0008 AC-2, AC-16. From the real file format to the same entry.
func TestReplace_Sample(t *testing.T) {
	repository := New(database.New(t))
	open := func() *jmdict.Reader {
		reader, err := jmdict.New(dictionary.Sample())
		if err != nil {
			t.Fatal(err)
		}
		return reader
	}
	// Twice: a load can be repeated.
	for range 2 {
		replaced, err := repository.Replace(ctx, open(), loadedAt)
		if err != nil {
			t.Fatal(err)
		}
		if replaced.Entries != 31 || replaced.Terms < 31 || replaced.Skipped != 0 || replaced.Bytes == 0 {
			t.Errorf("replaced = %+v", replaced)
		}
	}

	for _, key := range []string{"食べる", "たべる"} {
		found, err := repository.Search(ctx, key, 21)
		if err != nil {
			t.Fatal(err)
		}
		if len(found.Entries) == 0 || found.Entries[0].ID != 1358280 {
			t.Fatalf("%s didn't find 食べる first", key)
		}
		if !found.SourceDate.Equal(open().Date()) {
			t.Errorf("date = %v", found.SourceDate)
		}
	}

	reader := open()
	for {
		want, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		key, err := domain.SearchKey(want.Readings[0].Text)
		if err != nil {
			t.Fatal(err)
		}
		found, err := repository.Search(ctx, key, 100)
		if err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(found.Entries, func(entry *domain.Entry) bool { return entry.ID == want.ID })
		// Printed, because an empty list comes back as [] where it was nil.
		if i < 0 || fmt.Sprintf("%+v", *found.Entries[i]) != fmt.Sprintf("%+v", *want) {
			t.Errorf("entry %d changed on the way", want.ID)
		}
	}
}

// covers: spec 0008 AC-16
func TestReplace_CountsAndSkips(t *testing.T) {
	repository := New(database.New(t))
	entries := []*domain.Entry{
		// No term at all: the term and the entry both count as skipped.
		word(1, true, "\x00"),
		{ID: 2, Writings: []domain.Writing{{Text: "ネコ"}}, Readings: []domain.Reading{{Text: "ねこ", Common: true}, {Text: "\x01"}}},
	}
	// More than one batch.
	for id := range int32(batchSize + 1) {
		entries = append(entries, word(id+10, false, fmt.Sprint("よ", id)))
	}

	got := load(t, repository, entries...)

	got.Bytes = 0
	want := ports.Replaced{Entries: batchSize + 2, Terms: batchSize + 2, Skipped: 3}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("replaced = %+v, want %+v", got, want)
	}
	if ids := search(t, repository, "ねこ", 21); !slices.Equal(ids, []int32{2}) {
		t.Errorf("ねこ found %v, want 2 once", ids)
	}
}

// covers: spec 0008 AC-16, AC-17
func TestReplace_FailureKeepsTheOldData(t *testing.T) {
	repository := New(database.New(t))
	load(t, repository, word(1, true, "ふるい"))

	errFile := errors.New("the file is cut off")
	for name, bad := range map[string]struct {
		source *source
		want   error
	}{
		"the file fails": {&source{entries: []*domain.Entry{word(2, true, "あたらしい")}, err: errFile}, errFile},
		"no entries":     {&source{}, nil},
		"a number twice": {&source{entries: []*domain.Entry{word(2, true, "あ"), word(2, true, "い")}}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := repository.Replace(ctx, bad.source, loadedAt)
			if err == nil || bad.want != nil && !errors.Is(err, bad.want) {
				t.Errorf("Replace() error = %v, want %v", err, bad.want)
			}
			if got := search(t, repository, "ふるい", 21); !slices.Equal(got, []int32{1}) {
				t.Errorf("the old word: got %v, want 1", got)
			}
		})
	}
}

// covers: spec 0008 AC-16
func TestSearch_SeesTheOldDataWhileALoadRuns(t *testing.T) {
	repository := New(database.New(t))
	load(t, repository, word(1, true, "ことば"))

	var during []int32
	_, err := repository.Replace(ctx, &source{
		entries: []*domain.Entry{word(2, true, "ことば"), word(3, true, "ことば")},
		before:  func() { during = search(t, repository, "ことば", 21) },
	}, loadedAt)
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(during, []int32{1}) {
		t.Errorf("during the load: got %v, want 1", during)
	}
	if got := search(t, repository, "ことば", 21); !slices.Equal(got, []int32{2, 3}) {
		t.Errorf("after the load: got %v, want 2 and 3", got)
	}
}

func TestEntryExists(t *testing.T) {
	repository := New(database.New(t))
	load(t, repository, word(7, true, "ことば"))
	for id, want := range map[int32]bool{7: true, 8: false} {
		if got, err := repository.EntryExists(ctx, id); err != nil || got != want {
			t.Errorf("EntryExists(%d) = %v, %v, want %v", id, got, err, want)
		}
	}
}
