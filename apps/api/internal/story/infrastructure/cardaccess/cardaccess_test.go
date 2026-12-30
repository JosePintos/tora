package cardaccess

import (
	"context"
	"errors"
	"reflect"
	"testing"

	cardservices "github.com/JosePintos/tora/apps/api/internal/card/application/services"
	carddomain "github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/JosePintos/tora/apps/api/internal/story/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/story/domain"
	"github.com/google/uuid"
)

type mockCards struct {
	GetOwnedWithKanjiFn func() (*carddomain.Card, []carddomain.KanjiReading, error)
	LearnerKanjiFn      func(userID uuid.UUID, kanji []string) (map[string]carddomain.LearnerKanji, error)
	WordsWithKanjiFn    func(userID uuid.UUID, kanji string) ([]cardservices.WordWithKanji, bool, error)
	KanjiInUseFn        func(userID uuid.UUID) ([]carddomain.KanjiCount, map[string]carddomain.LearnerKanji, error)
}

func (m mockCards) WordsWithKanji(_ context.Context, userID uuid.UUID, kanji string) ([]cardservices.WordWithKanji, bool, error) {
	return m.WordsWithKanjiFn(userID, kanji)
}

func (m mockCards) KanjiInUse(_ context.Context, userID uuid.UUID) ([]carddomain.KanjiCount, map[string]carddomain.LearnerKanji, error) {
	return m.KanjiInUseFn(userID)
}

// covers: spec 0013 AC-2, AC-6, AC-10, AC-15
func TestWordsWithKanji(t *testing.T) {
	user, id := uuid.New(), uuid.New()
	adapter := New(mockCards{WordsWithKanjiFn: func(userID uuid.UUID, kanji string) ([]cardservices.WordWithKanji, bool, error) {
		if userID != user || kanji != "間" {
			t.Errorf("asked for %s of %v", kanji, userID)
		}
		return []cardservices.WordWithKanji{{
			Card: &carddomain.Card{ID: id, Front: "世間", Reading: "せけん", Back: "society"}, Sounds: []string{"けん"},
		}}, true, nil
	}})
	want := domain.WordsWithKanji{HasMore: true, Words: []domain.Word{
		{CardID: id, Front: "世間", Reading: "せけん", Back: "society", StoredSounds: []string{"けん"}},
	}}
	if got, err := adapter.WordsWithKanji(context.Background(), user, "間"); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("WordsWithKanji() = %+v, %v, want %+v", got, err, want)
	}

	errDatabase := errors.New("connection refused")
	broken := New(mockCards{WordsWithKanjiFn: func(uuid.UUID, string) ([]cardservices.WordWithKanji, bool, error) { return nil, false, errDatabase }})
	if _, err := broken.WordsWithKanji(context.Background(), user, "間"); !errors.Is(err, errDatabase) {
		t.Errorf("WordsWithKanji() = %v, want %v", err, errDatabase)
	}
}

// covers: spec 0013 AC-11, AC-12, AC-15
func TestKanjiInUse(t *testing.T) {
	user, id := uuid.New(), uuid.New()
	adapter := New(mockCards{KanjiInUseFn: func(userID uuid.UUID) ([]carddomain.KanjiCount, map[string]carddomain.LearnerKanji, error) {
		if userID != user {
			t.Errorf("asked for the kanji of %v", userID)
		}
		return []carddomain.KanjiCount{{Kanji: "世", Words: 2}}, map[string]carddomain.LearnerKanji{"世": {CardID: &id}, "間": {}}, nil
	}})
	want := domain.KanjiInUse{
		Counts: []domain.KanjiCount{{Kanji: "世", Words: 2}},
		Owned:  map[string]domain.OwnedKanji{"世": {CardID: &id}, "間": {}},
	}
	if got, err := adapter.KanjiInUse(context.Background(), user); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("KanjiInUse() = %+v, %v, want %+v", got, err, want)
	}

	errDatabase := errors.New("connection refused")
	broken := New(mockCards{KanjiInUseFn: func(uuid.UUID) ([]carddomain.KanjiCount, map[string]carddomain.LearnerKanji, error) {
		return nil, nil, errDatabase
	}})
	if _, err := broken.KanjiInUse(context.Background(), user); !errors.Is(err, errDatabase) {
		t.Errorf("KanjiInUse() = %v, want %v", err, errDatabase)
	}
}

func (m mockCards) GetOwnedWithKanji(context.Context, uuid.UUID, uuid.UUID) (*carddomain.Card, []carddomain.KanjiReading, error) {
	return m.GetOwnedWithKanjiFn()
}

func (m mockCards) LearnerKanji(_ context.Context, userID uuid.UUID, kanji []string) (map[string]carddomain.LearnerKanji, error) {
	return m.LearnerKanjiFn(userID, kanji)
}

// covers: spec 0012 AC-6, AC-15
func TestLearnerKanji(t *testing.T) {
	user, cardID := uuid.New(), uuid.New()
	adapter := New(mockCards{LearnerKanjiFn: func(userID uuid.UUID, kanji []string) (map[string]carddomain.LearnerKanji, error) {
		if userID != user || !reflect.DeepEqual(kanji, []string{"世", "間", "界"}) {
			t.Errorf("asked for %v of %v", kanji, userID)
		}
		return map[string]carddomain.LearnerKanji{"世": {CardID: &cardID}, "間": {}}, nil
	}})
	want := map[string]domain.OwnedKanji{"世": {CardID: &cardID}, "間": {}}
	if got, err := adapter.LearnerKanji(context.Background(), user, []string{"世", "間", "界"}); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("LearnerKanji() = %v, %v, want %v", got, err, want)
	}

	errDatabase := errors.New("connection refused")
	broken := New(mockCards{LearnerKanjiFn: func(uuid.UUID, []string) (map[string]carddomain.LearnerKanji, error) { return nil, errDatabase }})
	if _, err := broken.LearnerKanji(context.Background(), user, nil); !errors.Is(err, errDatabase) {
		t.Errorf("LearnerKanji() = %v, want %v", err, errDatabase)
	}
}

func TestCard(t *testing.T) {
	id := uuid.New()
	adapter := New(mockCards{GetOwnedWithKanjiFn: func() (*carddomain.Card, []carddomain.KanjiReading, error) {
		return &carddomain.Card{ID: id, Front: "紙", Reading: "がみ", KanjiWord: "手紙"},
			[]carddomain.KanjiReading{{Position: 0, Kanji: "紙", Reading: "がみ"}}, nil
	}})
	got, err := adapter.Card(context.Background(), uuid.New(), id)
	want := domain.Card{ID: id, Front: "紙", Reading: "がみ", IsKanjiCard: true, Sounds: []domain.Sound{{Kanji: "紙", Text: "がみ"}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Card() = %+v, %v, want %+v", got, err, want)
	}

	errDatabase := errors.New("connection refused")
	for from, want := range map[error]error{cardservices.ErrCardNotFound: ports.ErrCardNotFound, errDatabase: errDatabase} {
		adapter := New(mockCards{GetOwnedWithKanjiFn: func() (*carddomain.Card, []carddomain.KanjiReading, error) { return nil, nil, from }})
		if _, err := adapter.Card(context.Background(), uuid.New(), id); !errors.Is(err, want) {
			t.Errorf("Card() = %v, want %v", err, want)
		}
	}
}
