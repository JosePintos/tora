package postgres

import (
	"errors"
	"io"
	"reflect"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
	testdb "github.com/JosePintos/tora/apps/api/test/database"
)

type kanjiSource struct {
	kanji []domain.Kanji
	err   error
}

func (s *kanjiSource) Date() time.Time { return date }

func (s *kanjiSource) Next() (*domain.Kanji, error) {
	if len(s.kanji) == 0 {
		if s.err != nil {
			return nil, s.err
		}
		return nil, io.EOF
	}
	next := s.kanji[0]
	s.kanji = s.kanji[1:]
	return &next, nil
}

// covers: spec 0010 AC-15, AC-18
func TestReplaceKanji(t *testing.T) {
	repository := New(testdb.New(t))
	se := domain.Kanji{Literal: "世", On: []string{"セ"}, Kun: []string{"よ"}, Meanings: []string{"world"}}
	ken := domain.Kanji{Literal: "間", On: []string{"ケン"}, Kun: []string{}, Meanings: []string{}}
	load(t, repository, &domain.Entry{
		ID:       1,
		Writings: []domain.Writing{{Text: "世間"}, {Text: "鬱", SearchOnly: true}},
		Readings: []domain.Reading{{Text: "せけん"}},
		Meanings: []domain.Meaning{{Glosses: []string{"world"}}},
	})
	assertKanji := func(t *testing.T, want map[string]domain.Kanji) {
		t.Helper()
		found, err := repository.Search(ctx, "せけん", 1)
		if err != nil || len(found.Entries) != 1 {
			t.Fatalf("Search() = %+v, %v, want the word", found, err)
		}
		if !reflect.DeepEqual(found.Kanji, want) {
			t.Errorf("got kanji %+v, want %+v", found.Kanji, want)
		}
		if loaded := found.KanjiSourceDate != nil; loaded != (want != nil) || loaded && !found.KanjiSourceDate.Equal(date) {
			t.Errorf("got the kanji of %v", found.KanjiSourceDate)
		}
	}
	assertKanji(t, nil)
	if found, kanji, err := repository.FindKanji(ctx, []string{"世"}); err != nil || found != nil || len(kanji) != 0 {
		t.Errorf("FindKanji() without data = %v, %v, %v", found, kanji, err)
	}

	// 鬱 is in the data, but its writing is never offered, so it isn't read.
	utsu := domain.Kanji{Literal: "鬱"}
	if count, err := repository.ReplaceKanji(ctx, &kanjiSource{kanji: []domain.Kanji{se, ken, utsu}}, loadedAt, acceptAll); err != nil || count != 3 {
		t.Fatalf("ReplaceKanji() = %d, %v, want 3", count, err)
	}
	both := map[string]domain.Kanji{"世": se, "間": ken}
	assertKanji(t, both)
	if all, err := repository.AllKanji(ctx); err != nil || len(all) != 3 {
		t.Errorf("AllKanji() = %d kanji, %v, want 3", len(all), err)
	}

	t.Run("find some of them", func(t *testing.T) {
		found, kanji, err := repository.FindKanji(ctx, []string{"間", "界"})
		if err != nil || found == nil || !found.Equal(date) || !reflect.DeepEqual(kanji, map[string]domain.Kanji{"間": ken}) {
			t.Errorf("FindKanji() = %v, %+v, %v, want only 間", found, kanji, err)
		}
		if found, kanji, err := repository.FindKanji(ctx, nil); err != nil || found == nil || len(kanji) != 0 {
			t.Errorf("FindKanji() of nothing = %v, %v, %v, want the date", found, kanji, err)
		}
	})

	t.Run("a refused load leaves the old kanji", func(t *testing.T) {
		broken, refused := errors.New("cut off"), errors.New("refused")
		for name, tt := range map[string]struct {
			source *kanjiSource
			accept ports.Accept
			want   error
		}{
			"broken file": {&kanjiSource{kanji: []domain.Kanji{se}, err: broken}, acceptAll, broken},
			"bad date": {&kanjiSource{kanji: []domain.Kanji{se}}, ports.Accept{
				Date: func(before, after time.Time) error { return refused }, Size: acceptAll.Size,
			}, refused},
			"bad size": {&kanjiSource{kanji: []domain.Kanji{se}}, ports.Accept{
				Date: acceptAll.Date,
				Size: func(before, after int) error {
					if before != 3 || after != 1 {
						t.Errorf("size of %d after %d, want 1 after 3", after, before)
					}
					return refused
				},
			}, refused},
		} {
			if _, err := repository.ReplaceKanji(ctx, tt.source, loadedAt, tt.accept); !errors.Is(err, tt.want) {
				t.Errorf("%s: error = %v, want %v", name, err, tt.want)
			}
			assertKanji(t, both)
		}
	})
}

func TestEachEntry(t *testing.T) {
	repository := New(testdb.New(t))
	load(t, repository, word(2, true, "に"), word(1, true, "いち"))

	var ids []int32
	err := repository.EachEntry(ctx, func(entry *domain.Entry) error {
		ids = append(ids, entry.ID)
		return nil
	})
	if err != nil || !reflect.DeepEqual(ids, []int32{1, 2}) {
		t.Errorf("got %v, %v, want 1 and 2", ids, err)
	}
}

// loadingKanji runs during before it gives its only kanji.
type loadingKanji struct {
	kanjiSource
	during func()
}

func (s *loadingKanji) Next() (*domain.Kanji, error) {
	if len(s.kanji) > 0 {
		s.during()
	}
	return s.kanjiSource.Next()
}

// covers: spec 0010 AC-15, AC-18
func TestReplaceKanji_WhileALoadRuns(t *testing.T) {
	repository := New(testdb.New(t))
	kanji := func(literal string) []domain.Kanji { return []domain.Kanji{{Literal: literal}} }
	if _, err := repository.ReplaceKanji(ctx, &kanjiSource{kanji: kanji("世")}, loadedAt, acceptAll); err != nil {
		t.Fatal(err)
	}

	assertOnly := func(when, want string) {
		t.Helper()
		all, err := repository.AllKanji(ctx)
		if _, ok := all[want]; err != nil || len(all) != 1 || !ok {
			t.Errorf("%s: got %v, %v, want only %s", when, all, err, want)
		}
	}
	_, err := repository.ReplaceKanji(ctx, &loadingKanji{kanjiSource: kanjiSource{kanji: kanji("間")}, during: func() {
		assertOnly("during the load", "世")
		if _, err := repository.ReplaceKanji(ctx, &kanjiSource{kanji: kanji("界")}, loadedAt, acceptAll); !errors.Is(err, ports.ErrLoadRunning) {
			t.Errorf("a second load: error = %v, want %v", err, ports.ErrLoadRunning)
		}
		// The words have a lock of their own.
		load(t, repository, word(1, true, "ことば"))
	}}, loadedAt, acceptAll)
	if err != nil {
		t.Fatal(err)
	}
	assertOnly("after the load", "間")
}

// covers: spec 0010 AC-17. The entries come in batches, and none may get lost
// between two of them.
func TestEachEntry_BatchesAndErrors(t *testing.T) {
	repository := New(testdb.New(t))
	var entries []*domain.Entry
	for id := range int32(batchSize + 1) {
		entries = append(entries, word(id+1, true, "ことば"))
	}
	load(t, repository, entries...)

	var last int32
	if err := repository.EachEntry(ctx, func(entry *domain.Entry) error {
		if entry.ID != last+1 {
			t.Errorf("entry %d came after %d", entry.ID, last)
		}
		last = entry.ID
		return nil
	}); err != nil || last != batchSize+1 {
		t.Errorf("ended at %d, %v, want %d", last, err, batchSize+1)
	}

	calls, stop := 0, errors.New("stop")
	if err := repository.EachEntry(ctx, func(*domain.Entry) error { calls++; return stop }); !errors.Is(err, stop) || calls != 1 {
		t.Errorf("error = %v after %d entries, want %v after 1", err, calls, stop)
	}
}
