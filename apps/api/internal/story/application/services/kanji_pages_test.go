package services

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/story/domain"
	"github.com/google/uuid"
)

// newKanjiTest has one word, 世間, and a kanji card for 間 that is in review.
func newKanjiTest(t *testing.T) (*storyTest, uuid.UUID, *mockDictionary) {
	t.Helper()
	test, kanjiCard := &storyTest{user: uuid.New()}, uuid.New()
	check := func(userID uuid.UUID) {
		if userID != test.user {
			t.Errorf("asked for the data of %v, want %v", userID, test.user)
		}
	}
	owned := map[string]domain.OwnedKanji{"間": {CardID: &kanjiCard}}
	test.cards = &mockCards{
		WordsWithKanjiFn: func(userID uuid.UUID, _ string) (domain.WordsWithKanji, error) {
			check(userID)
			return domain.WordsWithKanji{Words: []domain.Word{{Front: "世間"}}, HasMore: true}, nil
		},
		LearnerKanjiFn: func(userID uuid.UUID, kanji []string) (map[string]domain.OwnedKanji, error) {
			check(userID)
			if !slices.Equal(kanji, []string{"間"}) {
				t.Errorf("asked about %v, want 間", kanji)
			}
			return owned, nil
		},
		KanjiInUseFn: func(userID uuid.UUID) (domain.KanjiInUse, error) {
			check(userID)
			return domain.KanjiInUse{Counts: []domain.KanjiCount{{Kanji: "世", Words: 1}, {Kanji: "間", Words: 1}}, Owned: owned}, nil
		},
	}
	test.reviews = &mockReviews{InReviewFn: func(userID uuid.UUID, cardIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
		check(userID)
		if !slices.Equal(cardIDs, []uuid.UUID{kanjiCard}) {
			t.Errorf("asked about the cards %v, want %v", cardIDs, kanjiCard)
		}
		return map[uuid.UUID]bool{kanjiCard: true}, nil
	}}
	test.stories = &fakeStories{t: t, wantUser: test.user, kanji: map[domain.Subject]string{{Kanji: "間", Reading: "けん"}: "Ken"}}
	dictionary := &mockDictionary{
		ExplainKanjiFn: func(string, []domain.Word) (domain.KanjiFacts, error) {
			return domain.KanjiFacts{SourceDate: &now, Meanings: []string{"interval"}, InWords: [][]domain.Reading{{{Base: "けん", Sounds: []string{"けん"}}}}}, nil
		},
		KanjiMeaningsFn: func(kanji []string) (*time.Time, map[string]string, error) {
			if !slices.Equal(kanji, []string{"世", "間"}) {
				t.Errorf("asked what %v mean, want 世 and 間 at once", kanji)
			}
			return &now, map[string]string{"間": "interval"}, nil
		},
	}
	test.service = NewStoryService(test.stories, test.cards, dictionary, test.reviews, fixedClock{})
	return test, kanjiCard, dictionary
}

// covers: spec 0013 AC-3, AC-7, AC-8, AC-10, AC-15
func TestReadKanji(t *testing.T) {
	test, kanjiCard, _ := newKanjiTest(t)
	got, err := test.service.ReadKanji(context.Background(), test.user, "間")
	want := &domain.KanjiPage{
		Kanji: "間", Meanings: []string{"interval"}, KanjiSourceDate: &now,
		Progress: domain.ProgressLearned, KanjiCardID: &kanjiCard, HasMore: true,
		Readings: []domain.ReadingGroup{{
			Base: "けん", Story: "Ken", Words: []domain.WordInGroup{{Word: domain.Word{Front: "世間"}, Sounds: []string{"けん"}}},
		}},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("ReadKanji() = %+v, %v, want %+v", got, err, want)
	}
	if test.stories.writes != 0 {
		t.Error("reading a page wrote something")
	}
}

// covers: spec 0013 AC-9
func TestReadKanji_RefusedBeforeReading(t *testing.T) {
	for _, text := range []string{"", "ま", "時間", "々", "a"} {
		test, _, dictionary := newKanjiTest(t)
		dictionary.ExplainKanjiFn = nil // Would panic.
		if got, err := test.service.ReadKanji(context.Background(), test.user, text); got != nil || !errors.Is(err, domain.ErrNotOneKanji) {
			t.Errorf("%q: got %v, %v, want %v", text, got, err, domain.ErrNotOneKanji)
		}
		if reads := test.cards.calls + test.cards.learnerCalls + test.stories.calls + test.reviews.calls; reads != 0 {
			t.Errorf("%q: %d reads, want none", text, reads)
		}
	}
}

// covers: spec 0013 AC-11, AC-12, AC-15, AC-18
func TestListKanji(t *testing.T) {
	test, _, _ := newKanjiTest(t)
	got, err := test.service.ListKanji(context.Background(), test.user)
	want := &domain.KanjiList{KanjiSourceDate: &now, Kanji: []domain.ListedKanji{
		{Literal: "世", Words: 1, Progress: domain.ProgressNoCard},
		{Literal: "間", Meaning: "interval", Words: 1, Progress: domain.ProgressLearned},
	}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("ListKanji() = %+v, %v, want %+v", got, err, want)
	}
	if test.reviews.calls != 1 {
		t.Errorf("asked %d times for the states, want once", test.reviews.calls)
	}
}

// covers: spec 0013 AC-8
func TestReadKanji_WithoutAKanjiCardAsksForNoState(t *testing.T) {
	test, _, _ := newKanjiTest(t)
	test.cards.LearnerKanjiFn = func(uuid.UUID, []string) (map[string]domain.OwnedKanji, error) {
		return map[string]domain.OwnedKanji{"間": {}}, nil
	}
	page, err := test.service.ReadKanji(context.Background(), test.user, "間")
	if err != nil || page.Progress != domain.ProgressLearned || page.KanjiCardID != nil || test.reviews.calls != 0 {
		t.Errorf("got %+v, %v after %d questions about states", page, err, test.reviews.calls)
	}
}

func TestKanjiPages_FailuresArePassedThrough(t *testing.T) {
	errDatabase := errors.New("connection refused")
	for name, fail := range map[string]func(*storyTest, *mockDictionary){
		"cards": func(s *storyTest, _ *mockDictionary) {
			s.cards.WordsWithKanjiFn = func(uuid.UUID, string) (domain.WordsWithKanji, error) { return domain.WordsWithKanji{}, errDatabase }
			s.cards.KanjiInUseFn = func(uuid.UUID) (domain.KanjiInUse, error) { return domain.KanjiInUse{}, errDatabase }
		},
		"dictionary": func(_ *storyTest, d *mockDictionary) {
			d.ExplainKanjiFn = func(string, []domain.Word) (domain.KanjiFacts, error) { return domain.KanjiFacts{}, errDatabase }
			d.KanjiMeaningsFn = func([]string) (*time.Time, map[string]string, error) { return nil, nil, errDatabase }
		},
		"states": func(s *storyTest, _ *mockDictionary) {
			s.reviews.InReviewFn = func(uuid.UUID, []uuid.UUID) (map[uuid.UUID]bool, error) { return nil, errDatabase }
		},
	} {
		t.Run(name, func(t *testing.T) {
			test, _, dictionary := newKanjiTest(t)
			fail(test, dictionary)
			if got, err := test.service.ReadKanji(context.Background(), test.user, "間"); got != nil || !errors.Is(err, errDatabase) {
				t.Errorf("ReadKanji() = %v, %v, want %v", got, err, errDatabase)
			}
			if got, err := test.service.ListKanji(context.Background(), test.user); got != nil || !errors.Is(err, errDatabase) {
				t.Errorf("ListKanji() = %v, %v, want %v", got, err, errDatabase)
			}
		})
	}
}

// The dictionary answers by position, so it must get the words as the cards came.
//
// covers: spec 0013 AC-1, AC-3, AC-4
func TestReadKanji_AsksTheDictionaryAboutTheWords(t *testing.T) {
	test, _, dictionary := newKanjiTest(t)
	words := []domain.Word{{Front: "人間", Reading: "にんげん", StoredSounds: []string{"げん"}}, {Front: "時間", Reading: "じかん"}}
	test.cards.WordsWithKanjiFn = func(_ uuid.UUID, kanji string) (domain.WordsWithKanji, error) {
		if kanji != "間" {
			t.Errorf("asked for the words with %s, want 間", kanji)
		}
		return domain.WordsWithKanji{Words: words}, nil
	}
	dictionary.ExplainKanjiFn = func(kanji string, got []domain.Word) (domain.KanjiFacts, error) {
		if kanji != "間" || !reflect.DeepEqual(got, words) {
			t.Errorf("asked about %s in %+v, want 間 in %+v", kanji, got, words)
		}
		return domain.KanjiFacts{On: []string{"カン", "ケン"}, Kun: []string{"ま"}, InWords: make([][]domain.Reading, len(got))}, nil
	}
	page, err := test.service.ReadKanji(context.Background(), test.user, "間")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(page.On, []string{"カン", "ケン"}) || !slices.Equal(page.Kun, []string{"ま"}) {
		t.Errorf("on'yomi %v and kun'yomi %v, want カン, ケン and ま", page.On, page.Kun)
	}
}

// A page without your stories or progress would look as if you had lost them.
//
// covers: spec 0013 AC-7, AC-8
func TestReadKanji_FailsWithoutStoriesOrProgress(t *testing.T) {
	errDatabase := errors.New("connection refused")
	for name, fail := range map[string]func(*storyTest){
		"stories": func(s *storyTest) { s.stories.err = errDatabase },
		"progress": func(s *storyTest) {
			s.cards.LearnerKanjiFn = func(uuid.UUID, []string) (map[string]domain.OwnedKanji, error) { return nil, errDatabase }
		},
	} {
		t.Run(name, func(t *testing.T) {
			test, _, _ := newKanjiTest(t)
			fail(test)
			if got, err := test.service.ReadKanji(context.Background(), test.user, "間"); got != nil || !errors.Is(err, errDatabase) {
				t.Errorf("ReadKanji() = %v, %v, want %v", got, err, errDatabase)
			}
		})
	}
}

// One question for each kanji card would be an N+1.
//
// covers: spec 0013 AC-11, AC-18
func TestListKanji_AsksForAllStatesAtOnce(t *testing.T) {
	test, _, dictionary := newKanjiTest(t)
	learned, learning := uuid.New(), uuid.New()
	test.cards.KanjiInUseFn = func(uuid.UUID) (domain.KanjiInUse, error) {
		return domain.KanjiInUse{Owned: map[string]domain.OwnedKanji{"世": {CardID: &learned}, "間": {CardID: &learning}, "水": {}}}, nil
	}
	test.reviews.InReviewFn = func(_ uuid.UUID, cardIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
		if len(cardIDs) != 2 || !slices.Contains(cardIDs, learned) || !slices.Contains(cardIDs, learning) {
			t.Errorf("asked about %v, want both kanji cards", cardIDs)
		}
		return map[uuid.UUID]bool{learned: true}, nil
	}
	dictionary.KanjiMeaningsFn = func([]string) (*time.Time, map[string]string, error) { return nil, nil, nil }

	list, err := test.service.ListKanji(context.Background(), test.user)
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.ListedKanji{
		{Literal: "世", Progress: domain.ProgressLearned},
		{Literal: "水", Progress: domain.ProgressLearned},
		{Literal: "間", Progress: domain.ProgressLearning},
	}
	if !slices.Equal(list.Kanji, want) || test.reviews.calls != 1 {
		t.Errorf("got %+v after %d questions about states, want %+v after one", list.Kanji, test.reviews.calls, want)
	}
}
