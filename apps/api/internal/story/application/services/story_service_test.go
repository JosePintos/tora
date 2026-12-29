package services

import (
	"context"
	"errors"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/story/application/commands"
	"github.com/JosePintos/tora/apps/api/internal/story/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/story/domain"
	"github.com/google/uuid"
)

var now = time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)

type fixedClock struct{}

func (fixedClock) Now() time.Time { return now }

// fakeStories keeps the stories of one user in memory, and counts every call.
type fakeStories struct {
	t        *testing.T
	word     string
	kanji    map[domain.Subject]string
	calls    int
	writes   int
	wantUser uuid.UUID
	err      error
}

func (f *fakeStories) WordStory(context.Context, uuid.UUID) (string, error) {
	f.calls++
	return f.word, f.err
}

func (f *fakeStories) SaveWordStory(_ context.Context, _ uuid.UUID, story string, at time.Time) error {
	f.write(at)
	f.word = story
	return f.err
}

func (f *fakeStories) RemoveWordStory(context.Context, uuid.UUID) error {
	f.write(now)
	f.word = ""
	return f.err
}

func (f *fakeStories) KanjiStories(_ context.Context, userID uuid.UUID, _ []string) (map[domain.Subject]string, error) {
	f.calls++
	f.checkUser(userID)
	return maps.Clone(f.kanji), f.err
}

func (f *fakeStories) SaveKanjiStory(_ context.Context, userID uuid.UUID, subject domain.Subject, story string, at time.Time) error {
	f.write(at)
	f.checkUser(userID)
	f.kanji[subject] = story
	return f.err
}

func (f *fakeStories) RemoveKanjiStory(_ context.Context, userID uuid.UUID, subject domain.Subject) error {
	f.write(now)
	f.checkUser(userID)
	delete(f.kanji, subject)
	return f.err
}

func (f *fakeStories) write(at time.Time) {
	f.calls++
	f.writes++
	if !at.Equal(now) {
		f.t.Errorf("saved at %v, want the time of the clock, %v", at, now)
	}
}

func (f *fakeStories) checkUser(userID uuid.UUID) {
	if userID != f.wantUser {
		f.t.Errorf("asked for the stories of %v, want %v", userID, f.wantUser)
	}
}

type mockCards struct {
	calls  int
	CardFn func(userID, cardID uuid.UUID) (domain.Card, error)
}

func (m *mockCards) Card(_ context.Context, userID, cardID uuid.UUID) (domain.Card, error) {
	m.calls++
	return m.CardFn(userID, cardID)
}

type mockDictionary struct {
	ExplainFn func(domain.Card) (*domain.Page, error)
}

func (m mockDictionary) Explain(_ context.Context, card domain.Card) (*domain.Page, error) {
	return m.ExplainFn(card)
}

type storyTest struct {
	user, card uuid.UUID
	cards      *mockCards
	stories    *fakeStories
	service    *StoryService
}

// newStoryTest has one card, and a dictionary that explains its kanji with readings.
func newStoryTest(t *testing.T, card domain.Card, readings map[string][]domain.Reading) *storyTest {
	t.Helper()
	test := &storyTest{user: uuid.New(), card: uuid.New()}
	card.ID = test.card
	test.cards = &mockCards{CardFn: func(userID, cardID uuid.UUID) (domain.Card, error) {
		if userID != test.user || cardID != test.card {
			return domain.Card{}, ports.ErrCardNotFound
		}
		return card, nil
	}}
	test.stories = &fakeStories{t: t, kanji: map[domain.Subject]string{}, wantUser: test.user}
	dictionary := mockDictionary{ExplainFn: func(card domain.Card) (*domain.Page, error) {
		page := &domain.Page{}
		for _, r := range card.Front {
			if own, ok := readings[string(r)]; ok {
				page.Kanji = append(page.Kanji, domain.Kanji{Literal: string(r), Readings: own})
			}
		}
		return page, nil
	}}
	test.service = NewStoryService(test.stories, test.cards, dictionary, fixedClock{})
	return test
}

func tegami(t *testing.T) *storyTest {
	return newStoryTest(t, domain.Card{Front: "手紙", Reading: "てがみ"}, map[string][]domain.Reading{
		"手": {{Base: "て", Sounds: []string{"て"}}},
		"紙": {{Base: "かみ", Sounds: []string{"がみ"}}},
	})
}

func (s *storyTest) saveWord(story string) (string, error) {
	return s.service.SaveWordStory(context.Background(), commands.SaveWordStoryCommand{UserID: s.user, CardID: s.card, Story: story})
}

func (s *storyTest) saveKanji(kanji string, reading *string, story string) (string, error) {
	return s.service.SaveKanjiStory(context.Background(), commands.SaveKanjiStoryCommand{
		UserID: s.user, CardID: s.card, Kanji: kanji, Reading: reading, Story: story,
	})
}

func (s *storyTest) page(t *testing.T) *domain.Page {
	t.Helper()
	page, err := s.service.Page(context.Background(), s.user, s.card)
	if err != nil {
		t.Fatal(err)
	}
	return page
}

// covers: spec 0011 AC-1, AC-2, AC-7, AC-12
func TestStories_SaveAndRemove(t *testing.T) {
	test := tegami(t)
	kami := "かみ"

	if got, err := test.saveWord("  Paper in a hand.\nA letter. "); err != nil || got != "Paper in a hand.\nA letter." {
		t.Fatalf("SaveWordStory() = %q, %v", got, err)
	}
	if got, err := test.saveKanji("紙", &kami, "a god of paper"); err != nil || got != "a god of paper" {
		t.Fatalf("SaveKanjiStory() = %q, %v", got, err)
	}
	if _, err := test.saveKanji("紙", nil, "threads"); err != nil {
		t.Fatal(err)
	}

	page := test.page(t)
	paper := page.Kanji[1]
	if page.WordStory != "Paper in a hand.\nA letter." || paper.MeaningStory != "threads" || paper.Readings[0].Story != "a god of paper" {
		t.Errorf("got %+v", page)
	}
	if hand := page.Kanji[0]; hand.MeaningStory != "" || hand.Readings[0].Story != "" {
		t.Errorf("手 got a story of 紙: %+v", hand)
	}

	for range 2 { // Again is no error.
		if got, err := test.saveWord(" \n"); err != nil || got != "" {
			t.Errorf("remove the word story: %q, %v", got, err)
		}
		if got, err := test.saveKanji("紙", &kami, ""); err != nil || got != "" {
			t.Errorf("remove the kanji story: %q, %v", got, err)
		}
	}
	if len(test.stories.kanji) != 1 || test.stories.word != "" {
		t.Errorf("left %q and %v, want only the meaning", test.stories.word, test.stories.kanji)
	}
}

// covers: spec 0011 AC-12, AC-16
func TestStories_Refused(t *testing.T) {
	text := func(s string) *string { return &s }
	long := strings.Repeat("あ", domain.MaxStoryLength+1)
	for _, tt := range []struct {
		name string
		save func(*storyTest) (string, error)
		want error
	}{
		{"a word story that is too long", func(s *storyTest) (string, error) { return s.saveWord(long) }, domain.ErrStoryTooLong},
		{"a word story with a null character", func(s *storyTest) (string, error) { return s.saveWord("a\x00") }, domain.ErrStoryCharacter},
		{"a kanji story that is too long", func(s *storyTest) (string, error) { return s.saveKanji("紙", nil, long) }, domain.ErrStoryTooLong},
		{"the sound instead of the reading", func(s *storyTest) (string, error) { return s.saveKanji("紙", text("がみ"), "x") }, domain.ErrNotOnPage},
		{"a reading of another kanji", func(s *storyTest) (string, error) { return s.saveKanji("紙", text("て"), "x") }, domain.ErrNotOnPage},
		{"an empty reading", func(s *storyTest) (string, error) { return s.saveKanji("紙", text(""), "x") }, domain.ErrNoReading},
		{"removing with an empty reading", func(s *storyTest) (string, error) { return s.saveKanji("紙", text(""), "") }, domain.ErrNoReading},
		{"a reading with a null character", func(s *storyTest) (string, error) { return s.saveKanji("紙", text("\x00"), "") }, domain.ErrReadingCharacter},
		{"another kanji", func(s *storyTest) (string, error) { return s.saveKanji("間", nil, "x") }, domain.ErrKanjiNotInFront},
		{"removing for another kanji", func(s *storyTest) (string, error) { return s.saveKanji("間", nil, "") }, domain.ErrKanjiNotInFront},
		{"two kanji at once", func(s *storyTest) (string, error) { return s.saveKanji("手紙", nil, "x") }, domain.ErrKanjiNotInFront},
		{"no kanji", func(s *storyTest) (string, error) { return s.saveKanji("", nil, "x") }, domain.ErrKanjiNotInFront},
	} {
		t.Run(tt.name, func(t *testing.T) {
			test := tegami(t)
			if got, err := tt.save(test); got != "" || !errors.Is(err, tt.want) {
				t.Errorf("got %q, %v, want %v", got, err, tt.want)
			}
			if test.stories.writes != 0 {
				t.Error("something was written")
			}
			if tooLate := errors.Is(tt.want, domain.ErrStoryTooLong) && test.cards.calls != 0; tooLate {
				t.Error("the card was read before the text was checked")
			}
		})
	}

	t.Run("the longest story", func(t *testing.T) {
		if _, err := tegami(t).saveWord(" " + strings.TrimSuffix(long, "あ") + " "); err != nil {
			t.Errorf("1,000 characters: %v", err)
		}
	})
}

// A front with too many kanji has none on its page, and a reading can leave the page.
//
// covers: spec 0011 AC-12, AC-16
func TestStories_RemoveWhatThePageNoLongerHas(t *testing.T) {
	test := newStoryTest(t, domain.Card{Front: "紙"}, nil)
	gone := "かみ"
	test.stories.kanji[domain.Subject{Kanji: "紙", Reading: gone}] = "old"

	if _, err := test.saveKanji("紙", &gone, "new"); !errors.Is(err, domain.ErrNotOnPage) {
		t.Errorf("change it: %v, want %v", err, domain.ErrNotOnPage)
	}
	if _, err := test.saveKanji("紙", nil, "new"); !errors.Is(err, domain.ErrNotOnPage) {
		t.Errorf("write about the meaning: %v, want %v", err, domain.ErrNotOnPage)
	}
	if _, err := test.saveKanji("紙", &gone, ""); err != nil || len(test.stories.kanji) != 0 {
		t.Errorf("remove it: %v, left %v", err, test.stories.kanji)
	}
}

// covers: spec 0011 AC-8, AC-16, AC-18
func TestStories_KanjiCard(t *testing.T) {
	card := domain.Card{Front: "間", Reading: "けん", IsKanjiCard: true}
	stories := map[domain.Subject]string{
		{Kanji: "間", Reading: "かん"}:  "time",
		{Kanji: "間", Reading: "あいだ"}: "between",
		{Kanji: "間", Reading: "けん"}:  "world",
		{Kanji: "間"}:                 "gate",
	}
	bases := func(page *domain.Page) string {
		var got []string
		for _, r := range page.Kanji[0].Readings {
			got = append(got, r.Base+":"+strings.Join(r.Sounds, "+")+":"+r.Story)
		}
		return strings.Join(got, " ")
	}
	own := map[string][]domain.Reading{"間": {{Base: "けん", Sounds: []string{"けん"}}}}

	test := newStoryTest(t, card, own)
	test.stories.word = "must never show"
	test.stories.kanji = stories
	page := test.page(t)
	if got, want := bases(page), "けん:けん:world あいだ::between かん::time"; got != want || page.Kanji[0].MeaningStory != "gate" || page.WordStory != "" {
		t.Errorf("got %s and %+v, want %s", got, page, want)
	}
	other := "かん"
	if _, err := test.saveKanji("間", &other, "a new one"); err != nil {
		t.Errorf("change another reading of the page: %v", err)
	}
	if _, err := test.saveWord("x"); !errors.Is(err, domain.ErrWordStoryOnKanjiCard) {
		t.Errorf("a word story: %v, want %v", err, domain.ErrWordStoryOnKanjiCard)
	}

	t.Run("without kanji data", func(t *testing.T) {
		test := newStoryTest(t, card, map[string][]domain.Reading{"間": nil})
		test.stories.kanji = stories
		if got, want := bases(test.page(t)), "あいだ::between かん::a new one けん::world"; got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	})
	t.Run("a word shows only its own readings", func(t *testing.T) {
		test := newStoryTest(t, domain.Card{Front: "世間"}, own)
		test.stories.kanji = stories
		if got, want := bases(test.page(t)), "けん:けん:world"; got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	})
}

// covers: spec 0011 AC-15
func TestStories_AnotherUsersCard(t *testing.T) {
	test := tegami(t)
	test.user = uuid.New()
	test.cards.CardFn = func(uuid.UUID, uuid.UUID) (domain.Card, error) { return domain.Card{}, ports.ErrCardNotFound }

	_, pageErr := test.service.Page(context.Background(), test.user, test.card)
	_, wordErr := test.saveWord("x")
	_, kanjiErr := test.saveKanji("紙", nil, "x")
	_, removeErr := test.saveKanji("紙", nil, "")
	for name, err := range map[string]error{"page": pageErr, "word": wordErr, "kanji": kanjiErr, "remove": removeErr} {
		if !errors.Is(err, ports.ErrCardNotFound) {
			t.Errorf("%s: %v, want %v", name, err, ports.ErrCardNotFound)
		}
	}
	if test.stories.calls != 0 {
		t.Error("stories were read or written before the check")
	}
}

func TestStories_Failures(t *testing.T) {
	errDatabase := errors.New("connection refused")
	test := tegami(t)
	test.stories.err = errDatabase

	page, pageErr := test.service.Page(context.Background(), test.user, test.card)
	word, wordErr := test.saveWord("x")
	kanji, kanjiErr := test.saveKanji("紙", nil, "x")
	if page != nil || word != "" || kanji != "" {
		t.Errorf("got %v, %q and %q with an error", page, word, kanji)
	}
	for name, err := range map[string]error{"page": pageErr, "word": wordErr, "kanji": kanjiErr} {
		if !errors.Is(err, errDatabase) {
			t.Errorf("%s: %v, want %v", name, err, errDatabase)
		}
	}
}

// covers: spec 0011 AC-7
func TestStories_WordWithoutKanji(t *testing.T) {
	test := newStoryTest(t, domain.Card{Front: "カップ", Reading: "カップ"}, nil)
	if got, err := test.saveWord("a cup"); err != nil || got != "a cup" {
		t.Fatalf("SaveWordStory() = %q, %v", got, err)
	}
	if page := test.page(t); page.WordStory != "a cup" || len(page.Kanji) != 0 {
		t.Errorf("got %+v, want only the word story", page)
	}
}

// The word story doesn't need the dictionary, and a kanji story can't be checked
// without it.
//
// covers: spec 0011 AC-16
func TestStories_DictionaryFailure(t *testing.T) {
	errDictionary := errors.New("connection refused")
	test := tegami(t)
	broken := mockDictionary{ExplainFn: func(domain.Card) (*domain.Page, error) { return nil, errDictionary }}
	test.service = NewStoryService(test.stories, test.cards, broken, fixedClock{})

	if page, err := test.service.Page(context.Background(), test.user, test.card); page != nil || !errors.Is(err, errDictionary) {
		t.Errorf("Page() = %+v, %v, want %v", page, err, errDictionary)
	}
	if got, err := test.saveKanji("紙", nil, "x"); got != "" || !errors.Is(err, errDictionary) || test.stories.writes != 0 {
		t.Errorf("SaveKanjiStory() = %q, %v after %d writes, want %v before any", got, err, test.stories.writes, errDictionary)
	}
	if _, err := test.saveWord("x"); err != nil {
		t.Errorf("SaveWordStory(): %v", err)
	}
	if _, err := test.saveKanji("紙", nil, ""); err != nil {
		t.Errorf("remove a kanji story: %v", err)
	}
}
