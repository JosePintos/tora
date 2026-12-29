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
