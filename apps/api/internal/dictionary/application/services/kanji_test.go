package services

import (
	"context"
	"errors"
	"io"
	"reflect"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
)

type mockKanjiStore struct {
	ReplaceKanjiFn func(loadedAt time.Time, accept ports.Accept) (int, error)
	source         ports.KanjiSource
}

func (m *mockKanjiStore) ReplaceKanji(_ context.Context, source ports.KanjiSource, loadedAt time.Time, accept ports.Accept) (int, error) {
	m.source = source
	return m.ReplaceKanjiFn(loadedAt, accept)
}

type datedKanji struct {
	ports.KanjiSource
	date time.Time
}

func (s datedKanji) Date() time.Time { return s.date }

// covers: spec 0010 AC-18
func TestKanjiLoad(t *testing.T) {
	today := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		name    string
		before  time.Time
		options LoadOptions
		want    *KanjiLoadResult
		wantErr error
	}{
		{"newer", today.AddDate(0, 0, -7), LoadOptions{SkipUnchanged: true}, &KanjiLoadResult{SourceDate: today, Kanji: 3, Duration: time.Minute}, nil},
		{"unchanged", today, LoadOptions{SkipUnchanged: true}, &KanjiLoadResult{SourceDate: today, Unchanged: true}, nil},
		{"older", today.AddDate(0, 0, 1), LoadOptions{}, nil, domain.ErrOlder},
	} {
		t.Run(tt.name, func(t *testing.T) {
			store := &mockKanjiStore{ReplaceKanjiFn: func(_ time.Time, accept ports.Accept) (int, error) {
				if err := accept.Date(tt.before, today); err != nil {
					return 0, err
				}
				if err := accept.Size(100, 89); !errors.Is(err, domain.ErrTooSmall) {
					t.Errorf("a file with 89%%: %v, want %v", err, domain.ErrTooSmall)
				}
				return 3, nil
			}}

			got, err := NewKanjiLoadService(store, &steppingClock{now: today}).Load(context.Background(), datedKanji{date: today}, tt.options)

			if !errors.Is(err, tt.wantErr) || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Load() = %+v, %v, want %+v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

type listedKanji struct {
	datedKanji
	kanji []*domain.Kanji
	end   error
}

func (s *listedKanji) Next() (*domain.Kanji, error) {
	if len(s.kanji) == 0 {
		return nil, s.end
	}
	next := s.kanji[0]
	s.kanji = s.kanji[1:]
	return next, nil
}

// covers: spec 0010 AC-18. A new format could hide every reading and keep the number
// of kanji, and no option may let that in.
func TestKanjiLoad_RefusesAFileWithoutReadings(t *testing.T) {
	on := &domain.Kanji{Literal: "世", On: []string{"セ"}}
	kun := &domain.Kanji{Literal: "間", Kun: []string{"あいだ"}}
	none := &domain.Kanji{Literal: "界", Meanings: []string{"world"}}
	broken := errors.New("cut off")
	for _, tt := range []struct {
		name  string
		kanji []*domain.Kanji
		end   error
		want  error
	}{
		{"all have one", []*domain.Kanji{on, kun}, io.EOF, nil},
		{"most have one", []*domain.Kanji{on, none, kun}, io.EOF, nil},
		{"few have one", []*domain.Kanji{none, on, none}, io.EOF, domain.ErrNoReading},
		{"a broken file keeps its own error", []*domain.Kanji{none}, broken, broken},
	} {
		t.Run(tt.name, func(t *testing.T) {
			store := &mockKanjiStore{}
			store.ReplaceKanjiFn = func(time.Time, ports.Accept) (int, error) {
				for count := 0; ; count++ {
					if _, err := store.source.Next(); errors.Is(err, io.EOF) {
						return count, nil
					} else if err != nil {
						return 0, err
					}
				}
			}
			source := &listedKanji{kanji: tt.kanji, end: tt.end}

			got, err := NewKanjiLoadService(store, &steppingClock{}).Load(context.Background(), source, LoadOptions{AllowSmaller: true, AllowOlder: true})

			if !errors.Is(err, tt.want) || (got != nil) != (tt.want == nil) {
				t.Fatalf("Load() = %+v, %v, want error %v", got, err, tt.want)
			}
			if got != nil && got.Kanji != len(tt.kanji) {
				t.Errorf("loaded %d kanji, want %d", got.Kanji, len(tt.kanji))
			}
		})
	}
}

// covers: spec 0010 AC-4, AC-15
func TestSearch_Kanji(t *testing.T) {
	date := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	found := ports.Found{
		SourceDate: &date,
		Entries: []*domain.Entry{{
			Writings: []domain.Writing{{Text: "世間"}, {Text: "鬱"}, {Text: "今日"}},
			Readings: []domain.Reading{{Text: "せけん"}},
		}},
		Kanji: map[string]domain.Kanji{
			"世": {Literal: "世", On: []string{"セ"}, Meanings: []string{"world"}},
			"間": {Literal: "間", On: []string{"ケン"}},
		},
	}
	search := func() *SearchResult {
		result, err := NewDictionaryService(&mockRepository{SearchFn: func(context.Context, string, int) (ports.Found, error) {
			return found, nil
		}}).Search(context.Background(), "せけん")
		if err != nil {
			t.Fatal(err)
		}
		return result
	}

	without := search()
	for _, form := range without.Words[0].Forms {
		if form.Parts != nil {
			t.Errorf("without kanji data %s has parts %v", form.Front, form.Parts)
		}
	}
	if without.KanjiSourceDate != nil || len(without.Kanji) != 0 {
		t.Errorf("without kanji data: got %v, %v", without.KanjiSourceDate, without.Kanji)
	}

	found.KanjiSourceDate = &date
	with := search()
	want := map[string][]domain.Part{
		"世間":  {{Kanji: "世", Reading: "せ"}, {Kanji: "間", Reading: "けん"}},
		"鬱":   {{Kanji: "鬱", Reading: "せけん"}},
		"今日":  nil,
		"せけん": {},
	}
	for _, form := range with.Words[0].Forms {
		if !reflect.DeepEqual(form.Parts, want[form.Front]) {
			t.Errorf("%s: got parts %#v, want %#v", form.Front, form.Parts, want[form.Front])
		}
	}
	// 鬱 isn't in the kanji dictionary, and is still there without meanings.
	if got := []domain.Kanji{found.Kanji["世"], found.Kanji["間"], {Literal: "鬱"}}; !reflect.DeepEqual(with.Kanji, got) {
		t.Errorf("got kanji %+v, want %+v", with.Kanji, got)
	}
}

type mockContent struct {
	kanji   map[string]domain.Kanji
	entries []*domain.Entry
}

func (m mockContent) AllKanji(context.Context) (map[string]domain.Kanji, error) { return m.kanji, nil }

func (m mockContent) EachEntry(_ context.Context, use func(*domain.Entry) error) error {
	for _, entry := range m.entries {
		if err := use(entry); err != nil {
			return err
		}
	}
	return nil
}

// covers: spec 0010 AC-17
func TestSplitCheck(t *testing.T) {
	entry := func(writing, reading string, common bool) *domain.Entry {
		return &domain.Entry{Writings: []domain.Writing{{Text: writing, Common: common}}, Readings: []domain.Reading{{Text: reading}}}
	}
	content := mockContent{
		kanji: map[string]domain.Kanji{"世": {On: []string{"セ"}}, "間": {On: []string{"ケン"}}},
		entries: []*domain.Entry{
			entry("世間", "せけん", true), entry("今日", "きょう", true), entry("水", "みず", true),
			entry("大人", "おとな", false), entry("カップ", "かっぷ", true),
		},
	}

	got, err := NewSplitCheckService(content).Check(context.Background())

	if err != nil || got.All != (SplitShare{2, 3}) || got.Several != (SplitShare{1, 2}) || got.Several.Percent() != 50 {
		t.Fatalf("Check() = %+v, %v", got, err)
	}
	if len(got.Samples) != 1 || got.Samples[0].Writing != "世間" || len(got.Failed) != 1 || got.Failed[0].Writing != "今日" {
		t.Errorf("samples %+v, failed %+v", got.Samples, got.Failed)
	}

	if _, err := NewSplitCheckService(mockContent{}).Check(context.Background()); !errors.Is(err, ErrNoDictionary) {
		t.Errorf("without kanji: %v, want %v", err, ErrNoDictionary)
	}
}

// covers: spec 0010 AC-18. Each option lets in only its own case.
func TestKanjiLoad_Options(t *testing.T) {
	today := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		name           string
		options        LoadOptions
		older, smaller error
	}{
		{"none", LoadOptions{}, domain.ErrOlder, domain.ErrTooSmall},
		{"allow smaller", LoadOptions{AllowSmaller: true}, domain.ErrOlder, nil},
		{"allow older", LoadOptions{AllowOlder: true}, nil, domain.ErrTooSmall},
	} {
		t.Run(tt.name, func(t *testing.T) {
			store := &mockKanjiStore{ReplaceKanjiFn: func(loadedAt time.Time, accept ports.Accept) (int, error) {
				if !loadedAt.Equal(today) {
					t.Errorf("loadedAt = %v, want %v", loadedAt, today)
				}
				if err := accept.Date(today, today.AddDate(0, 0, -1)); !errors.Is(err, tt.older) {
					t.Errorf("an older file: %v, want %v", err, tt.older)
				}
				if err := accept.Size(100, 89); !errors.Is(err, tt.smaller) {
					t.Errorf("a file with 89%%: %v, want %v", err, tt.smaller)
				}
				if err := accept.Size(100, 0); !errors.Is(err, domain.ErrNoEntries) {
					t.Errorf("an empty file: %v, want %v", err, domain.ErrNoEntries)
				}
				return 1, nil
			}}
			if _, err := NewKanjiLoadService(store, &steppingClock{now: today}).Load(context.Background(), datedKanji{date: today}, tt.options); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// covers: spec 0010 AC-1. Two words with the same kanji, and it is listed once.
func TestSearch_EachKanjiOnce(t *testing.T) {
	date := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	entry := func(writing, reading string) *domain.Entry {
		return &domain.Entry{Writings: []domain.Writing{{Text: writing}}, Readings: []domain.Reading{{Text: reading}}}
	}
	result, err := NewDictionaryService(&mockRepository{SearchFn: func(context.Context, string, int) (ports.Found, error) {
		return ports.Found{
			KanjiSourceDate: &date,
			Entries:         []*domain.Entry{entry("世間", "せけん"), entry("世界", "せかい")},
			Kanji: map[string]domain.Kanji{
				"世": {Literal: "世", On: []string{"セ"}}, "間": {Literal: "間", On: []string{"ケン"}}, "界": {Literal: "界", On: []string{"カイ"}},
			},
		}, nil
	}}).Search(context.Background(), "せ")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, kanji := range result.Kanji {
		got = append(got, kanji.Literal)
	}
	if want := []string{"世", "間", "界"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got the kanji %v, want %v", got, want)
	}
}

// covers: spec 0010 AC-17. A person reads the samples, so they must not change from
// one run to the next.
func TestSplitCheck_Samples(t *testing.T) {
	content := mockContent{kanji: map[string]domain.Kanji{}}
	first, second := "一丁七万丈三上下不与", "世丘丙両並中丸主久乏"
	for _, a := range first {
		for _, b := range second {
			writing := string(a) + string(b)
			content.kanji[string(a)], content.kanji[string(b)] = domain.Kanji{On: []string{"カ"}}, domain.Kanji{On: []string{"キ"}}
			content.entries = append(content.entries, &domain.Entry{
				// A writing that is only for searching is never on a card.
				Writings: []domain.Writing{{Text: writing, Common: true}, {Text: writing + "々", Common: true, SearchOnly: true}},
				Readings: []domain.Reading{{Text: "かき"}},
			})
		}
	}
	content.entries = append(content.entries, content.entries[0])
	check := func() *SplitCheck {
		result, err := NewSplitCheckService(content).Check(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		return result
	}

	got := check()

	if got.All != (SplitShare{101, 101}) || len(got.Samples) != splitSamples || len(got.Failed) != 0 {
		t.Errorf("got %+v, %d samples and %d failed, want 101 of 101, %d and 0", got.All, len(got.Samples), len(got.Failed), splitSamples)
	}
	if again := check(); !reflect.DeepEqual(got.Samples, again.Samples) {
		t.Error("the same data gave other samples")
	}
	if empty := (SplitShare{}).Percent(); empty != 0 {
		t.Errorf("Percent() of nothing = %v, want 0", empty)
	}
}
